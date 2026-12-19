package merge

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func claudeFixture(t *testing.T, repo map[string]string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	for name, body := range repo {
		writeFile(t, filepath.Join(dir, name), body)
	}
	return dir, t.TempDir()
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readJSON(t *testing.T, path string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return jsonOf(t, data)
}

func jsonOf(t *testing.T, data []byte) map[string]any {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var m map[string]any
	if err := decoder.Decode(&m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestPreviewClaude(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		settings   string // repo settings.jsonc
		config     string // repo config.jsonc
		liveSet    *string
		liveConfig *string
		wantSet    string // expected ~/.claude/settings.json, as JSON
		wantConfig string // expected ~/.claude.json, as JSON
	}{
		{
			// Blank settings are valid, and the config merge preserves app state.
			name:       "config keeps app state",
			settings:   "{}\n",
			config:     "{\"copyOnSelect\": false}\n",
			liveSet:    new(""),
			liveConfig: new("{\"copyOnSelect\": true, \"numStartups\": 5, \"projects\": {\"/x\": {\"a\": 1}}}\n"),
			wantSet:    `{}`,
			wantConfig: `{"copyOnSelect":false,"numStartups":5,"projects":{"/x":{"a":1}}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir, home := claudeFixture(t, map[string]string{"settings.jsonc": tt.settings, "config.jsonc": tt.config})
			setPath := filepath.Join(home, ".claude", "settings.json")
			configPath := filepath.Join(home, ".claude.json")
			if tt.liveSet != nil {
				writeFile(t, setPath, *tt.liveSet)
			}
			if tt.liveConfig != nil {
				writeFile(t, configPath, *tt.liveConfig)
			}

			for _, tc := range []struct{ repo, live, want string }{
				{"settings.jsonc", setPath, tt.wantSet},
				{"config.jsonc", configPath, tt.wantConfig},
			} {
				file, err := PreviewClaude(FilePreview{RepoPath: filepath.Join(dir, tc.repo), LivePath: tc.live})
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(file.Merged, jsonOf(t, []byte(tc.want))) {
					t.Errorf("%s = %v, want %s", file.LivePath, file.Merged, tc.want)
				}
			}
		})
	}
}

func TestPreviewClaudeSharedMergeFixture(t *testing.T) {
	t.Parallel()
	fixture := filepath.Join("testdata", "claude-merge")
	settings, err := os.ReadFile(filepath.Join(fixture, "settings.jsonc"))
	if err != nil {
		t.Fatal(err)
	}
	live, err := os.ReadFile(filepath.Join(fixture, "live.json"))
	if err != nil {
		t.Fatal(err)
	}
	dir, home := claudeFixture(t, map[string]string{"settings.jsonc": string(settings), "config.jsonc": "{}"})
	setPath := filepath.Join(home, ".claude", "settings.json")
	writeFile(t, setPath, string(live))
	file, err := PreviewClaude(FilePreview{RepoPath: filepath.Join(dir, "settings.jsonc"), LivePath: setPath})
	if err != nil {
		t.Fatal(err)
	}
	got, want := file.Merged, readJSON(t, filepath.Join(fixture, "merged.json"))
	if !reflect.DeepEqual(got, want) {
		t.Errorf("merged settings = %v, want %v", got, want)
	}
}

func TestPreviewClaudeFailures(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name         string
		repo         *string
		live         string
		wantLivePath bool
		wantMissing  bool
	}{
		{name: "invalid repo", repo: new("{,}"), live: "{}"},
		{name: "non-object repo patch", repo: new("[1]"), live: "{}"},
		{name: "invalid live", repo: new("{}"), live: "{,}", wantLivePath: true},
		{name: "missing repo", live: "{}", wantMissing: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := filepath.Join(t.TempDir(), "config.jsonc")
			live := filepath.Join(t.TempDir(), ".claude.json")
			if tt.repo != nil {
				writeFile(t, repo, *tt.repo)
			}
			writeFile(t, live, tt.live)

			_, err := PreviewClaude(FilePreview{RepoPath: repo, LivePath: live})
			wantPath := repo
			if tt.wantLivePath {
				wantPath = live
			}
			if err == nil || !strings.Contains(err.Error(), wantPath) {
				t.Fatalf("err = %v, want path %q", err, wantPath)
			}
			if got := errors.Is(err, fs.ErrNotExist); got != tt.wantMissing {
				t.Errorf("errors.Is(err, fs.ErrNotExist) = %t, want %t", got, tt.wantMissing)
			}
		})
	}
}
