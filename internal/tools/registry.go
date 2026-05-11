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
						"path": map[string]string{
							"type":        "string",
							"description": "relative path to file",
						},
					},
					"required": []string{"path"},
				},
			},
		},
		{
			Type: "function",
			Function: api.Function{
				Name:        "write_file",
				Description: "writes new content to file",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"path": map[string]string{
							"type":        "string",
							"description": "relative path to file",
						},
						"content": map[string]string{
							"type":        "string",
							"description": "source code or text to write",
						},
					},
					"required": []string{"path", "content"},
				},
			},
		},
		{
			Type: "function",
			Function: api.Function{
				Name:        "execute_command",
				Description: "executes a shell command and returns output",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"command": map[string]string{
							"type":        "string",
							"description": "shell command to execute",
						},
					},
					"required": []string{"command"},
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
	case "execute_command":
		return executeCommand(params["command"])
	default:
		return "unknown tool"
	}
}
