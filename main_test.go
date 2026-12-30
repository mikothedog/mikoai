package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mikoai/internal/mikoai"
)

func TestRoutes(t *testing.T) {
	h := handler(&mikoai.API{}, "test-session")
	for _, tc := range []struct {
		method, path string
		status       int
	}{
		{"GET", "/", 200}, {"GET", "/css/desktop-theme.css", 200}, {"GET", "/js/app.js", 200},
		{"GET", "/test/setup.js", 404}, {"POST", "/api/shutdown", 405}, {"POST", "/api/chat", 415},
	} {
		r := httptest.NewRequest(tc.method, "http://"+address+tc.path, nil)
		r.Header.Set("X-MikoAI-Session", "test-session")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.status {
			t.Error(tc.path, w.Code)
		}
	}
	for _, host := range []string{address, "invalid.test"} {
		r := httptest.NewRequest("POST", "http://"+host+"/api/chat", nil)
		r.Header.Set("Origin", "https://other.test")
		r.Header.Set("X-MikoAI-Session", "test-session")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 403 {
			t.Error(host, w.Code)
		}
	}
}

func TestDesktopCommands(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "args")
	t.Setenv("PATH", dir)
	t.Setenv("LOG", log)
	for _, name := range []string{"notify-send", "xdg-open", "zenity"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\nprintf '%s\\n' \"$@\" >> \"$LOG\"\n"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	notify(false)
	notify(true)
	openURL("file:///tmp/example")
	openURL("https://example.org")
	data, err := os.ReadFile(log)
	if err != nil || string(data) != "--app-name=mikoai\nmikoai\nResponse ready\n--app-name=mikoai\nmikoai\nAn error occurred\nhttps://example.org\n" {
		t.Fatal(string(data), err)
	}
	if !approve(t.Context(), "read_file", "/tmp/example") {
		t.Fatal("expected approval")
	}
	data, _ = os.ReadFile(log)
	if !strings.Contains(string(data), "--default-cancel") || !strings.Contains(string(data), "/tmp/example") {
		t.Fatal(string(data))
	}
}

func TestAPIRequiresSession(t *testing.T) {
	h := handler(&mikoai.API{}, "test-session")
	for method, path := range map[string]string{"GET": "/api/models", "POST": "/api/chat"} {
		for _, value := range []string{"", "wrong"} {
			r := httptest.NewRequest(method, "http://"+address+path, nil)
			r.Header.Set("X-MikoAI-Session", value)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != 403 || w.Header().Get("Cache-Control") != "no-store" {
				t.Errorf("%s: %d, %v", path, w.Code, w.Header())
			}
		}
	}
}
