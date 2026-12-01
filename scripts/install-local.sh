#!/usr/bin/env bash
# Usage: scripts/install-local.sh [bindir]
#
# Builds ./cmd/truss from this checkout and installs it as `truss` in a bin
# folder that is on your PATH. The folder is, in order: the argument, $BINDIR,
# or ~/.local/bin. It is created if missing. A running daemon keeps the old
# binary until you restart it (`truss daemon stop && truss daemon start`).
#
# Exit 0 on success, 1 if the build or the install fails.
set -eu

repo="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
bindir="${1:-${BINDIR:-$HOME/.local/bin}}"
name=truss
case "$(uname -s)" in MINGW* | MSYS* | CYGWIN*) name=truss.exe ;; esac

mkdir -p "$bindir"
tmp="$(mktemp "$bindir/.truss-install.XXXXXX")"
trap 'rm -f "$tmp"' EXIT

(cd "$repo" && go build -trimpath -ldflags="-s -w" -o "$tmp" ./cmd/truss)
chmod 755 "$tmp"
mv -f "$tmp" "$bindir/$name"

echo "installed: $bindir/$name ($("$bindir/$name" version))"
case ":$PATH:" in
*":$bindir:"*) ;;
*) echo "note: $bindir is not on your PATH; add it to your shell profile" >&2 ;;
esac
