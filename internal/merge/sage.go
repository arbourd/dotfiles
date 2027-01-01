package merge

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"strings"

	"go.yaml.in/yaml/v4"
)

// Match Sage's manifest schema. Pointers distinguish omitted and empty values.
type sageManifest struct {
	SchemaVersion  *int                     `yaml:"schema_version,omitempty"`
	LastSyncedAt   *string                  `yaml:"last_synced_at,omitempty"`
	ActiveProfiles *[]string                `yaml:"active_profiles,omitempty"`
	Profiles       *map[string]*sageProfile `yaml:"profiles,omitempty"`
	Skills         *[]*sageResource         `yaml:"skills,omitempty"`
	Agents         *[]*sageResource         `yaml:"agents,omitempty"`
	Tasks          *[]*sageResource         `yaml:"tasks,omitempty"`
	Memories       *[]*sageResource         `yaml:"memories,omitempty"`
	Commands       *[]*sageResource         `yaml:"commands,omitempty"`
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
// Repository mappings merge recursively, except skills, which merge by name.
func PreviewSage(f FilePreview) (FilePreview, error) {
	liveMap, err := readSageManifest(f.LivePath)
	if errors.Is(err, fs.ErrNotExist) {
		liveMap, err = map[string]any{}, nil
	}
	if err != nil {
		return f, err
	}
	repoMap, err := readSageManifest(f.RepoPath)
	if err != nil {
		return f, err
	}
	merged := mergePatch(liveMap, repoMap).(map[string]any)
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

func readSageManifest(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	m, err := decodeSageManifest(data)
	if err != nil {
		return nil, fmt.Errorf("decode %s: %w", path, err)
	}
	return m, nil
}

// decodeSageManifest uses Sage's field types so refs such as 00123 stay strings.
func decodeSageManifest(data []byte) (map[string]any, error) {
	var docs []yaml.Node
	if err := yaml.Load(data, &docs, yaml.WithAllDocuments()); err != nil {
		return nil, err
	}
	// Sage accepts one empty trailing document.
	if len(docs) == 2 {
		var extra any
		if err := docs[1].Decode(&extra); err == nil && extra == nil {
			docs = docs[:1]
		}
	}
	if len(docs) > 1 {
		return nil, errors.New("multiple YAML documents not supported")
	}
	m := make(map[string]any)
	if len(docs) == 0 {
		return m, nil
	}
	var manifest sageManifest
	if err := docs[0].Load(&manifest, yaml.WithKnownFields()); err != nil {
		return nil, err
	}
	encoded, err := yaml.Marshal(&manifest)
	if err != nil {
		return nil, err
	}
	if err := yaml.Unmarshal(encoded, &m); err != nil {
		return nil, err
	}
	// Recover null keys from the decoded YAML mapping, including inherited keys.
	var keys map[string]yaml.Node
	if err := docs[0].Load(&keys); err != nil {
		return nil, err
	}
	restoreNulls(m, keys)
	// Only profiles contain nested mappings. Lists are replaced as a whole.
	if profiles, ok := m["profiles"].(map[string]any); ok {
		var raw map[string]map[string]yaml.Node
		node := keys["profiles"]
		if err := node.Decode(&raw); err != nil {
			return nil, err
		}
		for name, fields := range raw {
			if profile, ok := profiles[name].(map[string]any); ok {
				restoreNulls(profile, fields)
			}
		}
	}
	skills, _ := m["skills"].([]any)
	if err := validateSkillNames(skills); err != nil {
		return nil, err
	}
	return m, nil
}

func restoreNulls(fields map[string]any, keys map[string]yaml.Node) {
	for key := range keys {
		if _, ok := fields[key]; !ok {
			fields[key] = nil
		}
	}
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
