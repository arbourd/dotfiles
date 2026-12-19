package merge

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestPreviewCodexKeepsLiveKeysAndLayersRepoTables(t *testing.T) {
	t.Parallel()
	dir, home := t.TempDir(), t.TempDir()
	repo := filepath.Join(dir, "repo.toml")
	live := filepath.Join(home, "live.toml")
	writeFile(t, repo, "[marketplaces.demo]\nsource_type = \"git\"\nref = \"v2\"\n")
	writeFile(t, live, "model = \"local-model\"\n\n[marketplaces.demo]\nref = \"v1\"\nextra = 1\n\n[projects.\"/tmp/x\"]\ntrust_level = \"trusted\"\n")

	file, err := PreviewCodex(FilePreview{RepoPath: repo, LivePath: live})
	if err != nil {
		t.Fatal(err)
	}
	got := file.Merged
	want := map[string]any{
		"model": "local-model",
		"marketplaces": map[string]any{
			// extra is live-only inside a table the repo also sets, so a non-recursive merge loses it.
			"demo": map[string]any{"source_type": "git", "ref": "v2", "extra": int64(1)},
		},
		"projects": map[string]any{"/tmp/x": map[string]any{"trust_level": "trusted"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("merged config differs\n got: %#v\nwant: %#v", got, want)
	}
	// The merge copies live tables, so the live input keeps its own ref.
	if got := file.Live.(map[string]any)["marketplaces"].(map[string]any)["demo"].(map[string]any)["ref"]; got != "v1" {
		t.Errorf("live ref = %v, want v1", got)
	}
}
