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

// Both paths are relative to home. Cleanup stops before removing root.
type staleFile struct {
	rel, root string
}

// Only skills and fish functions are eligible for stale-file cleanup.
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

func removeStale(u *ui.UI, home string, stale []staleFile) error {
	for _, f := range stale {
		dst, root := filepath.Join(home, f.rel), filepath.Join(home, f.root)
		if err := os.Remove(dst); err != nil {
			return err
		}
		u.Status(ui.Removed, dst)
		for parent := filepath.Dir(dst); parent != root; parent = filepath.Dir(parent) {
			if os.Remove(parent) != nil {
				break
			}
		}
	}
	return nil
}

// localParents requires each directory below home to be a real directory.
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
