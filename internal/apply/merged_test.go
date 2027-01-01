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

	"github.com/google/go-cmp/cmp"
	"github.com/pelletier/go-toml/v2"
	"github.com/tailscale/hujson"
	"go.yaml.in/yaml/v4"
)

func TestApplyMergedFiles(t *testing.T) {
	e, u := emptyHome(t)
	repo := filepath.Join(u.Dir, "config/agents/claude/config.jsonc")
	live := filepath.Join(e.Home, ".claude.json")
	putTestFile(t, repo, `{"a":1,"b":2}`)
	if err := Apply(u, false); err != nil {
		t.Fatal(err)
	}
	for _, dst := range []string{".claude/settings.json", ".claude.json", codexConfigPath} {
		requireMode(t, filepath.Join(e.Home, dst), 0o600)
	}
	const claudeNotice = "Claude plugins changed. Run `claude plugin marketplace update`."
	const codexNotice = "Codex plugins changed. Run `codex plugin marketplace upgrade`."
	for _, notice := range []string{claudeNotice, codexNotice} {
		if out := e.Out.String(); strings.Count(out, notice) != 1 || strings.Index(out, notice) < strings.LastIndex(out, "updated ") {
			t.Errorf("want one %q after all writes, got:\n%s", notice, out)
		}
	}

	const reordered = `{"b":2,"a":1}`
	putTestFile(t, live, reordered)
	codex := filepath.Join(e.Home, codexConfigPath)
	putTestFile(t, codex, "local_only = nan\n"+readTestFile(t, codex))
	e.Out.Reset()
	if err := Apply(u, true); err != nil {
		t.Fatal(err)
	}
	if got := readTestFile(t, live); got != reordered {
		t.Errorf("key reorder rewrote the file: %q", got)
	}
	if out := e.Out.String(); strings.Contains(out, "plugins changed") || strings.Contains(out, "updated ") {
		t.Errorf("equal files produced write output: %q", out)
	}

	putTestFile(t, repo, `{"a":3,"b":2}`)
	putTestFile(t, live, `{"a":"local edit","b":2,"local":true}`)
	e.Out.Reset()
	if err := Apply(u, false); err != nil {
		t.Fatal(err)
	}
	if got, want := readTestFile(t, live), "{\n  \"a\": 3,\n  \"b\": 2,\n  \"local\": true\n}\n"; got != want {
		t.Errorf("merged file = %q, want %q", got, want)
	}
	if out := e.Out.String(); !strings.Contains(out, "updated ") || strings.Contains(out, "plugins changed") {
		t.Errorf("want an update without a plugin notice, got: %q", out)
	}

	settings := filepath.Join(e.Home, ".claude/settings.json")
	putTestFile(t, settings, `{"enabledPlugins":{"old@m":true}}`)
	if err := os.Chmod(settings, 0o600); err != nil {
		t.Fatal(err)
	}
	e.Out.Reset()
	if err := Apply(u, false); err != nil {
		t.Fatal(err)
	}
	if out := e.Out.String(); !strings.Contains(out, claudeNotice) || strings.Contains(out, codexNotice) {
		t.Errorf("want only the Claude notice, got: %q", out)
	}
}

func TestApplySageManifest(t *testing.T) {
	e, u := emptyHome(t)
	repo := filepath.Join(u.Dir, "config/agents/sage.yaml")
	live := filepath.Join(e.Home, ".agents/sage.yaml")
	const skillsNotice = "Skills changed. Run `sage sync`."
	putTestFile(t, repo, "schema_version: 1\nskills:\n    - name: a\n      repo: https://github.com/o/r\n      path: a\n      ref: v1\n")
	if err := Apply(u, false); err != nil {
		t.Fatal(err)
	}
	requireMode(t, live, 0o600)
	if out := e.Out.String(); strings.Count(out, skillsNotice) != 1 {
		t.Errorf("want one %q, got:\n%s", skillsNotice, out)
	}

	// Sage rewrites the file on sync, and the user adds a skill outside the repository.
	putTestFile(t, live, `schema_version: 1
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
	before := readTestFile(t, live)
	e.Out.Reset()
	if err := Apply(u, false); err != nil {
		t.Fatal(err)
	}
	if got := readTestFile(t, live); got != before {
		t.Errorf("sync state or a live-only skill rewrote the manifest: %q", got)
	}
	if out := e.Out.String(); strings.Contains(out, skillsNotice) {
		t.Errorf("unchanged skills printed a notice: %q", out)
	}

	putTestFile(t, repo, strings.Replace(readTestFile(t, repo), "v1", "v2", 1))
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
	if err := yaml.Unmarshal([]byte(readTestFile(t, live)), &got); err != nil {
		t.Fatal(err)
	}
	if got.LastSyncedAt == "" || len(got.Skills) != 2 || got.Skills[0].Ref != "v2" || !slices.Equal(got.Skills[0].Profiles, []string{"dev"}) || got.Skills[1].Name != "local" {
		t.Errorf("merged manifest = %+v", got)
	}
	if out := e.Out.String(); !strings.Contains(out, skillsNotice) || strings.Contains(out, "plugins changed") {
		t.Errorf("want only the skills notice, got: %q", out)
	}
}

func TestApplyPluginNoticeAfterTouchFailure(t *testing.T) {
	e, u := emptyHome(t)
	if err := os.MkdirAll(filepath.Join(e.Home, ".config/fish/private.fish"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Apply(u, false); err == nil {
		t.Fatal("Apply accepted a directory in place of a private file")
	}
	const notice = "Claude plugins changed. Run `claude plugin marketplace update`."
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
			e, u := emptyHome(t)
			codex := filepath.Join(e.Home, codexConfigPath)
			if tc.badRepo {
				putTestFile(t, filepath.Join(u.Dir, "config/agents/codex/config.toml"), "[")
				putTestFile(t, codex, "local = true\n")
			} else {
				putTestFile(t, codex, "[")
			}
			if err := os.Chmod(codex, 0o644); err != nil {
				t.Fatal(err)
			}
			before := readTestFile(t, codex)
			if err := Apply(u, false); err == nil {
				t.Fatal("Apply accepted malformed TOML")
			}
			for _, dst := range []string{".bashrc", ".claude.json", ".claude/settings.json"} {
				if _, err := os.Lstat(filepath.Join(e.Home, dst)); !errors.Is(err, os.ErrNotExist) {
					t.Errorf("%s exists after parse failure or stat failed: %v", dst, err)
				}
			}
			if got := readTestFile(t, codex); got != before {
				t.Errorf("Codex content changed after parse failure: %q", got)
			}
			requireMode(t, codex, 0o644)
		})
	}
}

func TestApplyMergedFileReplacesUnchangedSymlink(t *testing.T) {
	e, u := emptyHome(t)
	const original = "local_only = true # keep this comment in the target\n"
	putTestFile(t, filepath.Join(u.Dir, "config/agents/codex/config.toml"), "")
	target := filepath.Join(e.Home, "target.toml")
	putTestFile(t, target, original)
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
	requireMode(t, link, 0o600)
	requireMode(t, target, 0o644)
	if got := readTestFile(t, link); got != "local_only = true\n" {
		t.Errorf("merged config = %q, want the live value", got)
	}
	if got := readTestFile(t, target); got != original {
		t.Errorf("symlink target changed: %q", got)
	}
}

func TestApplyClaudeMergeFixture(t *testing.T) {
	e, u := emptyHome(t)
	fixture := filepath.Join("..", "merge", "testdata", "claude-merge")
	settings := filepath.Join(e.Home, ".claude/settings.json")
	putTestFile(t, filepath.Join(u.Dir, "config/agents/claude/settings.jsonc"),
		readTestFile(t, filepath.Join(fixture, "settings.jsonc")))
	putTestFile(t, settings, readTestFile(t, filepath.Join(fixture, "live.json")))
	if err := Apply(u, false); err != nil {
		t.Fatal(err)
	}
	if got, want := readTestFile(t, settings), readTestFile(t, filepath.Join(fixture, "merged.json")); got != want {
		t.Errorf("merged bytes = %q, want %q", got, want)
	}
}

func TestDiffMergedModeChange(t *testing.T) {
	e, u := emptyHome(t)
	const dst = ".claude.json"
	live := filepath.Join(e.Home, dst)
	const config = "{\n  \"enabled\": true\n}\n"
	putTestFile(t, filepath.Join(u.Dir, "config/agents/claude/config.jsonc"), config)
	putTestFile(t, live, config)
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
	requireMode(t, live, 0o600)
	if got := e.Out.String(); !strings.Contains(got, "updated  ~/"+dst) {
		t.Errorf("missing mode update: %q", got)
	}
	if got := readTestFile(t, live); got != config {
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
			e, u := emptyHome(t)
			putTestFile(t, filepath.Join(u.Dir, "config/agents/claude/config.jsonc"), tc.repo)
			putTestFile(t, filepath.Join(e.Home, ".claude.json"), tc.live)
			if err := Diff(u); err != nil {
				t.Fatal(err)
			}
			if got := e.Out.String(); !strings.Contains(got, tc.want) {
				t.Errorf("diff missing %q:\n%s", tc.want, got)
			}
		})
	}
}

func TestApplyMergedFilesIsStable(t *testing.T) {
	// 9007199254740993 does not fit in a float64.
	const (
		liveJSON = `{"app":{"list":[1,2],"local":9007199254740993,"old":true},"local":true}`
		repoJSON = `{"app":{"list":[3],"old":null}}`
		wantJSON = `{
  "app": {
    "list": [
      3
    ],
    "local": 9007199254740993
  },
  "local": true
}
`
	)
	tests := []struct {
		name             string
		live, repo, want string
	}{
		{name: "antigravity", live: liveJSON, repo: repoJSON, want: wantJSON},
		{name: "claude", live: liveJSON, repo: repoJSON, want: wantJSON},
		{
			name: "codex",
			live: `local = true
[app]
expand = 1
local = 9007199254740993
[app.collapse]
value = 1
`,
			repo: `[app]
collapse = 2
[app.expand]
value = 2
`,
			want: `local = true

[app]
collapse = 2
local = 9007199254740993

[app.expand]
value = 2
`,
		},
		{
			name: "sage",
			live: `schema_version: 1
profiles: {dev: {}, old: {}, work: {description: old, includes: [dev]}}
agents: [{name: local}]
`,
			repo: `profiles: {old: null, work: {description: null}}
agents: [{name: review, ref: "00123"}]
`,
			want: `agents:
    - name: review
      ref: "00123"
profiles:
    dev: {}
    work:
        includes:
            - dev
schema_version: 1
`,
		},
	}
	if len(tests) != len(mergedFiles) {
		t.Fatalf("got %d merge cases for %d groups", len(tests), len(mergedFiles))
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			i := slices.IndexFunc(mergedFiles, func(g mergeGroup) bool { return g.id == tt.name })
			if i < 0 {
				t.Fatalf("unknown merge group %q", tt.name)
			}
			files := mergedFiles[i].files
			e, u := emptyHome(t)
			for _, f := range files {
				putTestFile(t, filepath.Join(u.Dir, f.src), tt.repo)
				putTestFile(t, filepath.Join(e.Home, f.dst), tt.live)
			}
			if err := Apply(u, false); err != nil {
				t.Fatal(err)
			}
			for _, f := range files {
				if diff := cmp.Diff(tt.want, readTestFile(t, filepath.Join(e.Home, f.dst))); diff != "" {
					t.Errorf("%s: merged file (-want +got):\n%s", f.dst, diff)
				}
			}
			again, err := planMerged(u.Dir, e.Home)
			if err != nil {
				t.Fatal(err)
			}
			for _, c := range again {
				if c.action != keep || c.notice != "" {
					t.Errorf("%s: second plan = %v, notice %q, want keep without a notice", c.dst, c.action, c.notice)
				}
			}
		})
	}
}

func TestMergeRealRepoIntoEmptyHome(t *testing.T) {
	e, u := emptyHome(t)
	for _, group := range mergedFiles {
		previews, err := PreviewMerged(u.Dir, e.Home, group.id)
		if err != nil {
			t.Fatal(err)
		}
		for _, preview := range previews {
			src := []byte(readTestFile(t, preview.RepoPath))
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
