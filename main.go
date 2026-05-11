package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
)

const (
	openRouterURL = "https://openrouter.ai/api/v1/chat/completions"
	defaultModel  = "inclusionai/ring-2.6-1t:free"
)

type ToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

type Message struct {
	Role       string     `json:"role"`
	Content    string     `json:"content"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
}

type Function struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

type Tool struct {
	Type     string   `json:"type"`
	Function Function `json:"function"`
}

type Request struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Tools    []Tool    `json:"tools,omitempty"`
}

type Response struct {
	Choices []struct {
		Message Message `json:"message"`
	} `json:"choices"`
}

func defineTools() []Tool {
	return []Tool{
		{
			Type: "function",
			Function: Function{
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
			Function: Function{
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
			Function: Function{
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

func sendRequest(apiKey string, reqData Request) (*Response, error) {
	jsonData, err := json.Marshal(reqData)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", openRouterURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("HTTP-Referer", "https://github.com/local/orbot")
	req.Header.Set("X-Title", "OrBot")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("api error: %s", string(body))
	}

	var openRouterResp Response
	if err := json.Unmarshal(body, &openRouterResp); err != nil {
		return nil, err
	}

	return &openRouterResp, nil
}

func executeTool(name, args string) string {
	var params map[string]string
	if err := json.Unmarshal([]byte(args), &params); err != nil {
		return fmt.Sprintf("error parsing args: %v", err)
	}

	switch name {
	case "read_file":
		path := params["path"]
		fmt.Printf("\033[36m>> reading file: %s\033[0m\n", path)
		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Sprintf("error reading file: %v", err)
		}
		return string(data)

	case "write_file":
		path := params["path"]
		fmt.Printf("\033[36m>> writing file: %s\033[0m\n", path)
		content := params["content"]
		err := os.WriteFile(path, []byte(content), 0644)
		if err != nil {
			return fmt.Sprintf("error writing file: %v", err)
		}
		return "file written successfully"

	case "execute_command":
		cmdStr := params["command"]
		fmt.Printf("\033[33m>> running command: %s\033[0m\n", cmdStr)
		cmd := exec.Command("sh", "-c", cmdStr)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Sprintf("error: %v\noutput: %s", err, string(out))
		}
		return string(out)

	default:
		return "unknown tool"
	}
}

// processAgentTurn handles tool execution loop until a text response is reached
func processAgentTurn(apiKey string, req *Request) {
	for {
		resp, err := sendRequest(apiKey, *req)
		if err != nil {
			fmt.Printf("\033[31mrequest failed: %v\033[0m\n", err)
			return
		}

		if len(resp.Choices) == 0 {
			fmt.Println("\033[31merror: empty response from api\033[0m")
			return
		}

		msg := resp.Choices[0].Message
		req.Messages = append(req.Messages, msg)

		if len(msg.ToolCalls) == 0 {
			fmt.Printf("\n\033[32magent:\033[0m %s\n", msg.Content)
			break
		}

		for _, tc := range msg.ToolCalls {
			result := executeTool(tc.Function.Name, tc.Function.Arguments)

			toolResponse := Message{
				Role:       "tool",
				ToolCallID: tc.ID,
				Content:    result,
			}
			req.Messages = append(req.Messages, toolResponse)
		}
	}
}

func main() {
	apiKey := os.Getenv("OPENROUTER_API_KEY")
	if apiKey == "" {
		fmt.Println("error: OPENROUTER_API_KEY not set")
		os.Exit(1)
	}

	req := Request{
		Model: defaultModel,
		Messages: []Message{
			{Role: "system", Content: "you are a cli coding assistant. use tools to read, write files, and execute shell commands. keep your text responses concise."},
		},
		Tools: defineTools(),
	}

	scanner := bufio.NewScanner(os.Stdin)

	// handle cli arguments if present
	if len(os.Args) > 1 {
		initialPrompt := strings.Join(os.Args[1:], " ")
		fmt.Printf("\033[34muser:\033[0m %s\n", initialPrompt)
		req.Messages = append(req.Messages, Message{Role: "user", Content: initialPrompt})
		processAgentTurn(apiKey, &req)

		return
	}

	// start repl loop
	for {
		fmt.Print("\n\033[34m> \033[0m")
		if !scanner.Scan() {
			break
		}

		userInput := strings.TrimSpace(scanner.Text())
		if userInput == "" {
			continue
		}
		if userInput == "exit" || userInput == "quit" {
			break
		}

		req.Messages = append(req.Messages, Message{Role: "user", Content: userInput})
		processAgentTurn(apiKey, &req)
	}
}
