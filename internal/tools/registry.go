package tools

import (
	"encoding/json"
	"fmt"
	"orbot/internal/api"
)

// DefineTools returns the list of available capabilities
func DefineTools() []api.Tool {
	return []api.Tool{
		{
			Type: "function",
			Function: api.Function{
				Name:        "read_file",
				Description: "reads file content",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"path": map[string]string{"type": "string", "description": "relative path"},
					},
					"required": []string{"path"},
				},
			},
		},
		{
			Type: "function",
			Function: api.Function{
				Name:        "write_file",
				Description: "writes new content to file (full overwrite). use carefully on small files.",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"path":    map[string]string{"type": "string", "description": "relative path"},
						"content": map[string]string{"type": "string", "description": "content to write"},
					},
					"required": []string{"path", "content"},
				},
			},
		},
		{
			Type: "function",
			Function: api.Function{
				Name:        "patch_file",
				Description: "replaces a specific block of text in a file with new content. prefer this over write_file for large files.",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"path":    map[string]string{"type": "string", "description": "relative path"},
						"search":  map[string]string{"type": "string", "description": "exact text block to replace. must match exactly including indents."},
						"replace": map[string]string{"type": "string", "description": "new text block to insert"},
					},
					"required": []string{"path", "search", "replace"},
				},
			},
		},
		{
			Type: "function",
			Function: api.Function{
				Name:        "execute_command",
				Description: "executes a generic shell command",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"command": map[string]string{"type": "string", "description": "shell command"},
					},
					"required": []string{"command"},
				},
			},
		},
		{
			Type: "function",
			Function: api.Function{
				Name:        "list_directory",
				Description: "lists files and folders in a directory",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"path": map[string]string{"type": "string", "description": "directory path"},
					},
					"required": []string{"path"},
				},
			},
		},
		{
			Type: "function",
			Function: api.Function{
				Name:        "search_code",
				Description: "searches for a string or regex pattern in the project",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"pattern": map[string]string{"type": "string", "description": "search pattern"},
						"path":    map[string]string{"type": "string", "description": "directory to search in, usually ."},
					},
					"required": []string{"pattern", "path"},
				},
			},
		},
		{
			Type: "function",
			Function: api.Function{
				Name:        "git_action",
				Description: "executes a git command (e.g. status, diff, log)",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"args": map[string]string{"type": "string", "description": "git arguments (e.g. 'diff HEAD')"},
					},
					"required": []string{"args"},
				},
			},
		},
	}
}

// ExecuteTool routes the tool call to specific implementation
func ExecuteTool(name, args string) string {
	var params map[string]string
	if err := json.Unmarshal([]byte(args), &params); err != nil {
		return fmt.Sprintf("error parsing args: %v", err)
	}

	switch name {
	case "read_file":
		return readFile(params["path"])
	case "write_file":
		return writeFile(params["path"], params["content"])
	case "patch_file":
		return patchFile(params["path"], params["search"], params["replace"])
	case "execute_command":
		return executeCommand(params["command"])
	case "list_directory":
		return listDirectory(params["path"])
	case "search_code":
		return searchCode(params["pattern"], params["path"])
	case "git_action":
		return gitAction(params["args"])
	default:
		return "unknown tool"
	}
}
