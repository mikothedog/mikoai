# MikoAI

Chat with local [Ollama](https://ollama.com/) models in a Linux desktop
window. MikoAI opens directly into chat, remembers the model you choose
and renders Markdown, code, tables and math.

**For local-only chat, run `mikoai --no-tools`.** With a TinyFish key,
compatible models can search the web and read public pages. File reads
and shell commands require your approval.

## Install

If you already have Ollama running with a local model, run these commands
as your regular user. On Ubuntu, install [Go 1.26.3 or newer](https://go.dev/dl/)
first.

```sh
git clone https://github.com/mikothedog/mikoai.git
cd mikoai
./install.sh
```

Open **MikoAI** from the applications menu or run `~/.local/bin/mikoai`.
You can bind a keyboard shortcut directly to that executable. No rofi
menu is required.

The installer builds from source. On Arch Linux and Ubuntu it can use
sudo to install missing native packages. The app, desktop entry and icon
are installed for your user. Node.js is only needed for frontend tests.

### First time using Ollama?

Install [Ollama for Linux](https://ollama.com/download/linux). If the
service isn't running, start `ollama serve` in another terminal. Download
a model with `ollama pull llama3.2`, then open MikoAI.

### Update

Run `git pull --ff-only` and `./install.sh` again from your checkout.

**Upgrading from a version that saved the model in browser storage?**
Open MikoAI without a prompt and select your preferred model once in the
dropdown. The new window cannot read the old browser preference. Until you
select a model, command-line prompts may go to a different local model.
Use `--model` to choose one explicitly for a single launch.

## Usage

Select a model in the dropdown to make it the default. If it disappears,
MikoAI chooses a general chat model or the first available local model.

```sh
mikoai --list-models
mikoai --no-tools
mikoai --model llama3.2 "Why is the sky blue?"
```

These examples assume `~/.local/bin` is on your PATH. An explicit
`--model` overrides the saved choice for one launch. If the requested
model is unavailable, the prompt stays unsent. For sensitive prompts,
type in the window to avoid shell history and process arguments.

MikoAI expects Ollama at `127.0.0.1:11434` and uses `127.0.0.1:8765`
for one desktop instance at a time. The desktop ID and Wayland class
are `io.github.mikothedog.mikoai`. Links open with `xdg-open`.

When the window is unfocused, MikoAI uses notify-send (libnotify) to report
“Response ready” or “An error occurred”. Notifications contain no chat text.
Stop cancels generation silently. Markdown and math render when a reply finishes.

MikoAI uses temporary, in-memory browser storage. Chat text, web results,
cookies and browser cache are discarded when the window closes. Your chosen
model is saved in `~/.config/mikoai/preferred-model` beside the optional API key
(or under `XDG_CONFIG_HOME`). Mesa's disk shader cache is disabled for the app
and its WebKit processes. No chat history is saved by MikoAI. Ollama,
external browsers and tools you approve can manage their own files.

## Search and tools

### Optional web access

[Create a TinyFish API key](https://agent.tinyfish.ai/api-keys) and save
just the key on one line in `~/.config/mikoai/tinyfish.key`. If you set
`XDG_CONFIG_HOME`, use that directory in place of `~/.config`. For example,
in Bash or Zsh, run these commands and paste the key into your editor.

```sh
dir="${XDG_CONFIG_HOME:-$HOME/.config}/mikoai"
mkdir -p "$dir"
touch "$dir/tinyfish.key"
chmod 600 "$dir/tinyfish.key"
nano "$dir/tinyfish.key"
```

Restart MikoAI after changing the key. Without a key, both web tools stay
disabled. MikoAI skips symlinks and files accessible to other users.
Keep your key outside the repository and never paste it into chat.

- `web_search` sends a query to TinySearch and returns up to five results.
- `web_fetch` sends one public HTTP(S) URL to TinyFetch and returns up to
  8 KiB of Markdown. A search and a page fetch count as two calls.

### Permissions

MikoAI excludes cloud tags and remote aliases from the local model list.
Before sending a prompt or tool result, it checks the selected model against
Ollama's local catalog. If verification fails, the request stops.
Models with Ollama tool support can call tools automatically.
Other models get plain chat. Ask naturally, with no special prefix.

- Web tools automatically send model-generated queries and URLs to TinyFish.
  These can include conversation details or private links. Use
  `mikoai --no-tools` for a private conversation.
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

## Desktop theme

MikoAI follows the desktop `theme` switcher, including live updates. It reads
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
go build -mod=vendor -trimpath -ldflags="-s -w" -o mikoai .
./mikoai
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

## License

MikoAI is [MIT licensed](LICENSE). Keep the bundled notices when redistributing
[KaTeX](static/katex/LICENSE), [webview_go](vendor/github.com/webview/webview_go/LICENSE),
[webview](vendor/github.com/webview/webview_go/libs/webview/LICENSE) and the
[WebView2 headers](vendor/github.com/webview/webview_go/libs/mswebview2/LICENSE).
