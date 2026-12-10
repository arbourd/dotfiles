package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

var bin string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "dot-test-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	bin = filepath.Join(dir, "dot")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "build dot: %v\n%s", err, out)
		os.Exit(1)
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

var readOnce sync.Once

// readSources reads every source file the binary is built from. Go's test cache keys on files
// read while tests run (not in TestMain), so this stops it replaying "ok" after a code change.
func readSources(root string) error {
	for _, name := range []string{"go.mod", "go.sum"} {
		if _, err := os.ReadFile(filepath.Join(root, name)); err != nil {
			return err
		}
	}
	for _, sub := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join(root, sub), func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			_, err = os.ReadFile(p)
			return err
		})
		if err != nil {
			return err
		}
	}
	return nil
}

type result struct {
	code           int
	stdout, stderr string
}

func dot(t *testing.T, env []string, args ...string) result {
	t.Helper()
	// Reads during tests include sources in Go's test cache key.
	readOnce.Do(func() {
		if err := readSources("../.."); err != nil {
			t.Fatal(err)
		}
	})
	home := t.TempDir()
	cmd := exec.Command(bin, args...)
	cmd.Env = append([]string{"HOME=" + home, "PATH=" + os.Getenv("PATH")}, env...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	code := 0
	if ee, ok := errors.AsType[*exec.ExitError](err); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return result{code, stdout.String(), stderr.String()}
}

func TestErrorsGoToStderrWithExit1(t *testing.T) {
	t.Parallel()
	tests := map[string][]string{
		"no command":      nil,
		"unknown command": {"nope"},
		"unknown target":  {"install", "bogus"},
		"empty target":    {"merge", ""},
		"missing clone":   {"update"},
	}
	for name, args := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := dot(t, nil, args...)
			if r.code != 1 {
				t.Errorf("exit %d, want 1", r.code)
			}
			if r.stdout != "" {
				t.Errorf("stdout = %q", r.stdout)
			}
			if !strings.HasPrefix(r.stderr, "error: ") {
				t.Errorf("stderr = %q", r.stderr)
			}
			if name == "missing clone" && (!strings.HasPrefix(r.stderr, "error: dotfiles not found at ") ||
				!strings.HasSuffix(r.stderr, "/.local/share/dotfiles; run dot init\n")) {
				t.Errorf("missing clone diagnostic = %q", r.stderr)
			}
		})
	}
}

func TestHelpExits0OnStdout(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{{"--help"}, {"-h"}, {"help"}, {"install", "--help"}, {"help", "merge"}} {
		r := dot(t, nil, args...)
		if r.code != 0 || r.stderr != "" || !strings.Contains(r.stdout, "Usage:") {
			t.Errorf("%q: exit %d, stdout %q, stderr %q", args, r.code, r.stdout, r.stderr)
		}
	}
}

func TestCompletionScripts(t *testing.T) {
	t.Parallel()
	for _, shell := range []string{"fish", "bash", "zsh"} {
		r := dot(t, nil, "completion", shell)
		if r.code != 0 || !strings.Contains(r.stdout, "dot") {
			t.Errorf("%s: exit %d, stderr %q", shell, r.code, r.stderr)
		}
	}
	r := dot(t, nil, "__complete", "install", "")
	for _, target := range []string{"brew", "defaults", "fisher", "vim"} {
		if !strings.Contains(r.stdout, target+"\t") {
			t.Errorf("install completion missing %s: %q", target, r.stdout)
		}
	}
}

func TestVersionFromRepo(t *testing.T) {
	t.Parallel()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(wd, "..", "..")
	sha, err := exec.Command("git", "-C", root, "rev-parse", "--short", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	r := dot(t, []string{"DOT_DIR=" + root}, "version")
	if want := "dot dev (" + strings.TrimSpace(string(sha)) + ")\n"; r.code != 0 || r.stdout != want {
		t.Errorf("exit %d, stdout %q, want %q, stderr %q", r.code, r.stdout, want, r.stderr)
	}
}
