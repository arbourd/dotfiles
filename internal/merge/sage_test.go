package merge

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"go.yaml.in/yaml/v4"
)

func TestPreviewSage(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		repo string
		live *string
		want string
	}{
		{
			name: "merge skills by name and preserve sync state",
			repo: `schema_version: 1
skills:
    - name: pinned
      repo: https://github.com/o/r
      path: pinned
      ref: v2
    - name: added
      repo: https://github.com/o/r
      path: added
      ref: v1
`,
			live: new(`schema_version: 1
last_synced_at: "2026-12-20T00:00:00Z"
skills:
    - name: local
      repo: https://github.com/o/local
      path: local
    - name: pinned
      repo: https://github.com/o/r
      path: pinned
`),
			want: `schema_version: 1
last_synced_at: "2026-12-20T00:00:00Z"
skills:
    - name: local
      repo: https://github.com/o/local
      path: local
    - name: pinned
      repo: https://github.com/o/r
      path: pinned
      ref: v2
    - name: added
      repo: https://github.com/o/r
      path: added
      ref: v1
`,
		},
		{
			name: "missing live manifest",
			repo: "schema_version: 1\nskills: [{name: a}]\n",
			want: "schema_version: 1\nskills: [{name: a}]\n",
		},
		{
			name: "null live manifest",
			repo: "skills: [{name: a}]\n",
			live: new("null\n"),
			want: "skills: [{name: a}]\n",
		},
		{
			name: "empty live manifest",
			repo: "skills: [{name: a}]\n",
			live: new(""),
			want: "skills: [{name: a}]\n",
		},
		{
			name: "empty trailing document",
			repo: "skills: [{name: a}]\n---\n",
			want: "skills: [{name: a}]\n",
		},
		{
			name: "inherited null deletes a key",
			repo: "<<: {profiles: null, active_profiles: []}\n",
			live: new("active_profiles: [dev]\nprofiles: {dev: {}}\n"),
			want: "active_profiles: []\n",
		},
		{
			name: "empty list replaces live list and null deletes a key",
			repo: "active_profiles: []\nprofiles: null\n",
			live: new("active_profiles: [dev]\nprofiles: {dev: {}}\n"),
			want: "active_profiles: []\n",
		},
		{
			name: "empty mapping preserves local profiles",
			live: new("profiles: {dev: {}}"),
			repo: "profiles: {}",
			want: "profiles: {dev: {}}",
		},
		{
			name: "delete one profile and patch another",
			live: new("profiles: {dev: {}, work: {description: old, includes: [dev]}}"),
			repo: "profiles: {dev: null, work: {description: null, agents: [review]}}",
			want: "profiles: {work: {includes: [dev], agents: [review]}}",
		},
		{
			name: "delete a field in a profile with a numeric name",
			live: new("profiles: {1: {description: old}}"),
			repo: "profiles: {1: {description: null}}",
			want: `profiles: {"1": {}}`,
		},
		{
			name: "inherited null deletes a nested description",
			live: new("profiles: {work: {description: old, agents: [review]}}"),
			repo: "profiles: {dev: &defaults {description: null}, work: {<<: *defaults}}",
			want: "profiles: {dev: {}, work: {agents: [review]}}",
		},
		{
			name: "null skill profiles inherit live profiles",
			live: new("skills: [{name: go, profiles: [dev]}]"),
			repo: "skills: [{name: go, ref: v2, profiles: null}]",
			want: "skills: [{name: go, ref: v2, profiles: [dev]}]",
		},
		{
			name: "preserve live profiles when repo omits them",
			repo: `skills:
    - name: pinned
      ref: v2
    - name: override
      profiles: [prod]
    - name: clear
      profiles: []
`,
			live: new(`skills:
    - name: pinned
      ref: v1
      local_path: /tmp/local
      profiles: [dev]
    - name: override
      profiles: [dev]
    - name: clear
      profiles: [dev]
`),
			want: `skills:
    - name: pinned
      ref: v2
      profiles: [dev]
    - name: override
      profiles: [prod]
    - name: clear
`,
		},
		{
			name: "cleared profiles stay absent after sync",
			repo: "skills: [{name: a, profiles: []}]\n",
			live: new("skills: [{name: a}]\n"),
			want: "skills: [{name: a}]\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			repo := filepath.Join(dir, "repo.yaml")
			live := filepath.Join(dir, "live.yaml")
			writeFile(t, repo, tt.repo)
			if tt.live != nil {
				writeFile(t, live, *tt.live)
			}

			file, err := PreviewSage(FilePreview{RepoPath: repo, LivePath: live})
			if err != nil {
				t.Fatal(err)
			}
			var want map[string]any
			if err := yaml.Unmarshal([]byte(tt.want), &want); err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(want, file.Merged); diff != "" {
				t.Errorf("merged manifest differs (-want +got):\n%s", diff)
			}
		})
	}
}

func TestPreviewSagePreservesStringFields(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	repo := filepath.Join(dir, "repo.yaml")
	live := filepath.Join(dir, "live.yaml")
	writeFile(t, repo, "skills: [{name: pinned, ref: 00123}]\n")
	writeFile(t, live, `skills:
    - name: pinned
      ref: v1
    - name: 00123
      ref: 00123
      path: 2026-12-20
      local_path: 123
      profiles: [00123]
agents: [{name: agent, ref: 00123}]
tasks: [{name: task, ref: 00123}]
memories: [{name: memory, ref: 00123}]
commands: [{name: command, ref: 00123}]
active_profiles: [00123]
profiles:
    00123:
        description: 00123
`)
	file, err := PreviewSage(FilePreview{RepoPath: repo, LivePath: live})
	if err != nil {
		t.Fatal(err)
	}
	data, err := yaml.Marshal(file.Merged)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := yaml.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	var want map[string]any
	if err := yaml.Unmarshal([]byte(`skills:
    - name: pinned
      ref: "00123"
    - name: "00123"
      ref: "00123"
      path: "2026-12-20"
      local_path: "123"
      profiles: ["00123"]
agents: [{name: agent, ref: "00123"}]
tasks: [{name: task, ref: "00123"}]
memories: [{name: memory, ref: "00123"}]
commands: [{name: command, ref: "00123"}]
active_profiles: ["00123"]
profiles:
    "00123":
        description: "00123"
`), &want); err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("merged manifest differs (-want +got):\n%s", diff)
	}
}

func TestPreviewSageRejectsInvalidSkills(t *testing.T) {
	t.Parallel()
	const valid = "skills: [{name: a}]\n"
	tests := []struct {
		name    string
		repo    string
		live    string
		wantErr string
	}{
		{
			name:    "repo skills must be a list",
			repo:    "skills: invalid\n",
			live:    valid,
			wantErr: "repo.yaml: yaml: construct errors",
		},
		{
			name:    "live skill needs a name",
			repo:    valid,
			live:    "skills: [{}]\n",
			wantErr: "live.yaml: skills[0] must have a nonempty name",
		},
		{
			name:    "duplicate live skill name",
			repo:    valid,
			live:    "skills: [{name: a}, {name: a}]\n",
			wantErr: `live.yaml: duplicate skill name "a"`,
		},
		{
			name:    "null skill needs a name",
			repo:    valid,
			live:    "skills: [null]\n",
			wantErr: "live.yaml: skills[0] must have a nonempty name",
		},
		{
			name:    "multiple repo YAML documents",
			repo:    valid + "---\nactive_profiles: [dev]\n",
			live:    valid,
			wantErr: "repo.yaml: multiple YAML documents not supported",
		},
		{
			name:    "null-tagged trailing document with content",
			repo:    valid + "---\n!!null [ignored]\n",
			live:    valid,
			wantErr: "repo.yaml: multiple YAML documents not supported",
		},
		{
			name:    "multiple live YAML documents",
			repo:    valid,
			live:    valid + "---\nactive_profiles: [dev]\n",
			wantErr: "live.yaml: multiple YAML documents not supported",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			repo := filepath.Join(dir, "repo.yaml")
			live := filepath.Join(dir, "live.yaml")
			writeFile(t, repo, tt.repo)
			writeFile(t, live, tt.live)

			_, err := PreviewSage(FilePreview{RepoPath: repo, LivePath: live})
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("PreviewSage() error = %v, want %q", err, tt.wantErr)
			}
		})
	}
}
