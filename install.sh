#!/bin/sh
# Instala o johnnycat em macOS e Linux.
#
#   (curl -Ls --tlsv1.2 --proto "=https" --retry 3 https://cli.johnnycat.net/install.sh || wget -t 3 -qO- https://cli.johnnycat.net/install.sh) | sh
#
# Variáveis opcionais:
#   JOHNNYCAT_VERSION       versão a instalar, como 0.1.0 (padrão: a última)
#   JOHNNYCAT_INSTALL_DIR   pasta de destino (padrão: /usr/local/bin, ou ~/.local/bin sem permissão)
#   JOHNNYCAT_RELEASES_URL  de onde baixar (padrão: as Releases do GitHub)
#
# O script confere a soma SHA-256 do que baixou e nunca chama sudo.

set -eu

# Tudo fica dentro de main, chamada na última linha: um download cortado no
# meio não executa um script pela metade.
main() {
	repo="https://github.com/guilhermevini/johnnycat-cli"
	base="${JOHNNYCAT_RELEASES_URL:-$repo/releases}"

	case "$base" in
	https://*) proto="=https" ;;
	http://localhost:* | http://127.0.0.1:*) proto="=http" ;;
	*) fail "JOHNNYCAT_RELEASES_URL precisa começar com https://" ;;
	esac

	case "$(uname -s)" in
	Darwin) os="darwin" ;;
	Linux) os="linux" ;;
	*) fail "sistema $(uname -s) não atendido; há binários para macOS e Linux (e um .zip para Windows em $repo/releases)" ;;
	esac
	case "$(uname -m)" in
	x86_64 | amd64) arch="amd64" ;;
	arm64 | aarch64) arch="arm64" ;;
	*) fail "processador $(uname -m) não atendido; há binários para x86_64 e arm64" ;;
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

	say "Baixando $file..."
	fetch "$from/$file" "$tmp/$file" || fail "não consegui baixar $from/$file"
	fetch "$from/checksums.txt" "$tmp/checksums.txt" || fail "não consegui baixar $from/checksums.txt"

	want="$(awk -v f="$file" '$2 == f { print $1 }' "$tmp/checksums.txt")"
	[ -n "$want" ] || fail "checksums.txt não tem a soma de $file"
	if command -v sha256sum >/dev/null 2>&1; then
		got="$(sha256sum "$tmp/$file" | awk '{ print $1 }')"
	elif command -v shasum >/dev/null 2>&1; then
		got="$(shasum -a 256 "$tmp/$file" | awk '{ print $1 }')"
	else
		fail "preciso de sha256sum ou shasum para conferir o download"
	fi
	[ "$got" = "$want" ] || fail "a soma SHA-256 de $file não confere; nada foi instalado"

	tar -xzf "$tmp/$file" -C "$tmp" johnnycat

	dir="${JOHNNYCAT_INSTALL_DIR:-}"
	if [ -z "$dir" ]; then
		if [ -d /usr/local/bin ] && [ -w /usr/local/bin ]; then
			dir="/usr/local/bin"
		else
			dir="$HOME/.local/bin"
		fi
	fi
	mkdir -p "$dir" || fail "não consegui criar $dir"
	[ -w "$dir" ] || fail "sem permissão para escrever em $dir; defina JOHNNYCAT_INSTALL_DIR ou rode a linha com sudo sh"

	# Copia e troca de uma vez, para não deixar um binário pela metade no lugar.
	cp "$tmp/johnnycat" "$dir/.johnnycat.new"
	chmod 755 "$dir/.johnnycat.new"
	mv -f "$dir/.johnnycat.new" "$dir/johnnycat"

	say "johnnycat $("$dir/johnnycat" --version | awk '{ print $NF }') instalado em $dir/johnnycat"
	case ":$PATH:" in
	*":$dir:"*) say "Comece com: johnnycat login" ;;
	*)
		say "Aviso: $dir não está no seu PATH. Acrescente ao arquivo do seu shell:"
		say "  export PATH=\"$dir:\$PATH\""
		;;
	esac
}

say() { printf '%s\n' "$*" >&2; }

fail() {
	say "erro: $*"
	exit 1
}

# fetch URL ARQUIVO
fetch() {
	rm -f "$2"
	if command -v curl >/dev/null 2>&1; then
		curl -fsSL --tlsv1.2 --proto "$proto" --retry 3 -o "$2" "$1" 2>/dev/null || return 1
	elif command -v wget >/dev/null 2>&1; then
		wget -q -t 3 -O "$2" "$1" || return 1
	else
		fail "preciso de curl ou wget"
	fi
	# Há versões do curl que, com --retry, saem com 0 depois de um 404:
	# só vale como baixado o que chegou ao disco.
	[ -s "$2" ]
}

main "$@"
