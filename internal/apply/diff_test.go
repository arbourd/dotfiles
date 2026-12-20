package apply

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/arbourd/dotfiles/internal/env/envtest"
	"znkr.io/diff/textdiff"
	"znkr.io/diff/textdiff/color"
)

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
		"0 creates, 0 updates, 1 remove, 0 conflicts",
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
	if err := os.WriteFile(filepath.Join(e.Home, ".bash_profile"), []byte(edited), 0o600); err != nil {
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
		"1 create, 2 updates, 0 removes, 1 conflict",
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
	requireMode(t, filepath.Join(e.Home, ".bash_profile"), 0o600)
	for _, dst := range []string{".bashrc", ".zshrc", nuConfig} {
		requireMode(t, filepath.Join(e.Home, dst), 0o644)
	}
	if got, want := readTestFile(t, filepath.Join(e.Home, ".bashrc")), readTestFile(t, filepath.Join(u.Dir, "config/sh/.bashrc")); got != want {
		t.Errorf("created file = %q, want %q", got, want)
	}

	// Force replaces the remaining conflict and a symlink without changing its target.
	link := filepath.Join(e.Home, ".bashrc")
	target := filepath.Join(t.TempDir(), "target")
	putTestFile(t, target, "outside the managed files")
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if err := Apply(u, true); err != nil {
		t.Fatal(err)
	}
	for _, dst := range []string{".bash_profile", ".bashrc"} {
		path := filepath.Join(e.Home, dst)
		requireMode(t, path, 0o644)
		if got, want := readTestFile(t, path), readTestFile(t, filepath.Join(u.Dir, "config/sh/.bashrc")); got != want {
			t.Errorf("%s = %q, want %q", dst, got, want)
		}
	}
	if got := readTestFile(t, target); got != "outside the managed files" {
		t.Errorf("symlink target changed: %q", got)
	}
	e.Out.Reset()
	if err := Diff(u); err != nil {
		t.Fatal(err)
	}
	if got := e.Out.String(); got != "No changes.\n" {
		t.Errorf("diff after force = %q", got)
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
			putTestFile(t, filepath.Join(u.Dir, "config/sh/.zshrc"), "source\n")
			putTestFile(t, filepath.Join(e.Home, ".zshrc"), "-- comment\nother\n")
			e.StdoutTTY, e.NoColor = tt.tty, tt.noColor
			e.Out.Reset()
			if err := Diff(u); err != nil {
				t.Fatal(err)
			}
			if want := "Conflict: .zshrc (modified, +1 -2)\n"; !strings.HasPrefix(e.Out.String(), want) {
				t.Errorf("Diff() omitted %q", want)
			}
			if got := strings.Contains(e.Out.String(), "\x1b["); got != tt.wantColor {
				t.Errorf("Diff() wrote ANSI color = %v, want %v:\n%q", got, tt.wantColor, e.Out.String())
			}
		})
	}
}

func TestDiffJSONCleanHome(t *testing.T) {
	e, u := appliedHome(t)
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
}

func TestDiffJSON(t *testing.T) {
	e, u := appliedHome(t)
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
	var entries []entry
	if err := json.Unmarshal(e.Out.Bytes(), &entries); err != nil {
		t.Fatal(err)
	}
	if want := len(sourceFiles()) + 4; len(entries) != want {
		t.Errorf("DiffJSON() wrote %d entries, want %d", len(entries), want)
	}
	byDst := map[string]entry{}
	for _, entry := range entries {
		if entry.Reason != "" && entry.Action != "conflict" {
			t.Errorf("%s: non-conflict has a reason", entry.Dst)
		}
		if strings.Contains(entry.Diff, "\x1b[") {
			t.Errorf("%s: diff has terminal colors: %q", entry.Dst, entry.Diff)
		}
		byDst[entry.Dst] = entry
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
		if entry.Kind != tt.kind || entry.Action != tt.action || entry.Src != tt.src {
			t.Errorf("%s: kind=%q action=%q src=%q, want %q %q %q", tt.dst, entry.Kind, entry.Action, entry.Src, tt.kind, tt.action, tt.src)
		}
		switch {
		case tt.diff == "":
			if entry.Diff != "" {
				t.Errorf("%s: kept file has diff %q", tt.dst, entry.Diff)
			}
		case tt.action == "update":
			if entry.Diff != tt.diff {
				t.Errorf("%s: diff = %q, want %q", tt.dst, entry.Diff, tt.diff)
			}
		case !strings.HasPrefix(entry.Diff, tt.diff):
			t.Errorf("%s: diff = %q, want prefix %q", tt.dst, entry.Diff, tt.diff)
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
	var entries []entry
	if err := json.Unmarshal(e.Out.Bytes(), &entries); err != nil {
		t.Fatalf("DiffJSON() returned invalid JSON: %v", err)
	}
	for _, entry := range entries {
		if entry.Dst != dst {
			continue
		}
		if entry.Action != "conflict" {
			t.Errorf("%s: action = %q, want conflict", dst, entry.Action)
		}
		if diff := entry.Diff; !strings.Contains(diff, "\uFFFD") || strings.Contains(diff, "\xff") {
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

func TestDiffModifiedCounts(t *testing.T) {
	e, u := appliedHome(t)
	putTestFile(t, filepath.Join(u.Dir, "config/sh/.zshrc"), "common\nsource\n")
	putTestFile(t, filepath.Join(e.Home, ".zshrc"), "common\nlocal 1\nlocal 2\nlocal 3\n")

	const patch = "--- a/.zshrc\n+++ b/.zshrc\n@@ -1,4 +1,2 @@\n common\n-local 1\n-local 2\n-local 3\n+source\n"
	e.Out.Reset()
	if err := Diff(u); err != nil {
		t.Fatal(err)
	}
	if want := "Conflict: .zshrc (modified, +1 -3)\n" + patch; !strings.Contains(e.Out.String(), want) {
		t.Errorf("Diff() omitted %q:\n%s", want, e.Out.String())
	}

	e.Out.Reset()
	if err := Apply(u, false); err == nil {
		t.Fatal("Apply() accepted the local edit")
	}
	if want := "modified, +3 -1\n"; !strings.Contains(e.Out.String(), want) {
		t.Errorf("Apply() omitted %q:\n%s", want, e.Out.String())
	}

	e.Out.Reset()
	if err := DiffJSON(u); err != nil {
		t.Fatal(err)
	}
	var entries []entry
	if err := json.Unmarshal(e.Out.Bytes(), &entries); err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(entries, func(e entry) bool { return e.Dst == ".zshrc" })
	if i < 0 {
		t.Fatal("DiffJSON() omitted .zshrc")
	}
	got := entries[i]
	if got.Reason != reasonModified || got.Diff != patch {
		t.Errorf("DiffJSON() .zshrc reason = %q, diff = %q, want %q and %q", got.Reason, got.Diff, reasonModified, patch)
	}
	if got.Added == nil || got.Removed == nil {
		t.Fatalf("DiffJSON() .zshrc has no counts: %+v", got)
	}
	if *got.Added != 1 || *got.Removed != 3 {
		t.Errorf("DiffJSON() .zshrc counts = added %d, removed %d, want 1, 3", *got.Added, *got.Removed)
	}
}

func TestLineCounts(t *testing.T) {
	colored := textdiff.Unified("-- comment\nother\n", "++ comment\n",
		textdiff.UnifiedHeader("a/file", "b/file"),
		textdiff.TerminalColors(color.HunkHeaders(1, 36), color.Deletes(1, 31), color.Inserts(1, 32)))
	for _, tt := range []struct {
		name           string
		body           string
		added, removed int
	}{
		{"headers only", "mode 0600 -> 0644\n--- a/file\n+++ b/file\n", 0, 0},
		{"comment edits", "--- a/file\n+++ b/file\n@@ -1 +1 @@\n--- comment\n+++ comment\n", 1, 1},
		{"colored comment edits", colored, 1, 2},
		{"repeated SGR", "\x1b[m\x1b[1m@@ -1 +1 @@\n\x1b[;31m\x1b[22m-old\n\x1b[0m\x1b[38;5;42m+new\n", 1, 1},
		{"non-SGR prefix", "@@ -1 +1 @@\n\x1b[2K-ignored\n\x1b[31+ignored\n", 0, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			added, removed := lineCounts(tt.body)
			if added != tt.added || removed != tt.removed {
				t.Errorf("lineCounts(%q) = +%d -%d, want +%d -%d", tt.body, added, removed, tt.added, tt.removed)
			}
		})
	}
}

func TestCountNoun(t *testing.T) {
	for count, want := range []string{"0 conflicts", "1 conflict", "2 conflicts"} {
		if got := countNoun(count, "conflict"); got != want {
			t.Errorf("countNoun(%d) = %q, want %q", count, got, want)
		}
	}
}
