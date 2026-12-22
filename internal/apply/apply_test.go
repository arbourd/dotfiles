package apply

import (
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/arbourd/dotfiles"
	"github.com/arbourd/dotfiles/internal/env/envtest"
	"github.com/arbourd/dotfiles/internal/ui"
)

func emptyHome(t testing.TB) (*envtest.Env, *ui.UI) {
	t.Helper()
	e := envtest.New(t)
	dir := t.TempDir()
	if err := os.CopyFS(dir, dotfiles.FS); err != nil {
		t.Fatal(err)
	}
	return e, ui.New(e.Env, dir, false)
}

func putTestFile(t *testing.T, path, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readTestFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func requireMode(t *testing.T, path string, want os.FileMode) {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode(); got != want {
		t.Fatalf("%s: mode = %v, want %v", path, got, want)
	}
}

func appliedHome(t *testing.T) (*envtest.Env, *ui.UI) {
	t.Helper()
	e, u := emptyHome(t)
	if err := Apply(u, false); err != nil {
		t.Fatal(err)
	}
	return e, u
}

func TestConflictReasons(t *testing.T) {
	e, u := appliedHome(t)
	for _, name := range []string{".bash_profile", ".bashrc", ".config/fish/config.fish"} {
		if err := os.Remove(filepath.Join(e.Home, name)); err != nil {
			t.Fatal(err)
		}
	}
	target := filepath.Join(e.Home, "local-profile")
	if err := os.Symlink(target, filepath.Join(e.Home, ".bash_profile")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(e.Home, ".bashrc"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("x\nupdated ~/.zshrc", filepath.Join(e.Home, ".config/fish/config.fish")); err != nil {
		t.Fatal(err)
	}
	zsh := filepath.Join(e.Home, ".zshrc")
	data, err := os.ReadFile(zsh)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(zsh, append(data, []byte("# my edit\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	const wantError = "4 conflicts. Review with 'dot diff' or overwrite with 'dot apply --force'"
	for _, tt := range []struct {
		name string
		tty  bool
		want string
	}{
		{
			name: "plain",
			want: "\nApplying dotfiles\n\n" +
				"conflict ~/.bash_profile             symlink to ~/local-profile\n" +
				"conflict ~/.bashrc                   directory\n" +
				"conflict ~/.zshrc                    modified, +1 -0\n" +
				"conflict ~/.config/fish/config.fish  symlink to x\\nupdated ~/.zshrc\n",
		},
		{
			name: "terminal",
			tty:  true,
			want: "\n\x1b[1;38;5;67m▍ Applying dotfiles\x1b[0m\n\n" +
				"\x1b[38;5;167m✗\x1b[0m conflict \x1b[38;5;244m~/.bash_profile             symlink to ~/local-profile\x1b[0m\n" +
				"\x1b[38;5;167m✗\x1b[0m conflict \x1b[38;5;244m~/.bashrc                   directory\x1b[0m\n" +
				"\x1b[38;5;167m✗\x1b[0m conflict \x1b[38;5;244m~/.zshrc                    modified, +1 -0\x1b[0m\n" +
				"\x1b[38;5;167m✗\x1b[0m conflict \x1b[38;5;244m~/.config/fish/config.fish  symlink to x\\nupdated ~/.zshrc\x1b[0m\n",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			e.StdoutTTY = tt.tty
			e.Out.Reset()
			if err := Apply(u, false); err == nil || err.Error() != wantError {
				t.Fatalf("Apply() = %v, want %q", err, wantError)
			}
			if got := e.Out.String(); got != tt.want {
				t.Errorf("Apply() = %q, want %q", got, tt.want)
			}
		})
	}
	e.StdoutTTY = false

	reasons := map[string]string{
		".bash_profile":            `symlink to ~/local-profile`,
		".bashrc":                  "directory",
		".zshrc":                   "modified",
		".config/fish/config.fish": `symlink to x\nupdated ~/.zshrc`,
	}
	t.Run("diff", func(t *testing.T) {
		e.Out.Reset()
		if err := Diff(u); err != nil {
			t.Fatal(err)
		}
		for path, reason := range reasons {
			want := "Conflict: " + path + " (" + reason
			if !strings.Contains(e.Out.String(), want) {
				t.Errorf("Diff() omitted %q", want)
			}
			if strings.HasPrefix(reason, "symlink to ") && !strings.Contains(e.Out.String(), "-"+reason+"\n") {
				t.Errorf("Diff() omitted body %q", "-"+reason)
			}
		}
	})
	t.Run("json", func(t *testing.T) {
		e.Out.Reset()
		if err := DiffJSON(u); err != nil {
			t.Fatal(err)
		}
		var entries []entry
		if err := json.Unmarshal(e.Out.Bytes(), &entries); err != nil {
			t.Fatal(err)
		}
		got := make(map[string]string)
		for _, entry := range entries {
			if hasCounts := entry.Added != nil || entry.Removed != nil; hasCounts != (entry.Reason == "modified") {
				t.Errorf("%s: reason %q, has counts = %t", entry.Dst, entry.Reason, hasCounts)
			}
			if entry.Action == "conflict" {
				got[entry.Dst] = entry.Reason
				if reason := reasons[entry.Dst]; strings.HasPrefix(reason, "symlink to ") && !strings.Contains(entry.Diff, "-"+reason+"\n") {
					t.Errorf("DiffJSON() omitted body %q", "-"+reason)
				}
			}
		}
		if !maps.Equal(got, reasons) {
			t.Errorf("DiffJSON() conflicts = %v, want %v", got, reasons)
		}
	})
}

func TestApplyConflictSourceLink(t *testing.T) {
	e, u := appliedHome(t)
	dst := filepath.Join(e.Home, ".bashrc")
	if err := os.Remove(dst); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(u.Dir, "config/sh/.bashrc")
	if err := os.Symlink(target, dst); err != nil {
		t.Fatal(err)
	}
	e.Out.Reset()
	if err := Apply(u, false); err == nil {
		t.Fatal("Apply() succeeded with a conflict")
	}
	want := "conflict ~/.bashrc  symlink to " + target + "\n"
	if !strings.Contains(e.Out.String(), want) {
		t.Errorf("Apply() omitted %q: %q", want, e.Out.String())
	}
}

func TestApplyPluginNoticeWithConflict(t *testing.T) {
	e, u := appliedHome(t)
	putTestFile(t, filepath.Join(e.Home, ".claude/settings.json"), `{"enabledPlugins":{"old@m":true}}`)
	putTestFile(t, filepath.Join(e.Home, ".zshrc"), "local edit\n")
	e.Out.Reset()
	const wantError = "1 conflict. Review with 'dot diff' or overwrite with 'dot apply --force'"
	if err := Apply(u, false); err == nil || err.Error() != wantError {
		t.Fatalf("Apply() = %v, want %q", err, wantError)
	}
	const notice = "warn     Claude plugins changed. Run 'claude plugin marketplace update'.\n"
	out := e.Out.String()
	if !strings.Contains(out, "conflict ~/.zshrc") || !strings.HasSuffix(out, notice) {
		t.Errorf("Apply() omitted the conflict or final plugin notice:\n%s", out)
	}
}

func TestApplyMissingSource(t *testing.T) {
	e, u := emptyHome(t)
	if err := os.Remove(filepath.Join(u.Dir, "config/sh/.zshrc")); err != nil {
		t.Fatal(err)
	}
	if err := Apply(u, false); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Apply() = %v, want missing source error", err)
	}
	entries, err := os.ReadDir(e.Home)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("home changed before planning completed: %v", entries)
	}
	if got := e.Out.String(); got != "" {
		t.Errorf("unexpected apply output: %q", got)
	}
}
