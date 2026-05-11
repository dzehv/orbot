package agent

import (
	"fmt"
	"orbot/internal/api"
	"orbot/internal/tools"
)

// ProcessTurn handles streaming tool execution loop until a text response is reached
func ProcessTurn(apiKey string, req *api.Request) {
	for {
		var fullContent string
		toolCallMap := make(map[int]*api.ToolCall)

		fmt.Print("\n\033[32magent:\033[0m ")

		err := api.SendStreamRequest(apiKey, *req, func(chunk *api.StreamResponse) {
			if len(chunk.Choices) == 0 {
				return
			}
			delta := chunk.Choices[0].Delta

			// stream regular text to console
			if delta.Content != nil && *delta.Content != "" {
				fmt.Print(*delta.Content)
				fullContent += *delta.Content
			}

			// aggregate tool call chunks
			for _, tcChunk := range delta.ToolCalls {
				idx := tcChunk.Index
				if _, exists := toolCallMap[idx]; !exists {
					toolCallMap[idx] = &api.ToolCall{
						ID:   tcChunk.ID,
						Type: "function",
					}
				}
				if tcChunk.Function.Name != "" {
					toolCallMap[idx].Function.Name = tcChunk.Function.Name
				}
				if tcChunk.Function.Arguments != "" {
					toolCallMap[idx].Function.Arguments += tcChunk.Function.Arguments
				}
			}
		})

		fmt.Println() // newline after stream finishes

		if err != nil {
			fmt.Printf("\033[31mrequest failed: %v\033[0m\n", err)
			return
		}

		// convert aggregated map to slice
		var finalToolCalls []api.ToolCall
		for i := 0; i < len(toolCallMap); i++ {
			if tc, ok := toolCallMap[i]; ok {
				finalToolCalls = append(finalToolCalls, *tc)
			}
		}

		// append assistant's full response to history
		assistantMsg := api.Message{
			Role:      "assistant",
			Content:   fullContent,
			ToolCalls: finalToolCalls,
		}
		req.Messages = append(req.Messages, assistantMsg)

		// if no tools were called, the turn is complete
		if len(finalToolCalls) == 0 {
			break
		}

		// execute requested tools and append results
		for _, tc := range finalToolCalls {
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
