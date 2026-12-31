#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"
bin="$HOME/.local/bin/mikoai"
data_home="${XDG_DATA_HOME:-$HOME/.local/share}"
app_id=io.github.mikothedog.mikoai

has() { command -v "$1" >/dev/null 2>&1; }

confirm() {
  local answer
  [[ -t 0 ]] && read -r -p "$1 [y/N] " answer && [[ $answer == [yY] ]]
}

# A working command or library also counts when installed outside the package manager.
manager=none
if has pacman; then
  manager=pacman
elif has apt-get; then
  manager=apt
fi

apt_ready=false
install_missing() {
  if (( $# == 0 )); then return; fi
  echo "Missing packages: $*"
  case $manager in
    pacman) sudo pacman -S --needed "$@" ;;
    apt)
      if ! "$apt_ready"; then
        sudo apt-get update
        apt_ready=true
      fi
      sudo apt-get install --no-upgrade "$@"
      ;;
    *) echo "Automatic package installation supports Arch Linux and Ubuntu." >&2; exit 1 ;;
  esac
}

# Go 1.21+ can select the toolchain required by go.mod automatically.
find_go() {
  local candidate version
  for candidate in go /usr/local/go/bin/go /usr/bin/go /usr/lib/go-*/bin/go; do
    has "$candidate" || continue
    version=$(GOTOOLCHAIN=local "$candidate" env GOVERSION 2>/dev/null) || continue
    if [[ $version =~ ^go1\.([0-9]+) ]] && (( BASH_REMATCH[1] >= 21 )); then
      go_cmd=$candidate
      return 0
    fi
  done
  return 1
}

packages=()
need() {
  if [[ $manager == pacman ]]; then
    packages+=("$1")
  else
    packages+=("$2")
  fi
}

if ! find_go; then
  # Ubuntu 22.04's default Go predates automatic toolchain selection.
  if [[ $manager == apt && -f /etc/os-release ]] && grep -q '^VERSION_CODENAME=jammy$' /etc/os-release; then
    need go golang-1.22-go
  else
    need go golang-go
  fi
fi
if [[ $manager == pacman ]]; then
  if ! has gcc || ! has g++; then packages+=(gcc); fi
else
  has gcc || packages+=(gcc)
  has g++ || packages+=(g++)
fi
has notify-send || need libnotify libnotify-bin
has xdg-open || need xdg-utils xdg-utils
has zenity || need zenity zenity
if ! has pkg-config; then
  need pkgconf pkg-config
  install_missing "${packages[@]}"
  packages=()
fi
pkg-config --exists gtk+-3.0 || need gtk3 libgtk-3-dev
pkg-config --exists webkit2gtk-4.1 || need webkit2gtk-4.1 libwebkit2gtk-4.1-dev
install_missing "${packages[@]}"
if ! find_go; then
  echo "Could not locate a Go toolchain with automatic version selection." >&2
  exit 1
fi

echo "Building MikoAI..."
mkdir -p "$(dirname "$bin")"
GOTOOLCHAIN=auto CGO_ENABLED=1 "$go_cmd" build -trimpath -ldflags="-s -w" -mod=vendor -o "$bin" .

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

# A running local server is sufficient, including a container without a host CLI.
list_models() { models=$("$bin" --list-models 2>/dev/null); }
if ! list_models; then
  if has ollama; then
    if ! has systemctl || ! systemctl cat ollama.service >/dev/null 2>&1 ||
       ! confirm "Start the existing Ollama service?"; then
      echo "Start Ollama with 'ollama serve' before opening MikoAI."
      exit 0
    fi
    sudo systemctl start ollama.service
  elif [[ $manager == pacman ]] && confirm "Install Ollama and start its system service?"; then
    install_missing ollama
    sudo systemctl start ollama.service
  elif [[ $manager == apt ]] && confirm "Run Ollama's official installer (may configure services and GPU drivers)?"; then
    packages=()
    has curl || packages+=(curl)
    has zstd || packages+=(zstd)
    install_missing "${packages[@]}"
    installer=$(mktemp)
    trap 'rm -f "$installer"' EXIT
    curl -fsSL https://ollama.com/install.sh -o "$installer"
    sh "$installer"
  else
    echo "MikoAI needs a local Ollama server to chat. Rerun ./install.sh for setup."
    exit 0
  fi
  for _ in {1..10}; do
    if list_models; then break; fi
    sleep 1
  done
  if [[ -z $models ]] && ! list_models; then
    echo "Start Ollama with 'ollama serve' before opening MikoAI."
    exit 0
  fi
fi
if [[ -z $models ]]; then
  if has ollama && confirm "Download llama3.2:1b as your first local model?"; then
    OLLAMA_HOST=127.0.0.1:11434 ollama pull llama3.2:1b
  else
    echo "No local models found. Add one to Ollama before opening MikoAI."
  fi
fi
