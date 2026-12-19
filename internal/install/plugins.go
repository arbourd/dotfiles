package install

import (
	"context"
	"fmt"
	"os"
	"strconv"

	"github.com/arbourd/dotfiles/internal/env"
	"github.com/arbourd/dotfiles/internal/ui"
)

// Plugins updates the marketplaces for installed agent tools.
func Plugins(ctx context.Context, u *ui.UI) error {
	updateMarketplace(ctx, u, env.Cmd{Name: "claude", Args: []string{"plugin", "marketplace", "update"}})

	// Git's detached HEAD advice can stall Codex when it checks out a pinned marketplace.
	count, _ := strconv.Atoi(os.Getenv("GIT_CONFIG_COUNT"))
	updateMarketplace(ctx, u, env.Cmd{
		Name: "codex",
		Args: []string{"plugin", "marketplace", "upgrade"},
		Env: []string{
			"GIT_CONFIG_COUNT=" + strconv.Itoa(count+1),
			fmt.Sprintf("GIT_CONFIG_KEY_%d=advice.detachedHead", count),
			fmt.Sprintf("GIT_CONFIG_VALUE_%d=false", count),
		},
	})
	return nil
}

func updateMarketplace(ctx context.Context, u *ui.UI, cmd env.Cmd) {
	label := cmd.Name + " marketplaces"
	if !env.Has(u.Env.Runner, cmd.Name) {
		u.Status(ui.Skipped, label+": "+cmd.Name+" not installed")
		return
	}
	if err := u.SpinCmd(ctx, label, cmd); err != nil {
		u.Status(ui.Warn, label+": update failed")
	}
}
