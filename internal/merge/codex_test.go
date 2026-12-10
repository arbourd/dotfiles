package merge

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/arbourd/dotfiles/internal/env/envtest"
	"github.com/arbourd/dotfiles/internal/ui"
	"github.com/pelletier/go-toml/v2"
)

func TestCodexMarketplaces(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		setup     func(*envtest.Env)
		wantCalls []string
		wantOut   string
	}{
		{"upgrades", func(e *envtest.Env) { e.Fake.Succeed("codex") }, []string{"codex plugin marketplace upgrade"}, "ok       codex marketplaces\n"},
		{"not installed", func(*envtest.Env) {}, nil, "skipped  codex marketplaces: codex not installed\n"},
		// A failed upgrade warns and does not fail the merge.
		{"upgrade fails", func(e *envtest.Env) { e.Fake.Fail("codex", "") }, []string{"codex plugin marketplace upgrade"}, "warn     codex marketplaces: update failed\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			e := envtest.New(t)
			u := ui.New(e.Env, filepath.Join(e.Home, "repo"), false)
			writeFile(t, filepath.Join(u.Dir, "config", "agents", "codex", "config.toml"), "a = 1\n")
			tt.setup(e)
			if err := Codex(t.Context(), u); err != nil {
				t.Fatalf("err = %v, want nil", err)
			}
			if got := e.Fake.Lines(); !slices.Equal(got, tt.wantCalls) {
				t.Errorf("calls = %v, want %v", got, tt.wantCalls)
			}
			if got := e.Out.String(); !strings.HasSuffix(got, tt.wantOut) {
				t.Errorf("output = %q, want suffix %q", got, tt.wantOut)
			}
		})
	}
}

func TestCodexMarketplaceUpgradeSuppressesDetachedHeadAdvice(t *testing.T) {
	tests := []struct {
		name  string
		count string
		want  []string
	}{
		{"unset", "", []string{"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=advice.detachedHead", "GIT_CONFIG_VALUE_0=false"}},
		{"appends to inherited entries", "1", []string{"GIT_CONFIG_COUNT=2", "GIT_CONFIG_KEY_1=advice.detachedHead", "GIT_CONFIG_VALUE_1=false"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("GIT_CONFIG_COUNT", tt.count)
			e := envtest.New(t)
			e.Fake.Succeed("codex")
			u := ui.New(e.Env, filepath.Join(e.Home, "repo"), false)
			writeFile(t, filepath.Join(u.Dir, "config", "agents", "codex", "config.toml"), "a = 1\n")

			if err := Codex(t.Context(), u); err != nil {
				t.Fatal(err)
			}
			if got := e.Fake.Calls()[0].Env; !slices.Equal(got, tt.want) {
				t.Errorf("upgrade environment = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCodexKeepsLiveKeysAndLayersRepoTables(t *testing.T) {
	t.Parallel()
	e := envtest.New(t)
	u := ui.New(e.Env, filepath.Join(e.Home, "repo"), false)
	repo := filepath.Join(u.Dir, "config", "agents", "codex", "config.toml")
	live := filepath.Join(e.Home, ".codex", "config.toml")
	writeFile(t, repo, "[marketplaces.demo]\nsource_type = \"git\"\nref = \"v2\"\n")
	writeFile(t, live, "model = \"local-model\"\n\n[marketplaces.demo]\nref = \"v1\"\nextra = 1\n\n[projects.\"/tmp/x\"]\ntrust_level = \"trusted\"\n")

	if err := Codex(context.Background(), u); err != nil {
		t.Fatal(err)
	}
	got := readConfig(t, live)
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
	if fi, err := os.Stat(live); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v, err = %v; want 0600", fi, err)
	}
	if got, want := e.Out.String(), "merged   config/agents/codex/config.toml → ~/.codex/config.toml\n"; !strings.HasPrefix(got, want) {
		t.Fatalf("status = %q, want prefix %q", got, want)
	}
}

func TestPreviewCodexKeepsLiveInput(t *testing.T) {
	t.Parallel()
	e := envtest.New(t)
	u := ui.New(e.Env, filepath.Join(e.Home, "repo"), false)
	writeFile(t, filepath.Join(u.Dir, "config", "agents", "codex", "config.toml"), "[marketplaces.demo]\nref = \"v2\"\n")
	writeFile(t, filepath.Join(e.Home, ".codex", "config.toml"), "[marketplaces.demo]\nref = \"v1\"\n")

	files, err := PreviewCodex(u)
	if err != nil {
		t.Fatal(err)
	}
	ref := func(v any) any {
		return v.(map[string]any)["marketplaces"].(map[string]any)["demo"].(map[string]any)["ref"]
	}
	if got := ref(files[0].Live); got != "v1" {
		t.Fatalf("live ref = %v, want v1", got)
	}
	if got := ref(files[0].Merged); got != "v2" {
		t.Fatalf("merged ref = %v, want v2", got)
	}
}

func TestCodexKeepsMalformedConfigPrivate(t *testing.T) {
	t.Parallel()
	e := envtest.New(t)
	u := ui.New(e.Env, filepath.Join(e.Home, "repo"), false)
	live := filepath.Join(e.Home, ".codex", "config.toml")
	writeFile(t, filepath.Join(u.Dir, "config", "agents", "codex", "config.toml"), "a = 1\n")
	writeFile(t, live, "a = [\n")
	if err := os.Chmod(live, 0o644); err != nil {
		t.Fatal(err)
	}

	if err := Codex(t.Context(), u); err == nil {
		t.Fatal("err = nil, want decode error")
	}
	if fi, err := os.Stat(live); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v, err = %v; want 0600", fi, err)
	}
}

func TestCodexCreatesConfigWhenMissing(t *testing.T) {
	t.Parallel()
	e := envtest.New(t)
	u := ui.New(e.Env, filepath.Join(e.Home, "repo"), false)
	repo := filepath.Join(u.Dir, "config", "agents", "codex", "config.toml")
	writeFile(t, repo, "[plugins.\"a@b\"]\nenabled = true\n")

	if err := Codex(context.Background(), u); err != nil {
		t.Fatal(err)
	}
	got := readConfig(t, filepath.Join(e.Home, ".codex", "config.toml"))
	if got["plugins"].(map[string]any)["a@b"].(map[string]any)["enabled"] != true {
		t.Fatalf("merged config = %#v", got)
	}
}

func TestCodexMergesRealRepoConfigOverMachineValues(t *testing.T) {
	t.Parallel()
	e := envtest.New(t)
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..")
	u := ui.New(e.Env, root, false)
	live := filepath.Join(e.Home, ".codex", "config.toml")
	writeFile(t, live, "machine_path = \"/Users/test\"\n[projects.\"/some/path\"]\ntrust_level = \"trusted\"\n[marketplaces.agent-skills]\nref = \"machine-version\"\nlocal_extra = 1\n")

	if err := Codex(context.Background(), u); err != nil {
		t.Fatal(err)
	}
	got := readConfig(t, live)
	// The repo file is read, not pinned: every repo value must win, and live-only keys must stay.
	b, err := os.ReadFile(filepath.Join(root, "config", "agents", "codex", "config.toml"))
	if err != nil {
		t.Fatal(err)
	}
	var repo map[string]any
	if err := toml.Unmarshal(b, &repo); err != nil {
		t.Fatal(err)
	}
	if len(repo) == 0 {
		t.Fatal("repo codex config is empty")
	}
	assertSubset(t, "", repo, got)

	if got["machine_path"] != "/Users/test" {
		t.Errorf("live machine_path lost: %#v", got)
	}
	projects, _ := got["projects"].(map[string]any)
	if p, _ := projects["/some/path"].(map[string]any); p["trust_level"] != "trusted" {
		t.Errorf("live project lost: %#v", got["projects"])
	}
	markets, _ := got["marketplaces"].(map[string]any)
	if m, _ := markets["agent-skills"].(map[string]any); m["local_extra"] != int64(1) {
		t.Errorf("live marketplace key lost: %#v", got["marketplaces"])
	}
}

// assertSubset fails for each key of want that is missing from got or differs from it.
func assertSubset(t *testing.T, path string, want, got map[string]any) {
	t.Helper()
	for k, w := range want {
		g, ok := got[k]
		if !ok {
			t.Errorf("%s%s: missing from merged config", path, k)
			continue
		}
		if wm, ok := w.(map[string]any); ok {
			gm, _ := g.(map[string]any)
			assertSubset(t, path+k+".", wm, gm)
		} else if !reflect.DeepEqual(g, w) {
			t.Errorf("%s%s = %#v, want repo value %#v", path, k, g, w)
		}
	}
}

func readConfig(t *testing.T, path string) map[string]any {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var data map[string]any
	if err := toml.Unmarshal(b, &data); err != nil {
		t.Fatal(err)
	}
	return data
}

func TestCodexStopsWhenWriteFails(t *testing.T) {
	t.Parallel()
	e := envtest.New(t)
	u := ui.New(e.Env, filepath.Join(e.Home, "repo"), false)
	writeFile(t, filepath.Join(u.Dir, "config", "agents", "codex", "config.toml"), "a = 1\n")
	dir := filepath.Join(e.Home, ".codex")
	if err := os.Mkdir(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	e.Fake.Succeed("codex")
	if err := Codex(t.Context(), u); err == nil {
		t.Fatal("want an error when config.toml cannot be written")
	}
	if calls := e.Fake.Lines(); len(calls) != 0 {
		t.Errorf("marketplaces ran after a failed write: %v", calls)
	}
}
