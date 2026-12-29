#!/bin/sh
# Installs johnnycat on macOS and Linux.
#
#   (curl -Ls --tlsv1.2 --proto "=https" --retry 3 https://cli.johnnycat.net/install.sh || wget -t 3 -qO- https://cli.johnnycat.net/install.sh) | sh
#
# Optional variables:
#   JOHNNYCAT_VERSION       version to install, such as 0.1.0 (default: the latest)
#   JOHNNYCAT_INSTALL_DIR   target folder (default: /usr/local/bin, or ~/.local/bin without permission)
#   JOHNNYCAT_RELEASES_URL  where to download from (default: the GitHub Releases)
#
# The script checks the SHA-256 sum of what it downloaded and never calls sudo.

set -eu

# Everything lives inside main, called on the last line: a download cut off
# midway does not run half a script.
main() {
	repo="https://github.com/guilhermevini/johnnycat-cli"
	base="${JOHNNYCAT_RELEASES_URL:-$repo/releases}"

	case "$base" in
	https://*) proto="=https" ;;
	http://localhost:* | http://127.0.0.1:*) proto="=http" ;;
	*) fail "JOHNNYCAT_RELEASES_URL must start with https://" ;;
	esac

	case "$(uname -s)" in
	Darwin) os="darwin" ;;
	Linux) os="linux" ;;
	*) fail "system $(uname -s) is not supported; there are binaries for macOS and Linux (and a .zip for Windows at $repo/releases)" ;;
	esac
	case "$(uname -m)" in
	x86_64 | amd64) arch="amd64" ;;
	arm64 | aarch64) arch="arm64" ;;
	*) fail "processor $(uname -m) is not supported; there are binaries for x86_64 and arm64" ;;
	esac

	version="${JOHNNYCAT_VERSION:-}"
	if [ -n "$version" ]; then
		from="$base/download/v${version#v}"
	else
		from="$base/latest/download"
	fi
	file="johnnycat_${os}_${arch}.tar.gz"

	tmp="$(mktemp -d)"
	trap 'rm -rf "$tmp"' EXIT INT TERM

	say "Downloading $file..."
	fetch "$from/$file" "$tmp/$file" || fail "could not download $from/$file"
	fetch "$from/checksums.txt" "$tmp/checksums.txt" || fail "could not download $from/checksums.txt"

	want="$(awk -v f="$file" '$2 == f { print $1 }' "$tmp/checksums.txt")"
	[ -n "$want" ] || fail "checksums.txt does not have the sum for $file"
	if command -v sha256sum >/dev/null 2>&1; then
		got="$(sha256sum "$tmp/$file" | awk '{ print $1 }')"
	elif command -v shasum >/dev/null 2>&1; then
		got="$(shasum -a 256 "$tmp/$file" | awk '{ print $1 }')"
	else
		fail "sha256sum or shasum is needed to check the download"
	fi
	[ "$got" = "$want" ] || fail "the SHA-256 sum of $file does not match; nothing was installed"

	tar -xzf "$tmp/$file" -C "$tmp" johnnycat

	dir="${JOHNNYCAT_INSTALL_DIR:-}"
	if [ -z "$dir" ]; then
		if [ -d /usr/local/bin ] && [ -w /usr/local/bin ]; then
			dir="/usr/local/bin"
		else
			dir="$HOME/.local/bin"
		fi
	fi
	mkdir -p "$dir" || fail "could not create $dir"
	[ -w "$dir" ] || fail "no permission to write to $dir; set JOHNNYCAT_INSTALL_DIR or run the line with sudo sh"

	# Copies and swaps in one step, to avoid leaving a half-written binary in place.
	cp "$tmp/johnnycat" "$dir/.johnnycat.new"
	chmod 755 "$dir/.johnnycat.new"
	mv -f "$dir/.johnnycat.new" "$dir/johnnycat"

	say "johnnycat $("$dir/johnnycat" --version | awk '{ print $NF }') installed at $dir/johnnycat"
	case ":$PATH:" in
	*":$dir:"*) say "Start with: johnnycat login" ;;
	*)
		say "Warning: $dir is not in your PATH. Add this to your shell file:"
		say "  export PATH=\"$dir:\$PATH\""
		;;
	esac
}

say() { printf '%s\n' "$*" >&2; }

fail() {
	say "error: $*"
	exit 1
}

# fetch URL FILE
fetch() {
	rm -f "$2"
	if command -v curl >/dev/null 2>&1; then
		curl -fsSL --tlsv1.2 --proto "$proto" --retry 3 -o "$2" "$1" 2>/dev/null || return 1
	elif command -v wget >/dev/null 2>&1; then
		wget -q -t 3 -O "$2" "$1" || return 1
	else
		fail "curl or wget is needed"
	fi
	# Some curl versions, with --retry, exit with 0 after a 404:
	# only what reached the disk counts as downloaded.
	[ -s "$2" ]
}

main "$@"
