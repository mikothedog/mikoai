#!/usr/bin/env bash
set -e

echo "==> Installing dependencies..."
if command -v pacman &>/dev/null; then
  sudo pacman -S --needed --noconfirm go gcc pkgconf gtk3 webkit2gtk-4.1 libnotify xdg-utils
fi

echo "==> Building zen-ai..."
cd "$(dirname "$0")/.."
go build -trimpath -ldflags="-s -w" -mod=vendor -o zen-ai .

echo "==> Installing binary to /usr/local/bin..."
sudo install -m 755 zen-ai /usr/local/bin/zen-ai

echo "==> Installing desktop launcher and icon..."
data_home="${XDG_DATA_HOME:-$HOME/.local/share}"
install -Dm644 data/io.github.mikothedog.zen-ai.desktop "$data_home/applications/io.github.mikothedog.zen-ai.desktop"
install -Dm644 data/io.github.mikothedog.zen-ai.svg "$data_home/icons/hicolor/scalable/apps/io.github.mikothedog.zen-ai.svg"

echo "==> Creating rofi launcher..."
install -Dm755 scripts/launch.sh "$HOME/.config/rofi/scripts/zen-ai.sh"

echo ""
echo "==> Done. Add this to your Hyprland keybinds:"
echo ""
echo "    hl.bind(SUPER .. \" + A\", hl.dsp.exec_cmd(\"~/.config/rofi/scripts/zen-ai.sh\"))"
echo ""
