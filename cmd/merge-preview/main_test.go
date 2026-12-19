package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func TestMergePreview(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "merge-preview")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	dir, home := t.TempDir(), t.TempDir()
	t.Setenv("DOT_DIR", dir)
	t.Setenv("HOME", home)

	type preview struct {
		RepoPath string          `json:"repo_path"`
		LivePath string          `json:"live_path"`
		Repo     json.RawMessage `json:"repo"`
		Live     json.RawMessage `json:"live"`
		Merged   json.RawMessage `json:"merged"`
	}
	claudeSettings := preview{
		filepath.Join(dir, "config/agents/claude/settings.jsonc"),
		filepath.Join(home, ".claude/settings.json"),
		json.RawMessage(`{"theme":"dark"}`), json.RawMessage(`{}`), json.RawMessage(`{"theme":"dark"}`),
	}
	claudeConfig := preview{
		filepath.Join(dir, "config/agents/claude/config.jsonc"),
		filepath.Join(home, ".claude.json"),
		json.RawMessage(`{"copyOnSelect":false}`), json.RawMessage(`{}`), json.RawMessage(`{"copyOnSelect":false}`),
	}
	codexConfig := preview{
		filepath.Join(dir, "config/agents/codex/config.toml"),
		filepath.Join(home, ".codex/config.toml"),
		json.RawMessage(`{"theme":"dark"}`), json.RawMessage(`{}`), json.RawMessage(`{"theme":"dark"}`),
	}
	for path, body := range map[string]string{
		claudeSettings.RepoPath: `{/* comment */ "theme":"dark"}`,
		claudeConfig.RepoPath:   `{"copyOnSelect":false}`,
		codexConfig.RepoPath:    "theme = 'dark'\n",
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for target, want := range map[string][]preview{
		"claude": {claudeSettings, claudeConfig},
		"codex":  {codexConfig},
	} {
		t.Run(target, func(t *testing.T) {
			out, err := exec.Command(bin, target).CombinedOutput()
			if err != nil {
				t.Fatalf("preview: %v\n%s", err, out)
			}
			var got []preview
			if err := json.Unmarshal(out, &got); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %s, want %+v", out, want)
			}
		})
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{nil, errUsage.Error() + "\n"},
		{[]string{"plugins"}, "unknown merge preview target \"plugins\"\n" + errUsage.Error() + "\n"},
		{[]string{"claude", "codex"}, errUsage.Error() + "\n"},
	} {
		out, err := exec.Command(bin, tc.args...).CombinedOutput()
		if err == nil || string(out) != tc.want {
			t.Errorf("args %q: err=%v, output=%q, want %q", tc.args, err, out, tc.want)
		}
	}
	entries, err := os.ReadDir(home)
	if err != nil || len(entries) != 0 {
		t.Fatalf("preview wrote to HOME: entries=%v, err=%v", entries, err)
	}
}
