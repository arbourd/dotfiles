package merge

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/pelletier/go-toml/v2"
)

// PreviewCodex computes the Codex config merge. A missing live file is empty.
func PreviewCodex(f FilePreview) (FilePreview, error) {
	live, repo := f.LivePath, f.RepoPath
	liveData, err := os.ReadFile(live)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return f, fmt.Errorf("read %s: %w", live, err)
	}
	repoData, err := os.ReadFile(repo)
	if err != nil {
		return f, fmt.Errorf("read %s: %w", repo, err)
	}
	liveMap := make(map[string]any)
	if err := toml.Unmarshal(liveData, &liveMap); err != nil {
		return f, fmt.Errorf("decode %s: %w", live, err)
	}
	repoMap := make(map[string]any)
	if err := toml.Unmarshal(repoData, &repoMap); err != nil {
		return f, fmt.Errorf("decode %s: %w", repo, err)
	}
	merged := make(map[string]any)
	deepMerge(merged, liveMap)
	deepMerge(merged, repoMap)
	f.Repo, f.Live, f.Merged = repoMap, liveMap, merged
	return f, nil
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
