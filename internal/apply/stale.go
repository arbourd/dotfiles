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

// removeStale checks only historical destinations for skills and fish functions.
func removeStale(u *ui.UI, targets map[string]bool, oldClone string) error {
	home := filepath.Clean(u.Env.Home)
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
			root := filepath.Join(home, dir)
			dst := filepath.Join(root, rel)
			if targets[strings.ToLower(filepath.Join(dir, rel))] ||
				!localParents(home, filepath.Dir(dst)) || !isStale(dst, key, oldClone) {
				continue
			}
			if err := os.Remove(dst); err != nil {
				return err
			}
			u.Status(ui.Removed, dst)
			for parent := filepath.Dir(dst); parent != root && os.Remove(parent) == nil; parent = filepath.Dir(parent) {
			}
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
