package providers

import (
	"context"
	"fmt"
	"testing"

	"github.com/maccavelli/go-llmprovider-sdk/internal/wiretest"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/wirecase"
)

// TestEffortNone_BudgetOverridesOff_0098 (0098-MADR EN5, amendment 5, the
// owner's ruling "A request's budget overrides a default 'off'
// (Recommended)"): under WithReasoning's EffortNone, a request that names a
// Budget and no Effort is sent thinking with its budget, on claude and
// OpenCode's messages route; a request with no Reasoning, or one with neither
// a budget nor an effort, still inherits none and sends no thinking.
func TestEffortNone_BudgetOverridesOff_0098(t *testing.T) {
	off := llmprovider.WithReasoning(&llmprovider.Reasoning{Effort: llmprovider.EffortNone})
	for _, id := range []llmprovider.ProviderID{llmprovider.ProviderClaude, llmprovider.ProviderOpencodeZen} {
		for _, tc := range []struct {
			name      string
			reasoning *llmprovider.Reasoning
			budget    string // the budget_tokens sent, "" for no thinking
		}{
			{"a budget, no effort", &llmprovider.Reasoning{Budget: 2000}, "2000"},
			{"no Reasoning", nil, ""},
			{"an empty Reasoning", &llmprovider.Reasoning{}, ""},
		} {
			srv := wiretest.NewServer(t, wirecase.Case{}.Reply)
			req := noneReq(llmprovider.EffortNone)
			req.Reasoning = tc.reasoning
			if _, err := noneProvider(t, id, "claude-sonnet-5", srv.URL, nil, off).Generate(context.Background(), req); err != nil {
				t.Fatalf("%s, %s: %v", id, tc.name, err)
			}
			thinking, thinks := lastBody(srv)["thinking"].(map[string]any)
			switch {
			case tc.budget == "" && thinks:
				t.Errorf("%s, %s: thinking %v; want none, inherited", id, tc.name, thinking)
			case tc.budget != "" && fmt.Sprint(thinking["budget_tokens"]) != tc.budget:
				t.Errorf("%s, %s: thinking %v; want budget_tokens %s", id, tc.name, thinking, tc.budget)
			}
		}
	}
}
