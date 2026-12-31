# Developing MikoAI

## Build without installing

Use Go 1.26.3 or newer with cgo enabled, a C/C++ toolchain, pkg-config,
GTK 3 and WebKitGTK 4.1 development files. The GUI needs a graphical session.
The Go dependency, web UI and fonts are included in the checkout.

```sh
go build -mod=vendor -trimpath -ldflags="-s -w" -o mikoai .
./mikoai
```

## Tests

Use Node.js 24 or newer with npm for the frontend suite.

```sh
go test -short -race ./...
go vet ./...
npm ci --ignore-scripts
npm test
npm audit
```

Go tests use local listeners and temporary files by default. To make one
live search and one page fetch using your configured key, run
`MIKOAI_LIVE_TEST=1 go test -count=1 -run TestLiveTinyFish ./internal/mikoai`.

CI also runs gofmt, ShellCheck,
JavaScript syntax checks and desktop entry validation.

Keep `go.sum`, `vendor/` and `package-lock.json` in Git. The vendored
`webview_go/webview.go` pkg-config directive uses WebKitGTK 4.1 instead of
upstream's 4.0. The vendored GTK backend also creates an ephemeral WebKit
context with the document viewer cache model. Reapply both changes after
regenerating the vendor tree to preserve temporary browser storage. Keep the
customization comment in `webview.cc` so Cgo rebuilds the changed backend.
The KaTeX test checks the bundled scripts, WOFF2 fonts, CSS and license
against the locked npm package. Update both copies together.

## Desktop theme

MikoAI follows the desktop `theme` switcher, including live updates. It reads
the active palette from `${XDG_STATE_HOME:-$HOME/.local/state}/theme/current`.
Charcoal is the fallback when no valid palette is available.

The switcher is optional. The app reads `theme/colors.json` and an optional
`mode` file under the active palette directory. A `reload` datagram to its
socket in `$XDG_RUNTIME_DIR/theme/` refreshes the palette without restarting.

## License

MikoAI is [MIT licensed](LICENSE). Keep the bundled notices when redistributing
[KaTeX](static/katex/LICENSE), [webview_go](vendor/github.com/webview/webview_go/LICENSE),
[webview](vendor/github.com/webview/webview_go/libs/webview/LICENSE) and the
[WebView2 headers](vendor/github.com/webview/webview_go/libs/mswebview2/LICENSE).
