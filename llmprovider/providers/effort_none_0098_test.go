package providers

import (
	"context"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"testing"

	"github.com/maccavelli/go-llmprovider-sdk/internal/wiretest"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/catalog"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/wirecase"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/providers/kilo"
)

// 0098-MADR: EffortNone and EffortMinimal on each built-in provider and
// route, by the model's facts.

// factsLayer is a caller layer that gives one model the facts info states,
// known for the fields given.
type factsLayer struct {
	model string
	info  catalog.ModelInfo
	known []catalog.Field
}

func (l factsLayer) Name() string { return "test" }

func (l factsLayer) Model(_ llmprovider.ProviderID, id string) (catalog.ModelInfo, bool) {
	if id != l.model {
		return catalog.ModelInfo{}, false
	}
	info := l.info
	info.ID = id
	return info.Known(l.known...), true
}

// noneReq is a one-turn request at effort.
func noneReq(effort llmprovider.Effort) *llmprovider.Request {
	return &llmprovider.Request{Input: []llmprovider.Item{llmprovider.MessageItem{Role: llmprovider.RoleUser, Text: "hi"}},
		Reasoning: &llmprovider.Reasoning{Effort: effort}}
}

// noneProvider builds id for model against srv, with layer when given.
func noneProvider(t *testing.T, id llmprovider.ProviderID, model, url string, layer *factsLayer,
	extra ...llmprovider.Option) llmprovider.Provider {
	t.Helper()
	opts := []llmprovider.Option{llmprovider.WithAPIKey("k"), llmprovider.WithModel(model),
		llmprovider.WithBaseURL(url), llmprovider.WithModelProbes(false), extractDoc()}
	if layer != nil {
		opts = append(opts, catalog.WithModelLayer(*layer))
	}
	p, err := New(id, append(opts, extra...)...)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// degraded is the WarningEffortDegraded among ws.
func degraded(ws []llmprovider.Warning) []llmprovider.Warning {
	var out []llmprovider.Warning
	for _, w := range ws {
		if w.Kind == llmprovider.WarningEffortDegraded {
			out = append(out, w)
		}
	}
	return out
}

// posts counts srv's POST requests.
func posts(srv *wiretest.Server) int {
	n := 0
	for _, r := range srv.Requests() {
		if r.Method == http.MethodPost {
			n++
		}
	}
	return n
}

// effortsLayer lists efforts for model.
func effortsLayer(model string, efforts ...llmprovider.Effort) *factsLayer {
	return &factsLayer{model: model, info: catalog.ModelInfo{Reasoning: catalog.ModelReasoning{Efforts: efforts}},
		known: []catalog.Field{catalog.FieldReasoningEfforts}}
}

// TestEffortNone_Mapping_0098 (0098-MADR EN1, EN9, EN10, EN18 to EN21,
// EN23, EN24, EN34): EffortNone with facts listing none, facts whose lowest
// is minimal, low or medium, and no facts. Each want is the effort sent, ""
// for none, then the effort the degraded warning names, "" for no warning.
// Messages sends no thinking (no toggle stated), Kilo's reasoning route and
// Together send nothing, and Grok sends nothing with no facts. On the
// Responses routes, none carries no summary and any other effort does.
func TestEffortNone_Mapping_0098(t *testing.T) {
	type want struct{ sent, warned string }
	asListed := [5]want{{"none", ""}, {"minimal", "minimal"}, {"low", "low"}, {"medium", "medium"}, {"none", ""}}
	off := [5]want{}
	grok := asListed
	grok[4] = want{}
	facts := [4][]llmprovider.Effort{
		{"none", "low", "medium", "high", "xhigh", "max"},
		{"minimal", "low", "medium", "high"},
		{"low", "medium", "high"},
		{"medium", "high", "xhigh"},
	}
	for _, tc := range []struct {
		id    llmprovider.ProviderID
		model string
		want  [5]want
	}{
		{llmprovider.ProviderOpenAI, "gpt-6-luna", asListed},
		{llmprovider.ProviderGrok, "grok-4.6", grok},
		{llmprovider.ProviderGemini, "gemini-3.8-flash", asListed},
		{llmprovider.ProviderClaude, "claude-sonnet-5", off},
		{llmprovider.ProviderOpencodeZen, "claude-sonnet-5", off},
		{llmprovider.ProviderOpencodeZen, "gpt-5.5", asListed},
		{llmprovider.ProviderOpencodeZen, "gemini-3.8-flash", asListed},
		{llmprovider.ProviderKilo, "openai/gpt-6-luna", off},
		{llmprovider.ProviderHuggingFace, "deepseek-ai/DeepSeek-V4.1-Flash", asListed},
		{llmprovider.ProviderTogether, "openai/gpt-oss-120b", off},
		{llmprovider.ProviderOllama, "llama3.3:latest", asListed},
	} {
		for i, name := range []string{"none listed", "lowest minimal", "lowest low", "lowest medium", "no facts"} {
			srv := wiretest.NewServer(t, wirecase.Case{}.Reply)
			var layer *factsLayer
			if i < 4 {
				layer = effortsLayer(tc.model, facts[i]...)
			}
			resp, err := noneProvider(t, tc.id, tc.model, srv.URL, layer).Generate(context.Background(),
				noneReq(llmprovider.EffortNone))
			if err != nil {
				t.Fatalf("%s/%s, %s: %v", tc.id, tc.model, name, err)
			}
			body, w := lastBody(srv), tc.want[i]
			if got := sentEffort(body); got != w.sent {
				t.Errorf("%s/%s, %s: sent %q; want %q", tc.id, tc.model, name, got, w.sent)
			}
			if r, ok := body["reasoning"].(map[string]any); ok && r["effort"] != nil {
				if _, summary := r["summary"]; summary == (r["effort"] == "none") &&
					(tc.id == llmprovider.ProviderOpenAI || tc.model == "gpt-5.5") {
					t.Errorf("%s/%s, %s: reasoning %v; want a summary only above none", tc.id, tc.model, name, r)
				}
			}
			if w.sent == "" {
				for _, key := range []string{"reasoning", "reasoning_effort", "thinking", "output_config"} {
					if v, ok := body[key]; ok {
						t.Errorf("%s/%s, %s: %s %v sent; want nothing", tc.id, tc.model, name, key, v)
					}
				}
			}
			warned := degraded(resp.Warnings)
			switch {
			case w.warned == "" && len(warned) != 0:
				t.Errorf("%s/%s, %s: warnings %v; want none", tc.id, tc.model, name, warned)
			case w.warned != "" && (len(warned) != 1 ||
				warned[0].Detail != "reasoning effort none is not offered for "+tc.model+"; sent "+w.warned):
				t.Errorf("%s/%s, %s: warnings %v; want one naming %s", tc.id, tc.model, name, warned, w.warned)
			}
		}
	}
}

// TestEffortMinimal_0098 (0098-MADR EN11, EN12, EN34): minimal is sent where
// listed, steps up to low where not, never to none, and on Grok with no facts
// is sent as low.
func TestEffortMinimal_0098(t *testing.T) {
	for _, tc := range []struct {
		name         string
		id           llmprovider.ProviderID
		model        string
		layer        *factsLayer
		sent, warned string
	}{
		{"listed", llmprovider.ProviderOpenAI, "gpt-5-mini", effortsLayer("gpt-5-mini", "minimal", "low", "medium", "high"),
			"minimal", ""},
		{"not listed", llmprovider.ProviderOpenAI, "gpt-5.6-luna",
			effortsLayer("gpt-5.6-luna", "none", "low", "medium", "high", "xhigh", "max"), "low", "low"},
		{"no facts", llmprovider.ProviderOpenAI, "gpt-6-luna", nil, "minimal", ""},
		{"Grok, no facts", llmprovider.ProviderGrok, "grok-4.6", nil, "low", "low"},
	} {
		srv := wiretest.NewServer(t, wirecase.Case{}.Reply)
		resp, err := noneProvider(t, tc.id, tc.model, srv.URL, tc.layer).Generate(context.Background(),
			noneReq(llmprovider.EffortMinimal))
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if got := sentEffort(lastBody(srv)); got != tc.sent {
			t.Errorf("%s: sent %q; want %q", tc.name, got, tc.sent)
		}
		warned := degraded(resp.Warnings)
		switch {
		case tc.warned == "" && len(warned) != 0:
			t.Errorf("%s: warnings %v; want none", tc.name, warned)
		case tc.warned != "" && (len(warned) != 1 ||
			warned[0].Detail != "reasoning effort minimal is not offered for "+tc.model+"; sent "+tc.warned):
			t.Errorf("%s: warnings %v; want one naming %s", tc.name, warned, tc.warned)
		}
	}
}

// TestEffortNone_NotReasoning_0098 (0098-MADR EN14): none on a model whose
// facts say it does not reason sends no reasoning setting, unwarned, in one
// request.
func TestEffortNone_NotReasoning_0098(t *testing.T) {
	for _, tc := range []struct {
		id    llmprovider.ProviderID
		model string
	}{
		{llmprovider.ProviderOpenAI, "gpt-4.1"},
		{llmprovider.ProviderGrok, "grok-4.20-0309-non-reasoning"},
		{llmprovider.ProviderGemini, "gemini-2.0-flash"},
		{llmprovider.ProviderOpencodeZen, "gpt-5.5"},
		{llmprovider.ProviderHuggingFace, "deepseek-ai/DeepSeek-V4.1-Flash"},
		{llmprovider.ProviderOllama, "llama3.3:latest"},
	} {
		srv := wiretest.NewServer(t, wirecase.Case{}.Reply)
		layer := &factsLayer{model: tc.model, known: []catalog.Field{catalog.FieldReasoning}}
		resp, err := noneProvider(t, tc.id, tc.model, srv.URL, layer).Generate(context.Background(),
			noneReq(llmprovider.EffortNone))
		if err != nil {
			t.Fatalf("%s/%s: %v", tc.id, tc.model, err)
		}
		body := lastBody(srv)
		if got := sentEffort(body); got != "" {
			t.Errorf("%s/%s: sent %q; want nothing", tc.id, tc.model, got)
		}
		gen, _ := body["generation_config"].(map[string]any)
		if _, ok := gen["thinking_summaries"]; ok {
			t.Errorf("%s/%s: thinking_summaries sent; want no reasoning setting", tc.id, tc.model)
		}
		if _, ok := body["reasoning"]; ok {
			t.Errorf("%s/%s: reasoning sent; want none", tc.id, tc.model)
		}
		if n := posts(srv); n != 1 {
			t.Errorf("%s/%s: %d requests; want 1", tc.id, tc.model, n)
		}
		if w := degraded(resp.Warnings); len(w) != 0 {
			t.Errorf("%s/%s: warnings %v; want none", tc.id, tc.model, w)
		}
	}
}

// refusedNone is the Responses wire's unsupported_value for none, with the
// list measured on o3 (0098-MADR amendment 1).
const refusedNone = `{"error":{"message":"Unsupported value: 'none' is not supported with the 'gpt-6-luna' model. ` +
	`Supported values are: 'low', 'medium', and 'high'.","type":"invalid_request_error",` +
	`"param":"reasoning.effort","code":"unsupported_value"}}`

// refusedNoneField is the Responses wire's refusal of the field, as gpt-4.1
// answered none (0098-MADR amendment 1).
const refusedNoneField = `{"error":{"message":"Unsupported parameter: 'reasoning.effort' is not supported with this model.",` +
	`"type":"invalid_request_error","param":"reasoning.effort","code":"unsupported_parameter"}}`

// refusedNoneLevel is the Interactions level form for none, with the list
// measured on gemini-3.8-flash (0098-MADR amendment 1).
const refusedNoneLevel = `{"error":{"message":"The value 'none' is not supported for 'generation_config.thinking_level'. ` +
	`Supported values: 'minimal', 'low', 'medium', 'high', 'xhigh'.","code":"invalid_request"}}`

// TestEffortNone_Learned_0098 (0098-MADR EN13, EN15, EN17, EN27): with no
// facts, none is sent; a refusal in a recorded form is learned and the
// request sent again up the ladder; a refusal of the field sends nothing,
// unwarned as degraded; a refusal of none passed back is never sent.
func TestEffortNone_Learned_0098(t *testing.T) {
	for _, tc := range []struct {
		name    string
		id      llmprovider.ProviderID
		model   string
		refusal string
		efforts []string
		warned  bool
	}{
		{"listed", llmprovider.ProviderOpenAI, "gpt-6-luna", refusedNone, []string{"none", "low"}, true},
		{"the field", llmprovider.ProviderOpenAI, "gpt-6-luna", refusedNoneField, []string{"none", ""}, false},
		{"Interactions", llmprovider.ProviderGemini, "gemini-3.8-flash", refusedNoneLevel, []string{"none", "minimal"}, true},
	} {
		srv := newLearnServer(t, tc.refusal)
		p := noneProvider(t, tc.id, tc.model, srv.URL, nil, catalog.WithCache(new(catalog.Cache)))
		resp, err := p.Generate(context.Background(), noneReq(llmprovider.EffortNone))
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if got := srv.efforts(); !slices.Equal(got, tc.efforts) {
			t.Errorf("%s: sent %q; want %q", tc.name, got, tc.efforts)
		}
		learned := slices.ContainsFunc(resp.Warnings, func(w llmprovider.Warning) bool {
			return w.Kind == llmprovider.WarningReasoningLearned &&
				w.Refused == (llmprovider.ReasoningRefusal{Model: tc.model, Effort: llmprovider.EffortNone})
		})
		if !learned {
			t.Errorf("%s: warnings %v; want none's refusal learned", tc.name, resp.Warnings)
		}
		if got := len(degraded(resp.Warnings)) == 1; got != tc.warned {
			t.Errorf("%s: degraded %v; want %t", tc.name, degraded(resp.Warnings), tc.warned)
		}
	}
	srv := newLearnServer(t)
	p := noneProvider(t, llmprovider.ProviderOpenAI, "gpt-6-luna", srv.URL, nil,
		catalog.WithCache(new(catalog.Cache)),
		llmprovider.WithReasoningRefusals(llmprovider.ReasoningRefusal{Model: "gpt-6-luna", Effort: llmprovider.EffortNone}))
	if _, err := p.Generate(context.Background(), noneReq(llmprovider.EffortNone)); err != nil {
		t.Fatal(err)
	}
	if got := srv.efforts(); !slices.Equal(got, []string{"minimal"}) {
		t.Errorf("none passed back as refused: sent %q; want minimal", got)
	}
}

// TestEffortNone_Fallback_0098 (0098-MADR EN5): a request's none outranks
// WithReasoning's effort and budget: OpenAI sends none, and Claude, on a model
// that cannot be off and takes a budget, sends the low budget, not the
// option's.
func TestEffortNone_Fallback_0098(t *testing.T) {
	option := llmprovider.WithReasoning(&llmprovider.Reasoning{Effort: llmprovider.EffortHigh, Budget: 8000})
	srv := wiretest.NewServer(t, wirecase.Case{}.Reply)
	if _, err := noneProvider(t, llmprovider.ProviderOpenAI, "gpt-6-luna", srv.URL, nil, option).Generate(
		context.Background(), noneReq(llmprovider.EffortNone)); err != nil {
		t.Fatal(err)
	}
	if got := sentEffort(lastBody(srv)); got != "none" {
		t.Errorf("openai: sent %q; want none", got)
	}
	srv = wiretest.NewServer(t, wirecase.Case{}.Reply)
	layer := &factsLayer{model: "claude-sonnet-5", info: catalog.ModelInfo{Reasoning: catalog.ModelReasoning{
		Efforts: []llmprovider.Effort{"low", "medium", "high"}}},
		known: []catalog.Field{catalog.FieldReasoningEfforts, catalog.FieldReasoningToggle, catalog.FieldReasoningBudget}}
	if _, err := noneProvider(t, llmprovider.ProviderClaude, "claude-sonnet-5", srv.URL, layer, option).Generate(
		context.Background(), noneReq(llmprovider.EffortNone)); err != nil {
		t.Fatal(err)
	}
	thinking, _ := lastBody(srv)["thinking"].(map[string]any)
	if fmt.Sprint(thinking["budget_tokens"]) != "1024" {
		t.Errorf("claude: thinking %v; want the low budget, 1024", thinking)
	}
}

// TestEffortNone_Messages_0098 (0098-MADR EN21, EN22): on claude and OpenCode's
// messages route, none sends no thinking where the facts state a toggle or
// say nothing, and the lowest listed effort where they state no toggle; with
// no thinking, a forced tool is sent as forced, unwarned.
func TestEffortNone_Messages_0098(t *testing.T) {
	efforts := []llmprovider.Effort{"low", "medium", "high", "max"}
	toggle := &factsLayer{model: "claude-sonnet-5", info: catalog.ModelInfo{Reasoning: catalog.ModelReasoning{
		Toggle: true, Efforts: efforts}}, known: []catalog.Field{catalog.FieldReasoningEfforts, catalog.FieldReasoningToggle}}
	noToggle := &factsLayer{model: "claude-sonnet-5", info: catalog.ModelInfo{Reasoning: catalog.ModelReasoning{
		Efforts: efforts}}, known: []catalog.Field{catalog.FieldReasoningEfforts, catalog.FieldReasoningToggle}}
	tool := llmprovider.Tool{Name: "get_weather", Schema: map[string]any{"type": "object"}}
	for _, id := range []llmprovider.ProviderID{llmprovider.ProviderClaude, llmprovider.ProviderOpencodeZen} {
		for _, tc := range []struct {
			name   string
			layer  *factsLayer
			effort string
		}{{"a toggle", toggle, ""}, {"no facts", nil, ""}, {"no toggle", noToggle, "low"}} {
			srv := wiretest.NewServer(t, wirecase.Case{}.Reply)
			req := noneReq(llmprovider.EffortNone)
			req.Tools, req.ToolChoice = []llmprovider.Tool{tool}, llmprovider.ForceTool("get_weather")
			resp, err := noneProvider(t, id, "claude-sonnet-5", srv.URL, tc.layer).Generate(context.Background(), req)
			if err != nil {
				t.Fatalf("%s, %s: %v", id, tc.name, err)
			}
			body := lastBody(srv)
			if got := sentEffort(body); got != tc.effort {
				t.Errorf("%s, %s: effort %q; want %q", id, tc.name, got, tc.effort)
			}
			_, thinks := body["thinking"]
			if thinks != (tc.effort != "") {
				t.Errorf("%s, %s: thinking %v; want it only where the model cannot be off", id, tc.name, body["thinking"])
			}
			forced := reflect.DeepEqual(body["tool_choice"], map[string]any{"type": "tool", "name": "get_weather"})
			warnedForce := slices.ContainsFunc(resp.Warnings, func(w llmprovider.Warning) bool {
				return w.Kind == llmprovider.WarningForcedChoiceDegraded
			})
			if forced == thinks || warnedForce != thinks {
				t.Errorf("%s, %s: tool_choice %v, forced-choice warning %t; want forced exactly when not thinking",
					id, tc.name, body["tool_choice"], warnedForce)
			}
		}
	}
}

// TestEffortNone_Google_0098 (0098-MADR EN24 to EN26): on OpenCode's google
// route a model with a budget and no levels is sent no thinkingBudget at none
// and the low budget at minimal; a level model is sent its level.
func TestEffortNone_Google_0098(t *testing.T) {
	budget := &factsLayer{model: "gemini-2.5-flash", known: []catalog.Field{catalog.FieldReasoningBudget}}
	for _, tc := range []struct {
		name   string
		effort llmprovider.Effort
		layer  *factsLayer
		want   map[string]any
	}{
		{"budget, none", llmprovider.EffortNone, budget, map[string]any{"includeThoughts": true}},
		{"budget, minimal", llmprovider.EffortMinimal, budget, map[string]any{"includeThoughts": true, "thinkingBudget": 1024}},
		{"levels, none", llmprovider.EffortNone, effortsLayer("gemini-2.5-flash", "minimal", "low", "high"),
			map[string]any{"includeThoughts": true, "thinkingLevel": "minimal"}},
	} {
		srv := wiretest.NewServer(t, wirecase.Case{}.Reply)
		if _, err := noneProvider(t, llmprovider.ProviderOpencodeZen, "gemini-2.5-flash", srv.URL, tc.layer).Generate(
			context.Background(), noneReq(tc.effort)); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		gen, _ := lastBody(srv)["generationConfig"].(map[string]any)
		if got := gen["thinkingConfig"]; fmt.Sprint(got) != fmt.Sprint(tc.want) {
			t.Errorf("%s: thinkingConfig %v; want %v", tc.name, got, tc.want)
		}
	}
	srv := wiretest.NewServer(t, wirecase.Case{}.Reply)
	layer := &factsLayer{model: "claude-sonnet-5", info: catalog.ModelInfo{Reasoning: catalog.ModelReasoning{Toggle: true}},
		known: []catalog.Field{catalog.FieldReasoningToggle, catalog.FieldReasoningBudget}}
	if _, err := noneProvider(t, llmprovider.ProviderClaude, "claude-sonnet-5", srv.URL, layer).Generate(
		context.Background(), noneReq(llmprovider.EffortMinimal)); err != nil {
		t.Fatal(err)
	}
	thinking, _ := lastBody(srv)["thinking"].(map[string]any)
	if fmt.Sprint(thinking["budget_tokens"]) != "1024" {
		t.Errorf("claude, budget, minimal: thinking %v; want the low budget, 1024", thinking)
	}
}

// TestEffortNone_KiloTogether_0098 (0098-MADR EN19, EN20): Kilo's reasoning
// route and Together send at none exactly the body no reasoning sends; Kilo's
// reasoning_effort route sends none as an effort.
func TestEffortNone_KiloTogether_0098(t *testing.T) {
	for _, tc := range []struct {
		id    llmprovider.ProviderID
		model string
	}{{llmprovider.ProviderKilo, "openai/gpt-6-luna"}, {llmprovider.ProviderTogether, "openai/gpt-oss-120b"}} {
		var bodies []map[string]any
		for _, reasoning := range []*llmprovider.Reasoning{nil, {Effort: llmprovider.EffortNone}} {
			srv := wiretest.NewServer(t, wirecase.Case{}.Reply)
			req := noneReq(llmprovider.EffortNone)
			req.Reasoning = reasoning
			if _, err := noneProvider(t, tc.id, tc.model, srv.URL, nil).Generate(context.Background(), req); err != nil {
				t.Fatalf("%s: %v", tc.id, err)
			}
			bodies = append(bodies, lastBody(srv))
		}
		if !reflect.DeepEqual(bodies[0], bodies[1]) {
			t.Errorf("%s: none sent %v; want the nil body %v", tc.id, bodies[1], bodies[0])
		}
	}
	srv := wiretest.NewServer(t, wirecase.Case{}.Reply)
	p := noneProvider(t, llmprovider.ProviderKilo, "openai/gpt-6-luna", srv.URL,
		effortsLayer("openai/gpt-6-luna", "none", "low", "medium", "high"), kilo.WithCapabilities("reasoning_effort"))
	if _, err := p.Generate(context.Background(), noneReq(llmprovider.EffortNone)); err != nil {
		t.Fatal(err)
	}
	if got := lastBody(srv)["reasoning_effort"]; got != "none" {
		t.Errorf("kilo, reasoning_effort route: %v; want none", got)
	}
}
