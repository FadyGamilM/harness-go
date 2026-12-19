// Guardrails. A cap on steps and tokens, so a stuck loop ends as a pause and not a bill, and a gate
// before anything the person cannot take back. The model proposes; the person decides.
package main

import (
	"errors"
	"fmt"
)

const (
	maxSteps  = 25      // model calls per task
	maxTokens = 300_000 // input plus output tokens per task
)

var askFirst = map[string]bool{"write_file": true, "delete_file": true} // changes something

// One budget per task: count every model call, and say when either cap is reached.
type budget struct{ steps, tokens int }

func (b *budget) count(used int) { b.steps++; b.tokens += used }
func (b *budget) spent() bool    { return b.steps >= maxSteps || b.tokens >= maxTokens }
func (b *budget) String() string { return fmt.Sprintf("%d steps and %d tokens", b.steps, b.tokens) }

// A no becomes an error the model can see, so it asks instead of trying again.
func gate(name string, args map[string]any) error {
	if askFirst[name] && !confirm(fmt.Sprintf("allow %s %v?", name, args)) {
		return errors.New("the person said no. Ask them what to do instead")
	}
	return nil
}
