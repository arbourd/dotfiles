package merge

// Repo-relative files that the merge targets read. The code builds its paths from these constants.
const (
	claudeSettingsFile = "config/agents/claude/settings.jsonc"
	claudeConfigFile   = "config/agents/claude/config.jsonc"
	codexConfigFile    = "config/agents/codex/config.toml"
	rexScript          = "config/rex/defaults.sh"
)

// RepoFiles lists the repository paths that merge reads.
var RepoFiles = []string{claudeSettingsFile, claudeConfigFile, codexConfigFile, rexScript}
