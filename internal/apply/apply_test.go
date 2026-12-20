package apply

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/arbourd/dotfiles"
	"github.com/arbourd/dotfiles/internal/env/envtest"
	"github.com/arbourd/dotfiles/internal/install"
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
		name   string
		home   []byte // contents of the home file, nil for none
		link   string // target of the home file, relative to the test dir
		force  bool
		source []byte
		want   action
	}{
		{name: "identical", home: shipped, source: shipped, want: keep},
		{name: "missing", source: shipped, want: create},
		{name: "shipped version", home: shipped, source: edited, want: write},
		{name: "local edit", home: edited, source: shipped, want: conflict},
		{name: "forced local edit", home: edited, source: shipped, force: true, want: write},
		{name: "other link", link: "elsewhere/init.lua", source: shipped, want: conflict},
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
				if err := os.Symlink(filepath.Join(root, tt.link), filepath.Join(home, f.dst)); err != nil {
					t.Fatal(err)
				}
			}
			got, err := decide(f, home, tt.source, tt.force)
			if err != nil || got != tt.want {
				t.Errorf("decide() = %v, %v, want %v", got, err, tt.want)
			}
		})
	}
}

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

	current := targets([]change{{file: file{dst: ".config/fish/functions/k.fish"}}})
	stale := findStale(e.Home, current)
	if err := removeStale(u, e.Home, stale); err != nil {
		t.Fatal(err)
	}
	if got, err := os.Readlink(link); err != nil || got != target {
		t.Errorf("retired function link = %q, %v, want %q", got, err, target)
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

func TestDiffShowsRemoval(t *testing.T) {
	e := envtest.New(t)
	const rel = ".agents/skills/vendor.json"
	path := filepath.Join(e.Home, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	planned := applyPlan{stale: []staleFile{{rel: rel, root: ".agents/skills"}}}
	if err := writeDiff(e.Out, e.Home, planned, nil); err != nil {
		t.Fatal(err)
	}
	got := e.Out.String()
	for _, want := range []string{
		"--- a/" + rel + "\n+++ /dev/null\n@@ -1 +0,0 @@\n-{}\n",
		"0 creates, 0 updates, 1 removes, 0 conflicts",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("writeDiff() omitted %q in:\n%s", want, got)
		}
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("file after diff: %v", err)
	}
}

func TestDiffHunks(t *testing.T) {
	e, u := appliedHome(t)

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

	e.Out.Reset()
	if err := Diff(u); err != nil {
		t.Fatal(err)
	}
	out := e.Out.String()
	for _, want := range []string{
		"--- a/.config/git/config\n+++ b/.config/git/config\n@@ -7,7 +7,7 @@\n",
		"-local edit\n+" + orig,
		"--- a/" + nuConfig + "\t\n+++ b/" + nuConfig + "\t\n@@ ",
		"0 creates, 0 updates, 0 removes, 2 conflicts",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("Diff() omitted %q in:\n%s", want, out)
		}
	}
}

func TestDiffAgreesWithPlan(t *testing.T) {
	e, u := appliedHome(t)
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
			e, u := appliedHome(t)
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

func TestDiffJSON(t *testing.T) {
	e, u := appliedHome(t)
	t.Run("clean home", func(t *testing.T) {
		e.Out.Reset()
		if err := DiffJSON(u); err != nil {
			t.Fatal(err)
		}
		if out := e.Out.String(); !strings.HasSuffix(out, "]\n") {
			t.Errorf("DiffJSON() output does not end with a closing bracket and newline:\n%s", out)
		}
		var entries []map[string]string
		if err := json.Unmarshal(e.Out.Bytes(), &entries); err != nil {
			t.Fatal(err)
		}
		if want := len(sourceFiles()) + 4; len(entries) != want {
			t.Errorf("DiffJSON() wrote %d entries, want %d", len(entries), want)
		}
		for _, entry := range entries {
			if entry["action"] != "keep" {
				t.Errorf("%s: action = %q, want keep", entry["dst"], entry["action"])
			}
			if diff, ok := entry["diff"]; ok {
				t.Errorf("%s: kept file has diff %q", entry["dst"], diff)
			}
		}
	})
	if err := os.Remove(filepath.Join(e.Home, ".bashrc")); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(e.Home, ".zshrc"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(e.Home, ".bash_profile"), []byte("local edit\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Exercise JSON output with terminal color available.
	e.StdoutTTY = true

	e.Out.Reset()
	if err := DiffJSON(u); err != nil {
		t.Fatal(err)
	}
	out := e.Out.String()
	if !strings.HasSuffix(out, "]\n") {
		t.Errorf("DiffJSON() output is not one plain JSON array:\n%s", out)
	}
	var entries []map[string]string
	if err := json.Unmarshal(e.Out.Bytes(), &entries); err != nil {
		t.Fatal(err)
	}
	if want := len(sourceFiles()) + 4; len(entries) != want {
		t.Errorf("DiffJSON() wrote %d entries, want %d", len(entries), want)
	}
	byDst := map[string]map[string]string{}
	for _, entry := range entries {
		if strings.Contains(entry["diff"], "\x1b[") {
			t.Errorf("%s: diff has terminal colors: %q", entry["dst"], entry["diff"])
		}
		byDst[entry["dst"]] = entry
	}

	for _, tt := range []struct {
		dst, kind, action, src, diff string
	}{
		{".config/git/config", "copy", "keep", "config/git/config", ""},
		{".bashrc", "copy", "create", "config/sh/.bashrc", "--- /dev/null\n+++ b/.bashrc\n@@ "},
		{".zshrc", "copy", "update", "config/sh/.zshrc", "mode 0600 -> 0644\n--- a/.zshrc\n+++ b/.zshrc\n"},
		{".bash_profile", "copy", "conflict", "config/sh/.bashrc", "--- a/.bash_profile\n+++ b/.bash_profile\n@@ "},
	} {
		entry, ok := byDst[tt.dst]
		if !ok {
			t.Errorf("DiffJSON() omitted %s", tt.dst)
			continue
		}
		if entry["kind"] != tt.kind || entry["action"] != tt.action || entry["src"] != tt.src {
			t.Errorf("%s: kind=%q action=%q src=%q, want %q %q %q", tt.dst, entry["kind"], entry["action"], entry["src"], tt.kind, tt.action, tt.src)
		}
		switch {
		case tt.diff == "":
			if _, ok := entry["diff"]; ok {
				t.Errorf("%s: kept file has diff %q", tt.dst, entry["diff"])
			}
		case tt.action == "update":
			if entry["diff"] != tt.diff {
				t.Errorf("%s: diff = %q, want %q", tt.dst, entry["diff"], tt.diff)
			}
		case !strings.HasPrefix(entry["diff"], tt.diff):
			t.Errorf("%s: diff = %q, want prefix %q", tt.dst, entry["diff"], tt.diff)
		}
	}
	if _, err := os.Stat(filepath.Join(e.Home, ".bashrc")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("DiffJSON() wrote .bashrc: %v", err)
	}
}

func TestDiffJSONInvalidUTF8(t *testing.T) {
	e, u := appliedHome(t)
	const dst = ".bash_profile"
	if err := os.WriteFile(filepath.Join(e.Home, dst), []byte("local edit \xff\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	e.Out.Reset()
	if err := DiffJSON(u); err != nil {
		t.Fatal(err)
	}
	if !utf8.Valid(e.Out.Bytes()) {
		t.Fatal("DiffJSON() returned invalid UTF-8")
	}
	var entries []map[string]string
	if err := json.Unmarshal(e.Out.Bytes(), &entries); err != nil {
		t.Fatalf("DiffJSON() returned invalid JSON: %v", err)
	}
	for _, entry := range entries {
		if entry["dst"] != dst {
			continue
		}
		if entry["action"] != "conflict" {
			t.Errorf("%s: action = %q, want conflict", dst, entry["action"])
		}
		if diff := entry["diff"]; !strings.Contains(diff, "\uFFFD") || strings.Contains(diff, "\xff") {
			t.Errorf("%s: diff = %q, want U+FFFD in place of 0xff", dst, diff)
		}
		return
	}
	t.Errorf("DiffJSON() omitted %s", dst)
}

func TestDiffJSONRemoval(t *testing.T) {
	e := envtest.New(t)
	const rel = ".agents/skills/vendor.json"
	path := filepath.Join(e.Home, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	planned := applyPlan{stale: []staleFile{{rel: rel, root: ".agents/skills"}}}
	got, err := planned.entries(e.Home)
	if err != nil {
		t.Fatal(err)
	}
	enc := json.NewEncoder(e.Out)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(got); err != nil {
		t.Fatal(err)
	}
	want := `[{"kind":"remove","action":"remove","dst":"` + rel + `","diff":"--- a/` + rel + `\n+++ /dev/null\n@@ -1 +0,0 @@\n-{}\n"}]` + "\n"
	if got := e.Out.String(); got != want {
		t.Errorf("encoded removal = %q, want %q", got, want)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("file after diff: %v", err)
	}
}

func TestDiffJSONEmptyPlan(t *testing.T) {
	entries, err := applyPlan{}.entries(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if data, err := json.Marshal(entries); err != nil || string(data) != "[]" {
		t.Errorf("empty plan encodes as %s, %v, want []", data, err)
	}
}

func appliedHome(t *testing.T) (*envtest.Env, *ui.UI) {
	t.Helper()
	e := envtest.New(t)
	dir := t.TempDir()
	if err := os.CopyFS(dir, dotfiles.FS); err != nil {
		t.Fatal(err)
	}
	u := ui.New(e.Env, dir, false)
	if err := Apply(u, false); err != nil {
		t.Fatal(err)
	}
	return e, u
}
