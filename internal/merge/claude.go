package merge

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// PreviewClaude computes one JSON merge patch. A missing live file is {}.
func PreviewClaude(f FilePreview) (FilePreview, error) {
	repo, err := os.ReadFile(f.RepoPath)
	if err != nil {
		return f, err
	}
	live, err := os.ReadFile(f.LivePath)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return f, err
	}
	if f.Repo, err = parseJSONC(repo); err != nil {
		return f, fmt.Errorf("decode %s: %w", f.RepoPath, err)
	}
	if _, ok := f.Repo.(map[string]any); !ok {
		return f, fmt.Errorf("%s: repo patch must be a JSON object", f.RepoPath)
	}
	if f.Live, err = parseJSONC(live); err != nil {
		return f, fmt.Errorf("decode %s: %w", f.LivePath, err)
	}
	f.Merged = mergePatch(f.Live, f.Repo)
	return f, nil
}
