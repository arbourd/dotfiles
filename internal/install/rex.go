package install

import (
	"context"
	"path/filepath"

	"github.com/arbourd/dotfiles/internal/env"
	"github.com/arbourd/dotfiles/internal/ui"
)

const rexDomain = "com.superlogical.rex"

// Rex applies preferences from config/rex/defaults.sh if the defaults domain exists.
func Rex(ctx context.Context, u *ui.UI) error {
	u.Log("Rex settings")
	if err := u.Env.Runner.Run(ctx, env.Cmd{Name: "defaults", Args: []string{"read", rexDomain}}); err != nil {
		u.Status(ui.Skipped, "rex settings: no preferences yet, launch Rex once and run dot install rex")
		return nil
	}

	return u.SpinCmd(ctx, "rex settings", env.Cmd{
		Name: "sh",
		Args: []string{filepath.Join(u.Dir, rexScript)},
	})
}
