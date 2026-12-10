package apply

import (
	"io/fs"
	"path"
	"slices"
)

// A file is copied from src in the repository to dst in the home directory.
type file struct {
	src, dst string
	mode     fs.FileMode
}

// A trailing slash marks a directory.
var touches = map[string]fs.FileMode{
	".config/fish/private.fish": 0o600,
	".config/git/private":       0o600,
	".gnupg/":                   0o700,
	".ssh/":                     0o700,
}

const (
	skillPrefix    = "config/skills/"
	functionPrefix = "config/sh/functions/"
	functionDir    = ".config/fish/functions"
)

var copies = []file{
	{"config/sh/.shrc", ".bash_profile", 0o644},
	{"config/sh/.shrc", ".bashrc", 0o644},
	{"config/sh/.shrc", ".zshrc", 0o644},
	{"config/sh/config.fish", ".config/fish/config.fish", 0o644},
	{"config/sh/fish_plugins", ".config/fish/fish_plugins", 0o644},
	{"config/sh/config.nu", "Library/Application Support/nushell/config.nu", 0o644},
	{"config/ghostty/config", ".config/ghostty/config", 0o644},
	{"config/git/config", ".config/git/config", 0o644},
	{"config/git/gitignore", ".config/git/gitignore", 0o644},
	{"config/lazygit/config.yml", "Library/Application Support/lazygit/config.yml", 0o644},
	{"config/gpg/gpg-agent.conf", ".gnupg/gpg-agent.conf", 0o600},
	{"config/nvim/init.lua", ".config/nvim/init.lua", 0o644},
	{"config/ssh/config", ".ssh/config", 0o600},
	{"config/vim/vimrc", ".vim/vimrc", 0o644},
	{"config/zed/settings.json", ".config/zed/settings.json", 0o644},
	{"config/agents/claude/CLAUDE.md", ".claude/CLAUDE.md", 0o644},
	{"config/agents/claude/statusline.nu", ".claude/statusline.nu", 0o644},
	{"config/agents/AGENTS.md", ".claude/AGENTS.md", 0o644},
	{"config/agents/AGENTS.md", ".gemini/GEMINI.md", 0o644},
	{"config/agents/AGENTS.md", ".codex/AGENTS.md", 0o644},
	{"config/agents/AGENTS.md", ".pi/agent/AGENTS.md", 0o644},
}

// skillDirs are where each skill in config/skills/ is copied.
var skillDirs = []string{".claude/skills", ".agents/skills"}

var fishFunctions = []string{
	"compose.fish",
	"k.fish",
	"kctx.fish",
	"kns.fish",
	"lg.fish",
	"tf.fish",
}

var skillFiles = []string{
	"git-get/SKILL.md",
	"git-open/SKILL.md",
	"git-sync/SKILL.md",
	"git-tmp/SKILL.md",
	"orchestrate/SKILL.md",
	"tabulate/SKILL.md",
}

func sourceFiles() []file {
	files := slices.Clone(copies)
	for _, name := range fishFunctions {
		files = append(files, file{functionPrefix + name, path.Join(functionDir, name), 0o644})
	}
	for _, rel := range skillFiles {
		for _, dir := range skillDirs {
			files = append(files, file{skillPrefix + rel, path.Join(dir, rel), 0o644})
		}
	}
	return files
}
