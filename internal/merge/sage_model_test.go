package merge

import (
	"fmt"
	"math/rand/v2"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"go.yaml.in/yaml/v4"
)

type sageCase struct {
	name             string
	live, repo, want map[string]any
	wantErr          string
}

func TestSageModel(t *testing.T) {
	t.Parallel()
	model, enabled := modelPath(t)

	tests := sageExamples(t)
	var replies []any
	if enabled {
		tests = append(tests, generatedSageCases()...)
		inputs := make([]modelInput, len(tests))
		for i, c := range tests {
			inputs[i] = sageInput(c.live, c.repo)
		}
		replies = runModel(t, model, inputs)
	}

	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			files := FilePreview{
				LivePath: filepath.Join(dir, "live.yaml"),
				RepoPath: filepath.Join(dir, "repo.yaml"),
			}
			live := "<missing file>"
			if tt.live != nil {
				live = sageYAML(t, tt.live)
				writeFile(t, files.LivePath, live)
			}
			repo := sageYAML(t, tt.repo)
			writeFile(t, files.RepoPath, repo)

			got := previewSageCase(t, files, tt)
			if enabled {
				if diff := cmp.Diff(got, replies[i]); diff != "" {
					t.Errorf("merge result (-Go +Lean):\n%s", diff)
				}
			}
			if t.Failed() {
				t.Logf("live.yaml:\n%s\nrepo.yaml:\n%s\nGo: %v", live, repo, got)
				if enabled {
					t.Logf("Lean: %v", replies[i])
				}
			}
		})
	}
}

func previewSageCase(t *testing.T, files FilePreview, tt sageCase) any {
	t.Helper()
	first, err := PreviewSage(files)
	if err != nil {
		if tt.wantErr == "" || !strings.HasSuffix(err.Error(), tt.wantErr) {
			t.Errorf("PreviewSage() error = %v, want %q", err, tt.wantErr)
		}
		return false // Lean encodes a rejected merge as false.
	}
	if tt.wantErr != "" {
		t.Errorf("PreviewSage() succeeded, want error %q", tt.wantErr)
	}
	if tt.want != nil {
		if diff := cmp.Diff(tt.want, first.Merged); diff != "" {
			t.Errorf("first preview (-want +got):\n%s", diff)
		}
	}

	checkSageRoundTrip(t, files, first.Merged)
	return modelResult(t, first.Merged)
}

func FuzzPreviewSage(f *testing.F) {
	f.Add("", "skills: [{name: go, ref: 00123}]")
	f.Add("skills: [{name: local}, {name: go, ref: v1}]", "skills: [{name: go, ref: v2}]")
	f.Add("skills: [{name: go, profiles: [dev]}]", "skills: [{name: go, profiles: []}]")
	f.Add("skills: null", "skills: []")
	f.Add("profiles: {work: {description: old}}", "profiles: {dev: &base {description: null}, work: {<<: *base}}")

	f.Fuzz(func(t *testing.T, live, repo string) {
		dir := t.TempDir()
		files := FilePreview{
			LivePath: filepath.Join(dir, "live.yaml"),
			RepoPath: filepath.Join(dir, "repo.yaml"),
		}
		writeFile(t, files.LivePath, live)
		writeFile(t, files.RepoPath, repo)
		first, err := PreviewSage(files)
		if err != nil {
			t.Skip()
		}
		checkSageRoundTrip(t, files, first.Merged)
	})
}

func checkSageRoundTrip(t *testing.T, files FilePreview, merged any) {
	t.Helper()
	writeFile(t, files.LivePath, sageYAML(t, merged))
	second, err := PreviewSage(files)
	if err != nil {
		t.Errorf("second preview after %v: %v", merged, err)
	} else if diff := cmp.Diff(merged, second.Merged); diff != "" {
		t.Errorf("repeat preview (-first +second):\n%s", diff)
	}
}

func sageExamples(t *testing.T) []sageCase {
	t.Helper()
	manifest := func(data string) map[string]any {
		t.Helper()
		var m map[string]any
		if err := yaml.Unmarshal([]byte(data), &m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	skills := func(list string) map[string]any { return manifest("skills: " + list) }
	empty, null, omitted := skills("[]"), skills("null"), map[string]any{}
	a, p := skills("[{name: a}]"), skills("[{name: p}]")
	dev := skills("[{name: p, profiles: [dev]}]")
	clear := skills("[{name: p, profiles: []}]")
	pin := skills("[{name: p, ref: v2}]")
	live := skills("[{name: local}, {name: pinned, ref: v1, profiles: [dev]}]")
	repo := skills("[{name: new}, {name: pinned, ref: v2}]")
	ordered := skills("[{name: local}, {name: pinned, ref: v2}, {name: new}]")
	cases := []sageCase{
		{
			name: "patch settings and update a skill",
			live: manifest("skills: [{name: p, profiles: [dev]}]\nprofiles: {dev: {}}\nlast_synced_at: old"),
			repo: manifest("skills: [{name: p, ref: v2}]\nprofiles: {work: {}}\nlast_synced_at: null"),
			want: manifest("skills: [{name: p, ref: v2, profiles: [dev]}]\nprofiles: {dev: {}, work: {}}"),
		},
		{
			name: "append new skills after live skills",
			live: skills("[{name: local}, {name: pinned, ref: v1}]"),
			repo: repo,
			want: ordered,
		},
		{
			name: "inherit empty profiles",
			live: clear,
			repo: p,
			want: clear,
		},
		{
			name: "omit empty profiles on new skill",
			live: empty,
			repo: clear,
			want: p,
		},
		{
			name: "clear empty live profiles",
			live: clear,
			repo: clear,
			want: p,
		},
		{
			name: "replace source and inherit profiles",
			live: skills("[{name: p, repo: r, path: src, local_path: /tmp/p, profiles: [dev]}]"),
			repo: pin,
			want: skills("[{name: p, ref: v2, profiles: [dev]}]"),
		},
		{
			name:    "case collision across manifests",
			live:    skills("[{name: A}]"),
			repo:    a,
			wantErr: `live.yaml: skill names "A" and "a" differ only by case`,
		},
		{
			name: "keep live order when repo reverses skills",
			live: skills("[{name: a, ref: v1}, {name: b}]"),
			repo: skills("[{name: b, ref: v2}, {name: a, ref: v2}]"),
			want: skills("[{name: a, ref: v2}, {name: b, ref: v2}]"),
		},
		{
			name: "missing live file",
			repo: a,
			want: a,
		},
		{
			name: "missing live file with empty repo skills",
			repo: empty,
			want: empty,
		},
		{
			name: "both omit skills",
			live: omitted,
			repo: omitted,
			want: omitted,
		},
		{
			name: "omitted repo preserves null",
			live: null,
			repo: omitted,
			want: null,
		},
		{
			name: "omitted repo preserves empty list",
			live: empty,
			repo: omitted,
			want: empty,
		},
		{
			name: "empty repo list replaces null",
			live: null,
			repo: empty,
			want: empty,
		},
		{
			name: "null repo initializes empty list",
			live: omitted,
			repo: null,
			want: empty,
		},
		{
			name: "null repo preserves live skills",
			live: a,
			repo: null,
			want: a,
		},
		{
			name: "empty repo preserves live skills",
			live: dev,
			repo: empty,
			want: dev,
		},
		{
			name: "update pin and inherit profiles",
			live: live,
			repo: repo,
			want: skills("[{name: local}, {name: pinned, ref: v2, profiles: [dev]}, {name: new}]"),
		},
		{
			name: "update pin and clear profiles",
			live: live,
			repo: skills("[{name: new}, {name: pinned, ref: v2, profiles: []}]"),
			want: ordered,
		},
		{
			name: "update pin and replace profiles",
			live: live,
			repo: skills("[{name: new}, {name: pinned, ref: v2, profiles: [prod]}]"),
			want: skills("[{name: local}, {name: pinned, ref: v2, profiles: [prod]}, {name: new}]"),
		},
	}
	for _, invalid := range []struct{ name, list, reason string }{
		{"empty name", `[{name: ""}]`, "skills[0] must have a nonempty name"},
		{"duplicate name", "[{name: a}, {name: a}]", `duplicate skill name "a"`},
		{"case collision", "[{name: a}, {name: A}]", `skill names "a" and "A" differ only by case`},
	} {
		bad := skills(invalid.list)
		cases = append(cases,
			sageCase{name: "live " + invalid.name, live: bad, repo: omitted, wantErr: "live.yaml: " + invalid.reason},
			sageCase{name: "repo " + invalid.name, live: a, repo: bad, wantErr: "repo.yaml: " + invalid.reason},
		)
	}
	return cases
}

func generatedSageCases() []sageCase {
	const seed = 101
	rng := rand.New(rand.NewPCG(seed, 0))
	names := []string{"a", "B", "00123", "Σ", "ς", "K", " ", "foo", "bar", "z"}
	values := []string{"", "00123", "v1", "v2", "2026-12-20"}
	profiles := [][]string{nil, {}, {"dev"}, {"prod", "dev", "prod"}}
	list := func() []any {
		skills := []any{}
		for _, i := range rng.Perm(len(names))[:rng.IntN(len(names)+1)] {
			skill := map[string]any{"name": names[i]}
			for _, field := range []string{"repo", "path", "ref", "local_path"} {
				if rng.IntN(2) == 0 {
					skill[field] = values[rng.IntN(len(values))]
				}
			}
			if p := profiles[rng.IntN(len(profiles))]; p != nil {
				skill["profiles"] = p
			}
			skills = append(skills, skill)
		}
		return skills
	}
	cases := make([]sageCase, 256)
	for i := range cases {
		live, repo := list(), list()
		var wantErr string
		switch rng.IntN(8) {
		case 0:
			live = append(live, map[string]any{"name": "X"})
			repo = append(repo, map[string]any{"name": "x"})
			wantErr = `live.yaml: skill names "X" and "x" differ only by case`
		case 1:
			repo = append(repo, map[string]any{"name": "x"}, map[string]any{"name": "x"})
			wantErr = `repo.yaml: duplicate skill name "x"`
		case 2:
			wantErr = fmt.Sprintf("live.yaml: skills[%d] must have a nonempty name", len(live))
			live = append(live, map[string]any{"name": ""})
		}
		cases[i] = sageCase{
			name:    fmt.Sprintf("seed%d/case%d", seed, i),
			live:    map[string]any{"skills": live},
			repo:    map[string]any{"skills": repo},
			wantErr: wantErr,
		}
	}
	return cases
}

// Go supplies Unicode lowercase keys for the skill names in both manifests.
func sageInput(live, repo map[string]any) modelInput {
	if live == nil {
		live = map[string]any{}
	}
	keys := make(map[string]string)
	for _, manifest := range []map[string]any{live, repo} {
		list, _ := manifest["skills"].([]any)
		for _, entry := range list {
			name := skillName(entry)
			keys[name] = strings.ToLower(name)
		}
	}
	return modelInput{Kind: "sage", Live: live, Repo: repo, Keys: keys}
}

func sageYAML(t *testing.T, value any) string {
	t.Helper()
	data, err := yaml.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
