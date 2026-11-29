package providers

import (
	"context"
	"fmt"
	"testing"

	"github.com/maccavelli/go-llmprovider-sdk/internal/wiretest"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/wirecase"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/providers/chatcompat"
)

// otherWires0099 are the eight providers 0099-MADR F14 extends 0098 EN5 to:
// each, with no facts, and how to build it.
var otherWires0099 = []struct {
	name  string
	id    llmprovider.ProviderID
	model string
}{
	{"openai", llmprovider.ProviderOpenAI, "gpt-6-luna"},
	{"chatcompat", "", "org/compat-0099"},
	{"grok", llmprovider.ProviderGrok, "grok-4.6"},
	{"gemini", llmprovider.ProviderGemini, "gemini-3.8-flash"},
	{"kilo", llmprovider.ProviderKilo, "openai/gpt-6-luna"},
	{"together", llmprovider.ProviderTogether, "openai/gpt-oss-120b"},
	{"huggingface", llmprovider.ProviderHuggingFace, "deepseek-ai/DeepSeek-V4.1-Flash"},
	{"ollama", llmprovider.ProviderOllama, "llama3.3:latest"},
}

// reasoningSent0099 is what body carries of reasoning, on any of the eight
// wires: the reasoning object, reasoning_effort, and Interactions'
// generation_config.thinking_level.
func reasoningSent0099(body map[string]any) string {
	got := map[string]any{}
	for _, key := range []string{"reasoning", "reasoning_effort"} {
		if v, ok := body[key]; ok {
			got[key] = v
		}
	}
	if g, ok := body["generation_config"].(map[string]any); ok {
		if v, ok := g["thinking_level"]; ok {
			got["thinking_level"] = v
		}
	}
	return fmt.Sprint(got)
}

// sent0099 builds the wire's provider against a fresh server with opts and
// layer, sends req, and returns what the request carried of reasoning.
func sent0099(t *testing.T, id llmprovider.ProviderID, model string, layer *factsLayer, req *llmprovider.Request,
	opts ...llmprovider.Option) string {
	t.Helper()
	srv := wiretest.NewServer(t, wirecase.Case{}.Reply)
	var p llmprovider.Provider
	if id == "" {
		var err error
		p, err = chatcompat.New(append([]llmprovider.Option{llmprovider.WithAPIKey("k"), llmprovider.WithModel(model),
			llmprovider.WithBaseURL(srv.URL), llmprovider.WithModelProbes(false), chatcompat.WithID("compat-0099")}, opts...)...)
		if err != nil {
			t.Fatal(err)
		}
	} else {
		p = noneProvider(t, id, model, srv.URL, layer, opts...)
	}
	if _, err := p.Generate(context.Background(), req); err != nil {
		t.Fatalf("%s/%s: %v", id, model, err)
	}
	return reasoningSent0099(lastBody(srv))
}

// request0099 is a request whose Reasoning is r.
func request0099(r *llmprovider.Reasoning) *llmprovider.Request {
	req := noneReq(llmprovider.EffortNone)
	req.Reasoning = r
	return req
}

// TestEffortNone_BudgetOverridesOff_OtherWires_0099 (0099-MADR F14, the
// owner's ruling "Send what it would without the default (Recommended)"):
// on the eight wires that send no budget, a request that names a Budget and
// no Effort, under WithReasoning's EffortNone, sends what it sends with no
// WithReasoning. A request with no Reasoning still inherits none; an option
// naming another effort is still inherited (B4); and with facts, the budget-
// only request takes the ladder as with no option (B4).
func TestEffortNone_BudgetOverridesOff_OtherWires_0099(t *testing.T) {
	off := llmprovider.WithReasoning(&llmprovider.Reasoning{Effort: llmprovider.EffortNone})
	low := llmprovider.WithReasoning(&llmprovider.Reasoning{Effort: llmprovider.EffortLow})
	budgetOnly := func() *llmprovider.Request { return request0099(&llmprovider.Reasoning{Budget: 2000}) }
	for _, w := range otherWires0099 {
		// (a) The budget-only request is treated as if no off default were set.
		want := sent0099(t, w.id, w.model, nil, budgetOnly())
		if got := sent0099(t, w.id, w.model, nil, budgetOnly(), off); got != want {
			t.Errorf("%s, a budget, no effort, under WithReasoning none: sent %s; want %s, as with no option", w.name, got, want)
		}
		// (b) A request with no Reasoning still inherits none.
		want = sent0099(t, w.id, w.model, nil, request0099(&llmprovider.Reasoning{Effort: llmprovider.EffortNone}))
		if got := sent0099(t, w.id, w.model, nil, request0099(nil), off); got != want {
			t.Errorf("%s, no Reasoning, under WithReasoning none: sent %s; want %s, none inherited", w.name, got, want)
		}
		// (c) B4: an option naming another effort is still inherited.
		want = sent0099(t, w.id, w.model, nil, request0099(&llmprovider.Reasoning{Effort: llmprovider.EffortLow}))
		if got := sent0099(t, w.id, w.model, nil, budgetOnly(), low); got != want {
			t.Errorf("%s, a budget, no effort, under WithReasoning low: sent %s; want %s, low inherited", w.name, got, want)
		}
	}
	// (d) B4: with facts listing efforts, the budget-only request under the
	// option's none takes the ladder as a request with no option does.
	facts := effortsLayer("gpt-5-mini", "minimal", "low", "medium", "high")
	want := sent0099(t, llmprovider.ProviderOpenAI, "gpt-5-mini", facts, budgetOnly())
	if got := sent0099(t, llmprovider.ProviderOpenAI, "gpt-5-mini", facts, budgetOnly(), off); got != want {
		t.Errorf("openai gpt-5-mini, facts minimal to high, a budget, no effort, under WithReasoning none: sent %s; want %s", got, want)
	}
}
