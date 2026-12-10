package apply

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/arbourd/dotfiles/internal/paths"
	"github.com/arbourd/dotfiles/internal/ui"
)

// Diff previews the changes Apply would make to copied files.
func Diff(u *ui.UI) error {
	home := filepath.Clean(u.Env.Home)
	planned, err := plan(u.Dir, home, paths.OldClone(u.Env), false)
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
		unifiedDiff(out, old, string(c.data))
	}
	for _, f := range planned.stale {
		old, _, err := diffContents(filepath.Join(home, f.rel))
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "--- a/%s\n+++ /dev/null\n", f.rel)
		unifiedDiff(out, old, "")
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

// unifiedDiff groups changes into hunks with three lines of context.
func unifiedDiff(out *bufio.Writer, old, next string) {
	a, b := diffLines(old), diffLines(next)
	lcs := make([][]int, len(a)+1)
	for i := range lcs {
		lcs[i] = make([]int, len(b)+1)
	}
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i][j] = 1 + lcs[i+1][j+1]
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	type line struct {
		prefix byte
		text   string
	}
	lines := make([]line, 0, max(len(a), len(b)))
	for i, j := 0, 0; i < len(a) || j < len(b); {
		switch {
		case i < len(a) && j < len(b) && a[i] == b[j]:
			lines = append(lines, line{' ', a[i]})
			i++
			j++
		case i < len(a) && (j == len(b) || lcs[i+1][j] >= lcs[i][j+1]):
			lines = append(lines, line{'-', a[i]})
			i++
		default:
			lines = append(lines, line{'+', b[j]})
			j++
		}
	}

	const context = 3
	oldLine, newLine, previousEnd := 0, 0, 0
	for i := 0; i < len(lines); {
		if lines[i].prefix == ' ' {
			i++
			continue
		}
		start, end := max(0, i-context), min(len(lines), i+context+1)
		for i++; i < len(lines) && i-context <= end; i++ {
			if lines[i].prefix != ' ' {
				end = min(len(lines), i+context+1)
			}
		}

		oldLine += start - previousEnd
		newLine += start - previousEnd
		oldCount, newCount := 0, 0
		for _, l := range lines[start:end] {
			if l.prefix != '+' {
				oldCount++
			}
			if l.prefix != '-' {
				newCount++
			}
		}
		fmt.Fprintf(out, "@@ -%s +%s @@\n", diffRange(oldLine, oldCount), diffRange(newLine, newCount))
		for _, l := range lines[start:end] {
			diffLine(out, l.prefix, l.text)
		}
		oldLine += oldCount
		newLine += newCount
		previousEnd = end
	}
}

func diffRange(linesBefore, count int) string {
	switch count {
	case 0:
		return fmt.Sprintf("%d,0", linesBefore)
	case 1:
		return fmt.Sprint(linesBefore + 1)
	default:
		return fmt.Sprintf("%d,%d", linesBefore+1, count)
	}
}

func diffLines(data string) []string {
	lines := slices.Collect(strings.SplitAfterSeq(data, "\n"))
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func diffLine(out *bufio.Writer, prefix byte, line string) {
	out.WriteByte(prefix)
	out.WriteString(line)
	if !strings.HasSuffix(line, "\n") {
		out.WriteString("\n\\ No newline at end of file\n")
	}
}
