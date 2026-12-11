#!/usr/bin/env sh
set -eu

REPO="${GRIMOIRE_REPO:-divijg19/Grimoire}"
BIN_NAME="${GRIMOIRE_BIN:-grimoire}"
VERSION="${GRIMOIRE_VERSION:-latest}"
INSTALL_DIR="${INSTALL_DIR:-}"
SKIP_VERIFY="${GRIMOIRE_SKIP_VERIFY:-0}"

usage() {
	cat <<EOF
Install the Grimoire release binary.

Usage: install.sh [options]

Options:
  --version <v>   Release version, e.g. v0.2.1 or 0.2.1 (default: latest)
  --dir <path>    Install directory (default: \$XDG_BIN_HOME or \$HOME/.local/bin)
  --bin <name>    Installed binary name (default: grimoire)
  --no-verify     Skip checksum verification (not recommended)
  -h, --help      Show this help

Environment:
  GRIMOIRE_REPO, GRIMOIRE_VERSION, GRIMOIRE_BIN, INSTALL_DIR,
  GRIMOIRE_SKIP_VERIFY, GRIMOIRE_BASE_URL, XDG_BIN_HOME
EOF
}

require_value() {
	case "${2:-}" in
	'' | --*)
		printf '%s needs a value\n' "$1" >&2; exit 2
		;;
	esac
}

while [ "$#" -gt 0 ]; do
	case "$1" in
	--version)
		require_value "$@"
		VERSION="$2"; shift 2
		;;
	--dir)
		require_value "$@"
		INSTALL_DIR="$2"; shift 2
		;;
	--bin)
		require_value "$@"
		BIN_NAME="$2"; shift 2
		;;
	--no-verify)
		SKIP_VERIFY=1; shift
		;;
	-h | --help)
		usage; exit 0
		;;
	*)
		echo "Unknown option: $1" >&2
		usage >&2; exit 2
		;;
	esac
done

case "$BIN_NAME" in
. | .. | */*)
	echo "Invalid binary name: $BIN_NAME (expected a filename)" >&2; exit 2
	;;
esac

if [ -z "$INSTALL_DIR" ]; then
	case "${XDG_BIN_HOME:-}" in
	/*) INSTALL_DIR="$XDG_BIN_HOME" ;;
	*)
		if [ -z "${HOME:-}" ]; then
			echo 'Set HOME or XDG_BIN_HOME, or choose an install directory with --dir.' >&2
			exit 1
		fi
		INSTALL_DIR="$HOME/.local/bin"
		;;
	esac
fi

# Resolve existing directories before creating any missing parents.
resolve_install_dir() {
	if [ -d "$1" ]; then
		(cd -P "$1" && pwd -P)
		return
	fi
	if [ -e "$1" ] || [ -L "$1" ]; then
		return 1
	fi
	parent="$(resolve_install_dir "$(dirname "$1")")" || return 1
	leaf="$(basename "$1")"
	case "$leaf" in
	.) printf '%s\n' "$parent" ;;
	..) dirname "$parent" ;;
	*)
		path="${parent%/}/$leaf"
		if [ -d "$path" ]; then
			(cd -P "$path" && pwd -P)
		elif [ ! -e "$path" ] && [ ! -L "$path" ]; then
			printf '%s\n' "$path"
		else
			return 1
		fi
		;;
	esac
}

case "$INSTALL_DIR" in
/*) ;;
*) INSTALL_DIR="$(pwd -P)/$INSTALL_DIR" ;;
esac
if ! INSTALL_DIR="$(resolve_install_dir "$INSTALL_DIR")"; then
	echo 'Cannot resolve the install directory; choose a writable directory with --dir.' >&2
	exit 1
fi
while [ "${INSTALL_DIR#//}" != "$INSTALL_DIR" ]; do
	INSTALL_DIR="${INSTALL_DIR#/}"
done
case "$INSTALL_DIR" in
/usr | /usr/*)
	echo 'Installing under /usr is not supported; choose a user-local directory.' >&2
	exit 1
	;;
esac

if [ "$VERSION" != "latest" ] && [ "${VERSION#v}" = "$VERSION" ]; then
	VERSION="v$VERSION"
fi

os_raw="$(uname -s | tr '[:upper:]' '[:lower:]')"
arch_raw="$(uname -m)"

case "$os_raw" in
linux*) os="linux" ;;
darwin*) os="darwin" ;;
*)
	echo "Unsupported OS: $os_raw (Windows users: download the Windows .exe from Releases)" >&2
	exit 1
	;;
esac

case "$arch_raw" in
x86_64 | amd64) arch="amd64" ;;
aarch64 | arm64) arch="arm64" ;;
*)
	echo "Unsupported architecture: $arch_raw" >&2
	exit 1
	;;
esac

tmp_dir="$(mktemp -d "${TMPDIR:-/tmp}/grimoire-installer.XXXXXX")"
stage_dir=
cleanup() {
	rm -rf "$tmp_dir"
	if [ -n "$stage_dir" ]; then
		rm -rf "$stage_dir"
	fi
}
trap cleanup 0
trap 'exit 1' HUP INT TERM

download() {
	url="$1"
	dest="$2"
	if command -v curl >/dev/null 2>&1; then
		curl -fgsSL -o "$dest" -- "$url"
	elif command -v wget >/dev/null 2>&1; then
		wget -q -O "$dest" -- "$url"
	else
		echo "Need curl or wget to download ${url}" >&2
		exit 1
	fi
}

if [ -n "${GRIMOIRE_BASE_URL:-}" ]; then
	base_url="${GRIMOIRE_BASE_URL%/}"
else
	if [ "$VERSION" = "latest" ]; then
		latest_json="$tmp_dir/latest.json"
		if ! download "https://api.github.com/repos/${REPO}/releases/latest" "$latest_json"; then
			echo "Could not resolve the latest release for $REPO; specify a tag with --version." >&2
			exit 1
		fi
		VERSION="$(sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' "$latest_json")"
	fi
	case "$VERSION" in
	v[0-9]*) ;;
	*)
		echo "Invalid release version: $VERSION" >&2; exit 2
		;;
	esac
	base_url="https://github.com/${REPO}/releases/download/${VERSION}"
fi

legacy_asset="grimoire-${os}-${arch}"
case "$VERSION" in
*[!a-zA-Z0-9.+-]*)
	echo "Invalid release version: $VERSION" >&2; exit 2
	;;
latest) artifact="$legacy_asset" ;; # Unversioned mirror override.
v[0-9]*) artifact="grimoire_${VERSION}_${os}_${arch}" ;;
*)
	echo "Invalid release version: $VERSION" >&2; exit 2
	;;
esac

if [ "$SKIP_VERIFY" != "1" ]; then
	checksums="${tmp_dir}/checksums.txt"
	download "${base_url}/checksums.txt" "$checksums"

	if ! entry="$(awk -v preferred="$artifact" -v legacy="$legacy_asset" '
		{
			name = $2
			sub(/^\*/, "", name)
			if (name != preferred && name != legacy) next
			count[name]++
			if (length($1) == 64 && $1 ~ /^[[:xdigit:]]+$/) hash[name] = tolower($1)
		}
		END {
			name = count[preferred] ? preferred : legacy
			if (count[name] != 1 || hash[name] == "") exit 1
			print name, hash[name]
		}
	' "$checksums")"; then
		echo "Expected one valid SHA-256 checksum for ${artifact} in checksums.txt." >&2
		exit 1
	fi
	artifact="${entry%% *}"
	expected="${entry#* }"
elif [ "$REPO" = divijg19/Grimoire ]; then
	case "$VERSION" in
	v0.1.5 | v0.2.0) artifact="$legacy_asset" ;;
	esac
fi

binary_tmp="${tmp_dir}/${artifact}"
echo "Downloading ${base_url}/${artifact} ..."
download "${base_url}/${artifact}" "$binary_tmp"

if [ "$SKIP_VERIFY" != "1" ]; then
	if command -v sha256sum >/dev/null 2>&1; then
		hash_output="$(sha256sum <"$binary_tmp")"
		actual="${hash_output%% *}"
	elif command -v shasum >/dev/null 2>&1; then
		hash_output="$(shasum -a 256 <"$binary_tmp")"
		actual="${hash_output%% *}"
	elif command -v openssl >/dev/null 2>&1; then
		hash_output="$(openssl dgst -sha256 <"$binary_tmp")"
		actual="${hash_output##* }"
	else
		echo "No SHA-256 tool found; re-run with --no-verify to override." >&2
		exit 1
	fi

	if [ "$expected" != "$actual" ]; then
		echo "Checksum mismatch for ${artifact}: expected ${expected}, got ${actual}" >&2
		exit 1
	fi
	echo "Checksum verified."
fi

if ! mkdir -p "$INSTALL_DIR" 2>/dev/null || [ ! -w "$INSTALL_DIR" ] || [ ! -x "$INSTALL_DIR" ]; then
	echo "Cannot install into ${INSTALL_DIR}; choose a writable directory with --dir." >&2
	exit 1
fi

target="${INSTALL_DIR}/${BIN_NAME}"
# Keep the staged executable on the destination filesystem for atomic replacement.
stage_dir="$(mktemp -d "${INSTALL_DIR}/.grimoire-installer.XXXXXX")"
cp "$binary_tmp" "$stage_dir/grimoire"
chmod 0755 "$stage_dir/grimoire"
if [ -d "$target" ]; then
	echo "Cannot replace directory: $target" >&2
	exit 1
fi
mv -f "$stage_dir/grimoire" "$target"

echo "Installed ${BIN_NAME} to ${target}"
case ":${PATH:-}:" in
*":${INSTALL_DIR}:"*) ;;
*) echo "Ensure ${INSTALL_DIR} is in your PATH." ;;
esac
