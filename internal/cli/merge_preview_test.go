package cli

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/arbourd/dotfiles/internal/env/envtest"
	"github.com/arbourd/dotfiles/internal/merge"
	"github.com/arbourd/dotfiles/internal/ui"
)

func TestMergePreview(t *testing.T) {
	e := envtest.New(t)
	e.DotDir = t.TempDir()
	for name, data := range map[string]string{
		"config/agents/claude/settings.jsonc": `{/* comment */ "big":9007199254740993,"fraction":1.0,}`,
		"config/agents/claude/config.jsonc":   `{"copyOnSelect":false}`,
		"config/agents/codex/config.toml":     "[tui]\ntheme = 'dark'\n",
	} {
		path := filepath.Join(e.DotDir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	e.Fake.Succeed("claude")
	e.Fake.Succeed("codex")
	if code := Main(context.Background(), e.Env, "", "", []string{"merge", "claude", "codex", "--dry-run"}); code != 0 {
		t.Fatalf("exit %d: %s", code, e.ErrOut)
	}
	var files []struct {
		RepoPath           string `json:"repo_path"`
		LivePath           string `json:"live_path"`
		Repo, Live, Merged json.RawMessage
	}
	if err := json.Unmarshal(e.Out.Bytes(), &files); err != nil {
		t.Fatal(err)
	}
	if len(files) != 3 {
		t.Fatalf("got %d file pairs, want 3", len(files))
	}
	for i, want := range []string{`{"big":9007199254740993,"fraction":1.0}`, `{"copyOnSelect":false}`, `{"tui":{"theme":"dark"}}`} {
		if string(files[i].Repo) != want || string(files[i].Merged) != want || string(files[i].Live) != "{}" {
			t.Errorf("file %d: repo=%s live=%s merged=%s, want repo and merged %s and live {}", i, files[i].Repo, files[i].Live, files[i].Merged, want)
		}
		if !strings.HasPrefix(files[i].RepoPath, e.DotDir+"/") || !strings.HasPrefix(files[i].LivePath, e.Home+"/") {
			t.Errorf("unexpected paths: %s → %s", files[i].RepoPath, files[i].LivePath)
		}
	}
	entries, err := os.ReadDir(e.Home)
	if err != nil || len(entries) != 0 || len(e.Fake.Calls()) != 0 || e.ErrOut.Len() != 0 {
		t.Fatalf("preview side effects: entries=%v err=%v calls=%v stderr=%s", entries, err, e.Fake.Lines(), e.ErrOut)
	}

	if err := os.WriteFile(filepath.Join(e.DotDir, "config/agents/codex/config.toml"), []byte("broken = ["), 0o644); err != nil {
		t.Fatal(err)
	}
	e.Out.Reset()
	if code := Main(context.Background(), e.Env, "", "", []string{"merge", "claude", "codex", "--dry-run"}); code != 1 || e.Out.Len() != 0 || !strings.Contains(e.ErrOut.String(), "decode ") {
		t.Fatalf("exit %d, stdout=%q stderr=%q", code, e.Out, e.ErrOut)
	}
}

func TestMergePreviewRequiresSafeArguments(t *testing.T) {
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"--dry-run"}, "merge --dry-run requires a target"},
	} {
		e := envtest.New(t)
		args := append([]string{"merge"}, tt.args...)
		code := Main(context.Background(), e.Env, "", "", args)
		if code != 1 || !strings.Contains(e.ErrOut.String(), tt.want) || e.Out.Len() != 0 || len(e.Fake.Calls()) != 0 {
			t.Errorf("%v: exit %d, stdout=%q stderr=%q calls=%v", args, code, e.Out, e.ErrOut, e.Fake.Lines())
		}
	}
}

func TestDryRunRejectsTargetWithoutPreview(t *testing.T) {
	e := envtest.New(t)
	r := &recorder{}
	preview := Target{Name: "preview", Preview: func(*ui.UI) ([]merge.FilePreview, error) { return nil, nil }}
	ts := Targets{Merge: append([]Target{preview}, r.targets("merge", "plain")...)}
	code := run(context.Background(), e.Env, "1.2.3", "abc123", ts, []string{"merge", "preview", "plain", "--dry-run"})
	if want := `merge target "plain" does not support --dry-run`; code != 1 || !strings.Contains(e.ErrOut.String(), want) || e.Out.Len() != 0 || len(r.ran) != 0 {
		t.Errorf("exit %d, stdout=%q stderr=%q ran=%v", code, e.Out, e.ErrOut, r.ran)
	}
}
