package agent

import (
	"fmt"
	"orbot/internal/api"
	"orbot/internal/tools"
)

// ProcessTurn handles tool execution loop until a text response is reached
func ProcessTurn(apiKey string, req *api.Request) {
	for {
		resp, err := api.SendRequest(apiKey, *req)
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
			result := tools.ExecuteTool(tc.Function.Name, tc.Function.Arguments)

			toolResponse := api.Message{
				Role:       "tool",
				ToolCallID: tc.ID,
				Content:    result,
			}
			req.Messages = append(req.Messages, toolResponse)
		}
	}
}
