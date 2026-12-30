package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"mikoai/internal/mikoai"

	"github.com/webview/webview_go"
)

//go:embed static/index.html static/css static/js static/katex/*.js static/katex/*.css static/katex/fonts/*.woff2 static/katex/LICENSE
var staticFiles embed.FS

const address = "127.0.0.1:" + mikoai.DefaultPort

func handler(api *mikoai.API, session string) http.Handler {
	authenticated := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if session == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-MikoAI-Session")), []byte(session)) != 1 {
				http.Error(w, "invalid session", http.StatusForbidden)
				return
			}
			next(w, r)
		}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/models", authenticated(api.HandleModels))
	mux.HandleFunc("POST /api/chat", authenticated(api.HandleChat))
	mux.HandleFunc("GET /css/desktop-theme.css", mikoai.ThemeStylesheet())
	assets, _ := fs.Sub(staticFiles, "static")
	mux.Handle("GET /", http.FileServer(http.FS(assets)))
	protected := http.NewCrossOriginProtection().Handler(mux)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != address {
			http.Error(w, "unexpected host", 403)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; object-src 'none'; base-uri 'none'; form-action 'none'")
		protected.ServeHTTP(w, r)
	})
}

func approve(ctx context.Context, name, value string) bool {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	prompt := fmt.Sprintf("Allow %s once? Output will be sent to the model.\n\n%s", name, strconv.QuoteToASCII(value))
	return exec.CommandContext(ctx, "zenity", "--question", "--no-markup", "--default-cancel", "--title=mikoai", "--text="+prompt).Run() == nil
}

func notify(failed bool) {
	text := "Response ready"
	if failed {
		text = "An error occurred"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	exec.CommandContext(ctx, "notify-send", "--app-name=mikoai", "mikoai", text).Run()
}

func openURL(raw string) {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return
	}
	exec.Command("xdg-open", u.String()).Run()
}

func main() {
	list := flag.Bool("list-models", false, "print installed local Ollama models and exit")
	model := flag.String("model", "", "preferred Ollama model")
	noTools := flag.Bool("no-tools", false, "disable automatic web tools and local tools")
	flag.Parse()
	api := &mikoai.API{}
	if *list {
		models, err := api.LocalModels(context.Background())
		if err != nil {
			log.Fatal(err)
		}
		for _, m := range models {
			fmt.Println(m.Name)
		}
		return
	}
	if !*noTools {
		web, err := mikoai.LoadTinyFish()
		if err != nil {
			log.Printf("web tools disabled: %v", err)
		}
		api.Policy.Web = web
		if _, err := exec.LookPath("zenity"); err == nil {
			api.Policy.Approve = approve
		}
	}
	ln, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	session := rand.Text()
	srv := &http.Server{
		Handler:           handler(api, session),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      11 * time.Minute,
		IdleTimeout:       30 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return ctx },
	}
	go func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()
	params := url.Values{}
	if *model != "" {
		params.Set("model", *model)
	}
	if query := strings.Join(flag.Args(), " "); query != "" {
		params.Set("q", query)
	}
	const origin = "http://" + address
	w := webview.New(false)
	// Only the app document receives the per-launch API credential.
	w.Init(fmt.Sprintf(`if (location.origin === %q && window === window.top) {
 window.mikoSession = %q;
 window.mikoPreferredModel = %q;
}`, origin, session, mikoai.LoadModelPreference()))
	w.Bind("saveModelPreference", mikoai.SaveModelPreference)
	w.SetTitle("MikoAI")
	w.SetSize(900, 700, webview.HintNone)
	w.Bind("openURL", func(raw string) { go openURL(raw) })
	w.Bind("notifyChat", func(failed bool) { go notify(failed) })
	stopThemeReloads := mikoai.ListenForThemeReloads(func() {
		w.Dispatch(func() {
			w.Eval(`{
				const theme = document.getElementById("desktop-theme");
				if (theme) theme.href = "/css/desktop-theme.css?v=" + Date.now();
			}`)
		})
	})
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		select {
		case <-signals:
			w.Terminate()
		case <-ctx.Done():
		}
	}()
	// URL fragments stay in the webview and are cleared on startup.
	w.Navigate(origin + "/#" + params.Encode())
	w.Run()
	signal.Stop(signals)
	cancel()
	<-stopped
	stopThemeReloads()
	w.Destroy()
	api.Shutdown(srv)
}
