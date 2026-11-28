package llmprovider

import (
	"errors"
	"testing"
)

// TestEffort_NoneMinimal_0098 (0098-MADR EN2, EN4): EffortNone is "none" and
// EffortMinimal "minimal"; a request and WithReasoning take each; EffortNone
// with a budget is refused before the network, from both, with
// ErrInvalidRequest, while EffortMinimal takes one.
func TestEffort_NoneMinimal_0098(t *testing.T) {
	if EffortNone != "none" || EffortMinimal != "minimal" {
		t.Errorf("EffortNone, EffortMinimal = %q, %q; want none, minimal", EffortNone, EffortMinimal)
	}
	input := []Item{MessageItem{Role: RoleUser, Text: "hi"}}
	for _, effort := range []Effort{EffortNone, EffortMinimal} {
		req := &Request{Input: input, Reasoning: &Reasoning{Effort: effort}}
		if err := req.validate(); err != nil {
			t.Errorf("a request at %s: %v; want valid", effort, err)
		}
		if _, err := ResolveOptions(ProviderOpenAI, []Option{WithReasoning(&Reasoning{Effort: effort})}); err != nil {
			t.Errorf("WithReasoning at %s: %v; want accepted", effort, err)
		}
	}
	budgeted := &Reasoning{Effort: EffortNone, Budget: 512}
	if err := (&Request{Input: input, Reasoning: budgeted}).validate(); !errors.Is(err, ErrInvalidRequest) {
		t.Errorf("a request at none with a budget: %v; want ErrInvalidRequest", err)
	}
	if _, err := ResolveOptions(ProviderOpenAI, []Option{WithReasoning(budgeted)}); !errors.Is(err, ErrInvalidRequest) {
		t.Errorf("WithReasoning at none with a budget: %v; want ErrInvalidRequest", err)
	}
	if err := (&Request{Input: input, Reasoning: &Reasoning{Effort: EffortMinimal, Budget: 512}}).validate(); err != nil {
		t.Errorf("a request at minimal with a budget: %v; want valid", err)
	}
}
