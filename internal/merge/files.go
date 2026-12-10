package merge

// Repo-relative files that the merge targets read. The code builds its paths from these constants.
const (
	claudeSettingsFile = "config/agents/claude/settings.jsonc"
	claudeConfigFile   = "config/agents/claude/config.jsonc"
	codexConfigFile    = "config/agents/codex/config.toml"
	rexScript          = "config/rex/defaults.sh"
)

// RepoFiles lists every repo-relative file the merge targets read, so a sparse clone can be checked against it.
var RepoFiles = []string{claudeSettingsFile, claudeConfigFile, codexConfigFile, rexScript}
