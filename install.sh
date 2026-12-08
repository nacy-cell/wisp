#!/bin/sh
# Install wisp from the latest GitHub release.
#
# Usage:
#   curl -fsSL https://github.com/nacy-cell/wisp/releases/latest/download/install.sh | sh
#
# Environment:
#   WISP_VERSION       release tag to install (default: latest)
#   WISP_INSTALL_DIR   install directory (default: $HOME/.local/bin)
#   WISP_BASE_URL      download base URL (for mirrors/testing)
#   WISP_NO_PATH=1     do not modify the user's shell PATH
#   WISP_SKILL=1       also install the Claude Code skill
#   WISP_SKILL_DIR     skill directory (default: $HOME/.claude/skills)

set -eu

repo="nacy-cell/wisp"
install_dir="${WISP_INSTALL_DIR:-$HOME/.local/bin}"

need() {
	command -v "$1" >/dev/null 2>&1 || {
		printf 'install.sh: %s is required\n' "$1" >&2
		exit 1
	}
}

add_to_path() {
	_wisp_dir=$1

	case ":$PATH:" in
		*":$_wisp_dir:"*) return 0 ;;
	esac

	if [ "${WISP_NO_PATH:-}" = "1" ]; then
		printf '\nPATH was not modified (WISP_NO_PATH=1). Add it manually:\n  export PATH="%s:$PATH"\n' "$_wisp_dir"
		return 0
	fi

	if [ -z "${HOME:-}" ]; then
		printf '\nwarning: HOME is not set; add this to your PATH manually:\n  export PATH="%s:$PATH"\n' "$_wisp_dir" >&2
		return 0
	fi

	_wisp_shell=$(basename "${SHELL:-sh}")
	case "$_wisp_shell" in
		zsh)
			_wisp_rc="$HOME/.zshrc"
			_wisp_line="export PATH=\"$_wisp_dir:\$PATH\""
			;;
		bash)
			if [ "$(uname -s)" = "Darwin" ]; then
				_wisp_rc="$HOME/.bash_profile"
			else
				_wisp_rc="$HOME/.bashrc"
			fi
			_wisp_line="export PATH=\"$_wisp_dir:\$PATH\""
			;;
		fish)
			_wisp_rc="$HOME/.config/fish/config.fish"
			mkdir -p "$(dirname "$_wisp_rc")"
			_wisp_line="set -gx PATH \"$_wisp_dir\" \$PATH"
			;;
		*)
			_wisp_rc="$HOME/.profile"
			_wisp_line="export PATH=\"$_wisp_dir:\$PATH\""
			;;
	esac

	if [ -f "$_wisp_rc" ] && grep -Fq "$_wisp_line" "$_wisp_rc"; then
		return 0
	fi

	if {
		printf '\n# >>> wisp installer >>>\n'
		printf '%s\n' "$_wisp_line"
		printf '# <<< wisp installer <<<\n'
	} >> "$_wisp_rc" 2>/dev/null; then
		printf '\nAdded %s to PATH in %s\n' "$_wisp_dir" "$_wisp_rc"
		printf 'Open a new shell or run: . %s\n' "$_wisp_rc"
	else
		printf '\nwarning: could not update %s; add this manually:\n  %s\n' "$_wisp_rc" "$_wisp_line" >&2
	fi
}

verify_checksum() {
	_wisp_asset=$1
	_wisp_expected=$(awk -v name="$_wisp_asset" '{ file = $2; sub(/^\*/, "", file); if (file == name) { print $1; exit } }' "$tmp/checksums.txt")
	if [ -z "$_wisp_expected" ]; then
		printf 'install.sh: no checksum for %s\n' "$_wisp_asset" >&2
		exit 1
	fi

	if command -v sha256sum >/dev/null 2>&1; then
		_wisp_actual=$(sha256sum "$tmp/$_wisp_asset" | awk '{ print $1 }')
	elif command -v shasum >/dev/null 2>&1; then
		_wisp_actual=$(shasum -a 256 "$tmp/$_wisp_asset" | awk '{ print $1 }')
	else
		printf 'install.sh: sha256sum or shasum is required\n' >&2
		exit 1
	fi

	if [ "$_wisp_actual" != "$_wisp_expected" ]; then
		printf 'install.sh: checksum mismatch for %s\n' "$_wisp_asset" >&2
		exit 1
	fi
}

install_skill() {
	if [ -z "${HOME:-}" ] && [ -z "${WISP_SKILL_DIR:-}" ]; then
		printf 'install.sh: HOME is not set; set WISP_SKILL_DIR to install the skill\n' >&2
		exit 1
	fi

	_wisp_skill_dir="${WISP_SKILL_DIR:-$HOME/.claude/skills}"
	_wisp_skill_asset="wisp-skill.tar.gz"
	printf 'downloading Claude Code skill...\n'
	curl -fsSL --retry 3 -o "$tmp/$_wisp_skill_asset" "$base_url/$_wisp_skill_asset"
	verify_checksum "$_wisp_skill_asset"
	mkdir -p "$_wisp_skill_dir"
	tar -xzf "$tmp/$_wisp_skill_asset" -C "$_wisp_skill_dir"
	chmod +x "$_wisp_skill_dir/wisp/scripts/wisp"
	printf 'Claude Code skill installed to %s/wisp\n' "$_wisp_skill_dir"
}

need curl
need tar

os=$(uname -s)
case "$os" in
	Linux)  os=linux ;;
	Darwin) os=darwin ;;
	*)
		printf 'install.sh: unsupported OS %s; download a release from https://github.com/%s/releases\n' "$os" "$repo" >&2
		exit 1
		;;
esac

arch=$(uname -m)
case "$arch" in
	x86_64|amd64)  arch=amd64 ;;
	arm64|aarch64) arch=arm64 ;;
	*)
		printf 'install.sh: unsupported architecture %s\n' "$arch" >&2
		exit 1
		;;
esac

if [ -n "${WISP_VERSION:-}" ] && [ "$WISP_VERSION" != "latest" ]; then
	tag=$WISP_VERSION
else
	latest_url=$(curl -fsSLI -o /dev/null -w '%{url_effective}' "https://github.com/$repo/releases/latest") || {
		printf 'install.sh: cannot determine the latest release tag\n' >&2
		exit 1
	}
	tag=${latest_url##*/}
fi

case "$tag" in
	v*) ;;
	*)
		printf 'install.sh: could not determine a release tag (got %s)\n' "$tag" >&2
		exit 1
		;;
esac

asset="wisp-$os-$arch.tar.gz"
base_url="${WISP_BASE_URL:-https://github.com/$repo/releases/download/$tag}"

tmp=$(mktemp -d "${TMPDIR:-/tmp}/wisp-install.XXXXXX")
trap 'rm -rf "$tmp"' 0 1 2 15

printf 'downloading wisp %s (%s/%s)...\n' "$tag" "$os" "$arch"
curl -fsSL --retry 3 -o "$tmp/$asset" "$base_url/$asset"
curl -fsSL --retry 3 -o "$tmp/checksums.txt" "$base_url/checksums.txt"

verify_checksum "$asset"

tar -xzf "$tmp/$asset" -C "$tmp"
if [ ! -f "$tmp/wisp" ]; then
	printf 'install.sh: archive does not contain wisp\n' >&2
	exit 1
fi

mkdir -p "$install_dir"
cp "$tmp/wisp" "$install_dir/wisp"
chmod 0755 "$install_dir/wisp"

printf 'wisp %s installed to %s/wisp\n' "$tag" "$install_dir"
add_to_path "$install_dir"

if [ "${WISP_SKILL:-}" = "1" ] || [ "${WISP_SKILL:-}" = "true" ]; then
	install_skill
fi