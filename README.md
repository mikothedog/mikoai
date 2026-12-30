# Zen AI

A Linux desktop chat app for local [Ollama](https://ollama.com/) models.
It streams replies, renders Markdown and math, and can search the web or
request local actions. **Use `--no-tools` for conversations that should stay
local.** Web search is enabled by default for models that support tools.

## Build and run

Use Go 1.26.3 or newer with cgo enabled, a C/C++ toolchain, pkg-config,
GTK 3 and WebKitGTK 4.1 development files. The GUI needs a graphical session.
The Go dependency, web UI and fonts are included in the checkout.
Node.js is only needed for development.

On Ubuntu 24.04, install the native packages below and install a suitable
[Go toolchain](https://go.dev/dl/) separately.

```sh
sudo apt install build-essential pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev libnotify-bin xdg-utils
```

On Arch Linux, use `sudo pacman -S --needed go gcc pkgconf gtk3 webkit2gtk-4.1 libnotify xdg-utils`.

Install Ollama separately. Run `ollama serve` in another terminal if the
service isn't already running. The app expects Ollama at `127.0.0.1:11434`
and uses `127.0.0.1:8765` for one desktop instance at a time.
From the repository root, try the following commands.

```sh
ollama pull llama3.2
go build -mod=vendor -trimpath -ldflags="-s -w" -o zen-ai .
./zen-ai --list-models
./zen-ai --no-tools
```

To start with a prompt, close the first window and run
`./zen-ai --model llama3.2 "Why is the sky blue?"`.
For sensitive prompts, type in the window to avoid shell history and process
arguments. If a requested model is unavailable, the prompt stays unsent.

## Optional desktop installation

Run `./scripts/install.sh` from a regular user account. On systems with
pacman the script installs missing build and desktop packages. It uses
sudo to install `/usr/local/bin/zen-ai` and writes the launcher and icon
under `${XDG_DATA_HOME:-$HOME/.local/share}`. The desktop ID and Wayland
window class are `io.github.mikothedog.zen-ai`.

The installer also writes `~/.config/rofi/scripts/zen-ai.sh`, replacing
any existing copy. With rofi and procps installed, run it to choose a
local model or enter a prompt. External links open with `xdg-open`.

When the window is unfocused, zen-ai uses notify-send (libnotify) to report
“Response ready” or “An error occurred”. Notifications contain no chat text.
Stop cancels generation silently. Markdown and math render when a reply finishes.

## Search and tools

Zen AI excludes cloud tags and remote aliases from the local model list.
Before sending a prompt or tool result, it checks the selected model against
Ollama's local catalog. If verification fails, the request stops.
Models with Ollama tool support can call tools automatically.
Other models get plain chat. Ask naturally, with no special prefix.

- Web searches send model-generated queries to DuckDuckGo. They can include
  conversation details. Use `zen-ai --no-tools` to disable all tools for a
  private conversation.
- With Zenity installed, models can also request text file reads and shell
  commands. Each requires confirmation. Check the exact request before
  approving it. Commands run with your account permissions, including network
  access. Output goes to the model. Declining ends the turn.

Only Ollama's structured tool calls are handled. JSON printed in an answer
is never executed. A turn uses either web or local tools, with up to four
calls. Later turns can still include earlier replies in their context.
Commands have a 30-second timeout and 50 KiB output limit. File reads are
limited to 256 KiB.

## Controls

| Key | Action |
|-----|--------|
| Enter / Shift+Enter | Send / new line |
| Ctrl+L | Focus input |
| Ctrl+J / Ctrl+K | Scroll down / up |
| Ctrl+G | Scroll to bottom |
| Up / Down / Escape | Navigate or close the open model list |

Use `:think `, `:code ` or `:ask ` before a prompt to pick a model by name.
The window keeps the transcript. Requests include up to 20 previous exchanges
within a 256 Ki character budget. A turn times out after 10 minutes.

Zen AI follows the desktop `theme` switcher, including live updates. It reads
the active palette from `${XDG_STATE_HOME:-$HOME/.local/state}/theme/current`.
Charcoal is the fallback when no valid palette is available.

The switcher is optional. The app reads `theme/colors.json` and an optional
`mode` file under the active palette directory. A `reload` datagram to its
socket in `$XDG_RUNTIME_DIR/theme/` refreshes the palette without restarting.

## Development

Use Node.js 24 or newer with npm for the frontend suite.

```sh
go test -short -race ./...
go vet ./...
npm ci --ignore-scripts
npm test
npm audit
```

Omit `-short` to include the live DuckDuckGo check. The other Go tests
use local listeners and temporary files. CI also runs gofmt, ShellCheck,
JavaScript syntax checks and desktop entry validation.

Keep `go.sum`, `vendor/` and `package-lock.json` in Git. The vendored
`webview_go/webview.go` pkg-config directive uses WebKitGTK 4.1 instead of
upstream's 4.0. Reapply that change after regenerating the vendor tree.
The KaTeX test checks the bundled scripts, WOFF2 fonts, CSS and license
against the locked npm package. Update both copies together.

## License

Zen AI is [MIT licensed](LICENSE). Keep the bundled notices when redistributing
[KaTeX](static/katex/LICENSE), [webview_go](vendor/github.com/webview/webview_go/LICENSE),
[webview](vendor/github.com/webview/webview_go/libs/webview/LICENSE) and the
[WebView2 headers](vendor/github.com/webview/webview_go/libs/mswebview2/LICENSE).
