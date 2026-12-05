package install

// Repo-relative files that the install targets read. The code builds its paths from these constants.
const (
	brewfile    = "Brewfile"
	macOSScript = "macos/defaults.sh"
	fishPlugins = "sh/fish_plugins"
)

// RepoFiles lists every repo-relative file the install targets read, so a sparse clone can be checked against it.
var RepoFiles = []string{brewfile, macOSScript, fishPlugins}
