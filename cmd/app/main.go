package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"orbot/internal/agent"
	"orbot/internal/api"
	"orbot/internal/tools"
)

// loadContext attempts to read project-specific instructions
func loadContext() string {
	var context strings.Builder

	if data, err := os.ReadFile("AI_CONTEXT.md"); err == nil {
		context.WriteString("\n\nproject guidelines (from AI_CONTEXT.md):\n")
		context.Write(data)
	}

	if data, err := os.ReadFile(".orbot_system"); err == nil {
		context.WriteString("\n\nlocal system prompt (from .orbot_system):\n")
		context.Write(data)
	}

	return context.String()
}

func main() {
	apiKey := os.Getenv("OPENROUTER_API_KEY")
	if apiKey == "" {
		fmt.Println("error: OPENROUTER_API_KEY not set")
		os.Exit(1)
	}

	baseSystemPrompt := "you are a cli coding assistant. use tools to read, write, patch files, and execute shell commands. keep your text responses concise."
	systemPrompt := baseSystemPrompt + loadContext()

	req := api.Request{
		Model: api.DefaultModel,
		Messages: []api.Message{
			{Role: "system", Content: systemPrompt},
		},
		Tools: tools.DefineTools(),
	}

	scanner := bufio.NewScanner(os.Stdin)

	// handle cli arguments if present
	if len(os.Args) > 1 {
		initialPrompt := strings.Join(os.Args[1:], " ")
		fmt.Printf("\033[34muser:\033[0m %s\n", initialPrompt)
		req.Messages = append(req.Messages, api.Message{Role: "user", Content: initialPrompt})
		agent.ProcessTurn(apiKey, &req)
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

		// handle memory clearing
		if userInput == "/clear" {
			req.Messages = []api.Message{
				{Role: "system", Content: systemPrompt},
			}
			fmt.Println("\033[32m>> context history cleared. ready for a new task.\033[0m")
			continue
		}

		req.Messages = append(req.Messages, api.Message{Role: "user", Content: userInput})
		agent.ProcessTurn(apiKey, &req)
	}
}
