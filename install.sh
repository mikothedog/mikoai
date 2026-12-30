#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"
bin="$HOME/.local/bin/zen-ai"
data_home="${XDG_DATA_HOME:-$HOME/.local/share}"
app_id=io.github.mikothedog.zen-ai

# Only request system privileges when build dependencies are missing.
if ! command -v go >/dev/null || ! command -v g++ >/dev/null ||
   ! command -v pkg-config >/dev/null || ! pkg-config --exists gtk+-3.0 webkit2gtk-4.1; then
  if command -v pacman >/dev/null; then
    sudo pacman -S --needed go gcc pkgconf gtk3 webkit2gtk-4.1 libnotify xdg-utils
  elif command -v apt-get >/dev/null; then
    sudo apt-get install build-essential pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev libnotify-bin xdg-utils
  else
    echo "Install Go, a C/C++ compiler, pkg-config, GTK 3 and WebKitGTK 4.1 development files first." >&2
    exit 1
  fi
fi
if ! command -v go >/dev/null; then
  echo "Install Go $(awk '/^go / {print $2}' go.mod) or newer from https://go.dev/dl/ and rerun ./install.sh." >&2
  exit 1
fi

echo "Building Zen AI..."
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

# Preserve existing keybindings without creating a launcher on new installs.
legacy="$HOME/.config/rofi/scripts/zen-ai.sh"
if [[ -f $legacy && ! -L $legacy ]]; then
  case "$(sha256sum < "$legacy" | cut -d' ' -f1)" in
    3181605911417985a50519f9bc2c9b9157eb497fdb39a9b99ba8396b56895d67|dec72bdfa192d063e39e7e9707808b67ca2204e9efd231a9e7ec6d891651c460)
      install -m755 scripts/launch.sh "$legacy" ;;
    *) if ! cmp -s scripts/launch.sh "$legacy"; then
         echo "Kept your custom launcher. For direct startup, bind your shortcut to $bin."
       fi ;;
  esac
fi

echo "Installed. Open Zen AI from your applications menu or run $bin"
if ! models=$("$bin" --list-models 2>/dev/null); then
  echo "Start Ollama with 'ollama serve' before opening Zen AI."
elif [[ -z $models ]]; then
  echo "Install a local model first, for example: ollama pull llama3.2"
fi
