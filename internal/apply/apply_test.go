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

func TestTouch(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "parent", "private")
	file := filepath.Join(dir, "file")
	checkMode := func(path string, want fs.FileMode) {
		t.Helper()
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode(); got != want {
			t.Fatalf("%s: mode = %v, want %v", path, got, want)
		}
	}

	if err := touch(dir+"/", 0o700); err != nil {
		t.Fatal(err)
	}
	checkMode(dir, fs.ModeDir|0o700)
	if err := touch(file, 0o600); err != nil {
		t.Fatal(err)
	}
	checkMode(file, 0o600)

	if err := os.WriteFile(file, []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(file, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := touch(file, 0o600); err != nil {
		t.Fatal(err)
	}
	checkMode(file, 0o600)
	if data, err := os.ReadFile(file); err != nil || string(data) != "secret" {
		t.Fatalf("contents = %q, error = %v", data, err)
	}

	link := filepath.Join(dir, "link")
	if err := os.Symlink(file, link); err != nil {
		t.Fatal(err)
	}
	if err := touch(link, 0o644); err != nil {
		t.Fatal(err)
	}
	checkMode(file, 0o600)
}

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
			got, err := decide(f, home, tt.source, clone, tt.force)
			if err != nil || got != tt.want {
				t.Errorf("decide() = %v, %v, want %v", got, err, tt.want)
			}
		})
	}
}

func TestEmbeddedPaths(t *testing.T) {
	for _, src := range slices.Concat(merge.RepoFiles, install.RepoFiles) {
		if _, err := fs.Stat(dotfiles.FS, src); err != nil {
			t.Error(err)
		}
	}
}

func TestRemoveStale(t *testing.T) {
	e := envtest.New(t)
	u := ui.New(e.Env, t.TempDir(), false)
	clone := oldClonePath(e.Env)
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

	retired := filepath.Join(e.Home, ".claude/skills/retired")
	personal := filepath.Join(e.Home, ".claude/skills/custom")
	retiredTarget := filepath.Join(clone, "retired")
	if err := os.MkdirAll(retiredTarget, 0o755); err != nil {
		t.Fatal(err)
	}
	personalTarget := t.TempDir()
	for link, target := range map[string]string{retired: retiredTarget, personal: personalTarget} {
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
	}

	current := targets([]change{{file: file{dst: ".agents/skills/git-get/SKILL.md"}}})
	stale := append(findStale(e.Home, current, clone), findRetiredSkillLinks(e.Home, clone)...)
	if err := removeStale(u, e.Home, stale); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Lstat(retired); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("retired skill link still exists: %v", err)
	}
	if target, err := os.Readlink(personal); err != nil || target != personalTarget {
		t.Errorf("personal skill link = %q, %v, want %q", target, err, personalTarget)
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

func TestDiffHunks(t *testing.T) {
	e := envtest.New(t)
	dir := t.TempDir()
	if err := os.CopyFS(dir, dotfiles.FS); err != nil {
		t.Fatal(err)
	}
	u := ui.New(e.Env, dir, false)
	if err := Apply(u, false); err != nil {
		t.Fatal(err)
	}

	gitConfig := filepath.Join(e.Home, ".config/git/config")
	data, err := os.ReadFile(gitConfig)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.SplitAfter(string(data), "\n")
	const n = 10 // 1-based, with 3 lines of context on both sides
	orig := lines[n-1]
	lines[n-1] = "local edit\n"
	if err := os.WriteFile(gitConfig, []byte(strings.Join(lines, "")), 0o644); err != nil {
		t.Fatal(err)
	}

	const nuConfig = "Library/Application Support/nushell/config.nu"
	if err := os.WriteFile(filepath.Join(e.Home, nuConfig), []byte("local edit\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	staleLink := filepath.Join(e.Home, ".agents/skills/old-skill")
	if err := os.Symlink(filepath.Join(oldClonePath(e.Env), "config/skills/old-skill"), staleLink); err != nil {
		t.Fatal(err)
	}

	e.Out.Reset()
	if err := Diff(u); err != nil {
		t.Fatal(err)
	}
	out := e.Out.String()
	for _, want := range []string{
		"--- a/.config/git/config\n+++ b/.config/git/config\n@@ -7,7 +7,7 @@\n",
		"-local edit\n+" + orig,
		"--- a/.agents/skills/old-skill\n+++ /dev/null\n@@ -1 +0,0 @@\n-symlink to ",
		"--- a/" + nuConfig + "\t\n+++ b/" + nuConfig + "\t\n@@ ",
		"0 creates, 0 updates, 1 removes, 2 conflicts",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("Diff() omitted %q in:\n%s", want, out)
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
	const nuConfig = "Library/Application Support/nushell/config.nu"
	if err := os.Chmod(filepath.Join(e.Home, nuConfig), 0o600); err != nil {
		t.Fatal(err)
	}
	const edited = "local edit"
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
		"mode 0600 -> 0644\n--- a/.zshrc\n+++ b/.zshrc\n",
		"mode 0600 -> 0644\n--- a/.bash_profile\n+++ b/.bash_profile\n@@ ",
		"mode 0600 -> 0644\n--- a/" + nuConfig + "\t\n+++ b/" + nuConfig + "\t\n",
		"-local edit\n\\ No newline at end of file",
		"1 creates, 2 updates, 0 removes, 1 conflicts",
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

func TestDiffColor(t *testing.T) {
	for _, tt := range []struct {
		name      string
		tty       bool
		noColor   bool
		wantColor bool
	}{
		{"terminal", true, false, true},
		{"NO_COLOR", true, true, false},
		{"pipe", false, false, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			e := envtest.New(t)
			dir := t.TempDir()
			if err := os.CopyFS(dir, dotfiles.FS); err != nil {
				t.Fatal(err)
			}
			u := ui.New(e.Env, dir, false)
			if err := Apply(u, false); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(e.Home, ".zshrc"), []byte("local edit\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			e.StdoutTTY, e.NoColor = tt.tty, tt.noColor
			e.Out.Reset()
			if err := Diff(u); err != nil {
				t.Fatal(err)
			}
			if got := strings.Contains(e.Out.String(), "\x1b["); got != tt.wantColor {
				t.Errorf("Diff() wrote ANSI color = %v, want %v:\n%q", got, tt.wantColor, e.Out.String())
			}
		})
	}
}
