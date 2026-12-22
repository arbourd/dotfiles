package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/arbourd/dotfiles"
	"github.com/arbourd/dotfiles/internal/env/envtest"
)

// repoHome returns a test environment whose DOT_DIR is a copy of the embedded repository.
func repoHome(t *testing.T) *envtest.Env {
	t.Helper()
	e := envtest.New(t)
	e.DotDir = t.TempDir()
	if err := os.CopyFS(e.DotDir, dotfiles.FS); err != nil {
		t.Fatal(err)
	}
	return e
}

// runMain runs dot with args and returns its standard output. It fails the test on a nonzero exit.
func runMain(t *testing.T, e *envtest.Env, args ...string) string {
	t.Helper()
	e.Out.Reset()
	e.ErrOut.Reset()
	if code := Main(t.Context(), e.Env, "", "", args); code != 0 {
		t.Fatalf("%v: exit %d: %s", args, code, e.ErrOut)
	}
	return e.Out.String()
}

// diffEntry holds the string fields of a dot diff --json entry.
type diffEntry struct {
	Kind, Action, Src, Dst, Diff string
}

func decodeEntries(t *testing.T, raw string) []diffEntry {
	t.Helper()
	var entries []diffEntry
	if err := json.Unmarshal([]byte(raw), &entries); err != nil {
		t.Fatalf("diff --json: %v:\n%s", err, raw)
	}
	return entries
}

// Copy entries are covered in apply.TestDiffJSON. This test covers the command and merge entries.
func TestDiffJSON(t *testing.T) {
	t.Parallel()
	e := repoHome(t)
	runMain(t, e, "apply")
	entries := decodeEntries(t, runMain(t, e, "diff", "--json"))
	if e.ErrOut.Len() != 0 {
		t.Errorf("diff --json wrote to stderr: %s", e.ErrOut)
	}

	mergeSources := map[string]string{
		".claude.json":                          "config/agents/claude/config.jsonc",
		".claude/settings.json":                 "config/agents/claude/settings.jsonc",
		".codex/config.toml":                    "config/agents/codex/config.toml",
		".gemini/antigravity-cli/settings.json": "config/agents/antigravity/settings.jsonc",
		".agents/sage.yaml":                     "config/agents/sage.yaml",
	}
	for _, entry := range entries {
		dst := entry.Dst
		src, ok := mergeSources[dst]
		if !ok {
			continue
		}
		if want := (diffEntry{Kind: "merge", Action: "keep", Src: src, Dst: dst}); entry != want {
			t.Errorf("%s: entry %v, want %v", dst, entry, want)
		}
		delete(mergeSources, dst)
	}
	if len(mergeSources) != 0 {
		t.Errorf("missing merge entries: %v", mergeSources)
	}
}

func TestDiffMerged(t *testing.T) {
	t.Parallel()
	e := repoHome(t)
	const src = "config/agents/claude/config.jsonc"
	const dst = ".claude.json"
	repo := filepath.Join(e.DotDir, src)
	live := filepath.Join(e.Home, dst)
	write := func(path, content string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	write(repo, `{"a": 1, "nested": {"remove": true}}`)
	runMain(t, e, "apply")
	write(live, `{"oauthAccount": "private", "nested": {"remove": true, "private": 42}, "a": 1}`)
	if out := runMain(t, e, "diff"); out != "No changes.\n" {
		t.Fatalf("key reorder and live-only keys produced a diff:\n%s", out)
	}

	write(repo, `{"a": 1, "nested": {"remove": null}}`)
	const removed = `-    "remove": true`
	text := runMain(t, e, "diff")
	for _, want := range []string{"Merge: " + dst, removed, "0 creates, 1 update, 0 removes, 0 conflicts"} {
		if !strings.Contains(text, want) {
			t.Errorf("text diff omitted %q:\n%s", want, text)
		}
	}
	raw := runMain(t, e, "diff", "--json")
	for _, private := range []string{"oauthAccount", "private"} {
		if strings.Contains(text, private) || strings.Contains(raw, private) {
			t.Errorf("diff exposed live-only key %q", private)
		}
	}

	entries := decodeEntries(t, raw)
	i := slices.IndexFunc(entries, func(entry diffEntry) bool { return entry.Dst == dst })
	if i < 0 {
		t.Fatalf("missing merge entry for %s", dst)
	}
	entry := entries[i]
	if !strings.Contains(entry.Diff, removed) || strings.Contains(entry.Diff, "\x1b[") {
		t.Errorf("diff = %q, want %q and no colors", entry.Diff, removed)
	}
	entry.Diff = ""
	if want := (diffEntry{Kind: "merge", Action: "update", Src: src, Dst: dst}); entry != want {
		t.Errorf("entry %v, want %v", entry, want)
	}
}

func TestDiffJSONPlanError(t *testing.T) {
	t.Parallel()
	e := repoHome(t)
	src := filepath.Join(e.DotDir, "config", "sh", ".bashrc")
	if err := os.Remove(src); err != nil {
		t.Fatal(err)
	}

	code := Main(t.Context(), e.Env, "", "", []string{"diff", "--json"})
	if code != 1 || !strings.Contains(e.ErrOut.String(), src) {
		t.Errorf("exit %d, stderr %q, want exit 1 and an error for %s", code, e.ErrOut, src)
	}
	if e.Out.Len() != 0 {
		t.Errorf("stdout %q", e.Out)
	}
}

func TestDiffJSONRejectsArgs(t *testing.T) {
	t.Parallel()
	code, e := runDot(t, &recorder{}, "diff", "--json", "extra")
	if code != 1 || !strings.Contains(e.ErrOut.String(), `diff takes no arguments, got "extra"`) {
		t.Errorf("exit %d, stderr %q", code, e.ErrOut)
	}
	if e.Out.Len() != 0 {
		t.Errorf("stdout %q", e.Out)
	}
}
