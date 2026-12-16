package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/arbourd/dotfiles"
)

func TestMerge(t *testing.T) {
	const path = "config/sh/.bashrc"
	b, err := dotfiles.FS.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(b)
	hash := hex.EncodeToString(sum[:])
	for _, tt := range []struct {
		name string
		base []string
		want []string
	}{
		{
			name: "new hash goes first",
			base: []string{"older", "earliest", "!"},
			want: []string{hash, "older", "earliest", "!"},
		},
		{
			name: "known hash stays in place",
			base: []string{"older", hash, "!", "earliest"},
			want: []string{"older", hash, "!", "earliest"},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			base, err := json.Marshal(map[string][]string{path: tt.base})
			if err != nil {
				t.Fatal(err)
			}
			out, err := merge(base)
			if err != nil {
				t.Fatal(err)
			}
			var got map[string][]string
			if err := json.Unmarshal(out, &got); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got[path], tt.want) {
				t.Errorf("%s = %v, want %v", path, got[path], tt.want)
			}

			again, err := merge(out)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(again, out) {
				t.Error("merging the output again changed it")
			}
		})
	}
}

func TestReadBase(t *testing.T) {
	repo := t.TempDir()
	t.Chdir(repo)
	t.Setenv("GIT_DIR", filepath.Join(repo, ".git"))
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_AUTHOR_NAME", "Test")
	t.Setenv("GIT_AUTHOR_EMAIL", "test@example.com")
	t.Setenv("GIT_COMMITTER_NAME", "Test")
	t.Setenv("GIT_COMMITTER_EMAIL", "test@example.com")
	runGit := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	runGit("init", "-b", "topic")
	runGit("remote", "add", "upstream", ".")
	if err := os.MkdirAll("internal/history", 0o755); err != nil {
		t.Fatal(err)
	}
	commitHistory := func(history string) {
		t.Helper()
		if err := os.WriteFile("internal/history/hashes.json", []byte(history), 0o644); err != nil {
			t.Fatal(err)
		}
		runGit("add", "internal/history/hashes.json")
		runGit("commit", "-m", "Update history")
	}
	assertBase := func(t *testing.T, want string) {
		t.Helper()
		got, err := readBase()
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Errorf("base history = %s, want %s", got, want)
		}
	}

	const origin = `{"origin":["old"]}`
	commitHistory(origin)
	runGit("update-ref", "refs/remotes/origin/main", "HEAD")
	t.Run("no local main", func(t *testing.T) {
		assertBase(t, origin)
	})

	const upstream = `{"upstream":["new"]}`
	commitHistory(upstream)
	runGit("update-ref", "refs/remotes/upstream/main", "HEAD")
	runGit("branch", "--track", "main", "upstream/main")
	t.Run("topic branch uses main upstream", func(t *testing.T) {
		assertBase(t, upstream)
	})

	t.Run("configured upstream cannot be resolved", func(t *testing.T) {
		t.Setenv("GIT_CONFIG_COUNT", "1")
		t.Setenv("GIT_CONFIG_KEY_0", "branch.main.remote")
		t.Setenv("GIT_CONFIG_VALUE_0", "unknown")
		if _, err := readBase(); err == nil {
			t.Fatal("readBase fell back to origin/main")
		}
	})

	runGit("switch", "main")
	const local = `{"local":["unpushed"]}`
	commitHistory(local)
	t.Run("hook on local main uses upstream", func(t *testing.T) {
		t.Chdir(t.TempDir())
		assertBase(t, upstream)
	})

	runGit("update-ref", "-d", "refs/remotes/upstream/main")
	t.Run("local main requires the upstream ref", func(t *testing.T) {
		if _, err := readBase(); err == nil {
			t.Fatal("readBase succeeded without the upstream ref")
		}
	})
}
