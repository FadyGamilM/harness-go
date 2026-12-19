package main

import (
	"context"
	"fmt"

	"google.golang.org/genai"
)

const model = "gemini-3.5-flash-lite"

var (
	ctx       = context.Background()
	client, _ = genai.NewClient(ctx, nil) // reads GEMINI_API_KEY from the environment
)

// runAgent loops: ask the model; if it called tools, run them and ask again; else we're done.
func runAgent(messages []*genai.Content) []*genai.Content {
	start := len(messages) - 1 // the user's line; dropped if the turn fails
	toolSet := &genai.GenerateContentConfig{Tools: tools}
	for {
		res, err := client.Models.GenerateContent(ctx, model, messages, toolSet)
		if err != nil {
			fmt.Println("error:", err)
			return messages[:start]
		}
		// Append the whole content, never just the text: the history only ever grows.
		messages = append(messages, res.Candidates[0].Content)
		calls := res.FunctionCalls()
		if len(calls) == 0 {
			fmt.Printf("\n(ai) > %s\n", res.Text())
			return messages
		}
		messages = append(messages, runTools(calls))
	}
}
