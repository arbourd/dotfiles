package apply

import (
	"io/fs"
	"testing"

	"github.com/arbourd/dotfiles"
	"github.com/arbourd/dotfiles/internal/install"
)

func TestEmbeddedPaths(t *testing.T) {
	for _, group := range mergedFiles {
		for _, f := range group.files {
			if _, err := fs.Stat(dotfiles.FS, f.src); err != nil {
				t.Error(err)
			}
		}
	}
	for _, src := range install.RepoFiles {
		if _, err := fs.Stat(dotfiles.FS, src); err != nil {
			t.Error(err)
		}
	}
}
