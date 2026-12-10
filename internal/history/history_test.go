package history

import (
	"crypto/sha256"
	"io/fs"
	"testing"

	"github.com/arbourd/dotfiles"
)

func TestHistoryCurrent(t *testing.T) {
	err := fs.WalkDir(dotfiles.FS, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}

		data, err := fs.ReadFile(dotfiles.FS, path)
		if err != nil {
			return err
		}

		sum := sha256.Sum256(data)
		if !Known(path, sum) {
			t.Errorf("missing hash for %s. Run go generate ./...", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
