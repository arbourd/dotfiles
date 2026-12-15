package apply

import (
	"bufio"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/arbourd/dotfiles/internal/ui"
	"znkr.io/diff/textdiff"
)

// Diff shows file changes, conflicts, and removals without writing to disk.
func Diff(u *ui.UI) error {
	home := filepath.Clean(u.Env.Home)
	planned, err := plan(u.Dir, home, false)
	if err != nil {
		return err
	}

	options := []textdiff.Option{textdiff.IndentHeuristic()}
	if u.Color() {
		options = append(options, textdiff.TerminalColors())
	}
	return writeDiff(u.Env.Stdout, home, planned, options)
}

func writeDiff(w io.Writer, home string, planned applyPlan, options []textdiff.Option) error {
	out := bufio.NewWriter(w)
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
			var err error
			old, mode, err = diffContents(filepath.Join(home, c.dst))
			if err != nil {
				return err
			}
		}
		if c.action == conflict {
			fmt.Fprintf(out, "Conflict: %s\n", c.dst)
		}
		if c.action != create && mode.IsRegular() && mode.Perm() != c.mode {
			fmt.Fprintf(out, "mode %04o -> %04o\n", mode.Perm(), c.mode)
		}
		if err := writeUnified(out, before, "b/"+c.dst, old, string(c.data), options); err != nil {
			return err
		}
	}
	for _, f := range planned.stale {
		old, _, err := diffContents(filepath.Join(home, f.rel))
		if err != nil {
			return err
		}
		if err := writeUnified(out, "a/"+f.rel, "/dev/null", old, "", options); err != nil {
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

// writeUnified writes a unified diff and keeps the header when only the mode differs.
func writeUnified(w io.Writer, before, after, old, next string, opts []textdiff.Option) error {
	opts = slices.Concat(opts, []textdiff.Option{textdiff.UnifiedHeader(before, after)})
	if old == next {
		// The library omits the header for equal contents, so take it from a placeholder diff.
		lines := strings.SplitAfterN(textdiff.Unified("", "\n", opts...), "\n", 3)
		_, err := io.WriteString(w, lines[0]+lines[1])
		return err
	}
	return textdiff.WriteUnified(w, old, next, opts...)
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
