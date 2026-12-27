package apply

import (
	"io/fs"
	"path"
	"slices"

	"github.com/arbourd/dotfiles/internal/merge"
	"github.com/pelletier/go-toml/v2"
	"go.yaml.in/yaml/v4"
)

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
	{"config/sh/.bashrc", ".bash_profile", 0o644},
	{"config/sh/.bashrc", ".bashrc", 0o644},
	{"config/sh/.zshrc", ".zshrc", 0o644},
	{"config/sh/config.fish", ".config/fish/config.fish", 0o644},
	{"config/sh/fish_plugins", fishPluginsPath, 0o644},
	{"config/sh/config.nu", "Library/Application Support/nushell/config.nu", 0o644},
	{"config/ghostty/config", ".config/ghostty/config", 0o644},
	{"config/git/config", ".config/git/config", 0o644},
	{"config/git/gitignore", ".config/git/gitignore", 0o644},
	{"config/lazygit/config.yml", "Library/Application Support/lazygit/config.yml", 0o644},
	{"config/leaf/config.toml", ".config/leaf/config.toml", 0o644},
	{"config/gpg/gpg-agent.conf", ".gnupg/gpg-agent.conf", 0o600},
	{"config/nvim/init.lua", nvimConfigPath, 0o644},
	{"config/ssh/config", ".ssh/config", 0o600},
	{"config/vim/vimrc", vimrcPath, 0o644},
	{"config/zed/settings.json", ".config/zed/settings.json", 0o644},
	{"config/agents/claude/CLAUDE.md", ".claude/CLAUDE.md", 0o644},
	{"config/agents/claude/statusline.nu", ".claude/statusline.nu", 0o644},
	{"config/agents/AGENTS.md", ".claude/AGENTS.md", 0o644},
	{"config/agents/AGENTS.md", ".gemini/GEMINI.md", 0o644},
	{"config/agents/AGENTS.md", ".codex/AGENTS.md", 0o644},
	{"config/agents/AGENTS.md", ".pi/agent/AGENTS.md", 0o644},
}

const (
	fishPluginsPath = ".config/fish/fish_plugins"
	nvimConfigPath  = ".config/nvim/init.lua"
	vimrcPath       = ".vim/vimrc"
)

const codexConfigPath = ".codex/config.toml"

var mergedFiles = []mergeGroup{
	{
		id:      "antigravity",
		preview: merge.PreviewJSON,
		encode:  merge.EncodeJSON,
		files: []file{
			{"config/agents/antigravity/settings.jsonc", ".gemini/antigravity-cli/settings.json", 0o600},
		},
	},
	{
		id:         "claude",
		preview:    merge.PreviewJSON,
		encode:     merge.EncodeJSON,
		noticeKeys: []string{"enabledPlugins", "extraKnownMarketplaces"},
		notice:     "Claude plugins changed. Run `claude plugin marketplace update`.",
		files: []file{
			{"config/agents/claude/settings.jsonc", ".claude/settings.json", 0o600},
			{"config/agents/claude/config.jsonc", ".claude.json", 0o600},
		},
	},
	{
		id:         "codex",
		preview:    merge.PreviewCodex,
		encode:     toml.Marshal,
		noticeKeys: []string{"marketplaces", "plugins"},
		notice:     "Codex plugins changed. Run `codex plugin marketplace upgrade`.",
		files: []file{
			{"config/agents/codex/config.toml", codexConfigPath, 0o600},
		},
	},
	{
		id:         "sage",
		preview:    merge.PreviewSage,
		encode:     yaml.Marshal,
		noticeKeys: []string{"skills"},
		notice:     "Skills changed. Run `sage sync`.",
		files: []file{
			{"config/agents/sage.yaml", ".agents/sage.yaml", 0o600},
		},
	},
}

const sageSkillDir = ".agents/skills"

var skillDirs = []string{".claude/skills", sageSkillDir}

var fishFunctions = []string{
	"compose.fish",
	"k.fish",
	"kctx.fish",
	"kns.fish",
	"lg.fish",
	"tf.fish",
	"wts.fish",
}

// sageSkills lists retired skills that Sage now installs into ~/.agents/skills.
var sageSkills = []string{
	"git-get/SKILL.md",
	"git-open/SKILL.md",
	"git-sync/SKILL.md",
	"git-tmp/SKILL.md",
	"orchestrate/SKILL.md",
	"tabulate/SKILL.md",
	"worktree/SKILL.md",
}

func sourceFiles() []file {
	files := slices.Clone(copies)
	for _, name := range fishFunctions {
		files = append(files, file{functionPrefix + name, path.Join(functionDir, name), 0o644})
	}
	return files
}
