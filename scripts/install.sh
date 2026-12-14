#!/bin/sh
# Install, update or uninstall SpaceKid for this user, no sudo needed.
# It also offers to remove the old container shortcut, which would keep
# answering to `spacekid`. Read it before running it: it is short.

set -eu

usage() {
	cat <<'EOF'
Usage:
  sh install.sh                    install or update to the latest release
  sh install.sh --version v3.0.0   install that release
  sh install.sh --uninstall        remove SpaceKid
  sh install.sh --yes              answer yes to every question (no prompts)

SpaceKid goes to ~/.local/bin (set SPACEKID_INSTALL_DIR to change it).
Every download is checked against the release's SHA256SUMS before it is used.
EOF
}

repo=victorradael/spacekid
dir=${SPACEKID_INSTALL_DIR:-$HOME/.local/bin}
tag=latest
action=install
yes=no

say() { printf '%s\n' "$*"; }
die() {
	printf 'spacekid install: %s\n' "$*" >&2
	exit 1
}

while [ $# -gt 0 ]; do
	case $1 in
	--uninstall) action=uninstall ;;
	--yes | -y) yes=yes ;;
	--version)
		[ $# -ge 2 ] || die "--version needs a release, like: --version v3.0.0"
		tag=$2
		shift
		;;
	-h | --help)
		usage
		exit 0
		;;
	*) die "unknown option $1 (run: sh install.sh --help)" ;;
	esac
	shift
done

# ask QUESTION: yes with --yes; otherwise asks on the terminal, and is no when
# there is none (a piped script must not read its own source as the answer).
ask() {
	[ "$yes" = yes ] && return 0
	[ -t 0 ] || return 1
	printf '%s [y/N] ' "$1"
	read -r answer || return 1
	case $answer in [yY]*) return 0 ;; *) return 1 ;; esac
}

# The shortcut the container-era README told users to add.
shortcut='^[[:space:]]*alias spacekid=.*victorradael/spacekid'

remove_old_shortcut() {
	for profile in "$HOME/.zshrc" "$HOME/.bashrc" "$HOME/.bash_profile" "$HOME/.profile"; do
		[ -f "$profile" ] && grep -q "$shortcut" "$profile" || continue
		say ""
		say "Found the old container shortcut in $profile:"
		grep "$shortcut" "$profile" | sed 's/^/  /'
		if [ ! -w "$profile" ]; then
			say "Cannot edit $profile: delete that line yourself. Until then, 'spacekid' keeps running the container."
		elif ask "Remove it? (a copy of the file is kept as $profile.spacekid-backup)"; then
			cp -p "$profile" "$profile.spacekid-backup"
			# Rewrite in place, so a linked dotfile stays a link. grep -v exits 1 when no line is left.
			{ grep -v "$shortcut" "$profile.spacekid-backup" || [ $? -eq 1 ]; } >"$profile"
			say "Removed. Backup: $profile.spacekid-backup"
			say "Open a new terminal (or run: unalias spacekid) so this one forgets it."
		else
			say "Left as is. Until you delete that line, 'spacekid' keeps running the container."
		fi
	done
	fish="${XDG_CONFIG_HOME:-$HOME/.config}/fish/functions/spacekid.fish"
	if [ -f "$fish" ] && grep -q 'victorradael/spacekid' "$fish"; then
		say ""
		say "Found the old container shortcut for fish: $fish"
		if ask "Remove it? (it is kept as $fish.spacekid-backup)"; then
			mv "$fish" "$fish.spacekid-backup"
			say "Removed. Backup: $fish.spacekid-backup"
			say "Open a new terminal (or run: functions -e spacekid) so this one forgets it."
		else
			say "Left as is. Until you delete that file, 'spacekid' keeps running the container."
		fi
	fi

	command -v docker >/dev/null 2>&1 || return 0
	images=$(docker images -q victorradael/spacekid 2>/dev/null) || return 0
	[ -n "$images" ] || return 0
	say ""
	say "The old SpaceKid container image is still on this computer."
	if ask "Remove it with docker rmi?"; then
		# shellcheck disable=SC2086 # one image id per word
		if docker rmi -f $images >/dev/null; then
			say "Removed the image."
		else
			say "Could not remove it. Try later with: docker rmi \$(docker images -q victorradael/spacekid)"
		fi
	else
		say "Left as is. Remove it later with: docker rmi \$(docker images -q victorradael/spacekid)"
	fi
}

if [ "$action" = uninstall ]; then
	if [ -f "$dir/spacekid" ]; then
		rm -f "$dir/spacekid"
		say "Removed $dir/spacekid. SpaceKid wrote nothing else to this computer;"
		say "the miniverses you created are your files and stay where they are."
	else
		say "SpaceKid is not installed in $dir (nothing to remove)."
	fi
	remove_old_shortcut
	exit 0
fi

case $(uname -s) in
Linux) os=linux ;;
Darwin) os=darwin ;;
*) die "SpaceKid runs on Linux and macOS only, not on $(uname -s)." ;;
esac
case $(uname -m) in
x86_64 | amd64) arch=amd64 ;;
aarch64 | arm64) arch=arm64 ;;
*) die "no SpaceKid build for the $(uname -m) processor (only x86_64 and arm64)." ;;
esac
case $tag in
latest) base=https://github.com/$repo/releases/latest/download ;;
v[0-9]*.[0-9]*.[0-9]*) base=https://github.com/$repo/releases/download/$tag ;;
[0-9]*.[0-9]*.[0-9]*) base=https://github.com/$repo/releases/download/v$tag ;;
*) die "--version wants a release like v3.0.0, not '$tag'." ;;
esac
base=${SPACEKID_DOWNLOAD_URL:-$base} # tests point this at a local folder
file=spacekid-$os-$arch

fetch() {
	if command -v curl >/dev/null 2>&1; then
		curl -fsSL -o "$2" "$1"
	elif command -v wget >/dev/null 2>&1; then
		wget -q -O "$2" "$1"
	else
		die "needs curl or wget to download SpaceKid."
	fi
}

sha256() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$1" | cut -d ' ' -f 1
	else
		shasum -a 256 "$1" | cut -d ' ' -f 1
	fi
}

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
trap 'exit 1' HUP INT TERM

say "Downloading $file ($tag)..."
fetch "$base/$file" "$tmp/$file" || die "download failed: $base/$file"
fetch "$base/SHA256SUMS" "$tmp/SHA256SUMS" || die "download failed: $base/SHA256SUMS"
expected=$(awk -v f="$file" '$2 == f || $2 == "*" f { print $1 }' "$tmp/SHA256SUMS")
[ -n "$expected" ] || die "SHA256SUMS lists no $file. Nothing was installed."
[ "$(sha256 "$tmp/$file")" = "$expected" ] ||
	die "checksum mismatch for $file: the download is damaged or was altered. Nothing was installed."
say "Checksum OK."

mkdir -p "$dir"
chmod 755 "$tmp/$file"
mv -f "$tmp/$file" "$dir/spacekid"
say "Installed $("$dir/spacekid" --version) to $dir/spacekid"

case ":$PATH:" in
*":$dir:"*) ;;
*)
	say ""
	say "$dir is not on your PATH yet. Add it once, then open a new terminal:"
	case ${SHELL:-} in
	*/zsh) say "  echo 'export PATH=\"$dir:\$PATH\"' >> ~/.zshrc" ;;
	*/fish) say "  fish_add_path $dir" ;;
	*/bash) [ "$os" = darwin ] && rc=.bash_profile || rc=.bashrc
		say "  echo 'export PATH=\"$dir:\$PATH\"' >> ~/$rc" ;;
	*) say "  echo 'export PATH=\"$dir:\$PATH\"' >> ~/.profile" ;;
	esac
	;;
esac

remove_old_shortcut

say ""
say "Done. Try: spacekid --help"
