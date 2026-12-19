package apply

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/arbourd/dotfiles/internal/merge"
)

// mergeGroup lists the merged files of one app.
type mergeGroup struct {
	id      string
	preview func(merge.FilePreview) (merge.FilePreview, error)
	encode  func(any) ([]byte, error)
	files   []file
	// notice prints once after apply changes any of noticeKeys.
	noticeKeys []string
	notice     string
}

// mergedFile is the merge behind a planned change.
type mergedFile struct {
	merge.FilePreview
	group    *mergeGroup
	liveMode fs.FileMode
}

// PreviewMerged returns an app's file previews in configuration order.
func PreviewMerged(dir, home, app string) ([]merge.FilePreview, error) {
	i := slices.IndexFunc(mergedFiles, func(group mergeGroup) bool { return group.id == app })
	if i < 0 {
		return nil, fmt.Errorf("unknown merge preview target %q", app)
	}
	group := &mergedFiles[i]
	previews := make([]merge.FilePreview, 0, len(group.files))
	for _, f := range group.files {
		preview, err := group.previewFile(dir, home, f)
		if err != nil {
			return nil, err
		}
		previews = append(previews, preview)
	}
	return previews, nil
}

func (group *mergeGroup) previewFile(dir, home string, f file) (merge.FilePreview, error) {
	return group.preview(merge.FilePreview{
		RepoPath: filepath.Join(dir, f.src),
		LivePath: filepath.Join(home, f.dst),
	})
}

// planMerged plans one change for each merged file. A merged file is never a conflict.
func planMerged(dir, home string) ([]change, error) {
	var changes []change
	for i := range mergedFiles {
		group := &mergedFiles[i]
		for _, f := range group.files {
			preview, err := group.previewFile(dir, home, f)
			if err != nil {
				return nil, err
			}
			c, err := planMergedFile(f, group, preview)
			if err != nil {
				return nil, fmt.Errorf("plan %s: %w", f.dst, err)
			}
			changes = append(changes, c)
		}
	}
	return changes, nil
}

// planMergedFile compares the file type, permissions, and parsed values.
func planMergedFile(f file, group *mergeGroup, preview merge.FilePreview) (change, error) {
	data, err := group.encode(preview.Merged)
	if err != nil {
		return change{}, err
	}
	notice, err := group.changeNotice(preview.Live, preview.Merged)
	if err != nil {
		return change{}, err
	}
	c := change{
		file:   f,
		data:   data,
		action: write,
		notice: notice,
		merged: &mergedFile{
			FilePreview: preview,
			group:       group,
		},
	}
	info, err := os.Lstat(preview.LivePath)
	if errors.Is(err, fs.ErrNotExist) {
		c.action = create
		return c, nil
	}
	if err != nil {
		return change{}, err
	}
	c.merged.liveMode = info.Mode()
	if !info.Mode().IsRegular() || info.Mode().Perm() != f.mode {
		return c, nil
	}
	live, err := group.encode(preview.Live)
	if err != nil {
		return change{}, err
	}
	if bytes.Equal(live, data) {
		c.action = keep
		c.data = nil
	}
	return c, nil
}

// changeNotice returns the notice if the merge changes any of its keys.
func (group *mergeGroup) changeNotice(live, merged any) (string, error) {
	before, err := group.encode(group.noticeValues(live))
	if err != nil {
		return "", err
	}
	after, err := group.encode(group.noticeValues(merged))
	if err != nil {
		return "", err
	}
	if bytes.Equal(before, after) {
		return "", nil
	}
	return group.notice, nil
}

func (group *mergeGroup) noticeValues(value any) map[string]any {
	object, _ := value.(map[string]any)
	values := make(map[string]any)
	for _, key := range group.noticeKeys {
		if v, ok := object[key]; ok {
			values[key] = v
		}
	}
	return values
}

// diffContents encodes the live and merged values at the key paths that the source sets.
func (m *mergedFile) diffContents() ([]byte, []byte, error) {
	repo, _ := m.Repo.(map[string]any)
	merged, _ := m.Merged.(map[string]any)
	// Show the whole live value when the merge replaces it with an object.
	before := m.Live
	if live, ok := m.Live.(map[string]any); ok {
		before = reduceMergeKeys(repo, live)
	}
	old, err := m.group.encode(before)
	if err != nil {
		return nil, nil, fmt.Errorf("encode live keys: %w", err)
	}
	next, err := m.group.encode(reduceMergeKeys(repo, merged))
	if err != nil {
		return nil, nil, fmt.Errorf("encode merged keys: %w", err)
	}
	return old, next, nil
}

// reduceMergeKeys keeps only the key paths of value that repo sets. It descends where
// both sides are objects and keeps any other value whole.
func reduceMergeKeys(repo, value map[string]any) map[string]any {
	reduced := make(map[string]any)
	for key, source := range repo {
		current, ok := value[key]
		if !ok {
			continue
		}
		sourceObject, sourceIsObject := source.(map[string]any)
		currentObject, currentIsObject := current.(map[string]any)
		if !sourceIsObject || !currentIsObject {
			reduced[key] = current
			continue
		}
		reduced[key] = reduceMergeKeys(sourceObject, currentObject)
	}
	return reduced
}
