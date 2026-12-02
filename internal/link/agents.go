package link

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/arbourd/dotfiles/internal/paths"
	"github.com/arbourd/dotfiles/internal/ui"
)

// Paths used to link agent files, relative to HOME.
var (
	personaDirs  = []string{".claude/agents", ".gemini/agents", ".config/opencode/agents", ".pi/agent/prompts"}
	skillDirs    = []string{".claude/skills", ".agents/skills"}
	instructions = []string{".claude/AGENTS.md", ".gemini/GEMINI.md", ".codex/AGENTS.md", ".pi/agent/AGENTS.md"}
)

func linkAgents(u *ui.UI) error {
	home := func(p string) string { return filepath.Join(u.Env.Home, p) }
	dir := func(p string) string { return home(p) + "/" }

	if err := paths.Ensure(dir(".claude"), 0); err != nil {
		return err
	}
	if err := linkGlob(u, claudeDir, []string{".claude"}, func(e os.DirEntry) bool {
		// These files are merged by dot.
		return e.Name() != "settings.jsonc" && e.Name() != "config.jsonc"
	}); err != nil {
		return err
	}

	for _, d := range slices.Concat(personaDirs, skillDirs, []string{".codex"}) {
		if err := paths.Ensure(dir(d), 0); err != nil {
			return err
		}
	}

	if err := linkGlob(u, personasDir, personaDirs, func(e os.DirEntry) bool {
		return strings.HasSuffix(e.Name(), ".md")
	}); err != nil {
		return err
	}

	if err := linkGlob(u, skillsDir, skillDirs, func(e os.DirEntry) bool {
		// Stat follows symlinks, like zsh's (/) qualifier.
		fi, err := os.Stat(filepath.Join(u.Dir, skillsDir, e.Name()))
		return err == nil && fi.IsDir()
	}); err != nil {
		return err
	}

	for _, f := range instructions {
		if err := paths.Symlink(u, filepath.Join(u.Dir, instructionsF), home(f)); err != nil {
			return err
		}
	}
	return nil
}

func linkGlob(u *ui.UI, srcDir string, destinations []string, keep func(os.DirEntry) bool) error {
	entries, err := glob(filepath.Join(u.Dir, srcDir), keep)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		for _, dest := range destinations {
			if err := paths.Symlink(u, entry, filepath.Join(u.Env.Home, dest)); err != nil {
				return err
			}
		}
	}
	return nil
}
