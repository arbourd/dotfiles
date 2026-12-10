// Package install manages Homebrew, Fisher, vim-plug, and macOS defaults.
package install

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/arbourd/dotfiles/internal/env"
	"github.com/arbourd/dotfiles/internal/paths"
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

// client bounds downloads to avoid hanging on a stalled connection.
var client = &http.Client{Timeout: 2 * time.Minute}

func fetch(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download %s: %w", url, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download %s: %s", url, resp.Status)
	}
	return io.ReadAll(resp.Body)
}

// BrewPaths are where the Homebrew installer puts brew on Apple silicon and Intel.
var BrewPaths = []string{"/opt/homebrew/bin/brew", "/usr/local/bin/brew"}

// Brew installs Homebrew if missing, then bundles the Brewfile.
func Brew(ctx context.Context, u *ui.UI) error {
	u.Log("Homebrew")
	brew := "brew"
	if !env.Has(u.Env.Runner, "brew") {
		script, err := fetch(ctx, BrewInstallURL)
		if err != nil {
			return err
		}
		// The installer prompts, so it needs the real terminal.
		err = u.Env.Runner.Run(ctx, env.Cmd{
			Name:   "/bin/bash",
			Args:   []string{"-c", string(script)},
			Stdin:  os.Stdin,
			Stdout: u.Env.Stdout,
			Stderr: u.Env.Stderr,
		})
		if err != nil {
			return fmt.Errorf("install homebrew: %w", err)
		}
		// The installer cannot change this process's PATH, so find brew where it installs it
		// and put its dir on PATH for later steps such as fisher, which need brew and its tools.
		if !env.Has(u.Env.Runner, "brew") {
			found := false
			for _, p := range BrewPaths {
				if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
					brew, found = p, true
					if err := os.Setenv("PATH", filepath.Dir(p)+string(os.PathListSeparator)+os.Getenv("PATH")); err != nil {
						return fmt.Errorf("add %s to PATH: %w", filepath.Dir(p), err)
					}
					break
				}
			}
			if !found {
				return fmt.Errorf("homebrew installed but brew not found in %s", strings.Join(BrewPaths, " or "))
			}
		}
	}
	u.Status(ui.OK, "homebrew installed")

	return u.SpinCmd(ctx, "homebrew packages", env.Cmd{
		Name: brew,
		Args: []string{"bundle", "--file", filepath.Join(u.Dir, brewfile)},
		Env:  []string{"HOMEBREW_BUNDLE_NO_LOCK=1"},
	})
}

// Defaults applies the macOS defaults in config/macos/defaults.sh.
func Defaults(ctx context.Context, u *ui.UI) error {
	u.Log("macOS defaults")
	return u.SpinCmd(ctx, "macos defaults", env.Cmd{Name: filepath.Join(u.Dir, macOSScript)})
}

// Fisher installs Fisher and updates all fish plugins.
func Fisher(ctx context.Context, u *ui.UI) error {
	// curl stays because `fisher update` downloads plugins with it.
	if err := require(u, "brew", "curl", "git"); err != nil {
		return err
	}

	u.Log("Fisher")
	if !env.Has(u.Env.Runner, "fish") {
		if err := u.SpinCmd(ctx, "fish", env.Cmd{Name: "brew", Args: []string{"install", "fish"}}); err != nil {
			return err
		}
	}

	fishDir := filepath.Join(u.Env.Home, ".config", "fish")
	if _, err := os.Stat(filepath.Join(fishDir, "fish_plugins")); err != nil {
		return fmt.Errorf("~/.config/fish/fish_plugins not found; run 'dot link' first")
	}

	if err := paths.Ensure(filepath.Join(fishDir, "functions")+"/", 0); err != nil {
		return err
	}
	// fisher's version is pinned in fish_plugins; `fisher install` would conflict with an existing fisher.
	// Only a managed sparse clone is restored: a full dev clone may hold the owner's uncommitted edits.
	if sparseClone(ctx, u) {
		if err := u.Env.Runner.Run(ctx, env.Cmd{
			Name:   "git",
			Args:   []string{"-C", u.Dir, "checkout", fishPlugins},
			Stdout: u.Env.Stdout,
			Stderr: u.Env.Stderr,
		}); err != nil {
			return fmt.Errorf("restore %s: %w", fishPlugins, err)
		}
	}

	// Downloading here makes a failed fetch an error; fish's `&&` only checks `source`.
	// FisherVersion matches the fisher pin in config/sh/fish_plugins, which `fisher update` keeps.
	script, err := fetch(ctx, FisherBaseURL+"/"+FisherCommit+"/functions/fisher.fish")
	if err != nil {
		return err
	}
	return u.SpinCmd(ctx, "fisher plugins", env.Cmd{
		Name:  "fish",
		Args:  []string{"-c", "source - && fisher update"},
		Stdin: bytes.NewReader(script),
	})
}

// sparseClone reports whether the dotfiles directory is a sparse checkout, as `dot init` makes.
func sparseClone(ctx context.Context, u *ui.UI) bool {
	var out bytes.Buffer
	err := u.Env.Runner.Run(ctx, env.Cmd{
		Name:   "git",
		Args:   []string{"-C", u.Dir, "config", "--bool", "--get", "core.sparseCheckout"},
		Stdout: &out,
	})
	return err == nil && strings.TrimSpace(out.String()) == "true"
}

// Vim installs vim-plug and updates every Vim plugin, and Neovim's vim.pack plugins when installed.
func Vim(ctx context.Context, u *ui.UI) error {
	if err := plug(ctx, u); err != nil {
		return err
	}
	if !env.Has(u.Env.Runner, "nvim") {
		return nil
	}
	return nvim(ctx, u)
}

// nvim updates Neovim's vim.pack plugins, cloning any missing ones.
func nvim(ctx context.Context, u *ui.UI) error {
	const config = ".config/nvim/init.lua"
	u.Log("Neovim")
	if _, err := os.Stat(filepath.Join(u.Env.Home, config)); err != nil {
		return fmt.Errorf("~/%s not found; run 'dot link' first", config)
	}
	return runEditor(ctx, u, "nvim plugins", env.Cmd{
		Name: "nvim",
		Args: []string{"--headless", "+lua vim.pack.update(nil, {force = true})", "+qall"},
	})
}

func plug(ctx context.Context, u *ui.UI) error {
	if err := require(u, "vim"); err != nil {
		return err
	}

	u.Log("Vim")
	if _, err := os.Stat(filepath.Join(u.Env.Home, ".vim/vimrc")); err != nil {
		return fmt.Errorf("~/.vim/vimrc not found; run 'dot link' first")
	}

	autoload := filepath.Join(u.Env.Home, ".vim/autoload")
	if err := paths.Ensure(autoload+"/", 0); err != nil {
		return err
	}
	err := u.Spin("vim-plug", func(_, _ io.Writer) error {
		body, err := fetch(ctx, VimPlugURL)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(autoload, "plug.vim"), body, 0o644)
	})
	if err != nil {
		return err
	}

	return runEditor(ctx, u, "vim plugins", env.Cmd{
		Name: "vim",
		Args: []string{"+PlugUpdate", "+PlugClean!", "+qall"},
		// Two newlines dismiss vim-plug prompts without a tty.
		Stdin: strings.NewReader("\n\n"),
	})
}

// runEditor runs an editor command under a spinner, showing its output only with -v or on failure.
func runEditor(ctx context.Context, u *ui.UI, title string, c env.Cmd) error {
	return u.Spin(title, func(stdout, stderr io.Writer) error {
		if u.Verbose {
			c.Stdout, c.Stderr = stdout, stderr
			return u.Env.Runner.Run(ctx, c)
		}
		var buf bytes.Buffer
		c.Stdout, c.Stderr = &buf, &buf
		err := u.Env.Runner.Run(ctx, c)
		if err != nil {
			_, _ = stdout.Write(buf.Bytes())
		}
		return err
	})
}
