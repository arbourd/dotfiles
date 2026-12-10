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
	brewfile := filepath.Join(e.DotDir, "config", "homebrew", "Brewfile")
	if err := os.MkdirAll(filepath.Dir(brewfile), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(brewfile, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	ts := Targets{
		Install: r.targets("install", "brew", "defaults", "fisher", "vim"),
		Merge:   r.targets("merge", "claude", "codex", "rex"),
	}
	return run(context.Background(), e.Env, "1.2.3", ts, args), e
}

func TestStepOrder(t *testing.T) {
	t.Parallel()
	tests := []struct {
		args []string
		want []string
	}{
		{[]string{"install"}, []string{"install brew", "install defaults", "install fisher", "install vim"}},
		{[]string{"merge"}, []string{"merge claude", "merge codex", "merge rex"}},
		{[]string{"install", "vim", "brew"}, []string{"install vim", "install brew"}},
		{[]string{"merge", "rex"}, []string{"merge rex"}},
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

func TestTargetsValidatedBeforeAnyRun(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{
		{"install", "brew", "bogus"},
		{"merge", ""},
		{"merge", "claude", "nope", "codex"},
	} {
		r := &recorder{}
		code, e := runDot(t, r, args...)
		if code != 1 {
			t.Errorf("%q: exit %d, want 1", args, code)
		}
		if len(r.ran) != 0 {
			t.Errorf("%q: ran %v before validating", args, r.ran)
		}
		want := `error: unknown ` + args[0] + ` target: "` + args[len(args)-1] + `"`
		if args[0] == "merge" && len(args) == 4 {
			want = `error: unknown merge target: "nope"`
		}
		if !strings.HasPrefix(e.ErrOut.String(), want+"\n") || !strings.Contains(e.ErrOut.String(), "Targets:") {
			t.Errorf("%q: stderr = %q", args, e.ErrOut)
		}
		if e.Out.Len() != 0 {
			t.Errorf("%q: stdout = %q", args, e.Out)
		}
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
		"no command":      {nil, "error: command required\n"},
		"unknown command": {[]string{"nope"}, `error: unknown command: "nope"` + "\n"},
		"unknown flag":    {[]string{"link", "--bogus"}, "error: unknown flag: --bogus\n"},
		"extra argument":  {[]string{"link", "x"}, `error: link takes no arguments, got "x"` + "\n"},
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

func TestVerboseBeforeOrAfterCommand(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{{"-v", "merge", "rex"}, {"merge", "rex", "--verbose"}} {
		r := &recorder{}
		if code, e := runDot(t, r, args...); code != 0 {
			t.Errorf("%q: exit %d: %s", args, code, e.ErrOut)
		}
		if !slices.Equal(r.ran, []string{"merge rex"}) {
			t.Errorf("%q: ran %v", args, r.ran)
		}
		if !slices.Equal(r.verbose, []bool{true}) {
			t.Errorf("%q: step saw verbose %v, want true", args, r.verbose)
		}
	}
	r := &recorder{}
	runDot(t, r, "merge", "rex")
	if !slices.Equal(r.verbose, []bool{false}) {
		t.Errorf("without -v: step saw verbose %v, want false", r.verbose)
	}
}

func TestMergeLogsHeaderOnlyWithoutTargets(t *testing.T) {
	t.Parallel()
	_, e := runDot(t, &recorder{}, "merge")
	if !strings.Contains(e.Out.String(), "Merging settings") {
		t.Errorf("no header: %q", e.Out)
	}
	_, e = runDot(t, &recorder{}, "merge", "codex")
	if strings.Contains(e.Out.String(), "Merging settings") {
		t.Errorf("header with a target: %q", e.Out)
	}
}

func TestRepoCommandsNeedAClone(t *testing.T) {
	t.Parallel()
	for _, cmd := range []string{"link", "install", "merge", "update", "version"} {
		r := &recorder{}
		e := envtest.New(t)
		e.DotDir = e.Home + "/missing"
		code := run(context.Background(), e.Env, "1.2.3", Targets{Install: r.targets("install", "brew"), Merge: r.targets("merge", "rex")}, []string{cmd})
		if code != 1 || !strings.Contains(e.ErrOut.String(), "run dot init") {
			t.Errorf("%s: exit %d, stderr %q", cmd, code, e.ErrOut)
		}
		if len(r.ran) != 0 {
			t.Errorf("%s: ran %v", cmd, r.ran)
		}
	}
}

// Q1: an interrupted old-style init left a .git-only clone, and link then
// deleted every working link as stale.
func TestRepoCommandsRefuseIncompleteClone(t *testing.T) {
	t.Parallel()
	for _, cmd := range []string{"link", "install", "merge"} {
		r := &recorder{}
		e := envtest.New(t)
		e.DotDir = t.TempDir()
		if err := os.Mkdir(filepath.Join(e.DotDir, ".git"), 0o755); err != nil {
			t.Fatal(err)
		}
		code := run(context.Background(), e.Env, "1.2.3", Targets{Install: r.targets("install", "brew"), Merge: r.targets("merge", "rex")}, []string{cmd})
		if code != 1 || !strings.Contains(e.ErrOut.String(), "incomplete (no Brewfile)") {
			t.Errorf("%s: exit %d, stderr %q", cmd, code, e.ErrOut)
		}
		if len(r.ran) != 0 {
			t.Errorf("%s: ran %v", cmd, r.ran)
		}
	}
}

// Update must accept the root Brewfile so it can apply the new sparse patterns.
func TestLegacyCloneAllowsOnlyUpdateAndVersion(t *testing.T) {
	t.Parallel()
	for cmd, allowed := range map[string]bool{"link": false, "install": false, "merge": false, "update": true, "version": true} {
		r := &recorder{}
		e := envtest.New(t)
		e.Fake.Succeed("git")
		e.DotDir = t.TempDir()
		if err := os.WriteFile(filepath.Join(e.DotDir, "Brewfile"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
		run(context.Background(), e.Env, "1.2.3", Targets{Install: r.targets("install", "brew"), Merge: r.targets("merge", "rex")}, []string{cmd})
		if refused := strings.Contains(e.ErrOut.String(), "incomplete (no Brewfile)"); refused == allowed {
			t.Errorf("%s: refused = %v, want %v; stderr %q", cmd, refused, !allowed, e.ErrOut)
		}
	}
}

// A stat error other than "missing" must surface as is, not tell the user to delete the clone.
func TestRepoCommandsReportUnreadableClone(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	tests := map[string]func(t *testing.T) string{
		// The checkout itself cannot be statted.
		"checkout": func(t *testing.T) string {
			parent := filepath.Join(t.TempDir(), "locked")
			if err := os.Mkdir(parent, 0o755); err != nil {
				t.Fatal(err)
			}
			lock(t, parent)
			return filepath.Join(parent, "dotfiles")
		},
		// The checkout is a directory, but Brewfile cannot be statted: no search permission.
		"Brewfile": func(t *testing.T) string {
			dir := filepath.Join(t.TempDir(), "dotfiles")
			if err := os.Mkdir(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			lock(t, dir)
			return dir
		},
	}
	for name, setup := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := &recorder{}
			e := envtest.New(t)
			e.DotDir = setup(t)
			code := run(context.Background(), e.Env, "1.2.3", Targets{Install: r.targets("install", "brew"), Merge: r.targets("merge", "rex")}, []string{"link"})
			if got := e.ErrOut.String(); code != 1 || !strings.Contains(got, "permission denied") || strings.Contains(got, "remove it") || strings.Contains(got, "run dot init") {
				t.Errorf("exit %d, stderr %q; want the permission error without cleanup advice", code, got)
			}
		})
	}
}

// lock removes all permissions from dir and restores them when the test ends.
func lock(t *testing.T, dir string) {
	t.Helper()
	if err := os.Chmod(dir, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
}

func TestHelpListsTargets(t *testing.T) {
	t.Parallel()
	code, e := runDot(t, &recorder{}, "install", "--help")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	want := "Targets:\n  brew      brew things\n  defaults  defaults things\n  fisher    fisher things\n  vim       vim things\n"
	if !strings.Contains(e.Out.String(), want) {
		t.Errorf("help = %q", e.Out)
	}
}

func TestCompletionOffersUntypedTargets(t *testing.T) {
	t.Parallel()
	code, e := runDot(t, &recorder{}, "__complete", "merge", "codex", "")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, e.ErrOut)
	}
	got := e.Out.String()
	for _, want := range []string{"claude\tclaude things", "rex\trex things"} {
		if !strings.Contains(got, want) {
			t.Errorf("completion missing %q: %q", want, got)
		}
	}
	if strings.Contains(got, "codex\t") {
		t.Errorf("completion offers a typed target: %q", got)
	}
}

// Pins the real install and merge dispatch order from zsh dot.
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
	if got, want := names(d.Install), []string{"brew", "defaults", "fisher", "vim"}; !slices.Equal(got, want) {
		t.Errorf("install targets = %v, want %v", got, want)
	}
	if got, want := names(d.Merge), []string{"claude", "codex", "rex"}; !slices.Equal(got, want) {
		t.Errorf("merge targets = %v, want %v", got, want)
	}
}

// Pins zsh dot's unknown-command behavior with --help.
func TestUnknownCommandWithHelp(t *testing.T) {
	t.Parallel()
	for name, args := range map[string][]string{
		"flag after":  {"bogus", "--help"},
		"help topic":  {"help", "bogus"},
		"empty topic": {"help", ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			code, e := runDot(t, &recorder{}, args...)
			if code != 1 || !strings.HasPrefix(e.ErrOut.String(), "error: unknown command") {
				t.Errorf("exit %d, stderr %q; want exit 1 and an unknown command error", code, e.ErrOut)
			}
		})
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
		want = append(want, target.Name)
	}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("CI install targets = %v, want %v", got, want)
	}
}
