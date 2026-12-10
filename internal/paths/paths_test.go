package paths

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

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
