package merge

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestSettingsModel(t *testing.T) {
	t.Parallel()
	model, enabled := modelPath(t, "SETTINGS_MODEL")
	if !enabled {
		t.Skip("set SETTINGS_MODEL to compare JSON and TOML merges with Lean")
	}

	tests := []struct {
		name       string
		preview    func(FilePreview) (FilePreview, error)
		live, repo string
	}{
		{
			name:    "json/nested deletions",
			preview: PreviewJSON,
			live:    `{"a":{"b":{"local":null,"old":1,"list":[1,2]}}}`,
			repo:    `{"a":{"b":{"old":null,"missing":null,"list":[null]}}}`,
		},
		{
			name:    "json/change types",
			preview: PreviewJSON,
			live:    `{"a":1,"b":{"old":true},"c":null}`,
			repo:    `{"a":{"remove":null},"b":false,"c":{"x":1},"d":{}}`,
		},
		{
			name:    "toml/nested tables",
			preview: PreviewCodex,
			live:    "[plugins.demo]\nlocal = true\nref = 'v1'\nlist = [1,2]",
			repo:    "[plugins.demo]\nref = 'v2'\nlist = [3]",
		},
		{
			name:    "toml/change types",
			preview: PreviewCodex,
			live:    "a = 1\nb.old = true\n[[agents]]\nname = 'local'",
			repo:    "a.x = 2\nb = false\n[[agents]]\nname = 'new'",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			files := FilePreview{
				LivePath: filepath.Join(dir, "live"),
				RepoPath: filepath.Join(dir, "repo"),
			}
			writeFile(t, files.LivePath, tt.live)
			writeFile(t, files.RepoPath, tt.repo)
			preview, err := tt.preview(files)
			if err != nil {
				t.Fatal(err)
			}

			input := modelInput{Live: preview.Live, Repo: preview.Repo}
			got := runModel(t, model, []modelInput{input})[0]
			// Compare numbers in the same JSON representation used by the model.
			data, err := json.Marshal(preview.Merged)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(jsonOf(t, data), got); diff != "" {
				t.Errorf("merge result (-Go +Lean):\n%s", diff)
			}
		})
	}
}

func modelPath(t *testing.T, name string) (string, bool) {
	t.Helper()
	model, enabled := os.LookupEnv(name)
	if enabled && !filepath.IsAbs(model) {
		t.Fatalf("%s must be an absolute executable path", name)
	}
	return model, enabled
}

type modelInput struct {
	Live any `json:"live"`
	Repo any `json:"repo"`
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
