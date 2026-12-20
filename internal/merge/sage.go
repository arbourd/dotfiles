package merge

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"strings"

	"go.yaml.in/yaml/v4"
)

// Match Sage's manifest schema. Pointers distinguish omitted and empty values.
type sageManifest struct {
	SchemaVersion  *int                    `yaml:"schema_version,omitempty"`
	LastSyncedAt   *string                 `yaml:"last_synced_at,omitempty"`
	ActiveProfiles *[]string               `yaml:"active_profiles,omitempty"`
	Profiles       *map[string]sageProfile `yaml:"profiles,omitempty"`
	Skills         *[]*sageResource        `yaml:"skills,omitempty"`
	Agents         *[]*sageResource        `yaml:"agents,omitempty"`
	Tasks          *[]*sageResource        `yaml:"tasks,omitempty"`
	Memories       *[]*sageResource        `yaml:"memories,omitempty"`
	Commands       *[]*sageResource        `yaml:"commands,omitempty"`
}

type sageResource struct {
	Name      string    `yaml:"name"`
	Repo      *string   `yaml:"repo,omitempty"`
	Path      *string   `yaml:"path,omitempty"`
	Ref       *string   `yaml:"ref,omitempty"`
	LocalPath *string   `yaml:"local_path,omitempty"`
	Profiles  *[]string `yaml:"profiles,omitempty"`
}

type sageProfile struct {
	Description *string   `yaml:"description,omitempty"`
	Includes    *[]string `yaml:"includes,omitempty"`
	Agents      *[]string `yaml:"agents,omitempty"`
	DetectFiles *[]string `yaml:"detect_files,omitempty"`
	DetectGrep  *[]string `yaml:"detect_grep,omitempty"`
}

// PreviewSage computes the Sage manifest merge. A missing live file is empty.
// Repository keys replace live keys, except skills, which merge by name.
func PreviewSage(f FilePreview) (FilePreview, error) {
	liveMap, err := readSageManifest(f.LivePath, true)
	if err != nil {
		return f, err
	}
	repoMap, err := readSageManifest(f.RepoPath, false)
	if err != nil {
		return f, err
	}
	merged := maps.Clone(liveMap)
	maps.Copy(merged, repoMap)
	if _, ok := repoMap["skills"]; ok {
		liveSkills, _ := liveMap["skills"].([]any)
		repoSkills, _ := repoMap["skills"].([]any)
		skills := mergeSkills(liveSkills, repoSkills)
		if err := validateSkillNames(skills); err != nil {
			return f, fmt.Errorf("merge %s: %w", f.LivePath, err)
		}
		merged["skills"] = skills
	}
	f.Repo, f.Live, f.Merged = repoMap, liveMap, merged
	return f, nil
}

func readSageManifest(path string, missingOK bool) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if missingOK && errors.Is(err, fs.ErrNotExist) {
		return map[string]any{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var manifest sageManifest
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&manifest); errors.Is(err, io.EOF) {
		return map[string]any{}, nil
	} else if err != nil {
		return nil, fmt.Errorf("decode %s: %w", path, err)
	}
	var extra any
	switch err := dec.Decode(&extra); {
	case errors.Is(err, io.EOF):
	case err != nil:
		return nil, fmt.Errorf("decode %s: %w", path, err)
	case extra == nil:
		// Sage accepts one empty trailing document.
		if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("decode %s: multiple YAML documents not supported", path)
		}
	default:
		return nil, fmt.Errorf("decode %s: multiple YAML documents not supported", path)
	}
	// Keep explicit null top-level keys, which the typed manifest omits.
	var keys map[string]yaml.Node
	if err := yaml.Unmarshal(data, &keys); err != nil {
		return nil, fmt.Errorf("decode %s: %w", path, err)
	}
	encoded, err := yaml.Marshal(&manifest)
	if err != nil {
		return nil, fmt.Errorf("encode %s: %w", path, err)
	}
	m := make(map[string]any)
	if err := yaml.Unmarshal(encoded, &m); err != nil {
		return nil, fmt.Errorf("decode %s: %w", path, err)
	}
	for key := range keys {
		if _, ok := m[key]; !ok {
			m[key] = nil
		}
	}
	skills, _ := m["skills"].([]any)
	if err := validateSkillNames(skills); err != nil {
		return nil, fmt.Errorf("decode %s: %w", path, err)
	}
	return m, nil
}

func validateSkillNames(skills []any) error {
	seen := make(map[string]string, len(skills))
	for i, skill := range skills {
		name := skillName(skill)
		if name == "" {
			return fmt.Errorf("skills[%d] must have a nonempty name", i)
		}
		key := strings.ToLower(name)
		if previous, ok := seen[key]; ok {
			if previous == name {
				return fmt.Errorf("duplicate skill name %q", name)
			}
			return fmt.Errorf("skill names %q and %q differ only by case", previous, name)
		}
		seen[key] = name
	}
	return nil
}

// mergeSkills replaces each live skill that the repository names, preserving omitted profiles.
// Live-only skills keep their place, so Sage still tracks them.
func mergeSkills(live, repo []any) []any {
	merged := make([]any, len(live), len(live)+len(repo))
	copy(merged, live)
	positions := make(map[string]int, len(live))
	for i, skill := range live {
		positions[skillName(skill)] = i
	}
	for _, skill := range repo {
		source := skill.(map[string]any)
		repoSkill := maps.Clone(source)
		// Sage omits empty profile lists when it saves the manifest.
		if profiles, ok := repoSkill["profiles"].([]any); ok && len(profiles) == 0 {
			delete(repoSkill, "profiles")
		}
		if i, ok := positions[skillName(skill)]; ok {
			liveSkill := live[i].(map[string]any)
			if profiles, ok := liveSkill["profiles"]; ok && source["profiles"] == nil {
				repoSkill["profiles"] = profiles
			}
			merged[i] = repoSkill
			continue
		}
		merged = append(merged, repoSkill)
	}
	return merged
}

func skillName(skill any) string {
	m, _ := skill.(map[string]any)
	name, _ := m["name"].(string)
	return name
}
