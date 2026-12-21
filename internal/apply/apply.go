// Package apply writes dotfiles into the home directory.
package apply

import (
	"cmp"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/arbourd/dotfiles/internal/ui"
)

// Apply updates managed dotfiles. It removes retired skill files and fish functions
// whose contents match a shipped version. It reports conflicts unless force is set.
func Apply(u *ui.UI, force bool) error {
	home := filepath.Clean(u.Env.Home)
	planned, err := plan(u.Dir, home, force)
	if err != nil {
		return err
	}

	u.Log("Applying dotfiles")
	var conflicts, pathWidth int
	for _, c := range planned.changes {
		if c.action == conflict {
			conflicts++
			path := u.Tilde(filepath.Join(home, c.dst))
			pathWidth = max(pathWidth, utf8.RuneCountInString(path))
		}
	}
	var notices []string
	defer func() {
		for _, notice := range notices {
			u.Status(ui.Warn, notice)
		}
	}()
	for _, c := range planned.changes {
		if c.action == keep {
			continue
		}
		dst := filepath.Join(home, c.dst)
		if c.action == conflict {
			u.StatusText(ui.Conflict, fmt.Sprintf("%-*s  %s", pathWidth, u.Tilde(dst), localReason(home, c)))
			continue
		}

		parentMode := cmp.Or(touches[filepath.Dir(c.dst)+"/"], 0o755)
		if err := writeFile(dst, c.data, c.mode, parentMode); err != nil {
			return fmt.Errorf("write %s: %w", dst, err)
		}
		u.Status(ui.Updated, dst)
		if c.notice != "" && !slices.Contains(notices, c.notice) {
			notices = append(notices, c.notice)
		}
	}

	for name, mode := range touches {
		if err := touch(home+"/"+name, mode); err != nil {
			return err
		}
	}

	if err := removeStale(u, home, planned.stale); err != nil {
		return err
	}
	if conflicts == 0 {
		return nil
	}
	return fmt.Errorf("%s. Review with 'dot diff' or overwrite with 'dot apply --force'", countNoun(conflicts, "conflict"))
}

func localReason(home string, c change) string {
	if c.reason != reasonModified {
		return c.reason
	}
	var body strings.Builder
	if err := writeChange(&body, home, c, diffOptions(false)); err != nil {
		return c.reason
	}
	// Reverse the counts to report local edits to the source.
	added, removed := lineCounts(body.String())
	return fmt.Sprintf("%s, +%d -%d", c.reason, removed, added)
}

func countNoun(count int, noun string) string {
	if count != 1 {
		noun += "s"
	}
	return fmt.Sprintf("%d %s", count, noun)
}
