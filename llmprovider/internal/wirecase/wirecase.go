// Package wirecase is G-wire's scenarios through the new API, shared by the
// provider packages' tests (0015-MADR D12; 0015-PLAN S2, S7). Each scenario
// sends what its 0002-PLAN Phase 7 counterpart sent, and maps the new API's
// result back to that counterpart's, so the P7 goldens still compare. It is
// imported only by tests.
package wirecase

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/maccavelli/go-llmprovider-sdk/internal/wiretest"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
)

const (
	jsonType     = "type"
	sseItemEvent = `event: response.output_item.done`
)

// Session pins the conversation id, so the goldens show every place it is
// sent.
const Session = "wire-session"

// Prompt is the text scenarios' user message.
const Prompt = "What is the weather in Paris?"

// firstCall is the call id of the first call a conversation replays.
const firstCall = "call_1"

// weatherTool is WeatherTool's name, and parisArguments a call's arguments
// to it, or to timeTool, the second tool. searchCall is the deferral
// scenarios' call to their search.
const (
	weatherTool    = "get_weather"
	parisArguments = `{"city":"Paris"}`
	timeTool       = "get_time"
	searchCall     = "call_search"
)

// user is a user message.
func user(text string) llmprovider.MessageItem {
	return llmprovider.MessageItem{Role: llmprovider.RoleUser, Text: text}
}

// Items is a conversation using every Item type, a system message and a
// replayed call signature.
func Items() []llmprovider.Item {
	return []llmprovider.Item{
		llmprovider.MessageItem{Role: llmprovider.RoleSystem, Text: "Be brief."},
		user(Prompt),
		llmprovider.ReasoningItem{Text: "The user wants the weather."},
		llmprovider.FunctionCallItem{CallID: firstCall, Name: weatherTool, Arguments: parisArguments, Signature: "sig-1"},
		llmprovider.FunctionCallOutputItem{CallID: firstCall, Output: `{"sky":"sunny"}`},
		llmprovider.MessageItem{Role: llmprovider.RoleAssistant, Text: "It is sunny."},
		user("And tomorrow?"),
	}
}

// citySchema is a tool schema taking a city.
func citySchema() map[string]any {
	return map[string]any{jsonType: "object", "properties": map[string]any{"city": map[string]any{jsonType: "string"}}}
}

// WeatherTool is the tool the tool scenarios offer.
func WeatherTool() llmprovider.Tool {
	return llmprovider.Tool{Name: weatherTool, Description: "Weather for a city", Schema: citySchema()}
}

// FlagTools offers WeatherTool strict and a second tool not strict, so the
// "flags" goldens show Tool.Strict set each way (0032-MADR D4).
func FlagTools() []llmprovider.Tool {
	strict, loose := true, false
	weather := WeatherTool()
	weather.Strict = &strict
	clock := llmprovider.Tool{Name: timeTool, Description: "Time in a city", Strict: &loose, Schema: citySchema()}
	return []llmprovider.Tool{weather, clock}
}

// FlagItems is two calls and their results, the first failed, so the
// "flags" goldens show FunctionCallOutputItem.IsError set and not set
// (0032-MADR D4).
func FlagItems() []llmprovider.Item {
	return []llmprovider.Item{
		user(Prompt),
		llmprovider.FunctionCallItem{CallID: firstCall, Name: weatherTool, Arguments: parisArguments},
		llmprovider.FunctionCallItem{CallID: "call_2", Name: timeTool, Arguments: parisArguments},
		llmprovider.FunctionCallOutputItem{CallID: firstCall, Output: "weather service offline", IsError: true},
		llmprovider.FunctionCallOutputItem{CallID: "call_2", Output: `{"time":"12:00"}`},
	}
}

// Opts are the options every case is built with.
func Opts(baseURL string, extra ...llmprovider.Option) []llmprovider.Option {
	return append([]llmprovider.Option{llmprovider.WithBaseURL(baseURL), llmprovider.WithSessionID(Session)}, extra...)
}

// ListingDataIDs is an OpenAI-style {"data":[{"id":…}]} listing.
func ListingDataIDs(ids ...string) string {
	entries := make([]string, len(ids))
	for i, id := range ids {
		entries[i] = fmt.Sprintf(`{"id":%q,"object":"model"}`, id)
	}
	return `{"object":"list","data":[` + strings.Join(entries, ",") + `]}`
}

// Canned replies. Each carries reasoning, text ("hello", which the listing
// probes look for) and a get_weather call, so every scenario decodes from one
// reply per wire.
const (
	ResponsesReply = `{"id":"resp_wire","status":"completed","output":[` +
		`{"type":"reasoning","summary":[{"type":"summary_text","text":"thinking"}]},` +
		`{"type":"message","role":"assistant","content":[{"type":"output_text","text":"hello"}]},` +
		`{"type":"function_call","call_id":"call_wire","name":"get_weather","arguments":"{\"city\":\"Paris\"}"}],` +
		`"usage":` + responsesUsage + `}`
	MessagesReply = `{"id":"msg_wire","type":"message","role":"assistant","stop_reason":"tool_use","content":[` +
		`{"type":"thinking","thinking":"thinking","signature":"sig_wire"},` +
		`{"type":"text","text":"hello"},` +
		`{"type":"tool_use","id":"toolu_wire","name":"get_weather","input":{"city":"Paris"}}],` +
		`"usage":{"input_tokens":15,"cache_creation_input_tokens":5,"cache_read_input_tokens":100,` +
		`"cache_creation":{"ephemeral_5m_input_tokens":3,"ephemeral_1h_input_tokens":2},"output_tokens":40,` +
		`"output_tokens_details":{"thinking_tokens":30}}}`
	InteractionsReply = `{"id":"v1_int_wire","status":"completed","steps":[` +
		`{"type":"thought","signature":"sig_wire","summary":[{"type":"text","text":"thinking"}]},` +
		`{"type":"model_output","content":[{"type":"text","text":"hello"}]},` +
		`{"type":"function_call","id":"call_wire","name":"get_weather","arguments":{"city":"Paris"}}],` +
		`"usage":{"total_input_tokens":120,"total_cached_tokens":100,"total_output_tokens":10,"total_thought_tokens":30,"total_tokens":160}}`
	GoogleReply = `{"candidates":[{"finishReason":"STOP","content":{"role":"model","parts":[` +
		`{"text":"thinking","thought":true},{"text":"hello"},` +
		`{"functionCall":{"name":"get_weather","args":{"city":"Paris"}},"thoughtSignature":"sig_wire"}]}}],` +
		`"usageMetadata":{"promptTokenCount":120,"cachedContentTokenCount":100,"candidatesTokenCount":10,"thoughtsTokenCount":30,"totalTokenCount":160}}`
	ChatReply = `{"id":"chat_wire","choices":[{"index":0,"finish_reason":"tool_calls","message":{` +
		`"role":"assistant","content":"hello","reasoning_content":"thinking",` +
		`"tool_calls":[{"id":"call_wire","type":"function","function":{"name":"get_weather","arguments":"{\"city\":\"Paris\"}"}}]}}],` +
		`"usage":{"prompt_tokens":120,"completion_tokens":40,"total_tokens":160,"prompt_tokens_details":{"cached_tokens":100,"cache_write_tokens":5},` +
		`"completion_tokens_details":{"reasoning_tokens":30}}}`
)

// responsesUsage is the Responses API's usage for the canned counts.
const responsesUsage = `{"input_tokens":120,"input_tokens_details":{"cached_tokens":100,"cache_write_tokens":5},"output_tokens":40,` +
	`"output_tokens_details":{"reasoning_tokens":30},"total_tokens":160}`

// Every canned reply reports the same counts in its own wire's spelling: 120
// input, 100 of them cached, and 40 output, 30 of them reasoning. Messages
// reports its reasoning as output_tokens_details.thinking_tokens (0015-MADR
// amendment "what `Usage` counts"; 0037-MADR D1).
// The wires that report a cache write report 5 of the input written, and
// Messages 2 of those with a one-hour lifetime; Gemini's two wires report no
// write (0036-MADR D2).
var (
	writeUsage    = llmprovider.Usage{InputTokens: 120, OutputTokens: 40, ReasoningTokens: 30, CachedTokens: 100, CacheWriteTokens: 5}
	googleUsage   = llmprovider.Usage{InputTokens: 120, OutputTokens: 40, ReasoningTokens: 30, CachedTokens: 100}
	messagesUsage = llmprovider.Usage{InputTokens: 120, OutputTokens: 40, ReasoningTokens: 30, CachedTokens: 100, CacheWriteTokens: 5,
		CacheWrite1hTokens: 2}
)

// lastGeneration is the path of a generation request: every one is a POST, and
// one scenario's POSTs all go to the same wire.
func lastGeneration(reqs []wiretest.Request) string {
	for _, r := range reqs {
		if r.Method == http.MethodPost {
			return r.Path
		}
	}
	return ""
}

// usageFor is the Usage the canned reply for a generation at path reports.
func usageFor(path string) llmprovider.Usage {
	switch {
	case strings.HasSuffix(path, "/messages"):
		return messagesUsage
	case strings.HasSuffix(path, ":generateContent"), strings.HasSuffix(path, ":streamGenerateContent"),
		strings.HasSuffix(path, "/interactions"):
		return googleUsage
	}
	return writeUsage
}

// SSEReply is ResponsesReply as the ChatGPT backend streams it.
var SSEReply = strings.Join([]string{
	`event: response.created`,
	`data: {"type":"response.created","response":{"id":"resp_wire"}}`,
	``,
	sseItemEvent,
	`data: {"type":"response.output_item.done","item":{"type":"reasoning","summary":[{"type":"summary_text","text":"thinking"}]}}`,
	``,
	sseItemEvent,
	`data: {"type":"response.output_item.done","item":{"type":"message","role":"assistant","content":[{"type":"output_text","text":"hello"}]}}`,
	``,
	sseItemEvent,
	`data: {"type":"response.output_item.done","item":{"type":"function_call","call_id":"call_wire","name":"get_weather","arguments":"{\"city\":\"Paris\"}"}}`,
	``,
	`event: response.completed`,
	`data: {"type":"response.completed","response":{"id":"resp_wire","usage":` + responsesUsage + `}}`,
	``, ``,
}, "\n")

// Case is one provider, or one route of a gateway, and the canned replies
// its wire needs.
type Case struct {
	Name    string
	Build   func(baseURL string, extra ...llmprovider.Option) (llmprovider.Provider, error)
	Listing string // body for GET .../models or /api/tags
	SSE     bool   // /responses answers with an event stream (the ChatGPT backend)
	// ContinueOpts are added for the continuation scenario.
	ContinueOpts []llmprovider.Option
	// NoContinuation marks a provider whose P7 type had no Continue, and so
	// no continuation golden.
	NoContinuation bool
}

// Reply is the canned reply for r.
func (c Case) Reply(r *http.Request) wiretest.Reply {
	path := r.URL.Path
	switch {
	case r.Method == http.MethodGet && (strings.HasSuffix(path, "/models") || path == "/api/tags"):
		return wiretest.Reply{Header: map[string]string{"Content-Type": "application/json"}, Body: c.Listing}
	case path == "/api/version":
		return wiretest.Reply{Body: `{"version":"0.12.0"}`}
	case strings.HasSuffix(path, "/responses") && c.SSE:
		return wiretest.Reply{Body: SSEReply}
	case strings.HasSuffix(path, "/responses"):
		return wiretest.Reply{Body: ResponsesReply}
	case strings.HasSuffix(path, "/messages"):
		return wiretest.Reply{Body: MessagesReply}
	case strings.HasSuffix(path, "/interactions"):
		return wiretest.Reply{Body: InteractionsReply}
	case strings.HasSuffix(path, ":generateContent"), strings.HasSuffix(path, ":streamGenerateContent"):
		// The stream path gets its stream form from the server (0088-MADR
		// ST88e).
		return wiretest.Reply{Body: GoogleReply}
	case strings.HasSuffix(path, "/chat/completions"):
		return wiretest.Reply{Body: ChatReply}
	}
	return wiretest.Reply{Status: http.StatusNotFound, Body: `{"error":{"message":"no canned reply for this path"}}`}
}

// explicit8192 names the scenario sent with an explicit WithMaxTokens(8192).
const explicit8192 = "explicit-8192"

// errSkip marks a scenario that has no golden for this case.
var errSkip = errors.New("scenario not recorded for this case")

// scenario is one of 0015-PLAN S2's scenarios, through the new API. Each
// returns what its P7 method returned: a string for text and tool
// arguments, a *Response for items, a []string for the listing.
type scenario struct {
	name string
	run  func(ctx context.Context, c Case, p llmprovider.Provider) (any, error)
}

func toolArguments(ctx context.Context, p llmprovider.Provider, reasoning *llmprovider.Reasoning) (any, error) {
	call, err := llmprovider.GenerateToolCall(ctx, p, &llmprovider.Request{
		Input: []llmprovider.Item{user(Prompt)}, Tools: []llmprovider.Tool{WeatherTool()}, Reasoning: reasoning})
	return call.Arguments, err
}

var scenarios = []scenario{
	{"text", func(ctx context.Context, _ Case, p llmprovider.Provider) (any, error) {
		return llmprovider.GenerateText(ctx, p, &llmprovider.Request{Input: []llmprovider.Item{user(Prompt)}})
	}},
	{"tool", func(ctx context.Context, _ Case, p llmprovider.Provider) (any, error) {
		return toolArguments(ctx, p, nil)
	}},
	{"thinking", func(ctx context.Context, _ Case, p llmprovider.Provider) (any, error) {
		return llmprovider.GenerateText(ctx, p, &llmprovider.Request{
			Input: []llmprovider.Item{user(Prompt)}, Reasoning: &llmprovider.Reasoning{}})
	}},
	{"thinking-tool", func(ctx context.Context, _ Case, p llmprovider.Provider) (any, error) {
		return toolArguments(ctx, p, &llmprovider.Reasoning{})
	}},
	{"items", func(ctx context.Context, _ Case, p llmprovider.Provider) (any, error) {
		return p.Generate(ctx, &llmprovider.Request{Input: Items()})
	}},
	{"continuation", func(ctx context.Context, c Case, p llmprovider.Provider) (any, error) {
		if c.NoContinuation {
			return nil, errSkip
		}
		return p.Generate(ctx, &llmprovider.Request{
			PreviousResponseID: "resp_previous", Input: []llmprovider.Item{user("And tomorrow?")}})
	}},
	{"flags", func(ctx context.Context, _ Case, p llmprovider.Provider) (any, error) {
		return p.Generate(ctx, &llmprovider.Request{Input: FlagItems(), Tools: FlagTools()})
	}},
	// The cache scenarios show what each wire sends for Request.Cache
	// (0039-MADR D2-D4).
	{"cache-short", func(ctx context.Context, _ Case, p llmprovider.Provider) (any, error) {
		return p.Generate(ctx, cacheRequest(llmprovider.CacheShort))
	}},
	{"cache-long", func(ctx context.Context, _ Case, p llmprovider.Provider) (any, error) {
		return p.Generate(ctx, cacheRequest(llmprovider.CacheLong))
	}},
	// The deferral scenarios show each wire's form for deferred tools
	// (0040-MADR D1 to D6): offered, then loaded by a search's result.
	{"defer-offer", func(ctx context.Context, _ Case, p llmprovider.Provider) (any, error) {
		return p.Generate(ctx, &llmprovider.Request{Input: []llmprovider.Item{user(Prompt)}, Tools: deferTools()})
	}},
	{"defer-load", func(ctx context.Context, _ Case, p llmprovider.Provider) (any, error) {
		return p.Generate(ctx, &llmprovider.Request{Input: deferLoadItems(), Tools: deferTools()})
	}},
	// effort-max shows each wire's EffortMax with no facts, and the warning
	// where the wire has no max (0061-MADR D3).
	{"effort-max", atEffort(llmprovider.EffortMax)},
	// effort-none and effort-minimal show each wire's EffortNone and
	// EffortMinimal with no facts: sent as asked where the wire carries an
	// effort, no thinking on the Messages wire, nothing on Kilo's reasoning
	// route, Together and Grok, and minimal as low on Grok (0098-MADR EN28).
	{"effort-none", atEffort(llmprovider.EffortNone)},
	{"effort-minimal", atEffort(llmprovider.EffortMinimal)},
	// image shows each wire's form for the user's text, a PNG by its bytes
	// and an image by URL, joined in one turn, and the warning where one is
	// dropped (0061-MADR D5, D11).
	{"image", func(ctx context.Context, _ Case, p llmprovider.Provider) (any, error) {
		resp, err := p.Generate(ctx, &llmprovider.Request{Input: ImageItems()})
		if err != nil {
			return nil, err
		}
		return map[string]any{"response": result(resp), "warnings": resp.Warnings}, nil
	}},
	// explicit-8192 is text with the provider built with WithMaxTokens(8192):
	// a given 8192 is the caller's, sent as given where the route takes a
	// limit, never read as the old default (0088-MADR ST16, ST100).
	{explicit8192, func(ctx context.Context, _ Case, p llmprovider.Provider) (any, error) {
		return llmprovider.GenerateText(ctx, p, &llmprovider.Request{Input: []llmprovider.Item{user(Prompt)}})
	}},
	{"listing", func(ctx context.Context, _ Case, p llmprovider.Provider) (any, error) {
		lister, ok := p.(llmprovider.ModelLister)
		if !ok {
			return nil, errSkip
		}
		return lister.ListModels(ctx)
	}},
}

// cacheRequest is the cache scenarios' request: instructions, a tool and a
// question, with retention.
func cacheRequest(retention llmprovider.CacheRetention) *llmprovider.Request {
	return &llmprovider.Request{Instructions: "Be brief.", Input: []llmprovider.Item{user(Prompt)},
		Tools: []llmprovider.Tool{WeatherTool()}, Cache: retention}
}

// deferTools is the deferral scenarios' tools: two direct tools, the
// caller's search, and two deferred tools (0040-PLAN Phase 7).
func deferTools() []llmprovider.Tool {
	takes := func(field string) map[string]any {
		return map[string]any{jsonType: "object", "properties": map[string]any{field: map[string]any{jsonType: "string"}}}
	}
	return []llmprovider.Tool{
		WeatherTool(),
		{Name: timeTool, Description: "Time in a city", Schema: citySchema()},
		{Name: "tool_search", Description: "Finds tools by keyword", Schema: takes("query"), Search: true},
		{Name: "lookup_stock", Description: "A stock's price", Schema: takes("symbol"), Deferred: true},
		{Name: "send_email", Description: "Sends an email", Schema: takes("to"), Deferred: true},
	}
}

// deferLoadItems is a search call and its result, which loads lookup_stock.
func deferLoadItems() []llmprovider.Item {
	return []llmprovider.Item{
		user(Prompt),
		llmprovider.FunctionCallItem{CallID: searchCall, Name: "tool_search", Arguments: `{"query":"stock"}`},
		llmprovider.FunctionCallOutputItem{CallID: searchCall, Output: "Loaded lookup_stock."},
		llmprovider.ToolLoadItem{CallID: searchCall, Name: "lookup_stock"},
	}
}

// atEffort is a scenario that asks for effort with no facts, and records the
// response and its warnings (0061-MADR D3; 0098-MADR EN28).
func atEffort(effort llmprovider.Effort) func(context.Context, Case, llmprovider.Provider) (any, error) {
	return func(ctx context.Context, _ Case, p llmprovider.Provider) (any, error) {
		resp, err := p.Generate(ctx, &llmprovider.Request{Input: []llmprovider.Item{user(Prompt)},
			Reasoning: &llmprovider.Reasoning{Effort: effort}})
		if err != nil {
			return nil, err
		}
		return map[string]any{"response": result(resp), "warnings": resp.Warnings}, nil
	}
}

// result makes a return value comparable with its P7 golden: a Response's
// items are tagged with their type, and only the fields P7 had are kept.
func result(v any) any {
	resp, ok := v.(*llmprovider.Response)
	if !ok || resp == nil {
		return v // a nil *Response is recorded as null, as P7 recorded it
	}
	items := make([]map[string]any, len(resp.Output))
	for i, item := range resp.Output {
		items[i] = map[string]any{jsonType: strings.TrimPrefix(fmt.Sprintf("%T", item), "llmprovider."), "item": item}
	}
	return map[string]any{"id": resp.ID, "finish_reason": resp.FinishReason, "output": items}
}

// Run is G-wire for cases: each scenario's requests, as normalised JSON,
// match testdata/wire/<case>/<scenario>.json in the calling package.
func Run(t *testing.T, cases []Case, update bool) {
	t.Helper()
	for _, c := range cases {
		for _, s := range scenarios {
			t.Run(c.Name+"/"+s.name, func(t *testing.T) {
				srv := wiretest.NewServer(t, c.Reply)
				// No scenario reaches a host but its own server: the SDK
				// fetches no document, and a case that needs one hands it in
				// through its Build (0015-PLAN S10; 0093-MADR D12).
				var extra []llmprovider.Option
				if s.name == "continuation" {
					extra = append(extra, c.ContinueOpts...)
				}
				if s.name == explicit8192 {
					extra = append(extra, llmprovider.WithMaxTokens(8192))
				}
				p, err := c.Build(srv.URL, extra...)
				if err != nil {
					t.Fatal(err)
				}
				got, err := s.run(context.Background(), c, p)
				if errors.Is(err, errSkip) {
					t.Skip("no golden for this scenario")
				}
				if resp, ok := got.(*llmprovider.Response); ok && resp != nil && err == nil {
					if want := usageFor(lastGeneration(srv.Requests())); resp.Usage != want {
						t.Errorf("Usage = %+v, want the canned reply's %+v", resp.Usage, want)
					}
				}
				rec := wiretest.Record{Requests: srv.Requests(), Result: result(got)}
				if err != nil {
					rec.Error = err.Error()
				}
				wiretest.Check(t, filepath.Join("testdata", "wire", c.Name, s.name+".json"), rec, update)
			})
		}
	}
}
