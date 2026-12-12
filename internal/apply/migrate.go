// Once every machine migrates, delete this file, the oldClone parameters, and the clone test cases.

package apply

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/arbourd/dotfiles/internal/env"
)

func oldClonePath(e *env.Env) string {
	if e.XDGDataHome != "" {
		return abs(filepath.Join(e.XDGDataHome, "dotfiles"))
	}
	return abs(filepath.Join(e.Home, ".local", "share", "dotfiles"))
}

func abs(p string) string {
	if a, err := filepath.Abs(p); err == nil {
		return a
	}
	return filepath.Clean(p)
}

func isCloneLink(path, oldClone string) bool {
	target, err := os.Readlink(path)
	if err != nil {
		return false
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(filepath.Dir(path), target)
	}
	return strings.HasPrefix(filepath.Clean(target), oldClone+string(filepath.Separator))
}

// cloneParent finds the outermost clone link so writes stay out of the old clone.
func cloneParent(home, dst, oldClone string) string {
	found := ""
	for dir := filepath.Dir(dst); len(dir) > len(home); dir = filepath.Dir(dir) {
		if isCloneLink(dir, oldClone) {
			found = dir
		}
	}
	return found
}

func findRetiredSkillLinks(home, oldClone string) []staleFile {
	active := make(map[string]bool)
	for _, rel := range skillFiles {
		name, _, _ := strings.Cut(rel, "/")
		active[strings.ToLower(name)] = true
	}
	var stale []staleFile
	for _, dir := range skillDirs {
		root := filepath.Join(home, dir)
		if !localParents(home, root) {
			continue
		}
		entries, _ := os.ReadDir(root)
		for _, entry := range entries {
			name := entry.Name()
			if entry.Type()&fs.ModeSymlink == 0 || active[strings.ToLower(name)] {
				continue
			}
			if isCloneLink(filepath.Join(root, name), oldClone) {
				stale = append(stale, staleFile{rel: filepath.Join(dir, name), root: dir})
			}
		}
	}
	return stale
}
