package mikoai

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
)

var themeColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func ThemeStylesheet() http.HandlerFunc {
	state := os.Getenv("XDG_STATE_HOME")
	if !filepath.IsAbs(state) {
		if home, err := os.UserHomeDir(); err == nil {
			state = filepath.Join(home, ".local", "state")
		}
	}
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		if filepath.IsAbs(state) {
			fmt.Fprint(w, readThemeCSS(filepath.Join(state, "theme", "current")))
		}
	}
}

func readThemeCSS(current string) string {
	root, err := os.OpenRoot(current)
	if err != nil {
		return ""
	}
	defer root.Close()

	data, err := root.ReadFile("theme/colors.json")
	if err != nil {
		return ""
	}
	var colors map[string]string
	if err := json.Unmarshal(data, &colors); err != nil {
		return ""
	}

	var css strings.Builder
	css.WriteString(":root {\n")
	for _, role := range []struct{ css, palette string }{
		{"background", "background"},
		{"surface", "surface"},
		{"surface-raised", "surface_raised"},
		{"border", "border"},
		{"muted", "muted"},
		{"secondary", "secondary"},
		{"foreground", "foreground"},
		{"accent", "accent"},
		{"link", "accent"},
		{"selection", "selection"},
		{"selection-fg", "selection_fg"},
		{"message-user", "selection"},
		{"message-user-fg", "selection_fg"},
		{"success", "success"},
		{"warning", "warning"},
		{"info", "info"},
		{"emphasis", "accent_hover"},
	} {
		color := colors[role.palette]
		if !themeColor.MatchString(color) {
			return ""
		}
		fmt.Fprintf(&css, "  --%s: %s;\n", role.css, color)
	}
	if data, err := root.ReadFile("mode"); err == nil {
		switch mode := strings.TrimSpace(string(data)); mode {
		case "dark", "light":
			fmt.Fprintf(&css, "  color-scheme: %s;\n", mode)
		}
	}
	css.WriteString("}\n")
	return css.String()
}

// ListenForThemeReloads subscribes to the desktop switcher's reload hook.
func ListenForThemeReloads(reload func()) func() {
	runtime := os.Getenv("XDG_RUNTIME_DIR")
	if !filepath.IsAbs(runtime) {
		return func() {}
	}
	dir := filepath.Join(runtime, "theme")
	if err := os.Mkdir(dir, 0700); err != nil && !os.IsExist(err) {
		return func() {}
	}
	info, err := os.Lstat(dir)
	if err != nil || info.Mode() != os.ModeDir|0700 || info.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid()) {
		return func() {}
	}

	path := filepath.Join(dir, "mikoai-"+rand.Text()+".sock")
	conn, err := net.ListenUnixgram("unixgram", &net.UnixAddr{Name: path, Net: "unixgram"})
	if err != nil {
		return func() {}
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		var message [len("reload") + 1]byte
		for {
			n, err := conn.Read(message[:])
			if err != nil {
				return
			}
			if string(message[:n]) == "reload" {
				reload()
			}
		}
	}()
	return func() {
		conn.Close()
		<-done
		os.Remove(path)
	}
}
