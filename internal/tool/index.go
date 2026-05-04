package tool

// CreateDefaultToolRegistry creates a Registry pre-loaded with all built-in tools.
func CreateDefaultToolRegistry() *Registry {
	reg := NewRegistry()
	reg.AddTools([]Definition{
		ReadFileTool(),
		WriteFileTool(),
		ListFilesTool(),
		GrepTool(),
		RunCommandTool(),
		AskUserTool(),
		LoadSkillTool(),
		EditFileTool(),
		PatchFileTool(),
		ModifyFileTool(),
		WebFetchTool(),
		WebSearchTool(),
	})
	return reg
}
