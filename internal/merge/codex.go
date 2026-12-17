package merge

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"

	"github.com/arbourd/dotfiles/internal/env"
	"github.com/arbourd/dotfiles/internal/ui"
	"github.com/pelletier/go-toml/v2"
)

// Codex merges config/agents/codex/config.toml into ~/.codex/config.toml and syncs plugin marketplaces.
func Codex(ctx context.Context, u *ui.UI) error {
	if err := codexConfig(u); err != nil {
		return err
	}
	return codexMarketplaces(ctx, u)
}

func codexConfig(u *ui.UI) error {
	live := codexLivePath(u)
	// Keep config.toml private, even when the merge below fails.
	if err := os.Chmod(live, 0o600); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	file, err := previewCodexFile(filepath.Join(u.Dir, codexConfigFile), live)
	if err != nil {
		return err
	}
	output, err := toml.Marshal(file.Merged)
	if err != nil {
		return fmt.Errorf("encode %s: %w", live, err)
	}
	if err := os.MkdirAll(filepath.Dir(live), 0o755); err != nil {
		return err
	}
	if err := writeReplace(live, output); err != nil {
		return fmt.Errorf("write %s: %w", live, err)
	}
	u.Status(ui.Merged, fmt.Sprintf("%s → %s", file.RepoPath, live))
	return nil
}

func codexLivePath(u *ui.UI) string {
	return filepath.Join(u.Env.Home, ".codex", "config.toml")
}

// PreviewCodex computes the Codex config merge. A missing live file is empty.
func PreviewCodex(u *ui.UI) ([]FilePreview, error) {
	file, err := previewCodexFile(filepath.Join(u.Dir, codexConfigFile), codexLivePath(u))
	if err != nil {
		return nil, err
	}
	return []FilePreview{file}, nil
}

func previewCodexFile(repo, live string) (FilePreview, error) {
	liveData, err := os.ReadFile(live)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return FilePreview{}, fmt.Errorf("read %s: %w", live, err)
	}
	repoData, err := os.ReadFile(repo)
	if err != nil {
		return FilePreview{}, fmt.Errorf("read %s: %w", repo, err)
	}
	liveMap := make(map[string]any)
	if err := toml.Unmarshal(liveData, &liveMap); err != nil {
		return FilePreview{}, fmt.Errorf("decode %s: %w", live, err)
	}
	repoMap := make(map[string]any)
	if err := toml.Unmarshal(repoData, &repoMap); err != nil {
		return FilePreview{}, fmt.Errorf("decode %s: %w", repo, err)
	}
	merged := make(map[string]any)
	deepMerge(merged, liveMap)
	deepMerge(merged, repoMap)
	return FilePreview{RepoPath: repo, LivePath: live, Repo: repoMap, Live: liveMap, Merged: merged}, nil
}

func codexMarketplaces(ctx context.Context, u *ui.UI) error {
	if !env.Has(u.Env.Runner, "codex") {
		u.Status(ui.Skipped, "codex marketplaces: codex not installed")
		return nil
	}
	// Codex's pinned checkout makes git print detached HEAD advice, which can stall the command.
	count, _ := strconv.Atoi(os.Getenv("GIT_CONFIG_COUNT"))
	cmd := env.Cmd{
		Name: "codex",
		Args: []string{"plugin", "marketplace", "upgrade"},
		Env: []string{
			"GIT_CONFIG_COUNT=" + strconv.Itoa(count+1),
			fmt.Sprintf("GIT_CONFIG_KEY_%d=advice.detachedHead", count),
			fmt.Sprintf("GIT_CONFIG_VALUE_%d=false", count),
		},
	}
	if err := u.SpinCmd(ctx, "codex marketplaces", cmd); err != nil {
		u.Status(ui.Warn, "codex marketplaces: update failed")
	}
	return nil
}

func deepMerge(dst, src map[string]any) {
	for key, value := range src {
		if srcMap, ok := value.(map[string]any); ok {
			dstMap, ok := dst[key].(map[string]any)
			if !ok {
				dstMap = make(map[string]any)
				dst[key] = dstMap
			}
			deepMerge(dstMap, srcMap)
			continue
		}
		dst[key] = value
	}
}
