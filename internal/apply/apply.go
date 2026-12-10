// Package apply copies dotfiles into the home directory.
package apply

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/arbourd/dotfiles/internal/history"
	"github.com/arbourd/dotfiles/internal/paths"
	"github.com/arbourd/dotfiles/internal/ui"
)

type action int

const (
	keep action = iota
	create
	write
	conflict
)

// A change is one file and what Apply does with it.
type change struct {
	file
	data   []byte
	action action
}

type applyPlan struct {
	changes []change
	stale   []staleFile
}

// Apply copies every file whose home copy is missing, unchanged since dot shipped it,
// or a link into the old clone. It reports other differences as conflicts, which
// force overwrites, and then removes stale files.
func Apply(u *ui.UI, force bool) error {
	home, oldClone := u.Env.Home, paths.DefaultPath(u.Env)
	planned, err := plan(u.Dir, home, oldClone, force)
	if err != nil {
		return err
	}

	u.Log("Applying dotfiles")
	conflicts := 0
	for _, c := range planned.changes {
		dst := filepath.Join(home, c.dst)
		switch c.action {
		case conflict:
			conflicts++
			u.Status(ui.Conflict, dst)
		case create, write:
			if dir := cloneParent(home, dst, oldClone); dir != "" {
				if err := os.Remove(dir); err != nil {
					return err
				}
			}
			parentMode := touches[filepath.Dir(c.dst)+"/"]
			if parentMode == 0 {
				parentMode = 0o755
			}
			if err := writeFile(dst, c.data, c.mode, parentMode); err != nil {
				return fmt.Errorf("write %s: %w", dst, err)
			}
			u.Status(ui.Updated, dst)
		}
	}

	for name, mode := range touches {
		if err := touchPath(home, name, mode); err != nil {
			return fmt.Errorf("touch %s: %w", name, err)
		}
	}

	if err := removeStale(u, planned.stale); err != nil {
		return err
	}
	if conflicts > 0 {
		return fmt.Errorf("%d conflicts; run 'dot apply --force' to overwrite them", conflicts)
	}
	return nil
}

// plan decides what Apply does with each file without changing anything.
func plan(dir, home, oldClone string, force bool) (applyPlan, error) {
	files := sourceFiles()
	changes := make([]change, 0, len(files))
	for _, f := range files {
		data, err := os.ReadFile(filepath.Join(dir, f.src))
		if err != nil {
			return applyPlan{}, err
		}
		a, err := decide(f, home, data, oldClone)
		if err != nil {
			return applyPlan{}, fmt.Errorf("plan %s: %w", f.dst, err)
		}
		if a == conflict && force {
			a = write
		}
		changes = append(changes, change{file: f, data: data, action: a})
	}
	return applyPlan{changes: changes, stale: findStale(home, targets(changes), oldClone)}, nil
}

// decide keeps exact matches, writes missing files, mode repairs, shipped versions, and clone links, and flags other differences.
func decide(f file, home string, data []byte, oldClone string) (action, error) {
	dst := filepath.Join(home, f.dst)
	info, err := os.Lstat(dst)
	if errors.Is(err, fs.ErrNotExist) {
		return create, nil
	}
	if cloneParent(home, dst, oldClone) != "" {
		return write, nil
	}
	if err != nil {
		return keep, err
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		if isCloneLink(dst, oldClone) {
			return write, nil
		}
		return conflict, nil
	}
	if !info.Mode().IsRegular() {
		return conflict, nil
	}

	have, err := os.ReadFile(dst)
	if err != nil {
		return keep, err
	}
	same := bytes.Equal(have, data)
	switch {
	case same && info.Mode().Perm() == f.mode:
		return keep, nil
	case same, history.Known(f.src, sha256.Sum256(have)):
		return write, nil
	default:
		return conflict, nil
	}
}

// isCloneLink reports whether path is a symlink into the old clone.
func isCloneLink(path, oldClone string) bool {
	target, err := os.Readlink(path)
	if err != nil {
		return false
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(filepath.Dir(path), target)
	}
	return strings.HasPrefix(filepath.Clean(target), oldClone+string(filepath.Separator))
}

// cloneParent returns the highest directory between home and dst that is a link
// into the old clone, or "" when there is none.
func cloneParent(home, dst, oldClone string) string {
	found := ""
	for dir := filepath.Dir(dst); len(dir) > len(home); dir = filepath.Dir(dir) {
		if isCloneLink(dir, oldClone) {
			found = dir
		}
	}
	return found
}

// writeFile replaces dst with data atomically, so a failed write leaves the old file.
func writeFile(dst string, data []byte, mode, parentMode fs.FileMode) error {
	dir := filepath.Dir(dst)
	if err := os.MkdirAll(dir, parentMode); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".dot-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name()) // fails harmlessly after the rename
	_, err = f.Write(data)
	if err := errors.Join(err, f.Chmod(mode), f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), dst)
}

func touchPath(home, name string, mode fs.FileMode) error {
	dst := filepath.Join(home, name)
	if strings.HasSuffix(name, "/") {
		if err := os.Mkdir(dst, mode); !errors.Is(err, fs.ErrExist) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if errors.Is(err, fs.ErrExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return f.Close()
}

// targets returns the home paths that dot manages.
func targets(changes []change) map[string]bool {
	paths := make(map[string]bool, len(changes))
	for _, c := range changes {
		paths[strings.ToLower(c.dst)] = true
	}
	return paths
}
