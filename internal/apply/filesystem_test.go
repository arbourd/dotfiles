package apply

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestTouch(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "parent", "private")
	file := filepath.Join(dir, "file")

	if err := touch(dir+"/", 0o700); err != nil {
		t.Fatal(err)
	}
	requireMode(t, dir, fs.ModeDir|0o700)
	if err := touch(file, 0o600); err != nil {
		t.Fatal(err)
	}
	requireMode(t, file, 0o600)

	if err := os.WriteFile(file, []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(file, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := touch(file, 0o600); err != nil {
		t.Fatal(err)
	}
	requireMode(t, file, 0o600)
	if data, err := os.ReadFile(file); err != nil || string(data) != "secret" {
		t.Fatalf("contents = %q, error = %v", data, err)
	}

	link := filepath.Join(dir, "link")
	if err := os.Symlink(file, link); err != nil {
		t.Fatal(err)
	}
	if err := touch(link, 0o644); err != nil {
		t.Fatal(err)
	}
	requireMode(t, file, 0o600)
}

func TestWriteFileRenameFailure(t *testing.T) {
	dir := t.TempDir()
	dst := filepath.Join(dir, "destination")
	putTestFile(t, filepath.Join(dst, "local"), "keep")
	if err := writeFile(dst, []byte("replacement"), 0o600, 0o755); err == nil {
		t.Fatal("writeFile replaced a nonempty directory")
	}
	if got := readTestFile(t, filepath.Join(dst, "local")); got != "keep" {
		t.Errorf("destination content changed: %q", got)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "destination" {
		t.Errorf("unexpected files after failed rename: %v", entries)
	}
}
