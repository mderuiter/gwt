#!/usr/bin/env bash

set -euo pipefail

die() {
	printf 'Error: %s\n' "$1" >&2
	exit 1
}

usage() {
	cat <<'EOF'
Usage: install.sh [--repo owner/name] [--version tag] [--prefix path]

Environment variables:
  GWT_REPO     GitHub repository in owner/name form
  GWT_VERSION  Release tag to install (default: latest)
  GWT_PREFIX   Installation prefix (default: ~/.local)
EOF
}

repo="${GWT_REPO:-}"
version="${GWT_VERSION:-latest}"
prefix="${GWT_PREFIX:-$HOME/.local}"

while [[ $# -gt 0 ]]; do
	case "$1" in
		--repo)
			repo="${2:-}"
			shift 2
			;;
		--version)
			version="${2:-}"
			shift 2
			;;
		--prefix)
			prefix="${2:-}"
			shift 2
			;;
		-h|--help)
			usage
			exit 0
			;;
		*)
			die "Unknown option: $1"
			;;
	esac
done

[[ -n "$repo" ]] || die "Set GWT_REPO=owner/name or pass --repo owner/name"

bindir="${prefix%/}/bin"
target="${bindir%/}/gwt"
tmpfile="$(mktemp)"
trap 'rm -f "$tmpfile"' EXIT

download() {
	local url="$1"
	if command -v curl >/dev/null 2>&1; then
		curl -fsSL "$url" -o "$tmpfile"
		return 0
	fi
	if command -v wget >/dev/null 2>&1; then
		wget -qO "$tmpfile" "$url"
		return 0
	fi
	die "curl or wget is required"
}

if [[ "$version" == "latest" ]]; then
	download "https://github.com/$repo/releases/latest/download/gwt"
else
	download "https://github.com/$repo/releases/download/$version/gwt"
fi

mkdir -p "$bindir"
install -m 755 "$tmpfile" "$target"
printf 'Installed gwt to %s\n' "$target"