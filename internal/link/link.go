// Package link manages dotfile symlinks in the home directory.
package link

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/arbourd/dotfiles/internal/paths"
	"github.com/arbourd/dotfiles/internal/ui"
)

// CleanDirs lists where to scan for stale repo links. Paths are relative to HOME.
var CleanDirs = []string{
	"", ".config/fish", ".config/fish/completions", ".config/fish/functions",
	".config/ghostty", ".config/git", ".config/nvim", ".config/zed", ".gnupg", ".local/bin",
	".local/share/bash-completion/completions", ".ssh", ".vim", ".zsh/completions",
	"Library/Application Support/lazygit", "Library/Application Support/nushell",
	".claude/skills", ".agents/skills",
}

// CleanAgentDirs lists home-relative agent directories scanned for stale links into the repo.
var CleanAgentDirs = []string{
	".claude", ".gemini", ".pi/agent", ".codex",
}

// Repo-relative paths that link reads beyond the single-file sources in the step tables.
const (
	functionsDir  = "config/sh/functions"
	claudeDir     = "config/agents/claude"
	skillsDir     = "config/skills"
	instructionsF = "config/agents/AGENTS.md"
)

// SourceDirs are repo-relative directories whose entries link globs into the home directory.
var SourceDirs = []string{functionsDir, claudeDir, skillsDir}

type ensure struct {
	path string
	mode os.FileMode
}

type entry struct{ src, link string }

type step struct {
	ensure *ensure
	entry  *entry
}

func mk(path string, mode os.FileMode) step { return step{ensure: &ensure{path, mode}} }
func ln(src, link string) step              { return step{entry: &entry{src, link}} }

// The split places the fish functions glob between the two step tables.
var dotfileStepsA = []step{
	mk(".config/fish/private.fish", 0o600),
	ln("config/sh/.shrc", ".bash_profile"),
	ln("config/sh/.shrc", ".bashrc"),
	ln("config/sh/.shrc", ".zshrc"),
	ln("config/sh/config.fish", ".config/fish/config.fish"),
	ln("config/sh/fish_plugins", ".config/fish/fish_plugins"),
	mk("Library/Application Support/nushell/", 0),
	ln("config/sh/config.nu", "Library/Application Support/nushell/config.nu"),
	mk(".config/fish/functions/", 0),
}

var dotfileStepsB = []step{
	mk(".config/ghostty/", 0),
	ln("config/ghostty/config", ".config/ghostty/config"),
	mk(".config/git/private", 0o600),
	ln("config/git/config", ".config/git/config"),
	ln("config/git/gitignore", ".config/git/gitignore"),
	mk("Library/Application Support/lazygit/", 0),
	ln("config/lazygit/config.yml", "Library/Application Support/lazygit/config.yml"),
	mk(".gnupg/", 0o700),
	ln("config/gpg/gpg-agent.conf", ".gnupg/gpg-agent.conf"),
	mk(".config/nvim/", 0),
	ln("config/nvim/init.lua", ".config/nvim/init.lua"),
	mk(".ssh/", 0o700), // what ssh-keygen creates
	ln("config/ssh/config", ".ssh/config"),
	mk(".vim/", 0),
	ln("config/vim/vimrc", ".vim/vimrc"),
	mk(".config/zed/", 0),
	ln("config/zed/settings.json", ".config/zed/settings.json"),
}

// Link creates dotfile and agent symlinks, then removes stale links.
func Link(ctx context.Context, u *ui.UI) error {
	u.Log("Symlinking dotfiles")
	if err := run(u, dotfileStepsA); err != nil {
		return err
	}
	// The fish functions are linked into the (now existing) functions dir.
	fns, err := glob(filepath.Join(u.Dir, functionsDir), func(e os.DirEntry) bool {
		return strings.HasSuffix(e.Name(), ".fish")
	})
	if err != nil {
		return err
	}
	for _, fn := range fns {
		if err := paths.Symlink(u, fn, filepath.Join(u.Env.Home, ".config/fish/functions")); err != nil {
			return err
		}
	}
	if err := run(u, dotfileStepsB); err != nil {
		return err
	}

	u.Log("Symlinking agent dotfiles")
	if err := linkAgents(u); err != nil {
		return err
	}
	if err := Clean(ctx, u); err != nil {
		return err
	}
	u.Log("Run dot merge to merge settings")
	return nil
}

// Clean removes stale dotfile and agent symlinks.
func Clean(_ context.Context, u *ui.UI) error {
	u.Log("Cleaning stale dotfile symlinks")
	if err := paths.CleanDir(u, u.Dir+"/", homeJoin(u, CleanDirs)...); err != nil {
		return err
	}
	u.Log("Cleaning stale agent dotfile symlinks")
	// Use the repo root to catch stale links to both agents/ and config/agents/.
	return paths.CleanDir(u, u.Dir+"/", homeJoin(u, CleanAgentDirs)...)
}

func homeJoin(u *ui.UI, rel []string) []string {
	out := make([]string, len(rel))
	for i, r := range rel {
		out[i] = filepath.Join(u.Env.Home, r)
	}
	return out
}

func run(u *ui.UI, steps []step) error {
	for _, s := range steps {
		if s.ensure != nil {
			p := filepath.Join(u.Env.Home, s.ensure.path)
			if strings.HasSuffix(s.ensure.path, "/") {
				p += "/"
			}
			if err := paths.Ensure(p, s.ensure.mode); err != nil {
				return err
			}
			continue
		}
		err := paths.Symlink(u, filepath.Join(u.Dir, s.entry.src), filepath.Join(u.Env.Home, s.entry.link))
		if err != nil {
			return err
		}
	}
	return nil
}

// glob returns sorted, non-hidden entries accepted by keep; a missing dir yields none.
func glob(dir string, keep func(os.DirEntry) bool) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") || !keep(e) {
			continue
		}
		out = append(out, filepath.Join(dir, e.Name()))
	}
	return out, nil
}
