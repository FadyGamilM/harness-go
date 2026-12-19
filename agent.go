package main

import (
	"context"
	"fmt"

	"google.golang.org/genai"
)

const model = "gemini-3.5-flash-lite"

var (
	ctx       = context.Background()
	client, _ = genai.NewClient(ctx, nil)
)

// runAgent loops: ask the model; if it called tools, run them and ask again; else we're done.
func runAgent(messages []*genai.Content) []*genai.Content {
	start := len(messages) - 1 // the user's line; dropped if the turn fails
	toolSet := &genai.GenerateContentConfig{Tools: tools}
	b := &budget{} // one budget per task = per call of runAgent
	for {
		res, err := client.Models.GenerateContent(ctx, model, messages, toolSet)
		if err != nil {
			fmt.Println("error:", err)
			return messages[:start]
		}
		if res.UsageMetadata != nil {
			b.count(int(res.UsageMetadata.TotalTokenCount))
		}
		// Append the whole content, never just the text: the history only ever grows.
		messages = append(messages, res.Candidates[0].Content)
		calls := res.FunctionCalls()
		if len(calls) == 0 {
			fmt.Printf("\n(ai) > %s\n", res.Text())
			return messages
		}
		// Over budget: answer the pending calls with an error (not run) so the history stays valid, then pause.
		paused := b.spent()
		toolResult := runTools(calls, paused)
		messages = append(messages, toolResult)
		if paused {
			fmt.Printf("\n(paused) stopped after %s. Type a message to continue.\n", b)
			return messages
		}
	}
}
