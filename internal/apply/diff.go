package apply

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/arbourd/dotfiles/internal/ui"
	"znkr.io/diff"
	"znkr.io/diff/textdiff"
)

// Diff shows file changes, conflicts, and removals without writing to disk.
func Diff(u *ui.UI) error {
	home := filepath.Clean(u.Env.Home)
	planned, err := plan(u.Dir, home, oldClonePath(u.Env), false)
	if err != nil {
		return err
	}

	out := bufio.NewWriter(u.Env.Stdout)
	var counts [conflict + 1]int
	for _, c := range planned.changes {
		counts[c.action]++
		if c.action == keep {
			continue
		}
		before, old := "/dev/null", ""
		var mode fs.FileMode
		if c.action != create {
			before = "a/" + c.dst
			old, mode, err = diffContents(filepath.Join(home, c.dst))
			if err != nil {
				return err
			}
		}
		if c.action == conflict {
			fmt.Fprintf(out, "Conflict: %s\n", c.dst)
		}
		fmt.Fprintf(out, "--- %s\n+++ b/%s\n", before, c.dst)
		if c.action != create && mode.IsRegular() && mode.Perm() != c.mode {
			fmt.Fprintf(out, "mode %04o -> %04o\n", mode.Perm(), c.mode)
		}
		if err := textdiff.WriteUnified(out, old, string(c.data), diff.Minimal()); err != nil {
			return err
		}
	}
	for _, f := range planned.stale {
		old, _, err := diffContents(filepath.Join(home, f.rel))
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "--- a/%s\n+++ /dev/null\n", f.rel)
		if err := textdiff.WriteUnified(out, old, "", diff.Minimal()); err != nil {
			return err
		}
	}
	if counts[keep] == len(planned.changes) && len(planned.stale) == 0 {
		fmt.Fprintln(out, "No changes.")
	} else {
		fmt.Fprintf(out, "%d creates, %d updates, %d removes, %d conflicts\n",
			counts[create], counts[write], len(planned.stale), counts[conflict])
	}
	return out.Flush()
}

func diffContents(path string) (string, fs.FileMode, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", 0, err
	}
	mode := info.Mode()
	if mode&fs.ModeSymlink != 0 {
		link, err := os.Readlink(path)
		return "symlink to " + link + "\n", mode, err
	}
	if !mode.IsRegular() {
		return fmt.Sprintf("file type: %s\n", mode.Type()), mode, nil
	}
	data, err := os.ReadFile(path)
	return string(data), mode, err
}
