#!/usr/bin/env bash
# claude-ctx-badge command-line installer (macOS without the app, or Linux). Safe to re-run.
#   curl -fsSL https://raw.githubusercontent.com/Drawever/claude-context-badge/main/install.sh | bash
# Downloads one self-contained binary and runs `ctx-badge install`.
set -euo pipefail

REPO="${CTX_BADGE_REPO:-Drawever/claude-context-badge}"
die() { printf '\033[1;31m✗\033[0m %s\n' "$*" >&2; exit 1; }

case "$(uname -s)/$(uname -m)" in
  Darwin/*)              ASSET=ctx-badge ;;
  Linux/x86_64)          ASSET=ctx-badge-linux-amd64 ;;
  Linux/aarch64|Linux/arm64) ASSET=ctx-badge-linux-arm64 ;;
  *) die "Unsupported system: $(uname -s) $(uname -m). macOS and Linux (x86_64, arm64) are supported." ;;
esac

HERE="$(cd "$(dirname "${BASH_SOURCE[0]:-$0}")" 2>/dev/null && pwd || true)"
if [ -n "$HERE" ] && [ -f "$HERE/main.go" ]; then
  # From a clone: build it (needs Go; Xcode on macOS), or use an existing build.
  if command -v go >/dev/null; then "$HERE/build.sh"; fi
  BIN="$HERE/dist/$ASSET"
  [ -x "$BIN" ] || die "No build found at $BIN. Install Go and re-run, or use the release download."
else
  TMP="$(mktemp -d)"; trap 'rm -rf "$TMP"' EXIT
  BIN="$TMP/ctx-badge"
  printf '\033[1;34m›\033[0m Downloading %s from %s\n' "$ASSET" "$REPO"
  curl -fsSL "https://github.com/$REPO/releases/latest/download/$ASSET" -o "$BIN"
  chmod +x "$BIN"
fi

"$BIN" install
