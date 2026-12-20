// The terminal. Read a line, hand it to the agent, repeat.
// The model remembers nothing. This slice is the whole memory, and the harness owns it.
package main

import "google.golang.org/genai"

func main() {
	var messages []*genai.Content
	for {
		userPrompt, ok := prompt()
		if !ok {
			return
		}
		if userPrompt == "" {
			continue
		}
		msgsHistory := append(compact(messages),
			genai.NewContentFromText(userPrompt, genai.RoleUser))
		messages = runAgent(msgsHistory)
	}
}
