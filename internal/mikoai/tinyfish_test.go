package mikoai

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

func webResponse(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}
}

func mockWeb(t *testing.T) *TinyFish {
	tf := newTinyFish("fake-key")
	tf.client.Transport = transport(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("X-API-Key") != "fake-key" || r.URL.Scheme != "https" {
			t.Error("missing authentication or TLS")
		}
		switch r.URL.Host {
		case "api.search.tinyfish.ai":
			if r.Method != "GET" || r.URL.Query().Get("query") != "example" {
				t.Error("unexpected search request")
			}
			return webResponse(200, `{"results":[{"title":"Result One","url":"https://example.com/","snippet":"sample"}]}`), nil
		case "api.fetch.tinyfish.ai":
			var body struct {
				URLs   []string
				Format string
			}
			if r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" ||
				json.NewDecoder(r.Body).Decode(&body) != nil || body.Format != "markdown" ||
				len(body.URLs) != 1 || body.URLs[0] != "https://example.com/" {
				t.Error("unexpected fetch request")
			}
			return webResponse(200, `{"results":[{"text":"Page contents"}]}`), nil
		default:
			return nil, errors.New("unexpected host")
		}
	})
	return tf
}

func TestLiveTinyFish(t *testing.T) {
	if testing.Short() || os.Getenv("MIKOAI_LIVE_TEST") != "1" {
		t.Skip("opt in with MIKOAI_LIVE_TEST=1")
	}
	tf, err := LoadTinyFish()
	if err != nil {
		t.Fatal(err)
	}
	if tf == nil {
		t.Fatal("missing tinyfish.key")
	}
	t.Run("search", func(t *testing.T) {
		result, err := tf.search(t.Context(), "Go programming language official documentation")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(result, "URL: https://") {
			t.Error("no HTTPS search results")
		}
	})
	t.Run("fetch", func(t *testing.T) {
		result, err := tf.fetch(t.Context(), "https://example.com/")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(result, "documentation examples") {
			t.Error("missing example page text")
		}
	})
}

func TestTinyFishConfig(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	if tf, err := LoadTinyFish(); tf != nil || err != nil {
		t.Fatal("missing key should disable web tools")
	}
	path := filepath.Join(dir, "mikoai", "tinyfish.key")
	if err := os.Mkdir(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"", "one\ntwo", strings.Repeat("x", 1025), "fake-key\n"} {
		if err := os.WriteFile(path, []byte(key), 0600); err != nil {
			t.Fatal(err)
		}
		tf, err := LoadTinyFish()
		if key == "fake-key\n" {
			if err != nil || tf == nil || tf.key != "fake-key" {
				t.Fatal("failed to load key")
			}
		} else if err == nil || tf != nil {
			t.Error("accepted invalid key")
		}
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if tf, err := LoadTinyFish(); err == nil || tf != nil {
		t.Error("accepted exposed key")
	}
}

func TestTinyFishCancel(t *testing.T) {
	tf := newTinyFish("fake-key")
	tf.client.Transport = transport(func(r *http.Request) (*http.Response, error) {
		return nil, r.Context().Err()
	})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := tf.fetch(ctx, "https://example.com"); !errors.Is(err, context.Canceled) {
		t.Error(err)
	}
}

func TestPageLimit(t *testing.T) {
	tf := newTinyFish("fake-key")
	tf.client.Transport = transport(func(r *http.Request) (*http.Response, error) {
		return webResponse(200, `{"results":[{"text":"`+strings.Repeat("€", maxPageBytes)+`"}]}`), nil
	})
	got, err := tf.fetch(t.Context(), "https://example.com")
	if err != nil || !utf8.ValidString(got) || len(got) > maxPageBytes+150 || !strings.HasSuffix(got, "[truncated]") {
		t.Error("expected bounded UTF-8 page", err)
	}
}

func TestWebInputValidation(t *testing.T) {
	tf := newTinyFish("fake-key")
	tf.client.Transport = transport(func(*http.Request) (*http.Response, error) {
		t.Fatal("invalid input sent to provider")
		return nil, nil
	})
	for _, raw := range []string{"", "not a URL", "file:///etc/passwd", "http://localhost:8080", "http://a.localhost.", "http://printer.local", "http://192.168.1.1", "http://100.64.0.1", "http://127.1", "http://[::1]", "http://[::ffff:127.0.0.1]", "http://169.254.169.254", "https://user:pass@example.com", "https://example.com/" + strings.Repeat("a", 2048)} {
		if _, err := tf.fetch(t.Context(), raw); err == nil {
			t.Errorf("accepted %.60q", raw)
		}
	}
	for _, query := range []string{"  ", strings.Repeat("a", 2001)} {
		if _, err := tf.search(t.Context(), query); err == nil {
			t.Error("accepted invalid query")
		}
	}
	if _, err := mockWeb(t).fetch(t.Context(), "https://example.com/#private"); err != nil {
		t.Error(err)
	}
}

func TestTinyFishErrors(t *testing.T) {
	for _, tc := range []struct {
		status     int
		body, want string
	}{
		{401, "private", "denied"}, {403, "private", "denied"}, {429, "private", "rate limit"}, {502, "private", "502"},
		{200, "private", "invalid"}, {200, strings.Repeat(" ", maxWebResponse+1), "too large"},
		{302, "private", "302"},
	} {
		tf := newTinyFish("fake-key")
		tf.client.Transport = transport(func(r *http.Request) (*http.Response, error) {
			if r.URL.Host != "api.search.tinyfish.ai" {
				t.Fatal("followed a redirect")
			}
			resp := webResponse(tc.status, tc.body)
			resp.Header = http.Header{"Location": {"https://other.example/"}}
			return resp, nil
		})
		_, err := tf.search(t.Context(), "private")
		if err == nil || !strings.Contains(err.Error(), tc.want) || strings.Contains(err.Error(), "private") || strings.Contains(err.Error(), tf.key) {
			t.Errorf("unexpected error for %d: %v", tc.status, err)
		}
	}
}

func TestWebResults(t *testing.T) {
	tf := newTinyFish("fake-key")
	tf.client.Transport = transport(func(r *http.Request) (*http.Response, error) {
		if r.Method == "POST" {
			return webResponse(200, `{"results":[],"errors":[{"code":"timeout"}]}`), nil
		}
		if r.URL.Query().Get("query") != "a & b + c" {
			t.Error("search query not preserved")
		}
		row := `{"title":"sample","url":"https://example.com/","snippet":"match"}`
		return webResponse(200, `{"results":[{"url":"file:///private"},`+strings.Repeat(row+",", 6)+row+`]}`), nil
	})
	got, err := tf.search(t.Context(), "a & b + c")
	if err != nil || strings.Count(got, "match") != 5 || strings.Contains(got, "private") {
		t.Error(got, err)
	}
	got, err = tf.fetch(t.Context(), "https://example.com/")
	if err != nil || !strings.Contains(got, "No page content") {
		t.Error(got, err)
	}
}

func BenchmarkWebSearch(b *testing.B) {
	tf := newTinyFish("fake-key")
	row := `{"title":"sample","url":"https://example.com/","snippet":"` + strings.Repeat("word ", 50) + `"}`
	body := `{"results":[` + strings.Repeat(row+",", 9) + row + `]}`
	tf.client.Transport = transport(func(*http.Request) (*http.Response, error) { return webResponse(200, body), nil })
	b.ReportAllocs()
	for b.Loop() {
		if _, err := tf.search(b.Context(), "example"); err != nil {
			b.Fatal(err)
		}
	}
}
