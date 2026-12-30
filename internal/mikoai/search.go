package mikoai

import (
	"context"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

var ddgClient = &http.Client{
	Timeout: 10 * time.Second,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || (req.URL.Host != "html.duckduckgo.com" && req.URL.Host != "duckduckgo.com") {
			return fmt.Errorf("unexpected search redirect")
		}
		if len(via) >= 3 {
			return fmt.Errorf("too many redirects")
		}
		req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64; rv:128.0) Gecko/20100101 Firefox/128.0")
		return nil
	},
}

var (
	titleRe   = regexp.MustCompile(`<a[^>]*class="result__a"[^>]*href="([^"]*)"[^>]*>\s*(.*?)\s*</a>`)
	snippetRe = regexp.MustCompile(`<a[^>]*class="result__snippet"[^>]*>\s*(.*?)\s*</a>`)
	tagRe     = regexp.MustCompile(`<[^>]*>`)
	spaceRe   = regexp.MustCompile(`\s+`)
)

func search(ctx context.Context, query string) (string, error) {
	query = strings.TrimSpace(query)
	if query == "" || len(query) > 2048 {
		return "", fmt.Errorf("empty or oversized search query")
	}
	u := fmt.Sprintf("https://html.duckduckgo.com/html/?q=%s", url.QueryEscape(query))

	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64; rv:128.0) Gecko/20100101 Firefox/128.0")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.5")
	req.Header.Set("Referer", "https://duckduckgo.com/")
	req.Header.Set("DNT", "1")

	resp, err := ddgClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("web search request failed")
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("search failed: %s", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}

	results := formatResults(query, string(body))
	if results == "" {
		return "", fmt.Errorf("web search returned no usable results")
	}
	return results, nil
}

func formatResults(query, html string) string {
	if strings.Contains(html, "anomaly-modal") || strings.Contains(html, "captcha") {
		return ""
	}

	titles := titleRe.FindAllStringSubmatch(html, 5)
	snippets := snippetRe.FindAllStringSubmatch(html, 5)

	n := len(titles)
	if n == 0 {
		return ""
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Web search results for \"%s\":\n\n", query)

	for i := 0; i < n; i++ {
		title := cleanHTML(titles[i][2])
		link := cleanURL(titles[i][1])
		snippet := ""
		if i < len(snippets) {
			snippet = cleanHTML(snippets[i][1])
		}
		fmt.Fprintf(&b, "%d. %s\n   URL: %s\n   %s\n\n", i+1, title, link, snippet)
	}

	return strings.TrimSpace(b.String())
}

func cleanURL(raw string) string {
	if strings.HasPrefix(raw, "//") {
		raw = "https:" + raw
	}
	decoded, err := url.QueryUnescape(raw)
	if err != nil {
		return raw
	}
	return decoded
}

func cleanHTML(s string) string {
	s = tagRe.ReplaceAllString(s, "")
	s = spaceRe.ReplaceAllString(s, " ")
	s = strings.TrimSpace(s)
	return html.UnescapeString(s)
}
