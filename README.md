# Zen AI

A Linux desktop chat app for local [Ollama](https://ollama.com/) models.
It streams replies, renders Markdown and math, and can search the web or
request local actions. **Use `--no-tools` for conversations that should stay
local.** Web search is enabled by default for models that support tools.

## Quick install

With [Ollama](https://ollama.com/) running and a local model installed,
run these commands as your regular Linux user.

```sh
git clone https://github.com/mikothedog/zen-ai.git
cd zen-ai
./install.sh
```

Open **Zen AI** from your applications menu or run `~/.local/bin/zen-ai`.
Bind a keyboard shortcut directly to that executable. The chat window
opens immediately. Pick a model from the dropdown once and Zen AI remembers
your choice on this device. If the model disappears, Zen AI chooses a
general chat model or the first available local model.

The installer builds the app locally and installs it for your user. It
can install missing native build packages with sudo on Arch and Ubuntu.
On Ubuntu, install [Go 1.26.3 or newer](https://go.dev/dl/) separately.
Run `./install.sh` again after updating the checkout. Existing shortcuts
to the original rofi launcher continue to work without rofi.

If Ollama isn't running, start `ollama serve` in another terminal.
If you have no models yet, try `ollama pull llama3.2` before opening Zen AI.

## Usage

```sh
zen-ai --list-models
zen-ai --no-tools
zen-ai --model llama3.2 "Why is the sky blue?"
```

These examples assume `~/.local/bin` is on your PATH. An explicit
`--model` overrides the saved choice for one launch. If the requested
model is unavailable, the prompt stays unsent. For sensitive prompts,
type in the window to avoid shell history and process arguments.

Zen AI expects Ollama at `127.0.0.1:11434` and uses `127.0.0.1:8765`
for one desktop instance at a time. The desktop ID and Wayland class
are `io.github.mikothedog.zen-ai`. Links open with `xdg-open`.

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

## Build without installing

Use Go 1.26.3 or newer with cgo enabled, a C/C++ toolchain, pkg-config,
GTK 3 and WebKitGTK 4.1 development files. The GUI needs a graphical session.
The Go dependency, web UI and fonts are included in the checkout.

```sh
go build -mod=vendor -trimpath -ldflags="-s -w" -o zen-ai .
./zen-ai
```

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
