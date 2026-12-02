#!/bin/sh
set -eu

# Everything runs from main, so a truncated download of this script runs nothing.
main() {
	if [ "$(uname -s)" != Darwin ]; then
		printf '%s\n' 'install.sh only supports macOS' >&2
		exit 1
	fi

	# Keep in sync with BrewInstallURL in internal/install/pins.go; Renovate bumps both.
	brew_install_url=https://raw.githubusercontent.com/Homebrew/install/6cb910c93f8194b1661a490278a488482399d380/install.sh

	brew_on_path=true
	if brew=$(command -v brew); then
		:
	else
		brew_on_path=false
		brew=
		for candidate in /opt/homebrew/bin/brew /usr/local/bin/brew; do
			if [ -x "$candidate" ]; then
				brew=$candidate
				break
			fi
		done
		if [ -z "$brew" ]; then
			install_homebrew
			for candidate in /opt/homebrew/bin/brew /usr/local/bin/brew; do
				if [ -x "$candidate" ]; then
					brew=$candidate
					break
				fi
			done
			if [ -z "$brew" ]; then
				printf '%s\n' 'Homebrew install finished but brew was not found' >&2
				exit 1
			fi
		fi
	fi

	eval "$("$brew" shellenv)"

	if brew list --formula arbourd/tap/dot >/dev/null 2>&1; then
		brew upgrade arbourd/tap/dot ||
			printf '%s\n' 'warning: brew upgrade arbourd/tap/dot failed; continuing with the installed dot' >&2
	else
		brew install arbourd/tap/dot
	fi

	dot init "$@"

	if [ "$brew_on_path" = false ]; then
		line="eval \"\$($brew shellenv)\""
		printf 'Add %s to your shell config to put brew and dot on your PATH.\n' "$line"
	fi
}

# Download the installer to a file so a failed or partial download never runs, and
# give it the terminal: under `curl | sh` stdin is this script, and the installer
# would go non-interactive and fail at sudo.
install_homebrew() {
	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT
	curl -fsSL -o "$tmp/install.sh" "$brew_install_url"
	if (: </dev/tty) 2>/dev/null; then
		/bin/bash "$tmp/install.sh" </dev/tty
	else
		/bin/bash "$tmp/install.sh" </dev/null
	fi
}

main "$@"
