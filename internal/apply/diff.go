package apply

import (
	"bufio"
	"encoding/json"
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

	return writeDiff(u.Env.Stdout, home, planned, diffOptions(u.Color()))
}

func diffOptions(color bool) []textdiff.Option {
	options := []textdiff.Option{textdiff.IndentHeuristic()}
	if color {
		options = append(options, textdiff.TerminalColors())
	}
	return options
}

// DiffJSON previews the apply plan as a JSON array, including unchanged files.
func DiffJSON(u *ui.UI) error {
	home := filepath.Clean(u.Env.Home)
	planned, err := plan(u.Dir, home, false)
	if err != nil {
		return err
	}
	entries, err := planned.entries(home)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(u.Env.Stdout)
	enc.SetEscapeHTML(false)
	return enc.Encode(entries)
}

type entry struct {
	Kind    string `json:"kind"`
	Action  string `json:"action"`
	Src     string `json:"src,omitempty"`
	Dst     string `json:"dst"`
	Reason  string `json:"reason,omitempty"`
	Diff    string `json:"diff,omitempty"`
	Added   *int   `json:"added,omitempty"`
	Removed *int   `json:"removed,omitempty"`
}

func (p applyPlan) entries(home string) ([]entry, error) {
	// Allocate the slice so an empty plan encodes as [].
	entries := make([]entry, 0, len(p.changes)+len(p.stale))
	options := diffOptions(false)
	for _, c := range p.changes {
		e := entry{Kind: c.kind(), Action: c.action.String(), Src: c.src, Dst: c.dst, Reason: c.reason}
		if c.action != keep {
			var diff strings.Builder
			if err := writeChange(&diff, home, c, options); err != nil {
				return nil, err
			}
			e.Diff = diff.String()
		}
		if c.reason == reasonModified {
			added, removed := lineCounts(e.Diff)
			e.Added, e.Removed = &added, &removed
		}
		entries = append(entries, e)
	}
	for _, f := range p.stale {
		var diff strings.Builder
		if err := writeRemoval(&diff, home, f, options); err != nil {
			return nil, err
		}
		entries = append(entries, entry{Kind: "remove", Action: "remove", Dst: f.rel, Diff: diff.String()})
	}
	return entries, nil
}

func writeDiff(w io.Writer, home string, planned applyPlan, options []textdiff.Option) error {
	out := bufio.NewWriter(w)
	var counts [conflict + 1]int
	for _, c := range planned.changes {
		counts[c.action]++
		if c.action == keep {
			continue
		}
		var body strings.Builder
		if err := writeChange(&body, home, c, options); err != nil {
			return err
		}
		if c.action == conflict {
			reason := c.reason
			if reason == reasonModified {
				added, removed := lineCounts(body.String())
				reason += fmt.Sprintf(", +%d -%d", added, removed)
			}
			fmt.Fprintf(out, "Conflict: %s (%s)\n", c.dst, reason)
		} else if c.merged != nil {
			fmt.Fprintf(out, "Merge: %s\n", c.dst)
		}
		if _, err := out.WriteString(body.String()); err != nil {
			return err
		}
	}
	for _, f := range planned.stale {
		if err := writeRemoval(out, home, f, options); err != nil {
			return err
		}
	}
	if counts[keep] == len(planned.changes) && len(planned.stale) == 0 {
		fmt.Fprintln(out, "No changes.")
	} else {
		fmt.Fprintf(out, "%s, %s, %s, %s\n",
			countNoun(counts[create], "create"), countNoun(counts[write], "update"),
			countNoun(len(planned.stale), "remove"), countNoun(counts[conflict], "conflict"))
	}
	return out.Flush()
}

func lineCounts(body string) (added, removed int) {
	inHunk := false
	for line := range strings.SplitSeq(body, "\n") {
		// Terminal colors can precede a hunk header or changed line.
		for strings.HasPrefix(line, "\x1b[") {
			i := 2
			for i < len(line) && (line[i] >= '0' && line[i] <= '9' || line[i] == ';') {
				i++
			}
			if i == len(line) || line[i] != 'm' {
				break
			}
			line = line[i+1:]
		}
		switch {
		case strings.HasPrefix(line, "@@ "):
			inHunk = true
		case inHunk && strings.HasPrefix(line, "+"):
			added++
		case inHunk && strings.HasPrefix(line, "-"):
			removed++
		}
	}
	return added, removed
}

func writeChange(w io.Writer, home string, c change, options []textdiff.Option) error {
	if c.merged != nil {
		return writeMergedDiff(w, c, options)
	}
	if c.action == create {
		return writeUnified(w, "/dev/null", "b/"+c.dst, "", string(c.data), options)
	}
	old, mode, err := diffContents(filepath.Join(home, c.dst), home)
	if err != nil {
		return err
	}
	if mode.IsRegular() && mode.Perm() != c.mode {
		fmt.Fprintf(w, "mode %04o -> %04o\n", mode.Perm(), c.mode)
	}
	return writeUnified(w, "a/"+c.dst, "b/"+c.dst, old, string(c.data), options)
}

func (c change) kind() string {
	if c.merged != nil {
		return "merge"
	}
	return "copy"
}

func writeMergedDiff(w io.Writer, c change, options []textdiff.Option) error {
	m := c.merged
	old, next, err := m.diffContents()
	if err != nil {
		return fmt.Errorf("diff %s: %w", c.dst, err)
	}
	if c.action == write {
		switch {
		case m.liveMode.Type() == fs.ModeSymlink:
			fmt.Fprintf(w, "replace symlink with regular file (mode %04o)\n", c.mode)
		case m.liveMode.IsRegular() && m.liveMode.Perm() != c.mode:
			fmt.Fprintf(w, "mode %04o -> %04o\n", m.liveMode.Perm(), c.mode)
		}
	}
	return writeUnified(w, "a/"+c.dst, "b/"+c.dst, string(old), string(next), options)
}

func writeRemoval(w io.Writer, home string, f staleFile, options []textdiff.Option) error {
	old, _, err := diffContents(filepath.Join(home, f.rel), home)
	if err != nil {
		return err
	}
	return writeUnified(w, "a/"+f.rel, "/dev/null", old, "", options)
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

func diffContents(path, home string) (string, fs.FileMode, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", 0, err
	}
	mode := info.Mode()
	if mode&fs.ModeSymlink != 0 {
		link, err := os.Readlink(path)
		return "symlink to " + linkText(link, home) + "\n", mode, err
	}
	if !mode.IsRegular() {
		return fmt.Sprintf("file type: %s\n", mode.Type()), mode, nil
	}
	data, err := os.ReadFile(path)
	return string(data), mode, err
}
