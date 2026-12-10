package apply

import (
	"crypto/sha256"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/arbourd/dotfiles/internal/history"
	"github.com/arbourd/dotfiles/internal/ui"
)

// A staleFile is a home-relative path to remove. Empty parents are removed up to root.
type staleFile struct {
	rel, root string
}

// findStale checks only historical destinations for skills and fish functions.
func findStale(home string, targets map[string]bool, oldClone string) []staleFile {
	var stale []staleFile
	for _, key := range history.Paths() {
		rel, ok := strings.CutPrefix(key, skillPrefix)
		dirs := skillDirs
		if !ok {
			rel, ok = strings.CutPrefix(key, functionPrefix)
			dirs = []string{functionDir}
		}
		if !ok {
			continue
		}
		for _, dir := range dirs {
			homeRel := filepath.Join(dir, rel)
			dst := filepath.Join(home, homeRel)
			if targets[strings.ToLower(homeRel)] ||
				!localParents(home, filepath.Dir(dst)) || !isStale(dst, key, oldClone) {
				continue
			}
			stale = append(stale, staleFile{rel: homeRel, root: dir})
		}
	}
	return stale
}

// findRetiredSkillLinks returns skill folders that link into the old clone but match no shipped skill.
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

func removeStale(u *ui.UI, home string, stale []staleFile) error {
	for _, f := range stale {
		dst, root := filepath.Join(home, f.rel), filepath.Join(home, f.root)
		if err := os.Remove(dst); err != nil {
			return err
		}
		u.Status(ui.Removed, dst)
		for parent := filepath.Dir(dst); parent != root && os.Remove(parent) == nil; parent = filepath.Dir(parent) {
		}
	}
	return nil
}

// localParents keeps cleanup from following links in directories below HOME.
func localParents(home, dir string) bool {
	if dir == home {
		return true
	}
	if !localParents(home, filepath.Dir(dir)) {
		return false
	}
	info, err := os.Lstat(dir)
	return err == nil && info.IsDir()
}

func isStale(dst, key, oldClone string) bool {
	info, err := os.Lstat(dst)
	if err != nil {
		return false
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		return isCloneLink(dst, oldClone)
	}
	if !info.Mode().IsRegular() {
		return false
	}
	data, err := os.ReadFile(dst)
	return err == nil && history.Known(key, sha256.Sum256(data))
}
