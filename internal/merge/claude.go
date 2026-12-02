package merge

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/arbourd/dotfiles/internal/env"
	"github.com/arbourd/dotfiles/internal/paths"
	"github.com/arbourd/dotfiles/internal/ui"
)

// Claude merges repository settings into Claude's live files and syncs plugin marketplaces.
func Claude(ctx context.Context, u *ui.UI) error {
	if err := claudeSettings(u); err != nil {
		return err
	}
	return claudeMarketplaces(ctx, u)
}

func claudeSettings(u *ui.UI) error {
	home := u.Env.Home
	if err := paths.Ensure(filepath.Join(home, ".claude")+"/", 0); err != nil {
		return err
	}

	files := []struct{ repo, live string }{
		{claudeSettingsFile, filepath.Join(home, ".claude", "settings.json")},
		{claudeConfigFile, filepath.Join(home, ".claude.json")},
	}

	// Merge both before writing either, so a missing or invalid file leaves both untouched.
	merged := make([][]byte, len(files))
	for i, f := range files {
		out, err := mergeFile(f.live, filepath.Join(u.Dir, f.repo))
		if err != nil {
			return fmt.Errorf("claude merge failed (%s): %w", filepath.Base(f.repo), err)
		}
		if len(out) == 0 {
			return fmt.Errorf("claude merge produced nothing (%s missing?)", filepath.Base(f.repo))
		}
		merged[i] = out
	}

	for i, f := range files {
		if err := writeReplace(f.live, merged[i]); err != nil {
			return err
		}
		u.Status(ui.Merged, filepath.Join(u.Dir, f.repo)+" → "+f.live)
	}
	return nil
}

// mergeFile patches the repo file over the live file; a missing repo file is empty.
func mergeFile(livePath, repoPath string) ([]byte, error) {
	repo, err := os.ReadFile(repoPath)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	live, err := os.ReadFile(livePath)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	patch, err := parseJSONC(repo)
	if err != nil {
		return nil, err
	}
	target, err := parseJSONC(live)
	if err != nil {
		return nil, err
	}
	out, err := marshal(mergePatch(target, patch), "  ")
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}

// writeReplace atomically replaces path without following a symlink there.
func writeReplace(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	if err := writeClose(tmp, data); err != nil {
		_ = os.Remove(name)
		return err
	}
	if err := os.Rename(name, path); err != nil {
		_ = os.Remove(name)
		return err
	}
	return nil
}

func writeClose(f *os.File, data []byte) error {
	if err := f.Chmod(0o600); err != nil {
		f.Close()
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func claudeMarketplaces(ctx context.Context, u *ui.UI) error {
	if !env.Has(u.Env.Runner, "claude") {
		u.Status(ui.Skipped, "claude marketplaces: claude not installed")
		return nil
	}
	// Continue local merges even when marketplace updates fail.
	if err := u.SpinCmd(ctx, "claude marketplaces", env.Cmd{Name: "claude", Args: []string{"plugin", "marketplace", "update"}}); err != nil {
		u.Status(ui.Warn, "claude marketplaces: update failed")
	}
	return nil
}
