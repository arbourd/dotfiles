// Package history identifies file contents that dot shipped.
package history

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"maps"
	"slices"
)

//go:generate go run ./gen

//go:embed hashes.json
var raw []byte

var byPath map[string][]string

func init() {
	if err := json.Unmarshal(raw, &byPath); err != nil {
		panic(err)
	}
}

// Known reports whether sum matches a recorded hash for the repository path.
func Known(path string, sum [sha256.Size]byte) bool {
	return slices.Contains(byPath[path], hex.EncodeToString(sum[:]))
}

// Paths returns the recorded repository paths in sorted order.
func Paths() []string {
	return slices.Sorted(maps.Keys(byPath))
}
