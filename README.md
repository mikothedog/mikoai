# zen-ai

A small Linux desktop chat UI for local Ollama models.

## Install

Requires Go 1.26.3 or later, a C++ compiler, pkg-config, GTK 3 and WebKitGTK 4.1
development files. Start Ollama on localhost:11434 and pull a local chat model.

```sh
./scripts/install.sh
zen-ai
zen-ai "why is the sky blue (lie to me)"
zen-ai --model llama3.2 "hello"
```

The installer uses pacman on Arch, installs the binary in /usr/local/bin
and copies the optional rofi launcher to ~/.config/rofi/scripts/zen-ai.sh.
For a local build without installing, run `go build -mod=vendor .`.
The rofi launcher uses `zen-ai --list-models` to show the same local models
as the app. Links use xdg-open.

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

## Test

```sh
go test -short -race ./...
go vet ./...
npm ci
npm test
```

Omit `-short` to include the live DuckDuckGo check. Node.js is only needed for
frontend tests. The bundled KaTeX distribution includes its [license](static/katex/LICENSE).
