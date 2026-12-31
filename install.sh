#!/bin/bash
# Downloads svgm, builds it, and installs it with the opencode skill, for this
# user only. Linux and macOS:
#   curl -fsSL https://raw.githubusercontent.com/gabrielluizsf/svg-creator/main/install.sh | bash
#
#   SVGM_REF              branch, tag or commit to install (default main)
#   SVGM_BIN              where the command goes (default ~/.local/bin)
#   OPENCODE_CONFIG_DIR   the opencode folder (default ~/.config/opencode)
set -euo pipefail

# All of it is in a function called by the last line: a download cut halfway
# then runs nothing.
main() {
  local need
  for need in go curl tar; do
    command -v "$need" >/dev/null || { echo "$need was not found; Go comes from https://go.dev/dl/" >&2; exit 1; }
  done

  local ref=${SVGM_REF:-main}
  local bin=${SVGM_BIN:-$HOME/.local/bin}
  local skill=${OPENCODE_CONFIG_DIR:-${XDG_CONFIG_HOME:-$HOME/.config}/opencode}/skills/svg-modeler
  work=$(mktemp -d)
  trap 'rm -rf "$work"' EXIT

  echo "downloading svg-creator ($ref)"
  curl -fsSL --proto '=https' --proto-redir '=https' -o "$work/source.tar.gz" \
    "https://github.com/gabrielluizsf/svg-creator/archive/$ref.tar.gz"
  mkdir "$work/source"
  tar -xzf "$work/source.tar.gz" -C "$work/source" --strip-components=1

  mkdir -p "$bin" "$skill/examples"
  bin=$(cd "$bin" && pwd)
  (cd "$work/source" && go build -trimpath -o "$work/svgm" ./cmd/svgm)
  install -m 755 "$work/svgm" "$bin/svgm"
  cp "$work/source/skill/svg-modeler/SKILL.md" "$skill/SKILL.md"
  cp "$work/source/examples/"* "$skill/examples/"

  echo "installed: $bin/svgm"
  echo "installed: $skill"
  case ":$PATH:" in
    *":$bin:"*) ;;
    *) echo "warning: $bin is not in your PATH; add it, or opencode will not find svgm" >&2 ;;
  esac
  command -v blender >/dev/null || echo "note: Blender was not found; only 'svgm blender' needs it"
  echo "Open opencode again and ask for an SVG."
}

main
