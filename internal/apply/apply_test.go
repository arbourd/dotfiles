package apply

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/arbourd/dotfiles"
	"github.com/arbourd/dotfiles/internal/env/envtest"
	"github.com/arbourd/dotfiles/internal/install"
	"github.com/arbourd/dotfiles/internal/merge"
	"github.com/arbourd/dotfiles/internal/ui"
)

func TestDecide(t *testing.T) {
	shipped, err := fs.ReadFile(dotfiles.FS, "config/nvim/init.lua")
	if err != nil {
		t.Fatal(err)
	}
	edited := []byte("local edit")
	tests := []struct {
		name       string
		home       []byte // contents of the home file, nil for none
		link       string // target of the home file, relative to the test dir
		parentLink bool   // the home file's directory links into the old clone
		force      bool
		source     []byte
		want       action
	}{
		{name: "identical", home: shipped, source: shipped, want: keep},
		{name: "missing", source: shipped, want: write},
		{name: "shipped version", home: shipped, source: edited, want: write},
		{name: "local edit", home: edited, source: shipped, want: conflict},
		{name: "forced local edit", home: edited, source: shipped, force: true, want: write},
		{name: "link into old clone", link: "clone/init.lua", source: shipped, want: write},
		{name: "other link", link: "elsewhere/init.lua", source: shipped, want: conflict},
		{name: "parent links into old clone", parentLink: true, source: shipped, want: write},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			home, clone := filepath.Join(root, "home"), filepath.Join(root, "clone")
			f := file{src: "config/nvim/init.lua", dst: ".config/nvim/init.lua", mode: 0o644}
			parent := filepath.Join(home, filepath.Dir(f.dst))
			if tt.parentLink {
				cloneDir := filepath.Join(clone, "nvim")
				if err := os.MkdirAll(cloneDir, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(cloneDir, "init.lua"), edited, 0o644); err != nil {
					t.Fatal(err)
				}
				if err := os.MkdirAll(filepath.Dir(parent), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(cloneDir, parent); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.MkdirAll(parent, 0o755); err != nil {
				t.Fatal(err)
			}
			if tt.home != nil {
				if err := os.WriteFile(filepath.Join(home, f.dst), tt.home, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if tt.link != "" {
				if err := os.Symlink(filepath.Join(root, tt.link), filepath.Join(home, f.dst)); err != nil {
					t.Fatal(err)
				}
			}
			if tt.force {
				dir := t.TempDir()
				if err := os.CopyFS(dir, dotfiles.FS); err != nil {
					t.Fatal(err)
				}
				changes, err := plan(dir, home, clone, tt.force)
				if err != nil {
					t.Fatal(err)
				}
				i := slices.IndexFunc(changes, func(c change) bool { return c.dst == f.dst })
				if i < 0 {
					t.Fatalf("plan() omitted %s", f.dst)
				}
				if got := changes[i].action; got != tt.want {
					t.Errorf("plan() action for %s = %v, want %v", f.dst, got, tt.want)
				}
				return
			}
			got, err := decide(f, home, tt.source, clone)
			if err != nil || got != tt.want {
				t.Errorf("decide() = %v, %v, want %v", got, err, tt.want)
			}
		})
	}
}

func TestEmbeddedPaths(t *testing.T) {
	stat := func(src string) {
		if _, err := fs.Stat(dotfiles.FS, src); err != nil {
			t.Error(err)
		}
	}
	for _, f := range sourceFiles() {
		stat(f.src)
	}
	for _, src := range slices.Concat(merge.RepoFiles, install.RepoFiles) {
		stat(src)
	}
}

func TestRemoveStale(t *testing.T) {
	e := envtest.New(t)
	u := ui.New(e.Env, t.TempDir(), false)
	clone := filepath.Join(t.TempDir(), "clone")
	shipped, err := fs.ReadFile(dotfiles.FS, "config/skills/git-get/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{
		".claude/skills/git-get/SKILL.md":  shipped,
		".agents/skills/git-get/SKILL.md":  shipped,
		".claude/skills/personal/SKILL.md": shipped,
		".claude/skills/git-open/SKILL.md": shipped,
	}
	for name, data := range files {
		path := filepath.Join(e.Home, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	current := targets([]change{{file: file{dst: ".agents/skills/git-get/SKILL.md"}}})
	if err := removeStale(u, current, clone); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Lstat(filepath.Join(e.Home, ".claude/skills/git-get")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("retired skill directory still exists: %v", err)
	}
	for name := range files {
		if name == ".claude/skills/git-get/SKILL.md" {
			continue
		}
		if _, err := os.Lstat(filepath.Join(e.Home, name)); err != nil {
			t.Error(err)
		}
	}
}
