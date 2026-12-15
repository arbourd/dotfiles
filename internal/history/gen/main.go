// Gen adds current embedded file hashes to hashes.json.
// Apply uses older hashes to recognize files from earlier releases.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/arbourd/dotfiles"
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("gen: ")

	base, err := readBase()
	if err != nil {
		log.Fatal(err)
	}
	out, err := merge(base)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("hashes.json", out, 0o644); err != nil {
		log.Fatal(err)
	}
}

func readBase() ([]byte, error) {
	// Exclude main/* because Git treats refs/heads/main as a prefix.
	mainRef, err := git("for-each-ref",
		"--format=%(upstream)",
		"--exclude=refs/heads/main/*",
		"refs/heads/main",
	)
	if err != nil {
		return nil, fmt.Errorf("find main's history ref: %w", err)
	}
	ref := strings.TrimSpace(string(mainRef))
	if ref == "" {
		_, err := git("config", "--get", "branch.main.merge")
		if err == nil {
			return nil, fmt.Errorf("cannot resolve the configured upstream of main")
		}
		if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 {
			return nil, fmt.Errorf("read main's tracking configuration: %w", err)
		}
		ref = "refs/remotes/origin/main"
	}
	base, err := git("cat-file", "blob", ref+":internal/history/hashes.json")
	if err != nil {
		return nil, fmt.Errorf("read history from %s: %w", ref, err)
	}
	return base, nil
}

func git(args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Stderr = os.Stderr
	return cmd.Output()
}

func merge(base []byte) ([]byte, error) {
	hashes := map[string][]string{}
	if err := json.Unmarshal(base, &hashes); err != nil {
		return nil, fmt.Errorf("decode base hashes: %w", err)
	}

	err := fs.WalkDir(dotfiles.FS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(dotfiles.FS, path)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(b)
		hash := hex.EncodeToString(sum[:])
		if !slices.Contains(hashes[path], hash) {
			hashes[path] = slices.Insert(hashes[path], 0, hash)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	out, err := json.MarshalIndent(hashes, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}
