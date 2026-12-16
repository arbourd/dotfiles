package cli

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/arbourd/dotfiles"
	"github.com/arbourd/dotfiles/internal/env/envtest"
)

func TestDiffJSON(t *testing.T) {
	e := envtest.New(t)
	e.DotDir = t.TempDir()
	if err := os.CopyFS(e.DotDir, dotfiles.FS); err != nil {
		t.Fatal(err)
	}
	if code := Main(context.Background(), e.Env, "", "", []string{"apply"}); code != 0 {
		t.Fatalf("apply: exit %d: %s", code, e.ErrOut)
	}
	if err := os.Remove(filepath.Join(e.Home, ".bashrc")); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(e.Home, ".zshrc"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(e.Home, ".bash_profile"), []byte("local edit\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	e.Out.Reset()
	e.ErrOut.Reset()
	if code := Main(context.Background(), e.Env, "", "", []string{"diff", "--json"}); code != 0 {
		t.Fatalf("diff --json: exit %d: %s", code, e.ErrOut)
	}
	if e.ErrOut.Len() != 0 {
		t.Errorf("diff --json wrote to stderr: %s", e.ErrOut)
	}
	var entries []struct{ Kind, Action, Src, Dst, Diff string }
	if err := json.Unmarshal(e.Out.Bytes(), &entries); err != nil {
		t.Fatalf("diff --json: %v:\n%s", err, e.Out)
	}
	actions := map[string]string{}
	for _, entry := range entries {
		if entry.Kind != "copy" || entry.Src == "" {
			t.Errorf("%s: kind %q, src %q", entry.Dst, entry.Kind, entry.Src)
		}
		actions[entry.Dst] = entry.Action
	}
	for dst, want := range map[string]string{".config/git/config": "keep", ".bashrc": "create", ".zshrc": "update", ".bash_profile": "conflict"} {
		if actions[dst] != want {
			t.Errorf("%s: action %q, want %q", dst, actions[dst], want)
		}
	}
	if _, err := os.Stat(filepath.Join(e.Home, ".bashrc")); err == nil {
		t.Error("diff --json wrote .bashrc")
	}
}

func TestDiffJSONPlanError(t *testing.T) {
	t.Parallel()
	e := envtest.New(t)
	e.DotDir = t.TempDir()
	if err := os.CopyFS(e.DotDir, dotfiles.FS); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(e.DotDir, "config", "sh", ".bashrc")
	if err := os.Remove(src); err != nil {
		t.Fatal(err)
	}

	code := Main(context.Background(), e.Env, "", "", []string{"diff", "--json"})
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
