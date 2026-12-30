#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"
bin="$HOME/.local/bin/mikoai"
data_home="${XDG_DATA_HOME:-$HOME/.local/share}"
app_id=io.github.mikothedog.mikoai

# Only request system privileges when build or desktop dependencies are missing.
if ! command -v notify-send >/dev/null || ! command -v xdg-open >/dev/null ||
   ! command -v go >/dev/null || ! command -v g++ >/dev/null ||
   ! command -v pkg-config >/dev/null || ! pkg-config --exists gtk+-3.0 webkit2gtk-4.1; then
  if command -v pacman >/dev/null; then
    sudo pacman -S --needed go gcc pkgconf gtk3 webkit2gtk-4.1 libnotify xdg-utils
  elif command -v apt-get >/dev/null; then
    sudo apt-get install build-essential pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev libnotify-bin xdg-utils
  else
    echo "Install Go, a C/C++ compiler, pkg-config, GTK 3 and WebKitGTK 4.1 development files, notify-send and xdg-open first." >&2
    exit 1
  fi
fi
if ! command -v go >/dev/null; then
  echo "Install Go $(awk '/^go / {print $2}' go.mod) or newer from https://go.dev/dl/ and rerun ./install.sh." >&2
  exit 1
fi

echo "Building MikoAI..."
mkdir -p "$(dirname "$bin")"
go build -trimpath -ldflags="-s -w" -mod=vendor -o "$bin" .

# Desktop sessions can have a different PATH from interactive shells.
desktop="$data_home/applications/$app_id.desktop"
install -Dm644 "data/$app_id.svg" "$data_home/icons/hicolor/scalable/apps/$app_id.svg"
mkdir -p "$(dirname "$desktop")"
while IFS= read -r line; do
  if [[ $line == Exec=* ]]; then
    printf 'Exec="%s"\n' "${bin//%/%%}"
  else
    printf '%s\n' "$line"
  fi
done < "data/$app_id.desktop" > "$desktop"

echo "Installed. Open MikoAI from your applications menu or run $bin"
if [[ -d "$data_home/$app_id" && ! -s "${XDG_CONFIG_HOME:-$HOME/.config}/mikoai/preferred-model" ]]; then
  echo "Your old browser preference won't carry over. Open MikoAI without a prompt"
  echo "and reselect your model once, or use --model for each command-line prompt."
fi
if ! models=$("$bin" --list-models 2>/dev/null); then
  echo "Start Ollama with 'ollama serve' before opening MikoAI."
elif [[ -z $models ]]; then
  echo "Install a local model first, for example: ollama pull llama3.2"
fi
