package merge

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pelletier/go-toml/v2"
)

func TestMergeModel(t *testing.T) {
	t.Parallel()
	model, enabled := modelPath(t)
	if !enabled {
		t.Skip("set MERGE_MODEL to compare Go merges with Lean")
	}

	tests := []struct {
		name       string
		live, repo string
		usesNull   bool
	}{
		{
			name: "nested mappings and lists",
			live: `{"profiles":{"dev":{},"work":{"description":"old","includes":["dev"],"agents":["a","b"]}}}`,
			repo: `{"profiles":{"work":{"description":"new","agents":["review"]}}}`,
		},
		{
			name: "empty mapping",
			live: `{"profiles":{"dev":{}}}`,
			repo: `{"profiles":{}}`,
		},
		{
			name:     "nested deletions",
			usesNull: true,
			live:     `{"profiles":{"dev":{},"work":{"description":"old","includes":["dev"]}},"active_profiles":["dev"]}`,
			repo:     `{"profiles":{"dev":null,"work":{"description":null}},"active_profiles":null}`,
		},
	}
	for _, tt := range tests {
		t.Run("json/"+tt.name, func(t *testing.T) {
			compareModel(t, model, "settings", PreviewJSON, tt.live, tt.repo)
		})
		t.Run("yaml/"+tt.name, func(t *testing.T) {
			compareModel(t, model, "sage", PreviewSage, tt.live, tt.repo)
		})
		if tt.usesNull {
			continue
		}
		t.Run("toml/"+tt.name, func(t *testing.T) {
			compareModel(t, model, "settings", PreviewCodex, asTOML(t, tt.live), asTOML(t, tt.repo))
		})
	}

	t.Run("json/change types", func(t *testing.T) {
		compareModel(t, model, "settings", PreviewJSON,
			`{"a":1,"b":{"old":true},"c":null}`,
			`{"a":{"remove":null},"b":false,"c":{"x":1},"d":{}}`)
	})
	t.Run("toml/change types", func(t *testing.T) {
		compareModel(t, model, "settings", PreviewCodex,
			"a = 1\nb.old = true\n[[agents]]\nname = 'local'",
			"a.x = 2\nb = false\n[[agents]]\nname = 'new'")
	})
}

func asTOML(t *testing.T, data string) string {
	t.Helper()
	raw, err := toml.Marshal(jsonOf(t, []byte(data)))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func compareModel(t *testing.T, model, kind string, preview func(FilePreview) (FilePreview, error), live, repo string) {
	t.Helper()
	dir := t.TempDir()
	files := FilePreview{
		LivePath: filepath.Join(dir, "live"),
		RepoPath: filepath.Join(dir, "repo"),
	}
	writeFile(t, files.LivePath, live)
	writeFile(t, files.RepoPath, repo)
	got, err := preview(files)
	if err != nil {
		t.Fatal(err)
	}

	input := modelInput{Kind: kind, Live: got.Live, Repo: got.Repo}
	reply := runModel(t, model, []modelInput{input})[0]
	if diff := cmp.Diff(modelResult(t, got.Merged), reply); diff != "" {
		t.Errorf("merge result (-Go +Lean):\n%s", diff)
	}
}

// Compare numbers and lists in the same JSON representation used by the model.
func modelResult(t *testing.T, merged any) map[string]any {
	t.Helper()
	data, err := json.Marshal(merged)
	if err != nil {
		t.Fatal(err)
	}
	return jsonOf(t, data)
}

func modelPath(t *testing.T) (string, bool) {
	t.Helper()
	model, enabled := os.LookupEnv("MERGE_MODEL")
	if enabled && !filepath.IsAbs(model) {
		t.Fatalf("MERGE_MODEL must be an absolute executable path")
	}
	return model, enabled
}

type modelInput struct {
	Kind string            `json:"kind"`
	Keys map[string]string `json:"keys"`
	Live any               `json:"live"`
	Repo any               `json:"repo"`
}

func runModel(t *testing.T, model string, inputs []modelInput) []any {
	t.Helper()
	data, err := json.Marshal(inputs)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), model)
	cmd.Stdin = bytes.NewReader(data)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	output, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s: %v\n%s", model, err, stderr.String())
	}
	var replies []any
	decoder := json.NewDecoder(bytes.NewReader(output))
	decoder.UseNumber()
	if err := decoder.Decode(&replies); err != nil {
		t.Fatalf("invalid model output: %v", err)
	}
	if len(replies) != len(inputs) {
		t.Fatalf("model returned %d results for %d cases", len(replies), len(inputs))
	}
	return replies
}
