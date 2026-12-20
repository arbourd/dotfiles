package apply

import (
	"bytes"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/arbourd/dotfiles"
	"github.com/arbourd/dotfiles/internal/env/envtest"
	"github.com/arbourd/dotfiles/internal/ui"
	"github.com/google/go-cmp/cmp"
	"github.com/pelletier/go-toml/v2"
	"github.com/tailscale/hujson"
	"go.yaml.in/yaml/v4"
)

func mergeTestHome(t *testing.T) (*envtest.Env, *ui.UI) {
	t.Helper()
	e := envtest.New(t)
	dir := t.TempDir()
	if err := os.CopyFS(dir, dotfiles.FS); err != nil {
		t.Fatal(err)
	}
	return e, ui.New(e.Env, dir, false)
}

func putMergeTestFile(t *testing.T, path, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readMergeTestFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func requireMergeMode(t *testing.T, path string, want os.FileMode) {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode(); got != want {
		t.Errorf("%s: mode = %v, want %v", path, got, want)
	}
}

func TestApplyMergedFiles(t *testing.T) {
	e, u := mergeTestHome(t)
	repo := filepath.Join(u.Dir, "config/agents/claude/config.jsonc")
	live := filepath.Join(e.Home, ".claude.json")
	putMergeTestFile(t, repo, `{"a":1,"b":2}`)
	if err := Apply(u, false); err != nil {
		t.Fatal(err)
	}
	for _, dst := range []string{".claude/settings.json", ".claude.json", codexConfigPath} {
		requireMergeMode(t, filepath.Join(e.Home, dst), 0o600)
	}
	const notice = "Plugins changed. Run 'dot install plugins'."
	if out := e.Out.String(); strings.Count(out, "Plugins changed") != 1 || strings.Index(out, notice) < strings.LastIndex(out, "updated ") {
		t.Errorf("want one %q after all writes, got:\n%s", notice, out)
	}

	const reordered = `{"b":2,"a":1}`
	putMergeTestFile(t, live, reordered)
	codex := filepath.Join(e.Home, codexConfigPath)
	putMergeTestFile(t, codex, "local_only = nan\n"+readMergeTestFile(t, codex))
	e.Out.Reset()
	if err := Apply(u, true); err != nil {
		t.Fatal(err)
	}
	if got := readMergeTestFile(t, live); got != reordered {
		t.Errorf("key reorder rewrote the file: %q", got)
	}
	if out := e.Out.String(); strings.Contains(out, "Plugins changed") || strings.Contains(out, "updated ") {
		t.Errorf("equal files produced write output: %q", out)
	}

	putMergeTestFile(t, repo, `{"a":3,"b":2}`)
	putMergeTestFile(t, live, `{"a":"local edit","b":2,"local":true}`)
	e.Out.Reset()
	if err := Apply(u, false); err != nil {
		t.Fatal(err)
	}
	if got, want := readMergeTestFile(t, live), "{\n  \"a\": 3,\n  \"b\": 2,\n  \"local\": true\n}\n"; got != want {
		t.Errorf("merged file = %q, want %q", got, want)
	}
	if out := e.Out.String(); !strings.Contains(out, "updated ") || strings.Contains(out, "Plugins changed") {
		t.Errorf("want an update without a plugin notice, got: %q", out)
	}

	settings := filepath.Join(e.Home, ".claude/settings.json")
	putMergeTestFile(t, settings, `{"enabledPlugins":{"old@m":true}}`)
	if err := os.Chmod(settings, 0o600); err != nil {
		t.Fatal(err)
	}
	e.Out.Reset()
	if err := Apply(u, false); err != nil {
		t.Fatal(err)
	}
	if out := e.Out.String(); !strings.Contains(out, "Plugins changed. Run 'dot install plugins'.") {
		t.Errorf("want a plugin notice, got: %q", out)
	}
}

func TestApplySageManifest(t *testing.T) {
	e, u := mergeTestHome(t)
	repo := filepath.Join(u.Dir, "config/agents/sage.yaml")
	live := filepath.Join(e.Home, ".agents/sage.yaml")
	const skillsNotice = "Skills changed. Run 'sage sync'."
	putMergeTestFile(t, repo, "schema_version: 1\nskills:\n    - name: a\n      repo: https://github.com/o/r\n      path: a\n      ref: v1\n")
	if err := Apply(u, false); err != nil {
		t.Fatal(err)
	}
	requireMergeMode(t, live, 0o600)
	if out := e.Out.String(); strings.Count(out, skillsNotice) != 1 {
		t.Errorf("want one %q, got:\n%s", skillsNotice, out)
	}

	// Sage rewrites the file on sync, and the user adds a skill outside the repository.
	putMergeTestFile(t, live, `schema_version: 1
last_synced_at: "2026-12-20T00:00:00Z"
profiles: {dev: {}}
skills:
    - name: a
      repo: https://github.com/o/r
      path: a
      ref: v1
      profiles: [dev]
    - name: local
      repo: https://github.com/o/local
      path: local
`)
	before := readMergeTestFile(t, live)
	e.Out.Reset()
	if err := Apply(u, false); err != nil {
		t.Fatal(err)
	}
	if got := readMergeTestFile(t, live); got != before {
		t.Errorf("sync state or a live-only skill rewrote the manifest: %q", got)
	}
	if out := e.Out.String(); strings.Contains(out, skillsNotice) {
		t.Errorf("unchanged skills printed a notice: %q", out)
	}

	putMergeTestFile(t, repo, strings.Replace(readMergeTestFile(t, repo), "v1", "v2", 1))
	e.Out.Reset()
	if err := Apply(u, false); err != nil {
		t.Fatal(err)
	}
	var got struct {
		LastSyncedAt string `yaml:"last_synced_at"`
		Skills       []struct {
			Name, Ref string
			Profiles  []string
		}
	}
	if err := yaml.Unmarshal([]byte(readMergeTestFile(t, live)), &got); err != nil {
		t.Fatal(err)
	}
	if got.LastSyncedAt == "" || len(got.Skills) != 2 || got.Skills[0].Ref != "v2" || !slices.Equal(got.Skills[0].Profiles, []string{"dev"}) || got.Skills[1].Name != "local" {
		t.Errorf("merged manifest = %+v", got)
	}
	if out := e.Out.String(); !strings.Contains(out, skillsNotice) || strings.Contains(out, "Plugins changed") {
		t.Errorf("want only the skills notice, got: %q", out)
	}
}

func TestApplyPluginNoticeAfterTouchFailure(t *testing.T) {
	e, u := mergeTestHome(t)
	if err := os.MkdirAll(filepath.Join(e.Home, ".config/fish/private.fish"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Apply(u, false); err == nil {
		t.Fatal("Apply accepted a directory in place of a private file")
	}
	const notice = "Plugins changed. Run 'dot install plugins'."
	if got := e.Out.String(); strings.Count(got, notice) != 1 {
		t.Errorf("want one %q after touch failure, got: %q", notice, got)
	}
}

func TestApplyMergeParseFailure(t *testing.T) {
	for _, tc := range []struct {
		name    string
		badRepo bool
	}{
		{name: "live"},
		{name: "source", badRepo: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, u := mergeTestHome(t)
			codex := filepath.Join(e.Home, codexConfigPath)
			if tc.badRepo {
				putMergeTestFile(t, filepath.Join(u.Dir, "config/agents/codex/config.toml"), "[")
				putMergeTestFile(t, codex, "local = true\n")
			} else {
				putMergeTestFile(t, codex, "[")
			}
			if err := os.Chmod(codex, 0o644); err != nil {
				t.Fatal(err)
			}
			before := readMergeTestFile(t, codex)
			if err := Apply(u, false); err == nil {
				t.Fatal("Apply accepted malformed TOML")
			}
			for _, dst := range []string{".bashrc", ".claude.json", ".claude/settings.json"} {
				if _, err := os.Lstat(filepath.Join(e.Home, dst)); !errors.Is(err, os.ErrNotExist) {
					t.Errorf("%s exists after parse failure or stat failed: %v", dst, err)
				}
			}
			if got := readMergeTestFile(t, codex); got != before {
				t.Errorf("Codex content changed after parse failure: %q", got)
			}
			requireMergeMode(t, codex, 0o644)
		})
	}
}

func TestApplyMergedFileReplacesUnchangedSymlink(t *testing.T) {
	e, u := mergeTestHome(t)
	const original = "local_only = true # keep this comment in the target\n"
	putMergeTestFile(t, filepath.Join(u.Dir, "config/agents/codex/config.toml"), "")
	target := filepath.Join(e.Home, "target.toml")
	putMergeTestFile(t, target, original)
	link := filepath.Join(e.Home, codexConfigPath)
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}

	if err := Diff(u); err != nil {
		t.Fatal(err)
	}
	want := "Merge: .codex/config.toml\nreplace symlink with regular file (mode 0600)\n"
	if got := e.Out.String(); !strings.Contains(got, want) {
		t.Errorf("diff missing %q:\n%s", want, got)
	}

	if err := Apply(u, false); err != nil {
		t.Fatal(err)
	}
	requireMergeMode(t, link, 0o600)
	requireMergeMode(t, target, 0o644)
	if got := readMergeTestFile(t, link); got != "local_only = true\n" {
		t.Errorf("merged config = %q, want the live value", got)
	}
	if got := readMergeTestFile(t, target); got != original {
		t.Errorf("symlink target changed: %q", got)
	}
}

func TestApplyClaudeMergeFixture(t *testing.T) {
	e, u := mergeTestHome(t)
	fixture := filepath.Join("..", "merge", "testdata", "claude-merge")
	settings := filepath.Join(e.Home, ".claude/settings.json")
	putMergeTestFile(t, filepath.Join(u.Dir, "config/agents/claude/settings.jsonc"),
		readMergeTestFile(t, filepath.Join(fixture, "settings.jsonc")))
	putMergeTestFile(t, settings, readMergeTestFile(t, filepath.Join(fixture, "live.json")))
	if err := Apply(u, false); err != nil {
		t.Fatal(err)
	}
	if got, want := readMergeTestFile(t, settings), readMergeTestFile(t, filepath.Join(fixture, "merged.json")); got != want {
		t.Errorf("merged bytes = %q, want %q", got, want)
	}
}

func TestDiffMergedModeChange(t *testing.T) {
	e, u := mergeTestHome(t)
	const dst = ".claude.json"
	live := filepath.Join(e.Home, dst)
	const config = "{\n  \"enabled\": true\n}\n"
	putMergeTestFile(t, filepath.Join(u.Dir, "config/agents/claude/config.jsonc"), config)
	putMergeTestFile(t, live, config)
	if err := os.Chmod(live, 0o644); err != nil {
		t.Fatal(err)
	}

	if err := Diff(u); err != nil {
		t.Fatal(err)
	}
	want := "Merge: .claude.json\nmode 0644 -> 0600\n--- a/.claude.json\n+++ b/.claude.json\n"
	if got := e.Out.String(); !strings.Contains(got, want) {
		t.Errorf("diff missing %q:\n%s", want, got)
	}
	e.Out.Reset()
	if err := DiffJSON(u); err != nil {
		t.Fatal(err)
	}
	var entries []entry
	if err := json.Unmarshal(e.Out.Bytes(), &entries); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, entry := range entries {
		if entry.Dst == dst {
			found = entry.Kind == "merge" && entry.Action == "update" && strings.HasPrefix(entry.Diff, "mode 0644 -> 0600\n")
		}
	}
	if !found {
		t.Errorf("JSON diff missing mode update for %s: %s", dst, e.Out.String())
	}

	e.Out.Reset()
	if err := Apply(u, false); err != nil {
		t.Fatal(err)
	}
	requireMergeMode(t, live, 0o600)
	if got := e.Out.String(); !strings.Contains(got, "updated  ~/"+dst) {
		t.Errorf("missing mode update: %q", got)
	}
	if got := readMergeTestFile(t, live); got != config {
		t.Errorf("merged config = %q, want %q", got, config)
	}
}

// The diff shows a live value that the merge replaces whole, at a key or at the top level.
func TestDiffMergedShowsReplacedValue(t *testing.T) {
	for _, tc := range []struct {
		name, repo, live, want string
	}{
		{"scalar at key", `{"prefs":{"enabled":true}}`, `{"prefs":false}`, "-  \"prefs\": false\n"},
		{"non-object file", `{"enabled":true}`, `[1]`, "-[\n-  1\n-]\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, u := mergeTestHome(t)
			putMergeTestFile(t, filepath.Join(u.Dir, "config/agents/claude/config.jsonc"), tc.repo)
			putMergeTestFile(t, filepath.Join(e.Home, ".claude.json"), tc.live)
			if err := Diff(u); err != nil {
				t.Fatal(err)
			}
			if got := e.Out.String(); !strings.Contains(got, tc.want) {
				t.Errorf("diff missing %q:\n%s", tc.want, got)
			}
		})
	}
}

func TestMergeRealRepoIntoEmptyHome(t *testing.T) {
	e, u := mergeTestHome(t)
	for _, group := range mergedFiles {
		previews, err := PreviewMerged(u.Dir, e.Home, group.id)
		if err != nil {
			t.Fatal(err)
		}
		for _, preview := range previews {
			src := []byte(readMergeTestFile(t, preview.RepoPath))
			var want map[string]any
			switch filepath.Ext(preview.RepoPath) {
			case ".jsonc":
				std, err := hujson.Standardize(src)
				if err != nil {
					t.Fatal(err)
				}
				decoder := json.NewDecoder(bytes.NewReader(std))
				decoder.UseNumber()
				if err := decoder.Decode(&want); err != nil {
					t.Fatal(err)
				}
				dropNulls(want)
			case ".toml":
				if err := toml.Unmarshal(src, &want); err != nil {
					t.Fatal(err)
				}
			case ".yaml":
				if err := yaml.Unmarshal(src, &want); err != nil {
					t.Fatal(err)
				}
			}
			if diff := cmp.Diff(want, preview.Merged); len(want) == 0 || diff != "" {
				t.Errorf("%s: merged contents differ (-want +got):\n%s", preview.RepoPath, diff)
			}
		}
	}
}

// dropNulls removes the null values that the merge treats as deletions.
func dropNulls(m map[string]any) {
	maps.DeleteFunc(m, func(_ string, v any) bool { return v == nil })
	for _, v := range m {
		if child, ok := v.(map[string]any); ok {
			dropNulls(child)
		}
	}
}
