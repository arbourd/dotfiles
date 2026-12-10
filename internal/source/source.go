// Package source provides a directory containing the runtime dotfiles.
package source

import (
	"os"

	"github.com/arbourd/dotfiles"
	"github.com/arbourd/dotfiles/internal/env"
	"github.com/arbourd/dotfiles/internal/paths"
)

// Open returns the dotfiles directory and a cleanup function to call when done.
func Open(e *env.Env) (string, func(), error) {
	if e.DotDir != "" {
		return paths.DotfilesPath(e), func() {}, nil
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
