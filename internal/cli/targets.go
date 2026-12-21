package cli

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/arbourd/dotfiles/internal/install"
	"github.com/arbourd/dotfiles/internal/ui"
)

// Target is a named install step.
type Target struct {
	Name string
	Desc string
	Run  func(ctx context.Context, u *ui.UI) error
}

func installTargets() []Target {
	return []Target{
		{"brew", "installs homebrew packages", install.Brew},
		{"defaults", "installs macos defaults", install.Defaults},
		{"fisher", "installs fisher packages", install.Fisher},
		{"plugins", "updates Claude Code and Codex plugin marketplaces", install.Plugins},
		{"rex", "installs Rex.app preferences from config/rex/defaults.sh", install.Rex},
		{"vim", "installs vim and neovim plugins (neovim when installed)", install.Vim},
	}
}

// selectTargets returns the named targets in order, or all targets by default.
// It fails on an unknown name before anything runs.
func selectTargets(cmd string, ts []Target, args []string) ([]Target, error) {
	if len(args) == 0 {
		return ts, nil
	}
	out := make([]Target, 0, len(args))
	for _, a := range args {
		i := slices.IndexFunc(ts, func(t Target) bool { return t.Name == a })
		if i < 0 {
			return nil, usageErrorf("unknown %s target: %q", cmd, a)
		}
		out = append(out, ts[i])
	}
	return out, nil
}

func targetHelp(ts []Target) string {
	width := 0
	for _, t := range ts {
		width = max(width, len(t.Name))
	}
	var b strings.Builder
	b.WriteString("Targets:\n")
	for _, t := range ts {
		fmt.Fprintf(&b, "  %-*s  %s\n", width, t.Name, t.Desc)
	}
	return strings.TrimSuffix(b.String(), "\n")
}
