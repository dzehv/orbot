package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const (
	OpenRouterURL = "https://openrouter.ai/api/v1/chat/completions"
	DefaultModel  = "inclusionai/ring-2.6-1t:free"
)

// ToolCall ...
type ToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

// Message ...
type Message struct {
	Role       string     `json:"role"`
	Content    string     `json:"content"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
}

// Function ...
type Function struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

// Tool ...
type Tool struct {
	Type     string   `json:"type"`
	Function Function `json:"function"`
}

// Request ...
type Request struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Tools    []Tool    `json:"tools,omitempty"`
}

// Response ...
type Response struct {
	Choices []struct {
		Message Message `json:"message"`
	} `json:"choices"`
}

// SendRequest executes http post to openrouter
func SendRequest(apiKey string, reqData Request) (*Response, error) {
	jsonData, err := json.Marshal(reqData)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", OpenRouterURL, bytes.NewBuffer(jsonData))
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
