// Package apply writes dotfiles into the home directory.
package apply

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/arbourd/dotfiles/internal/history"
	"github.com/arbourd/dotfiles/internal/ui"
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

type change struct {
	file
	data   []byte
	action action
	merged *mergedFile // nil for a copied file
}

type applyPlan struct {
	changes []change
	stale   []staleFile
}

// Apply updates managed dotfiles. It removes retired skill files and fish functions
// whose contents match a shipped version. It reports conflicts unless force is set.
func Apply(u *ui.UI, force bool) error {
	home := filepath.Clean(u.Env.Home)
	planned, err := plan(u.Dir, home, force)
	if err != nil {
		return err
	}

	u.Log("Applying dotfiles")
	conflicts := 0
	restart := make(map[*mergeGroup]bool)
	defer func() {
		for i := range mergedFiles {
			group := &mergedFiles[i]
			if restart[group] {
				u.Status(ui.Warn, "If plugins changed, restart "+group.app+".")
			}
		}
	}()
	for _, c := range planned.changes {
		dst := filepath.Join(home, c.dst)
		switch c.action {
		case conflict:
			conflicts++
			u.Status(ui.Conflict, dst)
		case create, write:
			parentMode := cmp.Or(touches[filepath.Dir(c.dst)+"/"], 0o755)
			if err := writeFile(dst, c.data, c.mode, parentMode); err != nil {
				return fmt.Errorf("write %s: %w", dst, err)
			}
			u.Status(ui.Updated, dst)
			if c.merged != nil {
				restart[c.merged.group] = true
			}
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
	if conflicts > 0 {
		return fmt.Errorf("%d conflicts; run 'dot apply --force' to overwrite them", conflicts)
	}
	return nil
}

// touch creates path and its parents. A trailing slash makes path a directory.
// An existing path keeps its contents and gets mode unless it is a symlink.
// Unlike Unix touch, this function does not update the modification time.
func touch(path string, mode fs.FileMode) error {
	clean := filepath.Clean(path)
	if err := os.MkdirAll(filepath.Dir(clean), 0o755); err != nil {
		return err
	}
	// Create with mode, so a private path is never briefly readable by others.
	if strings.HasSuffix(path, "/") {
		if err := os.Mkdir(clean, mode); err != nil && !errors.Is(err, fs.ErrExist) {
			return err
		}
	} else if f, err := os.OpenFile(clean, os.O_CREATE|os.O_WRONLY, mode); err != nil {
		return err
	} else if err := f.Close(); err != nil {
		return err
	}
	fi, err := os.Lstat(clean)
	if err != nil {
		return err
	}
	if fi.Mode()&fs.ModeSymlink != 0 {
		return nil
	}
	return os.Chmod(clean, mode)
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
		a, err := decide(f, home, data, force)
		if err != nil {
			return applyPlan{}, fmt.Errorf("plan %s: %w", f.dst, err)
		}
		changes = append(changes, change{file: f, data: data, action: a})
	}
	merged, err := planMerged(dir, home)
	if err != nil {
		return applyPlan{}, err
	}
	changes = append(changes, merged...)
	stale := findStale(home, targets(changes))
	return applyPlan{changes: changes, stale: stale}, nil
}

func decide(f file, home string, data []byte, force bool) (action, error) {
	dst := filepath.Join(home, f.dst)
	info, err := os.Lstat(dst)
	if errors.Is(err, fs.ErrNotExist) {
		return create, nil
	}
	if err != nil {
		return keep, err
	}
	if !info.Mode().IsRegular() {
		if force {
			return write, nil
		}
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
	case force, same, history.Known(f.src, sha256.Sum256(have)):
		return write, nil
	default:
		return conflict, nil
	}
}

func writeFile(dst string, data []byte, mode, parentMode fs.FileMode) error {
	dir := filepath.Dir(dst)
	if err := os.MkdirAll(dir, parentMode); err != nil {
		return err
	}
	// Stage the file in the destination directory so the rename is atomic.
	f, err := os.CreateTemp(dir, ".dot-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name()) //nolint:errcheck // the rename usually moved it
	_, err = f.Write(data)
	if err := errors.Join(err, f.Chmod(mode), f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), dst)
}

func targets(changes []change) map[string]bool {
	set := make(map[string]bool, len(changes))
	for _, c := range changes {
		set[strings.ToLower(c.dst)] = true
	}
	return set
}
