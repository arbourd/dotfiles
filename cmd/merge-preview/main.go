// Merge-preview prints Antigravity, Claude, Codex, and Sage merge previews as JSON for the dot-audit skill only.
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/arbourd/dotfiles/internal/apply"
	"github.com/arbourd/dotfiles/internal/merge"
)

func main() {
	if err := preview(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

var errUsage = errors.New("usage: merge-preview antigravity|claude|codex|sage")

func preview(args []string) error {
	if len(args) != 1 {
		return errUsage
	}
	dir, home := os.Getenv("DOT_DIR"), os.Getenv("HOME")
	if dir == "" || home == "" {
		return errors.New("DOT_DIR and HOME must be set")
	}
	files, err := apply.PreviewMerged(dir, home, args[0])
	if err != nil {
		return errors.Join(err, errUsage)
	}
	return merge.WritePreview(os.Stdout, files)
}
