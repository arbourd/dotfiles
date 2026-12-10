package install

// Repo-relative files that the install targets read. The code builds its paths from these constants.
const (
	brewfile    = "config/homebrew/Brewfile"
	macOSScript = "config/macos/defaults.sh"
	fishPlugins = "config/sh/fish_plugins"
)

// RepoFiles lists the source files used by the install targets for the embedded file test.
var RepoFiles = []string{brewfile, macOSScript, fishPlugins}
