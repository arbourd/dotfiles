package merge

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"maps"

	"github.com/tailscale/hujson"
	_ "modernc.org/sqlite" // registers the pure-Go "sqlite" driver
)

// parseError reports JSONC that could not be parsed.
type parseError struct{ err error }

func (e *parseError) Error() string { return "parse JSONC: " + e.err.Error() }
func (e *parseError) Unwrap() error { return e.err }

// parseJSONC decodes JSONC (comments, trailing commas). Blank input is {}.
// Numbers stay json.Number so large integers and 1.0 survive a round trip.
func parseJSONC(b []byte) (any, error) {
	if len(bytes.TrimSpace(b)) == 0 {
		return map[string]any{}, nil
	}
	// Standardize rewrites its input in place, so give it a copy.
	std, err := hujson.Standardize(bytes.Clone(b))
	if err != nil {
		return nil, &parseError{err}
	}
	dec := json.NewDecoder(bytes.NewReader(std))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, &parseError{err}
	}
	return v, nil
}

// mergePatch applies patch to target as an RFC 7396 merge patch.
// A non-object patch replaces target, a non-object target counts as {},
// and a null patch value deletes its key.
func mergePatch(target, patch any) any {
	p, ok := patch.(map[string]any)
	if !ok {
		return patch
	}
	t, _ := target.(map[string]any)
	out := make(map[string]any, len(t))
	maps.Copy(out, t)
	for k, v := range p {
		if v == nil {
			delete(out, k)
			continue
		}
		out[k] = mergePatch(out[k], v)
	}
	return out
}

// marshal encodes v without HTML escaping; indent "" is compact. No trailing newline.
func marshal(v any, indent string) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", indent)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

func openDB(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	return db, nil
}
