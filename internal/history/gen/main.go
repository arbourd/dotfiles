// Gen appends the SHA-256 hash of every embedded dotfile to hashes.json.
// It never removes a hash, so the file records every version dot shipped.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"os"
	"slices"

	"github.com/arbourd/dotfiles"
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("gen: ")
	if err := run("hashes.json"); err != nil {
		log.Fatal(err)
	}
}

func run(file string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	hashes := map[string][]string{}
	if err := json.Unmarshal(data, &hashes); err != nil {
		return fmt.Errorf("decode %s: %w", file, err)
	}

	err = fs.WalkDir(dotfiles.FS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(dotfiles.FS, path)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(b)
		if hash := hex.EncodeToString(sum[:]); !slices.Contains(hashes[path], hash) {
			hashes[path] = append(hashes[path], hash)
			slices.Sort(hashes[path])
		}
		return nil
	})
	if err != nil {
		return err
	}

	out, err := json.MarshalIndent(hashes, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(file, append(out, '\n'), 0o644)
}
