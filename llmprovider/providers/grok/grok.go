// Package grok is the xAI Grok provider (0015-MADR D2): the Responses API at
// api.x.ai, with an API key, an xAI OAuth session, or the Grok CLI's login.
//
// Build it with New, or providers.New(llmprovider.ProviderGrok, …), with
// WithAPIKey, or WithTokenSource and any source: a static or command-backed
// key, an OAuthSession from the Grok login, or a VendorCLISession on the
// Grok CLI's login. The token goes in Authorization as a bearer token, or in
// the token's own Header (R16). A 401 from a source that can refresh is
// retried once with a new token.
//
// Capabilities: tools, forced tool choice and continuation are Supported.
// Reasoning is BestEffort: a model that takes no effort is sent none once it
// has refused one (see Degradations, 0020-MADR F43). Native streaming is Supported:
// Stream asks the Responses API for an event stream and yields its events as
// they arrive (0031-MADR D1).
//
// Images are Supported: an ImageItem goes as a Responses input_image, its
// image_url a data URL of its bytes or its URL, joined to the user's message
// before it, whose text becomes an input_text part. xAI documents JPEG and
// PNG only, so a GIF or a WebP is refused before the network, with
// ErrUnsupported (Q10); an image by URL with no media type is sent. A model
// whose facts state its input without image is refused before the network,
// with ErrUnsupported (0061-MADR D5).
//
// Degradations:
//   - A tool result's IsError is not sent: the Responses API has no error
//     field, so Output is sent as it is (0032-MADR D3).
//   - A tool's Strict is sent as strict (0032-MADR D2).
//   - EffortNone and EffortMinimal are sent only where the model's facts
//     list efforts: none where listed, else the lowest listed, with a
//     WarningEffortDegraded. With no listed efforts EffortNone sends no
//     reasoning, so xAI's default applies, and EffortMinimal sends low;
//     xAI refuses none in a form no matcher reads (0098-MADR EN34).
//   - Reasoning takes an effort, high when none is named, the Grok CLI's
//     default (MADR 0012 §6); a Budget is not sent. A Reasoning with only
//     a Budget sends high, under WithReasoning's EffortNone too, which it
//     does not inherit (0099-MADR F14). The effort, max
//     included, is sent by the model's facts and what it refused (0062-MADR
//     D2, D3): one the facts do not list, or the model refused, steps to the
//     nearest it takes, lower first, with a WarningEffortDegraded naming
//     what was sent. xAI refuses an effort a model does not take ("Invalid
//     reasoning effort."), and the field itself on a model that takes none,
//     as grok-build-0.1 and grok-4.20-0309-non-reasoning do; such a model is
//     then sent no effort. No menu of model names decides (R6 removed).
//     A refusal of the effort sent, in a form 0062-PLAN Phase 1 recorded,
//     is remembered for the rest of the process, in memory only, and the
//     request is sent again, at most 7 times in all; the Response, or a
//     stream's done event, carries a WarningReasoningLearned whose Refused a
//     caller can keep, and pass back with WithReasoningRefusals on its next
//     start (0062-MADR D4 to D6).
//   - Instructions are sent as a leading system message, the shape the old
//     API already sent for a system item; the Responses instructions field
//     is not sent. xAI obeys both forms, measured on grok-4.6 and grok-4.7
//     (0021-MADR, amendment "L2 is the test's prompt, not the wire").
//   - ToolChoiceRequired and ToolChoiceNone are sent as "required" and
//     "none", the Responses API's values; only a named tool was measured
//     against xAI.
//
// ListModels returns the curated listing, probing each of the first
// catalog.MaxListed listed models with one short, billed generation unless
// llmprovider.WithModelProbes(false) says otherwise (0016-MADR A5; 0038-MADR
// D4).
//
// catalog.ListRaw returns the listing as xAI sends it:
// GET https://api.x.ai/v1/models (0041-MADR D9).
//
// xAI caches prompts on its own. Request.Cache sends the provider's session
// id as prompt_cache_key, which xAI treats as its x-grok-conv-id routing
// key; CacheLong sends the same as CacheShort (0039-MADR D3).
//
// Deferred tools (Tool.Deferred) go through grok-build's use_tool wrapper
// (0040-MADR D5): the tools sent are those not deferred, then use_tool, the
// same list before and after each load, so the cache holds. A result that
// ToolLoadItems follow is sent with its text, then the loaded tools'
// definitions as JSON. A use_tool call naming a deferred tool comes back as
// that tool's call, and is replayed as the wrapper call; one naming anything
// else, or with input that is not an object, stays a use_tool call. A caller
// tool named use_tool, beside a deferred tool, is refused with
// ErrInvalidRequest. A forced choice of a deferred tool, which tool_choice
// can name only in the list, appends it instead (D6). Either way the response
// carries WarningDeferralEmulated (D7).
//
// A refusal of a tool's schema, in the form xAI was recorded refusing with,
// is an *APIError of kind llmprovider.ErrToolSchemaRefused: HTTP 400, code
// invalid-argument, and a message holding the tag
// [invalid_client_tool_schema], then the tool's name and a colon. Its Tool is
// that name when the request sent a tool of it, after deferral, and never
// the use_tool wrapper; a refused API key keeps llmprovider.ErrAuthFailure.
// A failure inside a 200 body or a stream is not classified as the
// kind and keeps the kind it had, and a reply marked x-should-retry: true,
// or one that says the prompt is too long, keeps the kind those give it
// (0084-MADR D1 to D4, N4, N5).
//
// Model facts (0041-MADR D1, D2, A3). Each request reads what the caches
// already hold of its model: a caller's catalog.WithModelLayer, a listing
// that ListModels or catalog.List read, and the models.dev document given
// to New with catalog.WithMetadata (0093-MADR D2). A request never
// fetches, and never waits.
// From them come the efforts a request may send, xAI's listing above
// models.dev; an effort off them steps to the nearest listed.
// The output limit is optional on this wire (0089-MADR D6, DL47, DL48): a
// request's own MaxOutputTokens is sent as given, and WithMaxTokens' value
// cut to the model's stated limit, never raised; otherwise none is sent,
// and the service's own default applies. The Response, and a stream's done
// event, carry the limit sent in OutputLimit.
// A refusal of a given limit is returned as it came: this wire reads no
// stated cap, so none is kept, and the error's APIError.Observed stays
// zero (0089-MADR DL68, DL84).
// With no facts, the effort asked is sent, and a refusal learned.
package grok

import (
	"cmp"
	"context"
	"fmt"
	"iter"
	"log/slog"
	"net/http"
	"slices"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/auth"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/catalog"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/cacheref"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/listlimit"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/transport"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/wire"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/wire/deferral"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/wire/responses"
)

const (
	headerAuthorization = "Authorization"

	// probeMaxOutputTokens is the output limit a listing probe sends: the
	// default of the old API's probe provider, kept so the probe's request
	// is unchanged (0015-MADR D1).
	probeMaxOutputTokens = 8192
	probePrompt          = "Respond with ONLY the word Hello"
)

// BaseURL is the xAI API endpoint, for API keys and OAuth sessions alike.
const BaseURL = "https://api.x.ai/v1"

// storeOption is WithStore's value.
type storeOption bool

// WithStore sets whether responses are stored (MADR 0012 §6). Without it the
// service default applies, which keeps continuation working; callers under
// zero data retention pass false, after which a PreviousResponseID has
// nothing to chain from.
func WithStore(store bool) llmprovider.Option {
	return llmprovider.ScopedOption(llmprovider.ProviderGrok, "grok.WithStore", storeOption(store))
}

type provider struct {
	src       llmprovider.TokenSource
	model     string
	baseURL   string
	client    *http.Client
	caps      llmprovider.Capabilities
	maxTokens int
	// limitState is what the output limit reads of the options (limit.go).
	limitState
	reasoning *llmprovider.Reasoning // WithReasoning's default, or nil
	store     *bool                  // WithStore's value, or nil for the service default
	userAgent string
	logger    *slog.Logger
	probe     bool
	// cache is catalog.WithCache's, nil for the process's (0048-MADR D1).
	cache *cacheref.Value
	// refusals are WithReasoningRefusals' (0062-MADR D6).
	refusals []llmprovider.ReasoningRefusal
	// listing carries the caller's options, the session and the transport to
	// catalog's listing.
	listing []llmprovider.Option
	// session is the conversation id, sent as prompt_cache_key when a
	// request asks for caching (0039-MADR D3).
	session string
	// limit is catalog.WithLimit's n, which cuts ListModels's static
	// fallback; zero is no limit (0038-MADR A3).
	limit int
}

// New builds the Grok provider. It needs a credential: WithAPIKey, or
// WithTokenSource. No credential, an empty key, and an option
// llmprovider.ResolveOptions refuses give an error matching
// llmprovider.ErrInvalidRequest; an OAuth session that is not Grok's, or
// another vendor's CLI session, one matching llmprovider.ErrUnsupported.
// A key that is empty once trimmed is an empty key (llmprovider.NewStaticToken).
func New(opts ...llmprovider.Option) (llmprovider.Provider, error) {
	st, err := llmprovider.ResolveOptions(llmprovider.ProviderGrok, opts)
	if err != nil {
		return nil, err
	}
	src := st.TokenSource()
	switch s := src.(type) {
	case nil:
		return nil, fmt.Errorf("%w: grok needs WithAPIKey or WithTokenSource", llmprovider.ErrInvalidRequest)
	case *llmprovider.StaticToken:
		if s.Value == "" {
			return nil, fmt.Errorf("%w: grok api key is required", llmprovider.ErrInvalidRequest)
		}
	case *auth.OAuthSession:
		// R16: another provider's session is refused, so its token never
		// reaches xAI (0026-MADR F2).
		if owner := s.Owner(); owner != llmprovider.ProviderGrok {
			return nil, fmt.Errorf("%w: grok takes an API key, a Grok sign-in or the Grok CLI's login, not a %q session (0026-MADR F2)",
				llmprovider.ErrUnsupported, owner)
		}
	case *auth.VendorCLISession:
		if s.Provider != llmprovider.ProviderGrok {
			return nil, fmt.Errorf("%w: grok takes an API key, a Grok sign-in or the Grok CLI's login, not the %q CLI's login (0026-MADR F2)",
				llmprovider.ErrUnsupported, s.Provider)
		}
	}
	p := &provider{
		src:        src,
		model:      st.Model(),
		baseURL:    BaseURL,
		client:     st.HTTPClient(),
		maxTokens:  st.MaxTokens(),
		limitState: newLimitState(st),
		reasoning:  st.Reasoning(),
		userAgent:  st.UserAgent(),
		logger:     st.Logger(),
		probe:      st.ModelProbes(),
		cache:      cacheref.From(st.Values()),
		refusals:   st.ReasoningRefusals(),
		caps: llmprovider.Capabilities{
			Tools:            llmprovider.Supported,
			ForcedToolChoice: llmprovider.Supported,
			Reasoning:        llmprovider.BestEffort,
			Continuation:     llmprovider.Supported,
			NativeStreaming:  llmprovider.Supported,
			Images:           llmprovider.Supported,
		},
	}
	for _, v := range st.Values() {
		if store, ok := v.(storeOption); ok {
			s := bool(store)
			p.store = &s
		}
	}
	if base := st.BaseURL(); base != "" {
		p.baseURL = base
	}
	// A session outlives this provider, and may serve another: a caller's
	// client replaces a provider's default there, never another caller's,
	// and the discarding default logger is not shared (0026-MADR F37).
	shareHTTPClient(src, p.client, st.HTTPClientGiven())
	shareIdentity(src, st)
	if st.LoggerGiven() {
		shareLogger(src, st.Logger())
	}
	p.limit = listlimit.Of(st.Values())
	p.session = st.SessionID()
	p.listing = append(append([]llmprovider.Option(nil), opts...),
		llmprovider.WithSessionID(st.SessionID()), llmprovider.WithHTTPClient(p.client), llmprovider.WithBaseURL(p.baseURL))
	return p, nil
}

func (p *provider) ID() llmprovider.ProviderID { return llmprovider.ProviderGrok }

func (p *provider) Capabilities() llmprovider.Capabilities { return p.caps }

// Generate sends req to the Responses API. A 401 from a source that can
// refresh is retried once with a new token.
// When the SDK chose its output limit or left it out, it is read over the
// stream and returned whole (0088-MADR ST88).
func (p *provider) Generate(ctx context.Context, req *llmprovider.Request) (*llmprovider.Response, error) {
	if err := p.check(req); err != nil {
		return nil, err
	}
	if wire.OverStream(req, p.maxGiven) {
		return wire.Collect(string(llmprovider.ProviderGrok), p.Stream(ctx, req))
	}
	form, decoder := p.deferForm(req)
	if err := deferral.CheckDispatch(form, req); err != nil {
		return nil, err
	}
	// The tools the body holds, once, for the encoder and for naming a refused
	// one (0084-MADR D4).
	tools := deferral.Tools(req, form)
	// A 401 renews an InvalidatingSource's token and sends once more
	// (0020-MADR F2); a refusal of the effort sent is learned, and the
	// request built again (0062-MADR D5).
	effort, limit := p.learner(req), p.limitRetry(req, false)
	resp, err := wire.Send(ctx, string(llmprovider.ProviderGrok), p.src,
		func(token llmprovider.Token) wire.Call {
			return p.call(req, p.facts(ctx, req, token), false, effort, tools, p.chooseLimit(ctx, req, token, false, limit))
		},
		decoder.DecodeFor(string(llmprovider.ProviderGrok)), wire.Retries(limit.Check, effort.Check))
	// The limit sent, and a cap learned, are reported: on the response, or on
	// the error that ends the call (0089-MADR D5, D7, DL78).
	err = limit.Finish(resp, err, p.observe(req, false))
	// A refusal of a tool's schema names the tool it refused, when the body
	// held it (0084-MADR D2, D4).
	return resp, wire.NameRefusedTool(err, wire.Held{Listed: deferral.Listed(tools, form)})
}

// check refuses, before the network, what the capabilities refuse, and an
// image xAI does not take: its guide names JPEG and PNG only, so a GIF or a
// WebP is refused (0061-MADR D5, Q10). An image by URL with no media type
// is sent.
func (p *provider) check(req *llmprovider.Request) error {
	if err := p.caps.Check(req); err != nil {
		return err
	}
	for i, item := range req.Input {
		if img, ok := item.(llmprovider.ImageItem); ok && (img.MediaType == "image/gif" || img.MediaType == "image/webp") {
			return fmt.Errorf("%w: grok: Input[%d] is %s; xAI takes JPEG and PNG images only (0061-MADR D5, Q10)",
				llmprovider.ErrUnsupported, i, img.MediaType)
		}
	}
	return nil
}

// learner is req's effort, learned from the model's refusals of it
// (0062-MADR D2 to D6).
func (p *provider) learner(req *llmprovider.Request) *wire.Learner {
	return wire.NewLearner(p.cache.LearnedThinking(), string(llmprovider.ProviderGrok), p.baseURL,
		cmp.Or(req.Model, p.model), p.refusals, responses.MatchRefusal)
}

// Stream streams req from the Responses API as it is generated (0031-MADR
// D1): the request asks for an event stream, and each event is yielded as it
// arrives. A 401 before the first event renews a refreshable token and sends
// once more.
func (p *provider) Stream(ctx context.Context, req *llmprovider.Request) iter.Seq2[llmprovider.Event, error] {
	form, decoder := p.deferForm(req)
	err := p.check(req)
	if err == nil {
		err = deferral.CheckDispatch(form, req)
	}
	if err != nil {
		return func(yield func(llmprovider.Event, error) bool) { yield(llmprovider.Event{}, err) }
	}
	return func(yield func(llmprovider.Event, error) bool) {
		// Each range is its own request, with its own effort learner and its
		// own list of the tools the body holds (0084-MADR D4).
		effort, limit := p.learner(req), p.limitRetry(req, true)
		tools := deferral.Tools(req, form)
		stream := wire.StreamEventsRetry(ctx, string(llmprovider.ProviderGrok), p.src,
			func(token llmprovider.Token) wire.Call {
				return p.call(req, p.facts(ctx, req, token), true, effort, tools, p.chooseLimit(ctx, req, token, true, limit))
			},
			decoder.Events, wire.Retries(limit.Check, effort.Check))
		stream = limit.FinishStream(stream, p.observe(req, true))
		for ev, err := range wire.NameRefusedStream(stream, wire.Held{Listed: deferral.Listed(tools, form)}) {
			if !yield(ev, err) {
				return
			}
		}
	}
}

// facts is what the caches know of req's model, read for each request and
// never waited for (0041-MADR D1). The request's own token finds the cached
// listing, so the token source is not asked again.
func (p *provider) facts(ctx context.Context, req *llmprovider.Request, token llmprovider.Token) catalog.ModelInfo {
	info, _ := catalog.CachedFacts(ctx, llmprovider.ProviderGrok, cmp.Or(req.Model, p.model),
		slices.Concat(p.listing, []llmprovider.Option{llmprovider.WithAPIKey(token.Value)})...)
	return info
}

// deferForm is req's deferred-tool form, and the decoder its reply needs:
// Grok has no native form, so its deferred tools go through grok-build's
// use_tool wrapper, and the decoder unwraps a call to it (0040-MADR D5). The
// decoder writes to p's logger (0092-MADR ST20).
func (p *provider) deferForm(req *llmprovider.Request) (deferral.Form, responses.Decoder) {
	form := deferral.ForRequest(deferral.Grok, cmp.Or(req.Model, p.model), req)
	decoder := responses.Decoder{Logger: p.logger}
	if form == deferral.Dispatch {
		decoder.Dispatch = deferral.Dispatched(req.Tools)
	}
	return form, decoder
}

// body is the Responses request for req, with its model's facts, at the
// effort learner chooses, sending tools, the list deferral.Tools gave for the
// request.
func (p *provider) body(req *llmprovider.Request, facts catalog.ModelInfo, learner *wire.Learner,
	tools []llmprovider.Tool, outLimit llmprovider.SentLimit) (map[string]any, []llmprovider.Warning) {
	model := req.Model
	if model == "" {
		model = p.model
	}
	// The output limit chosen (0089-MADR D6); none when it is not sent.
	maxTokens := outLimit.Tokens
	input := req.Input
	if req.Instructions != "" {
		input = append([]llmprovider.Item{llmprovider.MessageItem{Role: llmprovider.RoleSystem, Text: req.Instructions}}, input...)
	}
	// Deferred tools go through the use_tool wrapper, or are appended when a
	// forced choice names one (0040-MADR D5, D6).
	form, _ := p.deferForm(req)
	sent := responses.Input(input)
	if form == deferral.Dispatch {
		sent = responses.InputDispatch(input, req)
	}
	body := map[string]any{
		"model":             model,
		"input":             sent,
		"max_output_tokens": maxTokens,
	}
	if p.store != nil {
		body["store"] = *p.store
		if !*p.store {
			// Stateless, so reasoning comes back encrypted to be replayed,
			// as Codex asks on every request (0021-MADR D4).
			body["include"] = []string{"reasoning.encrypted_content"}
		}
	}
	wire.AddResponsesTools(body, tools, req.ToolChoice)
	effort, warnings := p.effort(req, facts, learner)
	if effort != "" {
		body["reasoning"] = map[string]any{"effort": effort}
	}
	if req.PreviousResponseID != "" {
		body["previous_response_id"] = req.PreviousResponseID
	}
	wire.AddPromptCacheKey(body, req.Cache, p.session) // 0039-MADR D3
	return body, warnings
}

// effort is the reasoning effort to send, "" for none: the request's
// Reasoning, else WithReasoning's, an empty effort taken from WithReasoning,
// else high, the Grok CLI's default (MADR 0012 §6); sent by D3's ladder over
// the model's refusals and facts, with its warnings (0062-MADR D2, D3). A
// model that takes no effort refuses it, and is sent none from then on
// (0062-MADR, amendment "Phase 2's Grok cases"). none and minimal go out only
// when the facts list them: xAI refuses none in a form no matcher reads, so
// with no listed efforts none sends nothing and minimal sends low (0098-MADR
// EN34); a model whose facts say it does not reason is sent nothing for none
// (rule 5).
func (p *provider) effort(req *llmprovider.Request, facts catalog.ModelInfo, learner *wire.Learner) (string,
	[]llmprovider.Warning) {
	r := req.Reasoning
	if r == nil {
		r = p.reasoning
	}
	if r == nil {
		return "", nil
	}
	want := r.Effort
	// A budget-only request does not inherit WithReasoning's EffortNone
	// (0098-MADR EN5; 0099-MADR F14).
	if want == "" && p.reasoning != nil && !wire.BudgetOverridesOff(req.Reasoning, p.reasoning) {
		want = p.reasoning.Effort
	}
	if want == "" {
		want = llmprovider.EffortHigh
	}
	want = wire.Off(want, facts.Has(catalog.FieldReasoning) && !facts.Reasoning.Supported)
	listed, known := facts.Reasoning.Efforts, facts.Has(catalog.FieldReasoningEfforts)
	if !known {
		switch want {
		case llmprovider.EffortNone:
			want = ""
		case llmprovider.EffortMinimal:
			listed, known = wire.AboveMinimal(), true
		}
	}
	sent, warnings := learner.Effort(want, listed, known)
	return string(sent), warnings
}

// call is the Responses request for req, asking for an event stream when
// stream is set, at the effort effort chooses, sending tools.
func (p *provider) call(req *llmprovider.Request, facts catalog.ModelInfo, stream bool, effort *wire.Learner,
	tools []llmprovider.Tool, outLimit llmprovider.SentLimit) wire.Call {
	body, warnings := p.body(req, facts, effort, tools, outLimit)
	// The output limit, none unless the caller gives one (0089-MADR D6).
	wire.DropLimit(body, outLimit, "max_output_tokens")
	if stream {
		body["stream"] = true
	}
	form, _ := p.deferForm(req)
	return wire.Call{
		Provider: string(llmprovider.ProviderGrok),
		Client:   p.client,
		Logger:   p.logger,
		URL:      p.baseURL + "/responses",
		Body:     body,
		Stream:   stream,
		// Dispatched, or appended for a forced choice (0040-MADR D7); an
		// effort sent lower, and a refusal learned (0062-MADR D3, D6).
		Warnings: append(deferral.Warnings(form, req, cmp.Or(req.Model, p.model)), warnings...),
		// A model whose facts take no image is refused before the network
		// (0061-MADR D5).
		Refusal: wire.RefuseImages(cmp.Or(req.Model, p.model), req.Input, facts.Has(catalog.FieldInput),
			slices.Contains(facts.Input, catalog.ModalityImage)),
		Prepare: func(r *http.Request, token llmprovider.Token) {
			r.Header.Set("User-Agent", p.userAgent)
			token.Apply(r, headerAuthorization, "Bearer")
			if stream {
				r.Header.Set("Accept", "text/event-stream")
			}
		},
	}
}

// ListModels returns curated Grok text models available to this credential,
// probed unless WithModelProbes(false). It falls back to the static catalog.
func (p *provider) ListModels(ctx context.Context) ([]string, error) {
	cat, err := catalog.List(ctx, llmprovider.ProviderGrok, p.src, p.listing...)
	listed := cat.Recommended
	if err != nil || len(listed) == 0 {
		listed = listlimit.Cut(catalog.Static(llmprovider.ProviderGrok), p.limit)
	}
	// Probes are billed; they are on by default, and callers can turn them off (0016-MADR A5).
	if !p.probe {
		return listed, nil
	}
	healthy := wire.ProbeHealth(ctx, p.cache.ProbeStore(), llmprovider.ProviderGrok, p.baseURL, "", p.src, listed, catalog.MaxListed, func(ctx context.Context, model string) (string, error) {
		// The old API's probe provider: the default output limit, no store,
		// no reasoning (0015-MADR D1).
		probe := *p
		probe.model, probe.maxTokens, probe.store, probe.reasoning = model, probeMaxOutputTokens, nil, nil
		// The probe's 8192 is given: sent as it is (0088-MADR ST26; 0089-MADR DL53).
		probe.maxGiven = true
		resp, err := probe.Generate(ctx, &llmprovider.Request{Input: []llmprovider.Item{
			llmprovider.MessageItem{Role: llmprovider.RoleUser, Text: probePrompt}}})
		if err != nil {
			return "", err
		}
		return resp.OutputText(), nil
	})
	if len(healthy) > 0 {
		return healthy, nil
	}
	return listed, nil
}

// clientUser is a session that refreshes with a client of its own, such as
// *auth.OAuthSession.
type clientUser interface {
	UseHTTPClient(*http.Client)
	UseDefaultHTTPClient(*http.Client)
}

// shareHTTPClient gives src the provider's client, when src takes one: a
// caller's (given) through UseHTTPClient, the provider's default through
// UseDefaultHTTPClient, so a later caller's client replaces it (0016-MADR
// D8; 0026-MADR F37).
func shareHTTPClient(src llmprovider.TokenSource, client *http.Client, given bool) {
	user, ok := src.(clientUser)
	switch {
	case !ok:
	case given:
		user.UseHTTPClient(client)
	default:
		user.UseDefaultHTTPClient(client)
	}
}

// identityUser is a session that names the application using it, such as
// *auth.OAuthSession (0079-MADR D4).
type identityUser interface {
	UseIdentity(auth.Identity)
}

// shareIdentity gives src the application WithClientInfo named, when src takes
// one and st names an application other than this module, so a refresh src
// starts names it as the provider's requests do. A session that has an
// identity keeps it (0079-MADR D2, D4).
func shareIdentity(src llmprovider.TokenSource, st *llmprovider.Settings) {
	if st.ClientName() == transport.DefaultClientName {
		return
	}
	if user, ok := src.(identityUser); ok {
		user.UseIdentity(auth.Identity{Name: st.ClientName(), Version: st.ClientVersion()})
	}
}

// loggerUser is a session that reports through a logger, such as
// *auth.OAuthSession.
type loggerUser interface {
	UseLogger(*slog.Logger)
}

// shareLogger gives src the provider's WithLogger logger, when it takes one
// (0020-MADR F48).
func shareLogger(src llmprovider.TokenSource, logger *slog.Logger) {
	if user, ok := src.(loggerUser); ok {
		user.UseLogger(logger)
	}
}
