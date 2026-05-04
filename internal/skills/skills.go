// Package skills provides skill discovery, loading, and management for MiniCode.
// Skills are markdown files (SKILL.md) organized in directories across four
// search paths with project-level directories taking priority.
package skills

import (
	"os"
	"path/filepath"
	"strings"
)

// SkillSummary describes a skill's metadata without its full content.
type SkillSummary struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Path        string `json:"path"`
	Source      string `json:"source"`
}

// LoadedSkill extends SkillSummary with the full SKILL.md content.
type LoadedSkill struct {
	SkillSummary
	Content string `json:"content"`
}

// SkillSource describes where to search for skills.
type skillSource struct {
	Root   string
	Source string // "project" | "user" | "compat_project" | "compat_user"
}

const managedSkillDir = ".mini-code"
const compatSkillDir = ".claude"

// homeDir is a variable so tests can override it.
var homeDir = os.UserHomeDir

// getSkillRoots returns the four skill search directories in priority order.
func getSkillRoots(cwd string) []skillSource {
	home, _ := homeDir()
	return []skillSource{
		{Root: filepath.Join(cwd, managedSkillDir, "skills"), Source: "project"},
		{Root: filepath.Join(home, managedSkillDir, "skills"), Source: "user"},
		{Root: filepath.Join(cwd, compatSkillDir, "skills"), Source: "compat_project"},
		{Root: filepath.Join(home, compatSkillDir, "skills"), Source: "compat_user"},
	}
}

// getManagedSkillRoot returns the managed skill directory for a given scope.
func getManagedSkillRoot(scope, cwd string) string {
	if scope == "project" {
		return filepath.Join(cwd, managedSkillDir, "skills")
	}
	home, _ := homeDir()
	return filepath.Join(home, managedSkillDir, "skills")
}

// extractDescription parses the first non-heading paragraph from a SKILL.md
// markdown string to use as the skill description.
func extractDescription(markdown string) string {
	normalized := strings.ReplaceAll(markdown, "\r\n", "\n")

	paragraphs := strings.Split(normalized, "\n\n")
	for _, block := range paragraphs {
		block = strings.TrimSpace(block)
		if block == "" {
			continue
		}

		// Skip heading blocks
		if strings.HasPrefix(block, "#") {
			continue
		}

		// Find the first non-empty, non-heading line
		for _, line := range strings.Split(block, "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			return strings.ReplaceAll(line, "`", "")
		}
	}

	return "No description provided."
}

// listSkillDirs reads all skill subdirectories from a single source root.
func listSkillDirs(src skillSource) ([]LoadedSkill, error) {
	entries, err := os.ReadDir(src.Root)
	if err != nil {
		return nil, nil
	}

	var results []LoadedSkill
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		skillPath := filepath.Join(src.Root, entry.Name(), "SKILL.md")
		content, err := os.ReadFile(skillPath)
		if err != nil {
			continue
		}

		results = append(results, LoadedSkill{
			SkillSummary: SkillSummary{
				Name:        entry.Name(),
				Description: extractDescription(string(content)),
				Path:        skillPath,
				Source:      src.Source,
			},
			Content: string(content),
		})
	}
	return results, nil
}

// DiscoverSkills finds all skills across all four search directories.
// Earlier sources take priority; duplicate names are skipped.
func DiscoverSkills(cwd string) ([]SkillSummary, error) {
	seen := make(map[string]bool)
	var summaries []SkillSummary

	for _, src := range getSkillRoots(cwd) {
		skills, err := listSkillDirs(src)
		if err != nil {
			continue
		}
		for _, skill := range skills {
			if !seen[skill.Name] {
				seen[skill.Name] = true
				summaries = append(summaries, skill.SkillSummary)
			}
		}
	}

	return summaries, nil
}

// LoadSkill finds and loads a skill by name, searching in priority order.
// Returns nil if the skill is not found.
func LoadSkill(cwd, name string) (*LoadedSkill, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, nil
	}

	for _, src := range getSkillRoots(cwd) {
		skillPath := filepath.Join(src.Root, name, "SKILL.md")
		content, err := os.ReadFile(skillPath)
		if err != nil {
			continue
		}

		s := string(content)
		return &LoadedSkill{
			SkillSummary: SkillSummary{
				Name:        name,
				Description: extractDescription(s),
				Path:        skillPath,
				Source:      src.Source,
			},
			Content: s,
		}, nil
	}
	return nil, nil
}

// InstallSkillOptions holds parameters for installing a skill.
type InstallSkillOptions struct {
	Cwd        string
	SourcePath string
	Name       string // optional; inferred from directory name if empty
	Scope      string // "user" or "project"
}

func resolveSourcePath(cwd, sourcePath string) string {
	if !filepath.IsAbs(sourcePath) {
		return filepath.Join(cwd, sourcePath)
	}
	return sourcePath
}

// InstallSkill copies a skill from sourcePath into the managed skill directory.
func InstallSkill(opts InstallSkillOptions) (*SkillSummary, error) {
	scope := opts.Scope
	if scope == "" {
		scope = "user"
	}

	src := resolveSourcePath(opts.Cwd, opts.SourcePath)

	// Try to read a SKILL.md from the source directory
	entries, err := os.ReadDir(src)
	var content []byte
	var inferredName string

	if err == nil {
		for _, e := range entries {
			if !e.IsDir() && e.Name() == "SKILL.md" {
				content, err = os.ReadFile(filepath.Join(src, "SKILL.md"))
				if err != nil {
					content = nil
				} else {
					inferredName = filepath.Base(src)
				}
				break
			}
		}
		if content == nil {
			return nil, os.ErrNotExist
		}
	} else {
		// Try the path as a direct file
		tryPath := src
		if !strings.HasSuffix(tryPath, "SKILL.md") {
			tryPath = filepath.Join(tryPath, "SKILL.md")
		}
		content, err = os.ReadFile(tryPath)
		if err != nil {
			return nil, err
		}
		inferredName = filepath.Base(filepath.Dir(tryPath))
	}

	skillName := opts.Name
	if skillName == "" {
		skillName = inferredName
	}
	skillName = strings.TrimSpace(skillName)
	if skillName == "" {
		// fallback
		skillName = filepath.Base(src)
	}

	targetRoot := getManagedSkillRoot(scope, opts.Cwd)
	targetDir := filepath.Join(targetRoot, skillName)
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return nil, err
	}

	targetPath := filepath.Join(targetDir, "SKILL.md")
	if err := os.WriteFile(targetPath, content, 0o644); err != nil {
		return nil, err
	}

	return &SkillSummary{
		Name:        skillName,
		Description: extractDescription(string(content)),
		Path:        targetPath,
		Source:      scope,
	}, nil
}

// RemoveManagedSkill deletes the skill directory from the managed skill directory.
// Returns true if the skill was found and removed.
func RemoveManagedSkill(cwd, name, scope string) (bool, error) {
	path := filepath.Join(getManagedSkillRoot(scope, cwd), name)
	// Check if path exists first
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return false, nil
	}
	err := os.RemoveAll(path)
	if err != nil {
		return false, err
	}
	return true, nil
}
