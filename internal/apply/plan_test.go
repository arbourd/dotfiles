package apply

import (
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/arbourd/dotfiles"
)

func TestDecide(t *testing.T) {
	shipped, err := fs.ReadFile(dotfiles.FS, "config/nvim/init.lua")
	if err != nil {
		t.Fatal(err)
	}
	edited := []byte("local edit")
	tests := []struct {
		name           string
		home           []byte // contents of the home file, nil for none
		link           string // target of the home file
		force          bool
		source         []byte
		want           action
		reason         string
		added, removed int
	}{
		{name: "identical", home: shipped, source: shipped, want: keep},
		{name: "missing", source: shipped, want: create},
		{name: "shipped version", home: shipped, source: edited, want: write},
		{name: "local edit", home: edited, source: []byte("source\n"), want: conflict, reason: reasonModified, added: 1, removed: 1},
		{name: "forced local edit", home: edited, source: shipped, force: true, want: write},
		{name: "other link", link: "elsewhere/init.lua", source: shipped, want: conflict, reason: `symlink to elsewhere/init.lua`},
		{name: "control characters in link", link: "x\nupdated ~/.zshrc", source: shipped, want: conflict, reason: `symlink to x\nupdated ~/.zshrc`},
		{name: "forced link", link: "elsewhere/init.lua", source: shipped, force: true, want: write},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			home := filepath.Join(root, "home")
			f := file{src: "config/nvim/init.lua", dst: ".config/nvim/init.lua", mode: 0o644}
			parent := filepath.Join(home, filepath.Dir(f.dst))
			if err := os.MkdirAll(parent, 0o755); err != nil {
				t.Fatal(err)
			}
			if tt.home != nil {
				if err := os.WriteFile(filepath.Join(home, f.dst), tt.home, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if tt.link != "" {
				if err := os.Symlink(tt.link, filepath.Join(home, f.dst)); err != nil {
					t.Fatal(err)
				}
			}
			got, err := decide(f, home, tt.source, tt.force)
			if err != nil {
				t.Fatal(err)
			}
			if want := (verdict{action: tt.want, reason: tt.reason, added: tt.added, removed: tt.removed}); got != want {
				t.Errorf("decide() = %+v, want %+v", got, want)
			}
		})
	}
}

func TestDecideFIFO(t *testing.T) {
	home := t.TempDir()
	f := file{src: ".bashrc", dst: ".bashrc", mode: 0o644}
	if err := syscall.Mkfifo(filepath.Join(home, f.dst), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := decide(f, home, []byte("source\n"), false)
	if want := (verdict{action: conflict, reason: "not a regular file"}); err != nil || got != want {
		t.Errorf("decide() = %+v, %v, want %+v", got, err, want)
	}
}
