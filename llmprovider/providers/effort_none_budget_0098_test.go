package providers

import (
	"context"
	"fmt"
	"testing"

	"github.com/maccavelli/go-llmprovider-sdk/internal/wiretest"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/catalog"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/wirecase"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/providers/opencode"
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

// TestEffortNone_BudgetOverridesOff_OpenCodeRoutes_0098 (0098-MADR EN5,
// amendment 6, the coordinator's reading of the owner's ruling, which names
// OpenCode): on OpenCode's responses, chat and google routes, a request that
// names a Budget and no Effort does not inherit WithReasoning's EffortNone
// either. The responses route sends its default effort, medium; the chat
// route sends no reasoning setting; the google route, on a budget shape,
// sends the request's budget.
func TestEffortNone_BudgetOverridesOff_OpenCodeRoutes_0098(t *testing.T) {
	off := llmprovider.WithReasoning(&llmprovider.Reasoning{Effort: llmprovider.EffortNone})
	budgetOnly := func() *llmprovider.Request {
		req := noneReq(llmprovider.EffortNone)
		req.Reasoning = &llmprovider.Reasoning{Budget: 2000}
		return req
	}

	srv := wiretest.NewServer(t, wirecase.Case{}.Reply)
	if _, err := noneProvider(t, llmprovider.ProviderOpencodeZen, "gpt-5.5", srv.URL, nil, off,
		opencode.WithRoute(opencode.RouteResponses)).Generate(context.Background(), budgetOnly()); err != nil {
		t.Fatalf("responses: %v", err)
	}
	if r, _ := lastBody(srv)["reasoning"].(map[string]any); r["effort"] != "medium" {
		t.Errorf("responses, a budget, no effort: reasoning %v; want effort medium, the route's default", r)
	}

	srv = wiretest.NewServer(t, wirecase.Case{}.Reply)
	if _, err := noneProvider(t, llmprovider.ProviderOpencodeZen, "glm-0098", srv.URL, nil, off,
		opencode.WithRoute(opencode.RouteChatCompletions)).Generate(context.Background(), budgetOnly()); err != nil {
		t.Fatalf("chat: %v", err)
	}
	body := lastBody(srv)
	for _, key := range []string{"reasoning", "reasoning_effort"} {
		if v, ok := body[key]; ok {
			t.Errorf("chat, a budget, no effort: %s %v sent; want no reasoning setting", key, v)
		}
	}

	srv = wiretest.NewServer(t, wirecase.Case{}.Reply)
	budget := &factsLayer{model: "gemini-2.5-flash", known: []catalog.Field{catalog.FieldReasoningBudget}}
	if _, err := noneProvider(t, llmprovider.ProviderOpencodeZen, "gemini-2.5-flash", srv.URL, budget, off).Generate(
		context.Background(), budgetOnly()); err != nil {
		t.Fatalf("google: %v", err)
	}
	gen, _ := lastBody(srv)["generationConfig"].(map[string]any)
	if cfg, _ := gen["thinkingConfig"].(map[string]any); fmt.Sprint(cfg["thinkingBudget"]) != "2000" {
		t.Errorf("google, budget shape, a budget, no effort: thinkingConfig %v; want thinkingBudget 2000", cfg)
	}
}
