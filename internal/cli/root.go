// Package cli builds and runs dot's command tree.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"

	"github.com/spf13/cobra"

	"github.com/arbourd/dotfiles/internal/apply"
	"github.com/arbourd/dotfiles/internal/env"
	"github.com/arbourd/dotfiles/internal/merge"
	"github.com/arbourd/dotfiles/internal/source"
	"github.com/arbourd/dotfiles/internal/ui"
)

// usageError marks bad arguments so Main prints usage.
type usageError struct{ msg string }

func (e *usageError) Error() string { return e.msg }

func usageErrorf(format string, a ...any) error {
	return &usageError{fmt.Sprintf(format, a...)}
}

// Main runs dot with args and returns its exit code.
func Main(ctx context.Context, e *env.Env, version, commit string, args []string) int {
	return run(ctx, e, version, commit, DefaultTargets(), args)
}

func run(ctx context.Context, e *env.Env, version, commit string, ts Targets, args []string) int {
	a := &app{env: e, version: version, commit: commit, targets: ts}
	root := a.root()
	if args == nil {
		// cobra reads os.Args[1:] for nil args, which breaks test binaries.
		args = []string{}
	}
	root.SetArgs(args)
	root.SetOut(e.Stdout)
	root.SetErr(e.Stderr)

	cmd, err := root.ExecuteContextC(ctx)
	if err == nil {
		err = a.helpErr
	}
	if err == nil {
		return 0
	}
	ui.New(e, "", a.verbose).Err("error: " + err.Error())
	if _, ok := errors.AsType[*usageError](err); ok {
		fmt.Fprint(e.Stderr, cmd.UsageString())
		if t := cmd.Annotations["targets"]; t != "" {
			fmt.Fprintf(e.Stderr, "\n%s\n", t)
		}
	}
	return 1
}

type app struct {
	env     *env.Env
	version string
	commit  string
	targets Targets
	verbose bool
	// helpErr is set when --help names an unknown command; cobra's help func cannot return it.
	helpErr error
}

// withSource opens the dotfiles source, runs run with a UI for it, and then cleans up.
func (a *app) withSource(run func(*ui.UI) error) error {
	dir, cleanup, err := source.Open(a.env)
	if err != nil {
		return err
	}
	defer cleanup()
	return run(ui.New(a.env, dir, a.verbose))
}

func (a *app) root() *cobra.Command {
	root := &cobra.Command{
		Use:           "dot",
		Short:         "Sets up and maintains this machine with dotfiles",
		SilenceErrors: true,
		SilenceUsage:  true,
		// a bare root would otherwise print help and exit 0
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) > 0 {
				return usageErrorf("unknown command: %q", args[0])
			}
			return nil
		},
		RunE: func(*cobra.Command, []string) error {
			return usageErrorf("command required")
		},
	}
	root.PersistentFlags().BoolVarP(&a.verbose, "verbose", "v", false, "shows full output instead of spinners")
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return usageErrorf("%s", err)
	})

	// cobra shows root help for `dot bogus --help` and `dot help bogus`; reject them instead.
	help := root.HelpFunc()
	root.SetHelpFunc(func(c *cobra.Command, args []string) {
		if rest := c.Flags().Args(); c == root && len(rest) > 0 {
			a.helpErr = usageErrorf("unknown command: %q", rest[0])
			return
		}
		help(c, args)
	})
	root.SetHelpCommand(&cobra.Command{
		Use:   "help [command]",
		Short: "Help about any command",
		RunE: func(_ *cobra.Command, args []string) error {
			cmd, rest, err := root.Find(args)
			if err != nil || (cmd == root && len(rest) > 0) {
				return usageErrorf("unknown command: %q", args[0])
			}
			return cmd.Help()
		},
	})

	root.AddCommand(
		a.applyCommand(),
		a.diffCommand(),
		a.targetCommand("install", "installs all packages, or just the targets given", a.targets.Install),
		a.targetCommand("merge", "merges settings into claude and codex, or just the targets given", a.targets.Merge),
		&cobra.Command{
			Use:   "update",
			Short: "shows how to upgrade dot",
			Args:  noArgs,
			Run: func(_ *cobra.Command, _ []string) {
				fmt.Fprintln(a.env.Stdout, "Run brew upgrade dot to get the latest release, then run dot apply.")
			},
		},
		&cobra.Command{
			Use:   "version",
			Short: "prints the dot version and the build commit SHA",
			Args:  noArgs,
			Run: func(_ *cobra.Command, _ []string) {
				sha := a.commit
				if sha != "unknown" {
					sha = ui.New(a.env, "", a.verbose).Hyperlink("https://github.com/arbourd/dotfiles/commit/"+a.commit, a.commit[:min(7, len(a.commit))])
				}
				fmt.Fprintf(a.env.Stdout, "dot %s (%s)\n", a.version, sha)
			},
		},
	)
	return root
}

func (a *app) applyCommand() *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "apply",
		Short: "copies dotfiles into the home directory",
		Args:  noArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			return a.withSource(func(u *ui.UI) error {
				return apply.Apply(u, force)
			})
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "overwrites conflicting files")
	return cmd
}

func (a *app) diffCommand() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "diff",
		Short: "previews changes to copied dotfiles",
		Args:  noArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			return a.withSource(func(u *ui.UI) error {
				if asJSON {
					return apply.DiffJSON(u)
				}
				return apply.Diff(u)
			})
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "prints the plan for copied files and removals as one JSON array")
	return cmd
}

func noArgs(cmd *cobra.Command, args []string) error {
	if len(args) > 0 {
		return usageErrorf("%s takes no arguments, got %q", cmd.Name(), args[0])
	}
	return nil
}

// targetCommand builds install or merge, running named targets in order or all targets by default.
// Targets with a Preview add --dry-run, which prints their merges as JSON instead of running them.
func (a *app) targetCommand(name, short string, ts []Target) *cobra.Command {
	var dryRun bool
	cmd := &cobra.Command{
		Use:         name + " [TARGET]...",
		Short:       short,
		Long:        short + "\n\n" + targetHelp(ts),
		Annotations: map[string]string{"targets": targetHelp(ts)},
		Args: func(_ *cobra.Command, args []string) error {
			selected, err := selectTargets(name, ts, args)
			if err != nil || !dryRun {
				return err
			}
			if len(args) == 0 {
				return usageErrorf("%s --dry-run requires a target", name)
			}
			for _, t := range selected {
				if t.Preview == nil {
					return usageErrorf("%s target %q does not support --dry-run", name, t.Name)
				}
			}
			return nil
		},
		ValidArgsFunction: func(_ *cobra.Command, args []string, _ string) ([]cobra.Completion, cobra.ShellCompDirective) {
			var out []cobra.Completion
			for _, t := range ts {
				if !slices.Contains(args, t.Name) {
					out = append(out, cobra.CompletionWithDesc(t.Name, t.Desc))
				}
			}
			return out, cobra.ShellCompDirectiveNoFileComp
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			selected, _ := selectTargets(name, ts, args)
			return a.withSource(func(u *ui.UI) error {
				if dryRun {
					return preview(a.env.Stdout, u, selected)
				}
				if len(args) == 0 && name == "merge" {
					u.Log("Merging settings")
				}
				for _, t := range selected {
					if err := t.Run(cmd.Context(), u); err != nil {
						return err
					}
				}
				return nil
			})
		},
	}
	if slices.ContainsFunc(ts, func(t Target) bool { return t.Preview != nil }) {
		cmd.Flags().BoolVar(&dryRun, "dry-run", false, "prints the merge inputs and results as JSON without writing")
	}
	return cmd
}

// preview writes the merge previews of ts to w as one JSON array.
func preview(w io.Writer, u *ui.UI, ts []Target) error {
	var files []merge.FilePreview
	for _, t := range ts {
		f, err := t.Preview(u)
		if err != nil {
			return err
		}
		files = append(files, f...)
	}
	return merge.WritePreview(w, files)
}
