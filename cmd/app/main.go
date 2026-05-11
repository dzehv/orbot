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

func main() {
	apiKey := os.Getenv("OPENROUTER_API_KEY")
	if apiKey == "" {
		fmt.Println("error: OPENROUTER_API_KEY not set")
		os.Exit(1)
	}

	req := api.Request{
		Model: api.DefaultModel,
		Messages: []api.Message{
			{Role: "system", Content: "you are a cli coding assistant. use tools to read, write files, and execute shell commands. keep your text responses concise."},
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

		req.Messages = append(req.Messages, api.Message{Role: "user", Content: userInput})
		agent.ProcessTurn(apiKey, &req)
	}
}
