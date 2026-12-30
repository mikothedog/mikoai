package mikoai

import (
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const testThemeColors = `{
	"background":"#F4F2EC", "surface":"#EAE7E1", "surface_raised":"#FFFFFF",
	"border":"#D5D0C7", "foreground":"#161616", "secondary":"#59544D",
	"muted":"#716A60", "accent":"#A94516", "accent_hover":"#C86432",
	"selection":"#EAE6DC", "selection_fg":"#161616",
	"success":"#377B47", "warning":"#8A5800", "error":"#B73535", "info":"#425963"
}`

func TestThemeStylesheetFollowsCurrentPalette(t *testing.T) {
	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	theme := filepath.Join(state, "theme")
	light := filepath.Join(theme, "light")
	if err := os.MkdirAll(filepath.Join(light, "theme"), 0700); err != nil {
		t.Fatal(err)
	}
	colors := filepath.Join(light, "theme", "colors.json")
	if err := os.WriteFile(colors, []byte(testThemeColors), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(light, "mode"), []byte("light\n"), 0600); err != nil {
		t.Fatal(err)
	}
	handler := ThemeStylesheet()
	requestCSS := func() string {
		t.Helper()
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/css/desktop-theme.css", nil))
		if response.Code != http.StatusOK || response.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("unexpected stylesheet response: %d %v", response.Code, response.Header())
		}
		return response.Body.String()
	}
	if css := requestCSS(); css != "" {
		t.Fatalf("expected fallback with no active palette, got %q", css)
	}
	if err := os.Symlink("light", filepath.Join(theme, "current")); err != nil {
		t.Fatal(err)
	}
	css := requestCSS()
	for _, rule := range []string{"--background: #F4F2EC;", "--message-user-fg: #161616;", "color-scheme: light;"} {
		if !strings.Contains(css, rule) {
			t.Errorf("stylesheet missing %q: %s", rule, css)
		}
	}
	invalidColors := strings.Replace(testThemeColors, "#F4F2EC", "red; } body { display: none", 1)
	if err := os.WriteFile(colors, []byte(invalidColors), 0600); err != nil {
		t.Fatal(err)
	}
	if css := requestCSS(); css != "" {
		t.Fatalf("expected fallback with invalid palette, got %q", css)
	}
}

func TestListenForThemeReloads(t *testing.T) {
	runtime, err := os.MkdirTemp("/tmp", "mikoai-theme-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(runtime) })
	t.Setenv("XDG_RUNTIME_DIR", runtime)

	reloads := make(chan struct{}, 1)
	stop := ListenForThemeReloads(func() { reloads <- struct{}{} })
	t.Cleanup(stop)
	sockets, err := filepath.Glob(filepath.Join(runtime, "theme", "*.sock"))
	if err != nil || len(sockets) != 1 {
		t.Fatalf("expected one reload socket, got %v (%v)", sockets, err)
	}
	conn, err := net.DialUnix("unixgram", nil, &net.UnixAddr{Name: sockets[0], Net: "unixgram"})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.Write([]byte("reload")); err != nil {
		t.Fatal(err)
	}
	select {
	case <-reloads:
	case <-time.After(time.Second):
		t.Fatal("reload notification was not delivered")
	}
}
