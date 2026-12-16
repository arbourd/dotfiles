package install

import (
	"errors"
	"io"
	"path/filepath"
	"slices"
	"testing"

	"github.com/arbourd/dotfiles/internal/env"
	"github.com/arbourd/dotfiles/internal/env/envtest"
	"github.com/arbourd/dotfiles/internal/ui"
)

const rexHeading = "\nRex settings\n\n"

func TestRexSkipsWithoutPreferences(t *testing.T) {
	t.Parallel()
	e := envtest.New(t)
	e.Fake.Fail("defaults", "")
	u := ui.New(e.Env, t.TempDir(), false)
	if err := Rex(t.Context(), u); err != nil {
		t.Fatal(err)
	}
	want := rexHeading + "skipped  rex settings: no preferences yet, launch Rex once and run dot install rex\n"
	if got := e.Out.String(); got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
	if got, want := e.Fake.Lines(), []string{"defaults read com.superlogical.rex"}; !slices.Equal(got, want) {
		t.Errorf("ran %v, want %v", got, want)
	}
}

func TestRexRunsSettingsScript(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	script := filepath.Join(dir, "config", "rex", "defaults.sh")
	tests := []struct {
		name    string
		fail    bool
		wantOut string
	}{
		{"script succeeds", false, "ok       rex settings\n"},
		{"script fails", true, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			e := envtest.New(t)
			e.Fake.Succeed("defaults")
			e.Fake.Handle("sh", func(c env.Cmd) error {
				_, _ = io.WriteString(c.Stdout, "ran\n")
				if tt.fail {
					return errors.New("exit status 1")
				}
				return nil
			})
			u := ui.New(e.Env, dir, false)
			err := Rex(t.Context(), u)
			if (err != nil) != tt.fail {
				t.Fatalf("err = %v, fail = %v", err, tt.fail)
			}
			if got := e.Out.String(); got != rexHeading+"ran\n"+tt.wantOut {
				t.Errorf("output = %q", got)
			}
			if got := e.Fake.Lines(); len(got) != 2 || got[0] != "defaults read com.superlogical.rex" || got[1] != "sh "+script {
				t.Errorf("ran %v, want defaults read then sh %s", got, script)
			}
		})
	}
}
