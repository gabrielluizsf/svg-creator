#!/bin/bash
# Builds the svgm command and installs it with the opencode skill, for this
# user only. Linux and macOS.
#   SVGM_BIN              where the command goes (default ~/.local/bin)
#   OPENCODE_CONFIG_DIR   the opencode folder (default ~/.config/opencode)
set -eu
cd "$(dirname "$0")"

command -v go >/dev/null || { echo "Go was not found: install it from https://go.dev/dl/" >&2; exit 1; }

bin=${SVGM_BIN:-$HOME/.local/bin}
skill=${OPENCODE_CONFIG_DIR:-${XDG_CONFIG_HOME:-$HOME/.config}/opencode}/skills/svg-modeler
mkdir -p "$bin" "$skill/examples"
go build -trimpath -o "$bin/svgm" ./cmd/svgm
cp skill/svg-modeler/SKILL.md "$skill/SKILL.md"
cp examples/fox.json examples/bird.json examples/fox3d.py "$skill/examples/"

echo "installed: $bin/svgm"
echo "installed: $skill"
case ":$PATH:" in
  *":$bin:"*) ;;
  *) echo "warning: $bin is not in your PATH; add it, or opencode will not find svgm" >&2 ;;
esac
command -v blender >/dev/null || echo "note: Blender was not found; only 'svgm blender' needs it"
echo "Open opencode again and ask for an SVG."
