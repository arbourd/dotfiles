package apply

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/arbourd/dotfiles"
	"github.com/arbourd/dotfiles/internal/env/envtest"
	"github.com/arbourd/dotfiles/internal/ui"
)

func TestRemoveStale(t *testing.T) {
	e := envtest.New(t)
	u := ui.New(e.Env, t.TempDir(), false)
	shipped := mustRead(t, "config/sh/functions/k.fish")
	files := map[string][]byte{
		".config/fish/functions/k.fish":    shipped,
		".config/fish/functions/kctx.fish": shipped,
		".claude/skills/personal/SKILL.md": shipped,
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
	retired := filepath.Join(e.Home, ".config/fish/functions/lg.fish")
	if err := os.WriteFile(retired, mustRead(t, "config/sh/functions/lg.fish"), 0o644); err != nil {
		t.Fatal(err)
	}

	link := filepath.Join(e.Home, ".config/fish/functions/tf.fish")
	target := filepath.Join(t.TempDir(), "tf.fish")
	if err := os.WriteFile(target, mustRead(t, "config/sh/functions/tf.fish"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}

	// A directory symlink must not make files outside home eligible for cleanup.
	outside := t.TempDir()
	skill, err := os.ReadFile("testdata/git-get.md")
	if err != nil {
		t.Fatal(err)
	}
	outsideFile := filepath.Join(outside, "SKILL.md")
	if err := os.WriteFile(outsideFile, skill, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(e.Home, ".claude/skills/git-get")); err != nil {
		t.Fatal(err)
	}

	current := targets([]change{{file: file{dst: ".CONFIG/FISH/FUNCTIONS/K.FISH"}}})
	stale := findStale(e.Home, current)
	if err := removeStale(u, e.Home, stale); err != nil {
		t.Fatal(err)
	}
	if got, err := os.Readlink(link); err != nil || got != target {
		t.Errorf("retired function link = %q, %v, want %q", got, err, target)
	}
	if got := readTestFile(t, outsideFile); got != string(skill) {
		t.Errorf("retired skill outside home changed: %q", got)
	}
	if _, err := os.Lstat(retired); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("retired function still exists: %v", err)
	}
	for name := range files {
		if _, err := os.Lstat(filepath.Join(e.Home, name)); err != nil {
			t.Error(err)
		}
	}
}

func mustRead(t *testing.T, name string) []byte {
	t.Helper()
	data, err := fs.ReadFile(dotfiles.FS, name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestRemoveStaleMigratedSkill(t *testing.T) {
	e := envtest.New(t)
	u := ui.New(e.Env, t.TempDir(), false)
	data, err := os.ReadFile("testdata/git-get.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range skillDirs {
		path := filepath.Join(e.Home, dir, "git-get/SKILL.md")
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := removeStale(u, e.Home, findStale(e.Home, nil)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(e.Home, ".claude/skills/git-get")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("retired Claude skill directory still exists: %v", err)
	}
	if got, err := os.ReadFile(filepath.Join(e.Home, ".agents/skills/git-get/SKILL.md")); err != nil || string(got) != string(data) {
		t.Errorf("Sage skill changed: %v", err)
	}
}
