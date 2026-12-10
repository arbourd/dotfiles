// Package cli builds and runs dot's command tree.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/spf13/cobra"

	"github.com/arbourd/dotfiles/internal/apply"
	"github.com/arbourd/dotfiles/internal/env"
	"github.com/arbourd/dotfiles/internal/merge"
	"github.com/arbourd/dotfiles/internal/paths"
	"github.com/arbourd/dotfiles/internal/repo"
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
func Main(ctx context.Context, e *env.Env, version string, args []string) int {
	return run(ctx, e, version, DefaultTargets(), args)
}

func run(ctx context.Context, e *env.Env, version string, ts Targets, args []string) int {
	a := &app{env: e, version: version, targets: ts}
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
	u := a.cloneUI()
	_, isUsage := errors.AsType[*usageError](err)
	if isUsage {
		u.Err(err.Error())
	} else {
		u.Err("error: " + err.Error())
	}
	if isUsage {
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
	targets Targets
	verbose bool
	// helpErr is set when --help names an unknown command; cobra's help func cannot return it.
	helpErr error
}

func (a *app) ui() (*ui.UI, func(), error) {
	if a.env.DotDir != "" {
		if err := a.needRepo(a.cloneUI(), false); err != nil {
			return nil, nil, err
		}
	}
	dir, cleanup, err := source.Open(a.env)
	if err != nil {
		return nil, nil, fmt.Errorf("open dotfiles source: %w", err)
	}
	return ui.New(a.env, dir, a.verbose), cleanup, nil
}

func (a *app) cloneUI() *ui.UI {
	return ui.New(a.env, paths.DotfilesPath(a.env), a.verbose)
}

// Repo-relative Brewfile paths that mark a complete checkout.
const (
	brewfile       = "config/homebrew/Brewfile"
	legacyBrewfile = "Brewfile"
)

// needRepo checks for a Brewfile. Update and version also accept the old root-level path.
func (a *app) needRepo(u *ui.UI, legacy bool) error {
	fi, err := os.Stat(u.Dir)
	if errors.Is(err, fs.ErrNotExist) || (err == nil && !fi.IsDir()) {
		if a.env.DotDir != "" {
			return fmt.Errorf("DOT_DIR %s not found", u.Dir)
		}
		return fmt.Errorf("dotfiles not found at %s; run dot init", u.Dir)
	}
	if err != nil {
		return fmt.Errorf("check dotfiles at %s: %w", u.Dir, err)
	}
	files := []string{brewfile}
	if legacy {
		files = append(files, legacyBrewfile)
	}
	for _, f := range files {
		_, err := os.Stat(filepath.Join(u.Dir, f))
		if err == nil {
			return nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("check dotfiles at %s: %w", u.Dir, err)
		}
	}
	if a.env.DotDir != "" {
		return fmt.Errorf("DOT_DIR %s has no Brewfile", u.Dir)
	}
	return fmt.Errorf("dotfiles at %s are incomplete (no Brewfile); remove it and run dot init", u.Dir)
}

// step wraps work that runs from an existing clone, warning first when it is
// not the default one.
func (a *app) step(fn func(ctx context.Context, u *ui.UI, args []string) error) func(*cobra.Command, []string) error {
	return a.stepWith(false, fn)
}

func (a *app) stepWith(legacy bool, fn func(ctx context.Context, u *ui.UI, args []string) error) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		u := a.cloneUI()
		if err := a.needRepo(u, legacy); err != nil {
			return err
		}
		paths.WarnLocation(u, a.env)
		return fn(cmd.Context(), u, args)
	}
}

func (a *app) root() *cobra.Command {
	root := &cobra.Command{
		Use:           "dot",
		Short:         "Sets up and maintains this machine from the dotfiles repository",
		SilenceErrors: true,
		SilenceUsage:  true,
		// a bare root would otherwise print help and exit 0
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) > 0 {
				return usageErrorf("error: unknown command: %q", args[0])
			}
			return nil
		},
		RunE: func(*cobra.Command, []string) error {
			return usageErrorf("error: command required")
		},
	}
	root.PersistentFlags().BoolVarP(&a.verbose, "verbose", "v", false, "shows full output instead of spinners")
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return usageErrorf("error: %s", err)
	})

	// cobra shows root help for `dot bogus --help` and `dot help bogus`; reject them instead.
	help := root.HelpFunc()
	root.SetHelpFunc(func(c *cobra.Command, args []string) {
		if rest := c.Flags().Args(); c == root && len(rest) > 0 {
			a.helpErr = usageErrorf("error: unknown command: %q", rest[0])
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
				return usageErrorf("error: unknown command: %q", args[0])
			}
			return cmd.Help()
		},
	})

	root.AddCommand(
		&cobra.Command{
			Use:   "init",
			Short: "clones dotfiles to ~/.local/share/dotfiles as a sparse checkout",
			Args:  noArgs,
			RunE: func(cmd *cobra.Command, _ []string) error {
				return repo.Init(cmd.Context(), a.cloneUI())
			},
		},
		a.applyCommand(),
		&cobra.Command{
			Use:   "diff",
			Short: "previews changes to copied dotfiles",
			Args:  noArgs,
			RunE: func(_ *cobra.Command, _ []string) error {
				u, cleanup, err := a.ui()
				if err != nil {
					return err
				}
				defer cleanup()
				return apply.Diff(u)
			},
		},
		a.targetCommand("install", "installs all packages, or just the targets given", a.targets.Install),
		a.targetCommand("merge", "merges settings into claude, codex and rex, or just the targets given", a.targets.Merge),
		&cobra.Command{
			Use:   "update",
			Short: "updates the dotfiles repository",
			Args:  noArgs,
			RunE: a.stepWith(true, func(ctx context.Context, u *ui.UI, _ []string) error {
				return repo.Update(ctx, u)
			}),
		},
		&cobra.Command{
			Use:   "version",
			Short: "prints the dot version and the dotfiles commit sha",
			Args:  noArgs,
			RunE: func(cmd *cobra.Command, _ []string) error {
				u := a.cloneUI()
				if err := a.needRepo(u, true); err != nil {
					return err
				}
				sha, err := repo.Head(cmd.Context(), u)
				if err != nil {
					return err
				}
				var link string
				if url := repo.URL(cmd.Context(), u); url != "" {
					link = url + "/commit/" + sha
				}
				fmt.Fprintf(a.env.Stdout, "dot %s (%s)\n", a.version, u.Hyperlink(link, sha))
				return nil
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
			u, cleanup, err := a.ui()
			if err != nil {
				return err
			}
			defer cleanup()
			paths.WarnLocation(u, a.env)
			return apply.Apply(u, force)
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "overwrites conflicting files")
	return cmd
}

func noArgs(cmd *cobra.Command, args []string) error {
	if len(args) > 0 {
		return usageErrorf("error: %s takes no arguments, got %q", cmd.Name(), args[0])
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
				return usageErrorf("error: %s --dry-run requires a target", name)
			}
			for _, t := range selected {
				if t.Preview == nil {
					return usageErrorf("error: %s target %q does not support --dry-run", name, t.Name)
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
			u, cleanup, err := a.ui()
			if err != nil {
				return err
			}
			defer cleanup()
			if dryRun {
				return preview(a.env.Stdout, u, selected)
			}
			// After the dry-run branch: this warning goes to stdout and would corrupt the JSON.
			paths.WarnLocation(u, a.env)
			if len(args) == 0 && name == "merge" {
				u.Log("Merging settings")
			}
			for _, t := range selected {
				if err := t.Run(cmd.Context(), u); err != nil {
					return err
				}
			}
			return nil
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
