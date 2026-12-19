package cli

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/arbourd/dotfiles/internal/env/envtest"
	"github.com/arbourd/dotfiles/internal/ui"
)

type recorder struct {
	mu      sync.Mutex
	ran     []string
	verbose []bool // u.Verbose seen by each step
	fail    string // the step that fails, as "cmd name"
}

func (r *recorder) targets(cmd string, ns ...string) []Target {
	var ts []Target
	for _, n := range ns {
		ts = append(ts, Target{Name: n, Desc: n + " things", Run: func(_ context.Context, u *ui.UI) error {
			r.mu.Lock()
			defer r.mu.Unlock()
			r.ran = append(r.ran, cmd+" "+n)
			r.verbose = append(r.verbose, u.Verbose)
			if r.fail == cmd+" "+n {
				return errors.New(n + " failed")
			}
			return nil
		}})
	}
	return ts
}

func runDot(t *testing.T, r *recorder, args ...string) (int, *envtest.Env) {
	t.Helper()
	e := envtest.New(t)
	e.DotDir = t.TempDir()
	ts := Targets{
		Install: r.targets("install", "brew", "defaults", "fisher", "plugins", "rex", "vim"),
	}
	return run(context.Background(), e.Env, "1.2.3", "abc123", ts, args), e
}

func TestStepOrder(t *testing.T) {
	t.Parallel()
	tests := []struct {
		args []string
		want []string
	}{
		{[]string{"install"}, []string{"install brew", "install defaults", "install fisher", "install plugins", "install rex", "install vim"}},
		{[]string{"install", "vim", "brew"}, []string{"install vim", "install brew"}},
	}
	for _, tt := range tests {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			t.Parallel()
			r := &recorder{}
			if code, e := runDot(t, r, tt.args...); code != 0 {
				t.Fatalf("exit %d: %s", code, e.ErrOut)
			}
			if !slices.Equal(r.ran, tt.want) {
				t.Errorf("ran %v, want %v", r.ran, tt.want)
			}
		})
	}
}

func TestInstallPlugins(t *testing.T) {
	t.Parallel()
	e := envtest.New(t)
	e.DotDir = t.TempDir()
	e.Fake.Succeed("claude")
	e.Fake.Succeed("codex")
	if code := run(t.Context(), e.Env, "1.2.3", "abc123", DefaultTargets(), []string{"install", "plugins"}); code != 0 {
		t.Fatalf("exit %d: %s", code, e.ErrOut)
	}
	want := []string{"claude plugin marketplace update", "codex plugin marketplace upgrade"}
	if got := e.Fake.Lines(); !slices.Equal(got, want) {
		t.Errorf("calls = %v, want %v", got, want)
	}
}

func TestTargetsValidatedBeforeAnyRun(t *testing.T) {
	t.Parallel()
	args := []string{"install", "brew", "nope", "vim"}
	r := &recorder{}
	code, e := runDot(t, r, args...)
	if code != 1 {
		t.Errorf("%q: exit %d, want 1", args, code)
	}
	if len(r.ran) != 0 {
		t.Errorf("%q: ran %v before validating", args, r.ran)
	}
	want := `error: unknown install target: "nope"`
	if !strings.HasPrefix(e.ErrOut.String(), want+"\n") || !strings.Contains(e.ErrOut.String(), "Targets:") {
		t.Errorf("%q: stderr = %q", args, e.ErrOut)
	}
	if e.Out.Len() != 0 {
		t.Errorf("%q: stdout = %q", args, e.Out)
	}
}

func TestStepFailureStopsAndExits1(t *testing.T) {
	t.Parallel()
	r := &recorder{fail: "install defaults"}
	code, e := runDot(t, r, "install")
	if code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	if want := []string{"install brew", "install defaults"}; !slices.Equal(r.ran, want) {
		t.Errorf("ran %v, want %v", r.ran, want)
	}
	if got := e.ErrOut.String(); got != "error: defaults failed\n" {
		t.Errorf("stderr = %q", got)
	}
}

func TestUsageErrors(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		args []string
		want string
	}{
		"no command":                 {nil, "error: command required\n"},
		"removed merge command":      {[]string{"merge"}, `error: unknown command: "merge"` + "\n"},
		"unknown command":            {[]string{"nope"}, `error: unknown command: "nope"` + "\n"},
		"unknown flag":               {[]string{"apply", "--bogus"}, "error: unknown flag: --bogus\n"},
		"extra argument":             {[]string{"apply", "x"}, `error: apply takes no arguments, got "x"` + "\n"},
		"flag after unknown command": {[]string{"bogus", "--help"}, `error: unknown command: "bogus"` + "\n"},
		"unknown help topic":         {[]string{"help", "bogus"}, `error: unknown command: "bogus"` + "\n"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			code, e := runDot(t, &recorder{}, tt.args...)
			if code != 1 {
				t.Errorf("exit %d, want 1", code)
			}
			if got := e.ErrOut.String(); !strings.HasPrefix(got, tt.want) || !strings.Contains(got, "Usage:") {
				t.Errorf("stderr = %q", got)
			}
		})
	}
}

func TestVerboseFlag(t *testing.T) {
	t.Parallel()
	args := []string{"-v", "install", "rex"}
	r := &recorder{}
	if code, e := runDot(t, r, args...); code != 0 {
		t.Errorf("%q: exit %d: %s", args, code, e.ErrOut)
	}
	if !slices.Equal(r.ran, []string{"install rex"}) {
		t.Errorf("%q: ran %v", args, r.ran)
	}
	if !slices.Equal(r.verbose, []bool{true}) {
		t.Errorf("%q: step saw verbose %v, want true", args, r.verbose)
	}
	r = &recorder{}
	runDot(t, r, "install", "rex")
	if !slices.Equal(r.verbose, []bool{false}) {
		t.Errorf("without -v: step saw verbose %v, want false", r.verbose)
	}
}

func TestSourceCommandsReportMissingDotDir(t *testing.T) {
	t.Parallel()
	for _, cmd := range []string{"apply", "diff", "install"} {
		r := &recorder{}
		e := envtest.New(t)
		e.DotDir = e.Home + "/missing"
		code := run(context.Background(), e.Env, "1.2.3", "abc123", Targets{Install: r.targets("install", "brew")}, []string{cmd})
		if code != 1 || !strings.Contains(e.ErrOut.String(), "DOT_DIR "+e.DotDir+" not found") {
			t.Errorf("%s: exit %d, stderr %q", cmd, code, e.ErrOut)
		}
		if len(r.ran) != 0 {
			t.Errorf("%s: ran %v", cmd, r.ran)
		}
	}
}

func TestHelpListsTargets(t *testing.T) {
	t.Parallel()
	code, e := runDot(t, &recorder{}, "install", "--help")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	want := "Targets:\n  brew      brew things\n  defaults  defaults things\n  fisher    fisher things\n  plugins   plugins things\n  rex       rex things\n  vim       vim things\n"
	if !strings.Contains(e.Out.String(), want) {
		t.Errorf("help = %q", e.Out)
	}
}

func TestCompletionOffersUntypedTargets(t *testing.T) {
	t.Parallel()
	code, e := runDot(t, &recorder{}, "__complete", "install", "vim", "")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, e.ErrOut)
	}
	got := e.Out.String()
	if want := "brew\tbrew things"; !strings.Contains(got, want) {
		t.Errorf("completion missing %q: %q", want, got)
	}
	if strings.Contains(got, "vim\t") {
		t.Errorf("completion offers a typed target: %q", got)
	}
}

// Pins the default install dispatch order.
func TestDefaultTargetsOrder(t *testing.T) {
	t.Parallel()
	names := func(ts []Target) []string {
		var out []string
		for _, t := range ts {
			out = append(out, t.Name)
		}
		return out
	}
	d := DefaultTargets()
	if got, want := names(d.Install), []string{"brew", "defaults", "fisher", "plugins", "rex", "vim"}; !slices.Equal(got, want) {
		t.Errorf("install targets = %v, want %v", got, want)
	}
}

func TestCIInstallTargetsMatchDefaults(t *testing.T) {
	t.Parallel()
	workflow, err := os.ReadFile(filepath.Join("..", "..", ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}

	var got []string
	for line := range strings.SplitSeq(string(workflow), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		if _, args, ok := strings.Cut(line, "bin/dot install "); ok {
			got = append(got, strings.Fields(args)...)
		}
	}
	slices.Sort(got)
	got = slices.Compact(got)

	var want []string
	for _, target := range DefaultTargets().Install {
		// Marketplace commands use fake tools so CI does not update real marketplaces.
		if target.Name != "plugins" {
			want = append(want, target.Name)
		}
	}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("CI install targets = %v, want %v", got, want)
	}
}
