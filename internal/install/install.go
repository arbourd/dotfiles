// Package install manages Homebrew, macOS defaults, and Rex preferences.
package install

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/arbourd/dotfiles/internal/env"
	"github.com/arbourd/dotfiles/internal/ui"
)

func require(u *ui.UI, names ...string) error {
	for _, name := range names {
		if !env.Has(u.Env.Runner, name) {
			return fmt.Errorf("'%s' is required but not installed", name)
		}
	}
	return nil
}

// Brew bundles the Brewfile with Homebrew.
func Brew(ctx context.Context, u *ui.UI) error {
	u.Log("Homebrew")
	if err := require(u, "brew"); err != nil {
		return err
	}
	u.Status(ui.OK, "homebrew installed")

	return u.SpinCmd(ctx, "homebrew packages", env.Cmd{
		Name: "brew",
		Args: []string{"bundle", "--file", filepath.Join(u.Dir, brewfile)},
		Env:  []string{"HOMEBREW_BUNDLE_NO_LOCK=1"},
	})
}

// Defaults applies the macOS defaults in config/macos/defaults.sh.
func Defaults(ctx context.Context, u *ui.UI) error {
	u.Log("macOS defaults")
	return u.SpinCmd(ctx, "macos defaults", env.Cmd{Name: "sh", Args: []string{filepath.Join(u.Dir, macOSScript)}})
}
