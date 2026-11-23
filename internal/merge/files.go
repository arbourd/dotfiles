package merge

// Repo-relative files that the merge targets read. The code builds its paths from these constants.
const (
	claudeSettingsFile = "agents/claude/settings.jsonc"
	claudeConfigFile   = "agents/claude/config.jsonc"
	codexConfigFile    = "agents/codex/config.toml"
	orcaSettingsFile   = "orca/settings.jsonc"
	rexScript          = "rex/settings.zsh"
)

// RepoFiles lists every repo-relative file the merge targets read, so a sparse clone can be checked against it.
var RepoFiles = []string{claudeSettingsFile, claudeConfigFile, codexConfigFile, orcaSettingsFile, rexScript}
