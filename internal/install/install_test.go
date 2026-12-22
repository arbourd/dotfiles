package install

import (
	"slices"
	"strings"
	"testing"

	"github.com/arbourd/dotfiles/internal/env"
	"github.com/arbourd/dotfiles/internal/env/envtest"
	"github.com/arbourd/dotfiles/internal/ui"
)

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
