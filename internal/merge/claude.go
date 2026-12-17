package merge

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/arbourd/dotfiles/internal/env"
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
	files, err := PreviewClaude(u)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(u.Env.Home, ".claude"), 0o755); err != nil {
		return err
	}
	for _, file := range files {
		out, err := marshal(file.Merged, "  ")
		if err != nil {
			return err
		}
		if err := writeReplace(file.LivePath, append(out, '\n')); err != nil {
			return err
		}
		u.Status(ui.Merged, file.RepoPath+" → "+file.LivePath)
	}
	return nil
}

// PreviewClaude computes both Claude file merges.
func PreviewClaude(u *ui.UI) ([]FilePreview, error) {
	files := []FilePreview{
		{RepoPath: filepath.Join(u.Dir, claudeSettingsFile), LivePath: filepath.Join(u.Env.Home, ".claude", "settings.json")},
		{RepoPath: filepath.Join(u.Dir, claudeConfigFile), LivePath: filepath.Join(u.Env.Home, ".claude.json")},
	}
	for i, f := range files {
		var err error
		files[i], err = previewClaudeFile(f)
		if errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("claude merge produced nothing (%s missing?)", filepath.Base(f.RepoPath))
		}
		if err != nil {
			return nil, fmt.Errorf("claude merge failed (%s): %w", filepath.Base(f.RepoPath), err)
		}
	}
	return files, nil
}

// previewClaudeFile fills in f's parsed files and merge. A missing live file is {}.
func previewClaudeFile(f FilePreview) (FilePreview, error) {
	repo, err := os.ReadFile(f.RepoPath)
	if err != nil {
		return f, err
	}
	live, err := os.ReadFile(f.LivePath)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return f, err
	}
	if f.Repo, err = parseJSONC(repo); err != nil {
		return f, err
	}
	if _, ok := f.Repo.(map[string]any); !ok {
		return f, errors.New("repo patch must be a JSON object")
	}
	if f.Live, err = parseJSONC(live); err != nil {
		return f, err
	}
	f.Merged = mergePatch(f.Live, f.Repo)
	return f, nil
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

// writeClose sets owner permissions, writes data, and closes f.
func writeClose(f *os.File, data []byte) error {
	// A restrictive umask can remove owner permissions during os.CreateTemp.
	err := f.Chmod(0o600)
	if err == nil {
		_, err = f.Write(data)
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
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
