// Package source provides a directory containing the runtime dotfiles.
package source

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/arbourd/dotfiles"
	"github.com/arbourd/dotfiles/internal/env"
)

// Open uses DOT_DIR when set or extracts the embedded files to a temporary directory.
// Call the returned cleanup function after use.
func Open(e *env.Env) (string, func(), error) {
	if e.DotDir != "" {
		dir, err := filepath.Abs(e.DotDir)
		if err != nil {
			return "", nil, err
		}
		info, err := os.Stat(dir)
		if errors.Is(err, fs.ErrNotExist) || (err == nil && !info.IsDir()) {
			return "", nil, fmt.Errorf("DOT_DIR %s not found", dir)
		}
		if err != nil {
			return "", nil, err
		}
		return dir, func() {}, nil
	}

	dir, err := os.MkdirTemp("", "dot-")
	if err != nil {
		return "", nil, err
	}
	cleanup := func() { _ = os.RemoveAll(dir) }
	if err := os.CopyFS(dir, dotfiles.FS); err != nil {
		cleanup()
		return "", nil, err
	}
	return dir, cleanup, nil
}
