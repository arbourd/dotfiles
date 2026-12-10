// Package paths resolves the dotfiles directory and provides filesystem helpers.
package paths

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/arbourd/dotfiles/internal/env"
	"github.com/arbourd/dotfiles/internal/ui"
)

// DotfilesPath returns the directory dot manages: $DOT_DIR if set, otherwise
// the default path. The result is absolute and cleaned.
func DotfilesPath(e *env.Env) string {
	if e.DotDir != "" {
		return abs(e.DotDir)
	}
	return DefaultPath(e)
}

// DefaultPath returns where `init` clones the dotfiles: $XDG_DATA_HOME/dotfiles,
// or ~/.local/share/dotfiles when XDG_DATA_HOME is unset.
func DefaultPath(e *env.Env) string {
	if e.XDGDataHome != "" {
		return abs(filepath.Join(e.XDGDataHome, "dotfiles"))
	}
	return abs(filepath.Join(e.Home, ".local", "share", "dotfiles"))
}

func abs(p string) string {
	if a, err := filepath.Abs(p); err == nil {
		return a
	}
	return filepath.Clean(p)
}

// WarnLocation warns when $DOT_DIR points to a checkout other than the managed one.
func WarnLocation(u *ui.UI, e *env.Env) {
	if e.DotDir == "" {
		return
	}
	dir, def := DotfilesPath(e), DefaultPath(e)
	if sameDir(dir, def) {
		return
	}
	u.Status(ui.Warn, fmt.Sprintf("running from %s, not %s", dir, def))
}

// sameDir reports whether a and b are the same path, comparing symlink-resolved
// paths when both exist.
func sameDir(a, b string) bool {
	if a == b {
		return true
	}
	ra, errA := filepath.EvalSymlinks(a)
	rb, errB := filepath.EvalSymlinks(b)
	return errA == nil && errB == nil && ra == rb
}

// Ensure creates path and its parents; a trailing slash makes it a directory.
// Existing files are untouched, and a non-zero mode is applied to path unless it
// is a symlink, whose target belongs to someone else.
func Ensure(path string, mode fs.FileMode) error {
	// Create path with mode itself, so a private file or dir is never briefly
	// readable by others; the Chmod below still fixes existing paths.
	dirPerm, filePerm := fs.FileMode(0o755), fs.FileMode(0o666)
	if mode != 0 {
		dirPerm, filePerm = mode, mode
	}
	if strings.HasSuffix(path, "/") {
		if err := os.MkdirAll(filepath.Dir(filepath.Clean(path)), 0o755); err != nil {
			return fmt.Errorf("ensure %s: %w", path, err)
		}
		if err := os.Mkdir(path, dirPerm); err != nil && !errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("ensure %s: %w", path, err)
		}
	} else {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return fmt.Errorf("ensure %s: %w", path, err)
		}
		// No O_TRUNC: an existing file keeps its contents.
		f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, filePerm)
		if err != nil {
			return fmt.Errorf("ensure %s: %w", path, err)
		}
		if err := f.Close(); err != nil {
			return fmt.Errorf("ensure %s: %w", path, err)
		}
	}
	// Clean drops a trailing slash, which would make Lstat follow a symlink.
	if fi, err := os.Lstat(filepath.Clean(path)); mode != 0 && err == nil && fi.Mode()&fs.ModeSymlink == 0 {
		if err := os.Chmod(path, mode); err != nil {
			return fmt.Errorf("ensure %s: %w", path, err)
		}
	}
	return nil
}
