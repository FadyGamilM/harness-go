// Context management: keep what we send to the model small, and show what it costs.
package main

import (
	"fmt"
	"slices"

	"google.golang.org/genai"
)

const maxResult = 12_000 // characters a tool result may put into the context

// gemini-3.5-flash-lite, US dollars per million tokens.
// Check the pricing for ur model
const (
	priceInput     = 0.30
	priceCacheRead = 0.03
	priceOutput    = 2.50 // thinking tokens are billed as output
)

const compactAt = 100_000 // prompt tokens: past this, the next task starts from a summary

var (
	spent      float64 // dollars spent since the program started
	lastPrompt int     // prompt tokens of the latest model call = how big the history is now
)

// compact replaces the whole history with a model-written summary once it is too big.
// ponytail: runs between tasks only; one task is already bounded by the budget and fit().
func compact(messages []*genai.Content) []*genai.Content {
	if lastPrompt < compactAt {
		return messages
	}
	ask := genai.NewContentFromText("Summarize this conversation so far in under 300 words. Keep names, decisions, file paths and open tasks.", genai.RoleUser)
	res, err := client.Models.GenerateContent(ctx, model, slices.Concat(messages, []*genai.Content{ask}), nil)
	if err != nil || res.Text() == "" {
		fmt.Println("  (compaction failed, keeping full history)", err)
		return messages
	}
	fmt.Printf("  (compacted %d messages, %d prompt tokens → summary)\n", len(messages), lastPrompt)
	lastPrompt = 0
	return []*genai.Content{genai.NewContentFromText("Summary of our conversation so far:\n"+res.Text(), genai.RoleUser)}
}

// Compact at the source: a huge result is cut where it is made, with a note on how to get the rest.
func fit(output string) string {
	if len(output) <= maxResult { // bytes >= characters, so this is a cheap early exit
		return output
	}
	r := []rune(output) // cut by characters, never mid-character
	if len(r) <= maxResult {
		return output
	}
	return fmt.Sprintf("%s\n[cut: %d more characters. Ask for a smaller part.]", string(r[:maxResult]), len(r)-maxResult)
}

// cost prints what one call cost, and returns the tokens it used for the budget.
func cost(u *genai.GenerateContentResponseUsageMetadata) int {
	prompt, cached := int(u.PromptTokenCount), int(u.CachedContentTokenCount)
	out := int(u.CandidatesTokenCount + u.ThoughtsTokenCount)
	dollars := (float64(prompt-cached)*priceInput + float64(cached)*priceCacheRead + float64(out)*priceOutput) / 1e6
	spent += dollars
	lastPrompt = prompt
	fmt.Printf("  · %d prompt tokens (%d cached), %d out, $%.5f (session $%.4f)\n", prompt, cached, out, dollars, spent)
	return prompt + out
}
