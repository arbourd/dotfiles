package install

// Repo-relative files that the install targets read. The code builds its paths from these constants.
const (
	brewfile    = "config/homebrew/Brewfile"
	macOSScript = "config/macos/defaults.sh"
	fishPlugins = "config/sh/fish_plugins"
	rexScript   = "config/rex/defaults.sh"
)

// RepoFiles lists the repository paths that install reads.
var RepoFiles = []string{brewfile, macOSScript, fishPlugins, rexScript}
