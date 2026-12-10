package paths

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/arbourd/dotfiles/internal/env/envtest"
	"github.com/arbourd/dotfiles/internal/ui"
)

func newUI(t *testing.T) (*ui.UI, *envtest.Env) {
	t.Helper()
	e := envtest.New(t)
	return ui.New(e.Env, "", false), e
}

func mustSymlink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
}

func TestDotfilesPath(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name         string
		dotDir, xdg  string
		want, wantDf string // relative to home, except absolute DOT_DIR values
	}{
		{name: "default", want: ".local/share/dotfiles", wantDf: ".local/share/dotfiles"},
		{name: "xdg", xdg: "/xdg/data", want: "/xdg/data/dotfiles", wantDf: "/xdg/data/dotfiles"},
		{name: "dot dir wins", dotDir: "/dev/dotfiles", xdg: "/xdg/data", want: "/dev/dotfiles", wantDf: "/xdg/data/dotfiles"},
		{name: "cleaned", dotDir: "/dev/x/../dotfiles/", want: "/dev/dotfiles", wantDf: ".local/share/dotfiles"},
		{name: "spaces", dotDir: "/path with spaces/dotfiles", want: "/path with spaces/dotfiles", wantDf: ".local/share/dotfiles"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			e := envtest.New(t)
			e.DotDir, e.XDGDataHome = tt.dotDir, tt.xdg
			resolve := func(p string) string {
				if filepath.IsAbs(p) {
					return p
				}
				return filepath.Join(e.Home, p)
			}
			if got, want := DotfilesPath(e.Env), resolve(tt.want); got != want {
				t.Errorf("DotfilesPath = %q, want %q", got, want)
			}
			if got, want := DefaultPath(e.Env), resolve(tt.wantDf); got != want {
				t.Errorf("DefaultPath = %q, want %q", got, want)
			}
		})
	}
}

func TestWarnLocation(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		// setup returns DOT_DIR for an env whose default path is <home>/.local/share/dotfiles.
		setup func(t *testing.T, home string) string
		warn  bool
	}{
		{"unset", func(*testing.T, string) string { return "" }, false},
		{"equal to default", func(_ *testing.T, h string) string { return filepath.Join(h, ".local/share/dotfiles") }, false},
		{"other checkout", func(_ *testing.T, h string) string { return filepath.Join(h, "src/dotfiles") }, true},
		{"symlink to default", func(t *testing.T, h string) string {
			def := filepath.Join(h, ".local/share/dotfiles")
			if err := os.MkdirAll(def, 0o755); err != nil {
				t.Fatal(err)
			}
			link := filepath.Join(h, "alias")
			mustSymlink(t, def, link)
			return link
		}, false},
		{"existing other dir", func(t *testing.T, h string) string {
			if err := os.MkdirAll(filepath.Join(h, ".local/share/dotfiles"), 0o755); err != nil {
				t.Fatal(err)
			}
			other := filepath.Join(h, "other")
			if err := os.Mkdir(other, 0o755); err != nil {
				t.Fatal(err)
			}
			return other
		}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			u, e := newUI(t)
			e.DotDir = tt.setup(t, e.Home)
			WarnLocation(u, e.Env)
			got := e.Out.String()
			if !tt.warn {
				if got != "" {
					t.Fatalf("unexpected output %q", got)
				}
				return
			}
			want := u.Tilde("running from " + DotfilesPath(e.Env) + ", not " + DefaultPath(e.Env))
			if !strings.HasPrefix(got, "warn") || !strings.Contains(got, want) {
				t.Fatalf("output %q, want warn with %q", got, want)
			}
		})
	}
}

func TestEnsure(t *testing.T) {
	t.Parallel()
	t.Run("creates parents and file", func(t *testing.T) {
		t.Parallel()
		p := filepath.Join(t.TempDir(), "a b", "c", "file")
		if err := Ensure(p, 0); err != nil {
			t.Fatal(err)
		}
		if fi, err := os.Stat(p); err != nil || !fi.Mode().IsRegular() {
			t.Fatalf("want regular file, got %v, %v", fi, err)
		}
	})
	t.Run("trailing slash makes a directory", func(t *testing.T) {
		t.Parallel()
		p := filepath.Join(t.TempDir(), "x", "dir")
		if err := Ensure(p+"/", 0o700); err != nil {
			t.Fatal(err)
		}
		fi, err := os.Stat(p)
		if err != nil || !fi.IsDir() || fi.Mode().Perm() != 0o700 {
			t.Fatalf("want 0700 dir, got %v, %v", fi, err)
		}
	})
	t.Run("does not chmod through a symlink", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		dirTarget, fileTarget := filepath.Join(root, "dir-target"), filepath.Join(root, "file-target")
		if err := os.Mkdir(dirTarget, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fileTarget, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		dirLink, fileLink := filepath.Join(root, "dir-link"), filepath.Join(root, "file-link")
		for link, target := range map[string]string{dirLink: dirTarget, fileLink: fileTarget} {
			if err := os.Symlink(target, link); err != nil {
				t.Fatal(err)
			}
		}
		if err := Ensure(dirLink+"/", 0o700); err != nil {
			t.Fatal(err)
		}
		if err := Ensure(fileLink, 0o600); err != nil {
			t.Fatal(err)
		}
		for path, want := range map[string]fs.FileMode{dirTarget: 0o755, fileTarget: 0o644} {
			if fi, err := os.Stat(path); err != nil || fi.Mode().Perm() != want {
				t.Errorf("%s: mode %v, %v; want %v", path, fi.Mode().Perm(), err, want)
			}
		}
	})
	t.Run("leaves existing files untouched", func(t *testing.T) {
		t.Parallel()
		p := filepath.Join(t.TempDir(), "cfg", "private")
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("secret\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := Ensure(p, 0); err != nil {
			t.Fatal(err)
		}
		if b, _ := os.ReadFile(p); string(b) != "secret\n" {
			t.Fatalf("contents = %q", b)
		}
		if err := Ensure(p, 0o600); err != nil {
			t.Fatal(err)
		}
		fi, _ := os.Stat(p)
		if b, _ := os.ReadFile(p); string(b) != "secret\n" || fi.Mode().Perm() != 0o600 {
			t.Fatalf("contents = %q, mode = %v", b, fi.Mode().Perm())
		}
	})
}
