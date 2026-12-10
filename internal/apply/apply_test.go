package apply

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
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
		missing    bool   // the linked directory does not contain the home file
		force      bool
		source     []byte
		want       action
	}{
		{name: "identical", home: shipped, source: shipped, want: keep},
		{name: "missing", source: shipped, want: create},
		{name: "shipped version", home: shipped, source: edited, want: write},
		{name: "local edit", home: edited, source: shipped, want: conflict},
		{name: "forced local edit", home: edited, source: shipped, force: true, want: write},
		{name: "link into old clone", link: "clone/init.lua", source: shipped, want: write},
		{name: "other link", link: "elsewhere/init.lua", source: shipped, want: conflict},
		{name: "parent links into old clone", parentLink: true, source: shipped, want: write},
		{name: "missing file under linked parent", parentLink: true, missing: true, source: shipped, want: create},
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
				if !tt.missing {
					if err := os.WriteFile(filepath.Join(cloneDir, "init.lua"), edited, 0o644); err != nil {
						t.Fatal(err)
					}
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
				planned, err := plan(dir, home, clone, tt.force)
				if err != nil {
					t.Fatal(err)
				}
				i := slices.IndexFunc(planned.changes, func(c change) bool { return c.dst == f.dst })
				if i < 0 {
					t.Fatalf("plan() omitted %s", f.dst)
				}
				if got := planned.changes[i].action; got != tt.want {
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
	if err := removeStale(u, e.Home, findStale(e.Home, current, clone)); err != nil {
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

func TestDiffAgreesWithPlan(t *testing.T) {
	e := envtest.New(t)
	dir := t.TempDir()
	if err := os.CopyFS(dir, dotfiles.FS); err != nil {
		t.Fatal(err)
	}
	u := ui.New(e.Env, dir, false)
	if err := Apply(u, false); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(e.Home, ".bashrc")); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(e.Home, ".zshrc"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(e.Home, ".bash_profile"), 0o600); err != nil {
		t.Fatal(err)
	}
	shipped, err := os.ReadFile(filepath.Join(dir, "config/sh/.shrc"))
	if err != nil {
		t.Fatal(err)
	}
	edited := string(shipped) + "local edit"
	if err := os.WriteFile(filepath.Join(e.Home, ".bash_profile"), []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	e.Out.Reset()
	if err := Diff(u); err != nil {
		t.Fatal(err)
	}
	out := e.Out.String()
	for _, want := range []string{
		"--- /dev/null\n+++ b/.bashrc\n",
		"--- a/.zshrc\n+++ b/.zshrc\nmode 0600 -> 0644",
		"--- a/.bash_profile\n+++ b/.bash_profile\nmode 0600 -> 0644\n@@ -37,4 +37,3 @@\n",
		"-local edit\n\\ No newline at end of file",
		"1 creates, 1 updates, 0 removes, 1 conflicts",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("Diff() omitted %q", want)
		}
	}
	if err := Apply(u, false); err == nil {
		t.Fatal("Apply() accepted the local edit")
	}
	if data, err := os.ReadFile(filepath.Join(e.Home, ".bash_profile")); err != nil || string(data) != edited {
		t.Errorf("conflict changed: %q, %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(e.Home, ".bashrc")); err != nil {
		t.Error(err)
	}
	if info, err := os.Stat(filepath.Join(e.Home, ".zshrc")); err != nil || info.Mode().Perm() != 0o644 {
		t.Errorf("mode repair failed: %v, %v", info, err)
	}
}
