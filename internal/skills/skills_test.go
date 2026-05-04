package skills

import (
	"os"
	"path/filepath"
	"testing"
)

func writeSkill(t *testing.T, root, name, content string) {
	t.Helper()
	dir := filepath.Join(root, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// withHomeDir overrides the package-level homeDir function for the duration of a test.
func withHomeDir(t *testing.T, dir string) {
	t.Helper()
	orig := homeDir
	homeDir = func() (string, error) { return dir, nil }
	t.Cleanup(func() { homeDir = orig })
}

func TestExtractDescription(t *testing.T) {
	tests := []struct {
		name     string
		markdown string
		expected string
	}{
		{
			name:     "simple paragraph",
			markdown: "# My Skill\n\nThis is a skill description.",
			expected: "This is a skill description.",
		},
		{
			name:     "heading skip",
			markdown: "## Another heading\n\nNot this one.\n\nThis is the description.",
			expected: "Not this one.",
		},
		{
			name:     "inline code stripped",
			markdown: "# Skill\n\nUse `my-tool` for the job.",
			expected: "Use my-tool for the job.",
		},
		{
			name:     "no content",
			markdown: "",
			expected: "No description provided.",
		},
		{
			name:     "only headings",
			markdown: "# Title\n\n## Subtitle",
			expected: "No description provided.",
		},
		{
			name:     "CRLF normalization",
			markdown: "# Title\r\n\r\nDescription here.",
			expected: "Description here.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractDescription(tt.markdown)
			if got != tt.expected {
				t.Errorf("extractDescription() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestDiscoverSkills(t *testing.T) {
	cwd := t.TempDir()
	hDir := t.TempDir()
	withHomeDir(t, hDir)

	// Create skills in different sources
	writeSkill(t, filepath.Join(cwd, ".mini-code", "skills"), "project-skill", "# Project Skill\n\nProject-level skill.")
	writeSkill(t, filepath.Join(hDir, ".mini-code", "skills"), "user-skill", "# User Skill\n\nUser-level skill.")
	writeSkill(t, filepath.Join(cwd, ".claude", "skills"), "compat-project-skill", "# Compat\n\nCompat project skill.")
	writeSkill(t, filepath.Join(hDir, ".claude", "skills"), "compat-user-skill", "# Compat User\n\nCompat user skill.")

	skills, err := DiscoverSkills(cwd)
	if err != nil {
		t.Fatalf("DiscoverSkills failed: %v", err)
	}

	if len(skills) != 4 {
		t.Fatalf("expected 4 skills, got %d", len(skills))
	}

	// Verify all names are present
	names := make(map[string]bool)
	for _, s := range skills {
		names[s.Name] = true
	}
	for _, expected := range []string{"project-skill", "user-skill", "compat-project-skill", "compat-user-skill"} {
		if !names[expected] {
			t.Errorf("missing skill: %s", expected)
		}
	}
}

func TestDiscoverSkills_PriorityOverride(t *testing.T) {
	cwd := t.TempDir()
	hDir := t.TempDir()
	withHomeDir(t, hDir)

	// Same name in project and user - project should win
	writeSkill(t, filepath.Join(cwd, ".mini-code", "skills"), "dupe-skill", "# Project\n\nProject description.")
	writeSkill(t, filepath.Join(hDir, ".mini-code", "skills"), "dupe-skill", "# User\n\nUser description.")

	skills, err := DiscoverSkills(cwd)
	if err != nil {
		t.Fatal(err)
	}

	if len(skills) != 1 {
		t.Fatalf("expected 1 skill (deduped), got %d", len(skills))
	}
	if skills[0].Source != "project" {
		t.Errorf("expected project source, got %s", skills[0].Source)
	}
	if skills[0].Description != "Project description." {
		t.Errorf("expected project description, got %q", skills[0].Description)
	}
}

func TestDiscoverSkills_Empty(t *testing.T) {
	cwd := t.TempDir()
	hDir := t.TempDir()
	withHomeDir(t, hDir)

	skills, err := DiscoverSkills(cwd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(skills) != 0 {
		t.Fatalf("expected 0 skills, got %d", len(skills))
	}
}

func TestLoadSkill(t *testing.T) {
	cwd := t.TempDir()
	hDir := t.TempDir()
	withHomeDir(t, hDir)

	writeSkill(t, filepath.Join(cwd, ".mini-code", "skills"), "my-skill", "# My Skill\n\nThis does stuff.")

	skill, err := LoadSkill(cwd, "my-skill")
	if err != nil {
		t.Fatalf("LoadSkill failed: %v", err)
	}
	if skill == nil {
		t.Fatal("expected skill to be loaded")
	}
	if skill.Name != "my-skill" {
		t.Errorf("expected name 'my-skill', got %q", skill.Name)
	}
	if skill.Description != "This does stuff." {
		t.Errorf("unexpected description: %q", skill.Description)
	}
	if skill.Source != "project" {
		t.Errorf("expected source 'project', got %q", skill.Source)
	}
	if skill.Content != "# My Skill\n\nThis does stuff." {
		t.Errorf("content mismatch: %q", skill.Content)
	}
}

func TestLoadSkill_NotFound(t *testing.T) {
	cwd := t.TempDir()
	hDir := t.TempDir()
	withHomeDir(t, hDir)

	skill, err := LoadSkill(cwd, "nonexistent")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if skill != nil {
		t.Fatal("expected nil for nonexistent skill")
	}
}

func TestLoadSkill_EmptyName(t *testing.T) {
	cwd := t.TempDir()
	hDir := t.TempDir()
	withHomeDir(t, hDir)

	skill, err := LoadSkill(cwd, "  ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if skill != nil {
		t.Fatal("expected nil for empty skill name")
	}
}

func TestInstallSkill(t *testing.T) {
	cwd := t.TempDir()
	hDir := t.TempDir()
	withHomeDir(t, hDir)

	// Create a source skill directory
	srcDir := filepath.Join(cwd, "source-skill")
	writeSkill(t, srcDir, "", "# Source Skill\n\nDescription here.")

	summary, err := InstallSkill(InstallSkillOptions{
		Cwd:        cwd,
		SourcePath: srcDir,
		Scope:      "project",
	})
	if err != nil {
		t.Fatalf("InstallSkill failed: %v", err)
	}

	if summary.Name != "source-skill" {
		t.Errorf("expected name 'source-skill', got %q", summary.Name)
	}
	if summary.Description != "Description here." {
		t.Errorf("unexpected description: %q", summary.Description)
	}

	// Verify file was created
	expectedPath := filepath.Join(cwd, ".mini-code", "skills", "source-skill", "SKILL.md")
	data, err := os.ReadFile(expectedPath)
	if err != nil {
		t.Fatalf("expected installed skill file at %s: %v", expectedPath, err)
	}
	if string(data) != "# Source Skill\n\nDescription here." {
		t.Errorf("content mismatch: %q", string(data))
	}
}

func TestInstallSkill_WithExplicitName(t *testing.T) {
	cwd := t.TempDir()
	hDir := t.TempDir()
	withHomeDir(t, hDir)

	srcDir := filepath.Join(cwd, "orig-name")
	writeSkill(t, srcDir, "", "# Original\n\nDesc.")

	summary, err := InstallSkill(InstallSkillOptions{
		Cwd:        cwd,
		SourcePath: srcDir,
		Name:       "custom-name",
		Scope:      "user",
	})
	if err != nil {
		t.Fatalf("InstallSkill failed: %v", err)
	}
	if summary.Name != "custom-name" {
		t.Errorf("expected 'custom-name', got %q", summary.Name)
	}

	// Verify it was installed under the custom name
	expectedPath := filepath.Join(hDir, ".mini-code", "skills", "custom-name", "SKILL.md")
	if _, err := os.Stat(expectedPath); os.IsNotExist(err) {
		t.Error("installed skill not found at expected path")
	}
}

func TestRemoveManagedSkill(t *testing.T) {
	cwd := t.TempDir()
	hDir := t.TempDir()
	withHomeDir(t, hDir)

	// Install a skill
	writeSkill(t, filepath.Join(cwd, ".mini-code", "skills"), "to-remove", "# Remove\n\nPlease remove me.")

	removed, err := RemoveManagedSkill(cwd, "to-remove", "project")
	if err != nil {
		t.Fatalf("RemoveManagedSkill failed: %v", err)
	}
	if !removed {
		t.Error("expected skill to be removed")
	}

	// Verify it's gone
	skillPath := filepath.Join(cwd, ".mini-code", "skills", "to-remove")
	if _, err := os.Stat(skillPath); !os.IsNotExist(err) {
		t.Error("skill directory still exists after removal")
	}
}

func TestRemoveManagedSkill_Nonexistent(t *testing.T) {
	cwd := t.TempDir()
	hDir := t.TempDir()
	withHomeDir(t, hDir)

	removed, err := RemoveManagedSkill(cwd, "nonexistent", "project")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if removed {
		t.Error("expected false for nonexistent skill")
	}
}

func TestGetManagedSkillRoot(t *testing.T) {
	cwd := t.TempDir()
	hDir := t.TempDir()
	withHomeDir(t, hDir)

	projectRoot := getManagedSkillRoot("project", cwd)
	if !filepath.IsAbs(projectRoot) {
		t.Error("expected absolute path for project root")
	}
	if projectRoot != filepath.Join(cwd, ".mini-code", "skills") {
		t.Errorf("unexpected project root: %s", projectRoot)
	}

	userRoot := getManagedSkillRoot("user", cwd)
	if userRoot != filepath.Join(hDir, ".mini-code", "skills") {
		t.Errorf("unexpected user root: %s", userRoot)
	}
}

func TestListSkillDirs(t *testing.T) {
	cwd := t.TempDir()
	skillsDir := filepath.Join(cwd, "skills")

	writeSkill(t, skillsDir, "skill-a", "# A\n\nSkill A description.")
	writeSkill(t, skillsDir, "skill-b", "# B\n\nSkill B description.")

	// Create a non-skill directory (no SKILL.md)
	os.MkdirAll(filepath.Join(skillsDir, "not-a-skill"), 0o755)

	src := skillSource{Root: skillsDir, Source: "project"}
	skills, err := listSkillDirs(src)
	if err != nil {
		t.Fatalf("listSkillDirs failed: %v", err)
	}

	if len(skills) != 2 {
		t.Fatalf("expected 2 skills, got %d", len(skills))
	}
}

func TestListSkillDirs_Nonexistent(t *testing.T) {
	src := skillSource{Root: "/nonexistent/path", Source: "project"}
	skills, err := listSkillDirs(src)
	if err != nil {
		t.Fatalf("unexpected error for nonexistent dir: %v", err)
	}
	if len(skills) != 0 {
		t.Fatalf("expected 0 skills, got %d", len(skills))
	}
}

func TestDiscoverSkills_ValidatesSources(t *testing.T) {
	cwd := t.TempDir()
	hDir := t.TempDir()
	withHomeDir(t, hDir)

	// Only create skills in compat sources
	writeSkill(t, filepath.Join(cwd, ".claude", "skills"), "legacy-skill", "# Legacy\n\nFrom .claude directory.")
	writeSkill(t, filepath.Join(hDir, ".claude", "skills"), "global-legacy", "# Global Legacy\n\nFrom global .claude.")

	skills, err := DiscoverSkills(cwd)
	if err != nil {
		t.Fatalf("DiscoverSkills failed: %v", err)
	}

	if len(skills) != 2 {
		t.Fatalf("expected 2 skills from compat sources, got %d", len(skills))
	}

	// Verify sources
	for _, s := range skills {
		if s.Source != "compat_project" && s.Source != "compat_user" {
			t.Errorf("expected compat source, got %q for %s", s.Source, s.Name)
		}
	}
}
