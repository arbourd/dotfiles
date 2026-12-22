package apply

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/arbourd/dotfiles/internal/history"
	"znkr.io/diff"
	"znkr.io/diff/textdiff"
)

type action int

const (
	keep action = iota
	create
	write
	conflict
)

func (a action) String() string {
	return [...]string{keep: "keep", create: "create", write: "update", conflict: "conflict"}[a]
}

const reasonModified = "modified"

type change struct {
	file
	data   []byte
	action action
	reason string
	merged *mergedFile // nil for a copied file
	notice string
	// For modified conflicts, counts run from the live file to the source.
	added, removed int
}

type applyPlan struct {
	changes []change
	stale   []staleFile
}

// plan requires a home path normalized by filepath.Clean.
func plan(dir, home string, force bool) (applyPlan, error) {
	files := sourceFiles()
	changes := make([]change, 0, len(files))
	for _, f := range files {
		data, err := os.ReadFile(filepath.Join(dir, f.src))
		if err != nil {
			return applyPlan{}, err
		}
		v, err := decide(f, home, data, force)
		if err != nil {
			return applyPlan{}, fmt.Errorf("plan %s: %w", f.dst, err)
		}
		c := change{file: f, data: data, action: v.action, reason: v.reason, added: v.added, removed: v.removed}
		switch f.dst {
		case fishPluginsPath:
			c.notice = "Fish plugins changed. Run 'fisher update'."
		case nvimConfigPath:
			c.notice = `Neovim configuration changed. Run 'nvim "+lua vim.pack.update()"'.`
		case vimrcPath:
			c.notice = "Vim configuration changed. Run 'vim +PlugUpdate'."
		}
		changes = append(changes, c)
	}
	merged, err := planMerged(dir, home)
	if err != nil {
		return applyPlan{}, err
	}
	changes = append(changes, merged...)
	stale := findStale(home, targets(changes))
	return applyPlan{changes: changes, stale: stale}, nil
}

type verdict struct {
	action         action
	reason         string
	added, removed int
}

func decide(f file, home string, data []byte, force bool) (verdict, error) {
	dst := filepath.Join(home, f.dst)
	info, err := os.Lstat(dst)
	if errors.Is(err, fs.ErrNotExist) {
		return verdict{action: create}, nil
	}
	if err != nil {
		return verdict{}, err
	}
	if !info.Mode().IsRegular() {
		if force {
			return verdict{action: write}, nil
		}
		reason, err := nonRegularReason(dst, home, info.Mode())
		return verdict{action: conflict, reason: reason}, err
	}

	have, err := os.ReadFile(dst)
	if err != nil {
		return verdict{}, err
	}
	if bytes.Equal(have, data) {
		if info.Mode().Perm() == f.mode {
			return verdict{action: keep}, nil
		}
		return verdict{action: write}, nil
	}
	if force || history.Known(f.src, sha256.Sum256(have)) {
		return verdict{action: write}, nil
	}
	added, removed := lineCounts(string(have), string(data))
	return verdict{action: conflict, reason: reasonModified, added: added, removed: removed}, nil
}

// lineCounts uses the same diff options as the rendered patch.
func lineCounts(old, next string) (added, removed int) {
	for _, e := range textdiff.Edits(old, next, diffOptions(false)...) {
		switch e.Op {
		case diff.Insert:
			added++
		case diff.Delete:
			removed++
		}
	}
	return added, removed
}

func withCounts(reason string, added, removed int) string {
	if reason != reasonModified {
		return reason
	}
	return fmt.Sprintf("%s, +%d -%d", reason, added, removed)
}

func nonRegularReason(path, home string, mode fs.FileMode) (string, error) {
	switch mode.Type() {
	case fs.ModeSymlink:
		target, err := os.Readlink(path)
		if err != nil {
			return "", err
		}
		return "symlink to " + linkText(target, home), nil
	case fs.ModeDir:
		return "directory", nil
	default:
		return "not a regular file", nil
	}
}

// linkText shortens $HOME to ~ and escapes control characters, without quotes.
func linkText(target, home string) string {
	if rest, ok := strings.CutPrefix(target, home+"/"); ok {
		target = "~/" + rest
	}
	q := strconv.Quote(target)
	return q[1 : len(q)-1]
}
