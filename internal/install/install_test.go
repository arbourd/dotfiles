package install

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/arbourd/dotfiles/internal/env"
	"github.com/arbourd/dotfiles/internal/env/envtest"
	"github.com/arbourd/dotfiles/internal/ui"
)

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// serve points url at an httptest server for the test's lifetime.
func serve(t *testing.T, url *string, body string) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(body)) }))
	old := *url
	*url = srv.URL
	t.Cleanup(func() { *url = old; srv.Close() })
}

func newUI(t *testing.T) (*ui.UI, *envtest.Env) {
	t.Helper()
	e := envtest.New(t)
	return ui.New(e.Env, t.TempDir(), false), e
}

func TestRequire(t *testing.T) {
	t.Parallel()
	u, e := newUI(t)
	e.Fake.Succeed("have")
	if err := require(u, "have"); err != nil {
		t.Fatal(err)
	}
	err := require(u, "have", "missing_cmd")
	if err == nil || err.Error() != "'missing_cmd' is required but not installed" {
		t.Fatalf("err = %v", err)
	}
}

func TestBrewBundlesWithoutLockfile(t *testing.T) {
	t.Parallel()
	u, e := newUI(t)
	var got env.Cmd
	e.Fake.Handle("brew", func(c env.Cmd) error { got = c; return nil })

	if err := Brew(t.Context(), u); err != nil {
		t.Fatal(err)
	}
	want := "brew bundle --file " + u.Dir + "/config/homebrew/Brewfile"
	if lines := e.Fake.Lines(); !slices.Equal(lines, []string{want}) {
		t.Fatalf("lines = %q", lines)
	}
	if !slices.Contains(got.Env, "HOMEBREW_BUNDLE_NO_LOCK=1") {
		t.Fatalf("env = %q", got.Env)
	}
	if out := e.Out.String(); !strings.Contains(out, "homebrew installed") || !strings.Contains(out, "homebrew packages") {
		t.Fatalf("out = %q", out)
	}
}

func TestVimFailsBeforeApply(t *testing.T) {
	t.Parallel()
	u, e := newUI(t)
	e.Fake.Succeed("vim")
	err := Vim(t.Context(), u)
	if want := "~/.vim/vimrc not found; run 'dot apply' first"; err == nil || err.Error() != want {
		t.Fatalf("err = %v, want %q", err, want)
	}
}

func TestVimDownloadFailureSkipsVim(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	old := VimPlugURL
	VimPlugURL = srv.URL
	t.Cleanup(func() { VimPlugURL = old; srv.Close() })
	u, e := newUI(t)
	write(t, filepath.Join(e.Home, ".vim", "vimrc"), "")
	e.Fake.Succeed("vim")

	if err := Vim(t.Context(), u); err == nil || !strings.Contains(err.Error(), "404") {
		t.Fatalf("err = %v, want a 404", err)
	}
	if lines := e.Fake.Lines(); len(lines) != 0 {
		t.Fatalf("lines = %q, want none", lines)
	}
	if _, err := os.Stat(filepath.Join(e.Home, ".vim", "autoload", "plug.vim")); !os.IsNotExist(err) {
		t.Fatalf("plug.vim written after a failed download: %v", err)
	}
}

func TestVimOutput(t *testing.T) {
	serve(t, &VimPlugURL, "\" plug")
	for _, tc := range []struct {
		name string
		fail bool
	}{
		{"hidden on success", false},
		{"shown on failure", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u, e := newUI(t)
			write(t, filepath.Join(e.Home, ".vim", "vimrc"), "")
			var stdin []byte
			e.Fake.Handle("vim", func(c env.Cmd) error {
				stdin, _ = io.ReadAll(c.Stdin)
				_, _ = c.Stdout.Write([]byte("vim-output\n"))
				if tc.fail {
					return envtest.ExitError{Name: "vim", Code: 1}
				}
				return nil
			})

			err := Vim(t.Context(), u)
			if (err != nil) != tc.fail {
				t.Fatalf("err = %v", err)
			}
			all := e.Out.String() + e.ErrOut.String()
			if got := strings.Contains(all, "vim-output"); got != tc.fail {
				t.Fatalf("output shown = %v, want %v\n%s", got, tc.fail, all)
			}
			if !tc.fail {
				if string(stdin) != "\n\n" {
					t.Fatalf("stdin = %q", stdin)
				}
				if lines := e.Fake.Lines(); !slices.Equal(lines, []string{"vim +PlugUpdate +PlugClean! +qall"}) {
					t.Fatalf("lines = %q", lines)
				}
			}
			plug, err := os.ReadFile(filepath.Join(e.Home, ".vim", "autoload", "plug.vim"))
			if err != nil || string(plug) != "\" plug" {
				t.Fatalf("plug.vim = %q, %v", plug, err)
			}
		})
	}
}

func TestVimAlsoUpdatesNvim(t *testing.T) {
	serve(t, &VimPlugURL, "\" plug")
	u, e := newUI(t)
	write(t, filepath.Join(e.Home, ".config", "nvim", "init.lua"), "")
	write(t, filepath.Join(e.Home, ".vim", "vimrc"), "")
	e.Fake.Succeed("vim")
	e.Fake.Succeed("nvim")

	if err := Vim(t.Context(), u); err != nil {
		t.Fatal(err)
	}
	want := []string{"vim +PlugUpdate +PlugClean! +qall", "nvim --headless +lua vim.pack.update(nil, {force = true}) +qall"}
	if lines := e.Fake.Lines(); !slices.Equal(lines, want) {
		t.Fatalf("lines = %q", lines)
	}
}

func TestNvimNeedsApply(t *testing.T) {
	serve(t, &VimPlugURL, "\" plug")
	u, e := newUI(t)
	write(t, filepath.Join(e.Home, ".vim", "vimrc"), "")
	e.Fake.Succeed("vim")
	e.Fake.Succeed("nvim")

	err := Vim(t.Context(), u)
	if want := "~/.config/nvim/init.lua not found; run 'dot apply' first"; err == nil || err.Error() != want {
		t.Fatalf("err = %v, want %q", err, want)
	}
}
