// Package kilo is the Kilo Gateway provider (0015-MADR D2), the inference API
// behind the Kilo Code agent.
//
// Build it with New, or providers.New(llmprovider.ProviderKilo, …). The
// credential is a Kilo API key, WithAPIKey, or the session auth's Kilo device
// login returns, WithTokenSource (0017-MADR D2); without one, Kilo's anonymous
// token is sent, which free models accept (MADR 0012 §1.7). Another
// provider's OAuth session, or a vendor CLI login, is refused. The token goes
// in Authorization as a bearer token, or in its own Header (R16).
// A URL-prefixed token ("https://host/prefix:secret") selects that backend,
// and may name the organization (MADR 0012 §3.3). A token that begins as a
// URL, "{scheme}://", and is not that form with a URL that can be read is sent
// nowhere: the request fails with llmprovider.ErrInvalidRequest (0107-MADR
// VB47). So is one whose URL names a user, or that holds "@" after the first
// ":" past "://" (0107-MADR VB48).
//
// Only POST {base}/chat/completions is used. Kilo also answers /responses and
// /messages with the same model — it translates formats, unlike OpenCode —
// but those routes are undocumented, and Kilo's /responses sends reasoning
// as text alone, which is read but never replayed. One route reaches the whole
// catalog.
//
// Chat Completions stays the only route (0091-MADR ST1). A read of Kilo's
// docs on 2026-11-23 found its /responses undocumented. Probes of the same
// day (kilo-auto/free) found it returning no encrypted reasoning when asked
// for (round 1), and reporting a tool call cut inside its arguments as a
// completed reply, with arguments that do not parse (round 2).
//
// Capabilities: tools are Supported. Forced tool choice and reasoning are
// BestEffort: they are sent only when the model accepts them, as WithCapabilities
// declares (all are sent when it is not given). Continuation is Unsupported:
// Chat Completions is stateless. Native streaming is Supported:
// Stream asks for an event stream, with its usage, and yields its events as
// they arrive (0031-MADR E1, E5).
//
// Images are Supported: an ImageItem goes as a Chat Completions image_url
// part, {"url": …}, its bytes as a data URL, joined to the user's message
// before it, whose text becomes a text part. A model whose facts state its
// input without image is refused before the network, with ErrUnsupported
// (0061-MADR D5).
//
// Degradations:
//   - A tool result's IsError is not sent: Chat Completions has no error
//     field, so Output is sent as it is (0032-MADR D3).
//   - A tool's Strict is sent as function.strict (0032-MADR D2).
//   - EffortNone sends what no Reasoning sends where the model accepts
//     "reasoning", so the service's default applies there, and is an
//     effort, none or the lowest listed, on reasoning_effort (0098-MADR
//     EN19, EN20).
//   - Reasoning takes an effort: Kilo's reasoning object {effort}, or
//     {enabled: true} with no effort named, when the model accepts "reasoning"; else
//     reasoning_effort (medium when no effort is named) when it accepts that. A Budget is
//     not sent. A Reasoning with only a Budget takes WithReasoning's effort
//     when the option sets one other than EffortNone (low, say). With no
//     option, or under EffortNone, which it does not inherit, it sends
//     {enabled: true} on the reasoning route and medium on the
//     reasoning_effort route (0099-MADR F14).
//   - The effort, max included, in either field, is sent by the model's
//     facts and what it refused (0062-MADR D2, D3): one the facts do not
//     list, or the model refused, steps to the nearest it takes, lower
//     first, with a WarningEffortDegraded naming what was sent; with none
//     left, the reasoning object is sent as {enabled: true}.
//     A refusal of the effort sent, in a form 0062-PLAN Phase 1 recorded,
//     is remembered for the rest of the process, in memory only, and the
//     request is sent again, at most 7 times in all; the Response, or a
//     stream's done event, carries a WarningReasoningLearned whose Refused a
//     caller can keep, and pass back with WithReasoningRefusals on its next
//     start (0062-MADR D4 to D6).
//   - A tool choice is sent only when the model accepts tool_choice;
//     otherwise the tools are offered unforced, and ToolChoiceNone sends no
//     tools (0020-MADR F40).
//   - Instructions are sent as a leading system message.
//
// Requests carry provider.data_collection "deny" unless WithDataCollection(true)
// (MADR 0012 §3.3). ListModels returns the curated gateway listing; it never
// probes, as the gateway meters every call (MADR 0012 §1.6).
//
// catalog.ListRaw returns the listing as Kilo sends it:
// GET https://api.kilo.ai/api/gateway/models, or an organization's
// /api/organizations/{id}/models (0041-MADR D9).
//
// Request.Cache, for a model whose id starts "anthropic/", sends OpenRouter's
// top-level cache_control with Anthropic's TTL: "5m" for CacheShort, "1h"
// for CacheLong (0039-MADR D4). Another model gets nothing for it. Kilo
// caches Claude on its own too, keyed by X-KiloCode-TaskId, which is sent
// either way.
//
// Deferred tools (Tool.Deferred) have no native form here (0040-MADR D6):
// each tool a ToolLoadItem loads is appended to the tools, in load order,
// and a ToolLoadItem itself sends nothing. The response carries
// WarningDeferralEmulated (D7), and the prompt cache breaks once at each
// load.
// OpenRouter's deferred_tools is not sent: Kilo's gateway does not honour it
// (A2).
//
// Model facts (0041-MADR D1, D2, A3). Each request reads what the caches
// already hold of its model: a caller's catalog.WithModelLayer, a listing
// that ListModels or catalog.List read, and the models.dev document given
// to New with catalog.WithMetadata (0093-MADR D2). A request never
// fetches, and never waits.
// The output limit (0089-MADR D6, D7, DL65): a request's own
// MaxOutputTokens is sent as given, and WithMaxTokens' value cut to the
// model's stated limit, never raised. Otherwise the model's chosen output
// fact (catalog.CachedLimits) is sent, held to its window and to a cap the
// service stated, and to the room the stated window, else the stated input
// limit, leaves the request's input, estimated from its content as pi does
// (0088-MADR ST87), as 0089-MADR DL65 decided (measured 2026-11-24: with none sent,
// Kilo cut one model at 128,000 of 131,072 stated); with no fact, none is sent. A refusal of a limit the SDK chose that
// states a cap (Anthropic's or OpenAI's form, or Kilo's range form "The
// max_tokens parameter is illegal.：限制数值范围[1,M]", whose lower bound must
// be 1, DL95) or a window (OpenRouter's or Kilo's form), validated as
// 0089-MADR D4 says, is sent once more at the cap
// or at the room the window leaves; a cap is kept for the rest of the
// process, in memory only, and reported in a WarningLimitLearned, unless
// llmprovider.WithoutLimitLearning is given. A caller's own limit refused
// in a cap form is returned, not resent, and its cap kept alike; a call
// that fails after a cap was kept carries it as its error's
// APIError.Observed (DL78, DL80, DL86). The Response, and a stream's
// done event, carry the limit sent in OutputLimit.
// Its reasoning_details replay is unchanged.
package kilo

import (
	"cmp"
	"context"
	"fmt"
	"iter"
	"log/slog"
	"net/http"
	"slices"
	"strings"

	"github.com/maccavelli/go-llmprovider-sdk/internal/kiloendpoint"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/auth"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/catalog"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/cacheref"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/limitmemo"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/listlimit"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/wire"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/wire/chatcompletions"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/wire/deferral"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/wire/messages"
)

// The wire shapes here were measured against the live gateway on the date
// llmprovider's wireShapesProbedOnKilo holds, which its live probes check.

const (
	// anonymousToken is the bearer Kilo's own client sends without a login;
	// free models answer it and paid ones fail with a typed error (MADR 0012
	// §1.7).
	anonymousToken = "anonymous"

	headerAuthorization = "Authorization"
	// Kilo keys the editor, the task and the organization on these headers
	// (llmprovider's identification.go has the same names, for its tests).
	headerEditor       = "X-KILOCODE-EDITORNAME"
	headerTask         = "X-KiloCode-TaskId"
	headerOrganization = "X-KILOCODE-ORGANIZATIONID"

	paramTools           = "tools"
	paramToolChoice      = "tool_choice"
	paramReasoning       = "reasoning"
	paramReasoningEffort = "reasoning_effort"
)

// Kilo's scoped options' values.
type (
	organizationOption   string
	capabilitiesOption   []string
	dataCollectionOption bool
)

// WithOrganization scopes generation and listing to a Kilo organization:
// requests carry X-KILOCODE-ORGANIZATIONID and the listing is the
// organization's, as Kilo's client does (MADR 0012 §3.3). A URL-prefixed token
// whose path is .../api/organizations/{id} names the organization without it.
func WithOrganization(id string) llmprovider.Option {
	return llmprovider.ScopedOption(llmprovider.ProviderKilo, "kilo.WithOrganization", organizationOption(id))
}

// WithCapabilities declares the request parameters the model accepts, as
// published in its supported_parameters (catalog.KiloModelCapabilities).
// Without it every parameter is sent: the gateway is the authority, and not
// sending one only because it cannot be confirmed would degrade requests.
func WithCapabilities(params ...string) llmprovider.Option {
	return llmprovider.ScopedOption(llmprovider.ProviderKilo, "kilo.WithCapabilities",
		capabilitiesOption(append([]string(nil), params...)))
}

// WithDataCollection lets Kilo route to upstreams that may train on prompts
// when allow is true: it drops the data_collection "deny" preference every
// request otherwise sends (MADR 0012 §3.3). A model that requires collection is
// refused without it, with ErrNotPermitted and data_collection_required.
func WithDataCollection(allow bool) llmprovider.Option {
	return llmprovider.ScopedOption(llmprovider.ProviderKilo, "kilo.WithDataCollection", dataCollectionOption(allow))
}

type provider struct {
	src       llmprovider.TokenSource
	model     string
	baseURL   string // WithBaseURL's, or "" for Kilo Gateway
	org       string // WithOrganization's, or ""
	client    *http.Client
	capsKnown bool
	caps      map[string]bool
	collect   bool
	maxTokens int
	// maxGiven reports that WithMaxTokens gave maxTokens (0088-MADR ST15);
	// learn is false under llmprovider.WithoutLimitLearning (0089-MADR DL73).
	maxGiven  bool
	learn     bool
	limits    *limitmemo.Memo        // catalog.WithCache's memo of output caps, nil for the process's
	reasoning *llmprovider.Reasoning // WithReasoning's default, or nil
	userAgent string
	editor    string
	session   string
	logger    *slog.Logger
	// listing carries the caller's options, the session and the transport to
	// catalog's listing.
	listing []llmprovider.Option
	// limit is catalog.WithLimit's n, which cuts ListModels's static
	// fallback; zero is no limit (0038-MADR A3).
	limit int
	// thinking is the memo of refused thinking settings, catalog.WithCache's
	// or the process's; refusals are WithReasoningRefusals' (0062-MADR D5,
	// D6).
	thinking *wire.Learned
	refusals []llmprovider.ReasoningRefusal
}

// New builds the Kilo provider. Without a key it sends Kilo's anonymous
// token, and so for a key that is empty once trimmed
// (llmprovider.NewStaticToken). An option llmprovider.ResolveOptions refuses
// gives an error matching llmprovider.ErrInvalidRequest; an OAuth session for another provider, or a
// vendor CLI session, one matching llmprovider.ErrUnsupported.
func New(opts ...llmprovider.Option) (llmprovider.Provider, error) {
	st, err := llmprovider.ResolveOptions(llmprovider.ProviderKilo, opts)
	if err != nil {
		return nil, err
	}
	src := st.TokenSource()
	switch s := src.(type) {
	case nil:
		src = llmprovider.NewStaticToken(anonymousToken)
	case *llmprovider.StaticToken:
		if s.Value == "" {
			src = &llmprovider.StaticToken{Value: anonymousToken, Header: s.Header}
		}
	case *auth.OAuthSession:
		// The Kilo device login's session is a Kilo credential, applied like
		// a key (0017-MADR D2). R16: another provider's session is refused.
		if s.Provider != llmprovider.ProviderKilo {
			return nil, fmt.Errorf("%w: kilo takes an API key or a Kilo device-login session, not a %s session (0016-MADR D10)",
				llmprovider.ErrUnsupported, s.Provider)
		}
	case *auth.VendorCLISession:
		return nil, fmt.Errorf("%w: kilo takes an API key or a Kilo device-login session, not a vendor CLI login (0016-MADR D10)",
			llmprovider.ErrUnsupported)
	}
	p := &provider{
		src:       src,
		model:     st.Model(),
		baseURL:   st.BaseURL(),
		client:    st.HTTPClient(),
		maxTokens: st.MaxTokens(),
		maxGiven:  st.MaxTokensGiven(),
		learn:     !limitmemo.LearningOff(st.Values()),
		limits:    cacheref.From(st.Values()).LimitMemo(),
		reasoning: st.Reasoning(),
		userAgent: st.UserAgent(),
		editor:    st.ClientName(),
		session:   st.SessionID(),
		logger:    st.Logger(),
		thinking:  cacheref.From(st.Values()).LearnedThinking(),
		refusals:  st.ReasoningRefusals(),
	}
	for _, v := range st.Values() {
		switch v := v.(type) {
		case organizationOption:
			p.org = string(v)
		case capabilitiesOption:
			p.capsKnown, p.caps = true, map[string]bool{}
			for _, c := range v {
				p.caps[c] = true
			}
		case dataCollectionOption:
			p.collect = bool(v)
		}
	}
	p.limit = listlimit.Of(st.Values())
	p.listing = append(append([]llmprovider.Option(nil), opts...),
		llmprovider.WithSessionID(p.session), llmprovider.WithHTTPClient(p.client))
	if p.org != "" {
		p.listing = append(p.listing, catalog.WithKiloOrganization(p.org))
	}
	return p, nil
}

func (p *provider) ID() llmprovider.ProviderID { return llmprovider.ProviderKilo }

// Capabilities reports what Kilo offers. Tools are always offered, as before;
// a tool choice and reasoning are sent only where the model accepts them.
func (p *provider) Capabilities() llmprovider.Capabilities {
	return llmprovider.Capabilities{
		Tools:            llmprovider.Supported,
		ForcedToolChoice: llmprovider.BestEffort,
		Reasoning:        llmprovider.BestEffort,
		Continuation:     llmprovider.Unsupported,
		NativeStreaming:  llmprovider.Supported,
		Images:           llmprovider.Supported,
	}
}

// supports reports whether the model accepts a request parameter. Unknown
// capabilities send everything.
func (p *provider) supports(param string) bool { return !p.capsKnown || p.caps[param] }

// Generate sends req to the gateway's chat completions.
// When the SDK chose its output limit or left it out, it is read over the
// stream and returned whole (0088-MADR ST88).
func (p *provider) Generate(ctx context.Context, req *llmprovider.Request) (*llmprovider.Response, error) {
	if err := p.Capabilities().Check(req); err != nil {
		return nil, err
	}
	if wire.OverStream(req, p.maxGiven) {
		return wire.Collect(string(llmprovider.ProviderKilo), p.Stream(ctx, req))
	}
	// A 401 renews an InvalidatingSource's token and sends once more
	// (0020-MADR F2); a refusal of the effort sent is learned, and the
	// request built again (0062-MADR D5).
	effort, limit := p.learner(req), p.limitRetry(req, false)
	resp, err := wire.Send(ctx, string(llmprovider.ProviderKilo), p.src,
		func(token llmprovider.Token) wire.Call { return p.call(ctx, req, token, false, effort, limit) },
		chatcompletions.DecodeFor(string(llmprovider.ProviderKilo)), wire.Retries(limit.Check, effort.Check))
	// The limit sent, and a cap learned, are reported: on the response, or on
	// the error that ends the call (0089-MADR D5, D7, DL78).
	err = limit.Finish(resp, err, p.observe(req, false))
	return resp, err
}

// learner is req's effort, learned from the model's refusals of it
// (0062-MADR D2 to D6).
func (p *provider) learner(req *llmprovider.Request) *wire.Learner {
	return wire.NewLearner(p.thinking, string(llmprovider.ProviderKilo), p.baseURL, cmp.Or(req.Model, p.model), p.refusals,
		chatcompletions.MatchRefusal)
}

// Stream streams req from the Chat Completions API as it is generated
// (0031-MADR E1, E5): the request asks for an event stream with its usage,
// and each event is yielded as it arrives. A 401 before the first event
// renews a refreshable token and sends once more.
func (p *provider) Stream(ctx context.Context, req *llmprovider.Request) iter.Seq2[llmprovider.Event, error] {
	if err := p.Capabilities().Check(req); err != nil {
		return func(yield func(llmprovider.Event, error) bool) { yield(llmprovider.Event{}, err) }
	}
	return func(yield func(llmprovider.Event, error) bool) {
		// Each range is its own request, with its own effort learner.
		effort, limit := p.learner(req), p.limitRetry(req, true)
		stream := wire.StreamEventsRetry(ctx, string(llmprovider.ProviderKilo), p.src,
			func(token llmprovider.Token) wire.Call { return p.call(ctx, req, token, true, effort, limit) },
			chatcompletions.Events, wire.Retries(limit.Check, effort.Check))
		for ev, err := range limit.FinishStream(stream, p.observe(req, true)) {
			if !yield(ev, err) {
				return
			}
		}
	}
}

// call is the Chat Completions request for req, asking for an event stream
// with its usage when stream is set (0031-MADR E5).
func (p *provider) call(ctx context.Context, req *llmprovider.Request, token llmprovider.Token, stream bool,
	effort *wire.Learner, limit *wire.LimitRetry) wire.Call {
	endpoints, err := kiloendpoint.Resolve(p.baseURL, token.Value, p.org)
	if err != nil {
		// Refused before anything reads the token, the facts' caches included
		// (0107-MADR VB47).
		return wire.Call{Provider: string(llmprovider.ProviderKilo),
			Refusal: fmt.Errorf("%w: kilo: %w", llmprovider.ErrInvalidRequest, err)}
	}
	gateway, org := endpoints.Gateway, endpoints.Org
	facts := p.facts(ctx, req, token)
	// Kilo requires no limit, so no choice refuses the request; a refusal
	// would go before the network, as Claude's does.
	chosen, refused := limit.Choose(p.limitInput(ctx, req, token, stream))
	body, warnings := p.body(req, facts, effort, chosen)
	limit.Sent(chosen.Tokens)
	if stream {
		body["stream"] = true
		body["stream_options"] = map[string]any{"include_usage": true}
	}
	model := cmp.Or(req.Model, p.model)
	return wire.Call{
		Provider: string(llmprovider.ProviderKilo),
		Client:   p.client,
		Logger:   p.logger,
		URL:      gateway + "/chat/completions",
		Body:     body,
		Stream:   stream,
		Warnings: append(deferral.Warnings(deferral.ForRequest(deferral.Other, model, req), req, model), warnings...), // 0040-MADR D7; 0062-MADR D3, D6
		// A model whose facts take no image is refused before the network
		// (0061-MADR D5).
		Refusal: cmp.Or(refused, wire.RefuseImages(cmp.Or(req.Model, p.model), req.Input, facts.Has(catalog.FieldInput),
			slices.Contains(facts.Input, catalog.ModalityImage))),
		Prepare: func(r *http.Request, token llmprovider.Token) {
			r.Header.Set("User-Agent", p.userAgent)
			r.Header.Set(headerEditor, p.editor)
			r.Header.Set(headerTask, p.session)
			token.Apply(r, headerAuthorization, "Bearer")
			if org != "" {
				r.Header.Set(headerOrganization, org)
			}
			if stream {
				r.Header.Set("Accept", "text/event-stream")
			}
		},
	}
}

// facts is what the caches know of req's model, read for each request and
// never waited for (0041-MADR D1). The request's own token finds the cached
// listing, so the token source is not asked again.
func (p *provider) facts(ctx context.Context, req *llmprovider.Request, token llmprovider.Token) catalog.ModelInfo {
	info, _ := catalog.CachedFacts(ctx, llmprovider.ProviderKilo, cmp.Or(req.Model, p.model),
		slices.Concat(p.listing, []llmprovider.Option{llmprovider.WithAPIKey(token.Value)})...)
	return info
}

// body is the Chat Completions request for req, with its model's facts and
// the output limit chosen, none when it is not sent (0089-MADR D6).
func (p *provider) body(req *llmprovider.Request, facts catalog.ModelInfo, learner *wire.Learner,
	limit llmprovider.SentLimit) (map[string]any, []llmprovider.Warning) {
	model := req.Model
	if model == "" {
		model = p.model
	}
	maxTokens := limit.Tokens
	input := req.Input
	if req.Instructions != "" {
		input = append([]llmprovider.Item{llmprovider.MessageItem{Role: llmprovider.RoleSystem, Text: req.Instructions}}, input...)
	}
	effort, reasoning, warnings := p.reasoningFields(req, facts, learner)
	body := chatcompletions.Body(model, maxTokens, input, chatcompletions.Opts{
		ReasoningEffort: effort,
		Reasoning:       reasoning,
		// Deferred tools are appended as loaded: the gateway does not
		// forward defer_loading (0040-MADR D6, A2).
		Tools:      deferral.Tools(req, deferral.ForRequest(deferral.Other, model, req)),
		SendStrict: true,
		ToolChoice: req.ToolChoice,
		// 301 of 366 models accept "tools" but only 279 accept
		// "tool_choice"; offering the tools unforced is strictly better than
		// a 400, and ToolChoiceNone sends none (0020-MADR F40).
		NoToolChoice: !p.supports(paramToolChoice),
		// The gateway's reasoning_details go back as they came (0021-MADR W9).
		ReplayReasoningDetails: true,
	})
	if !limit.Sent {
		delete(body, "max_tokens")
	}
	if !p.collect {
		// Kilo's opt-out from upstreams that train on prompts, which its client
		// sends with hide_prompt_training_models (MADR 0012 §3.3).
		body["provider"] = map[string]any{"data_collection": "deny"}
	}
	// A Claude model gets OpenRouter's top-level cache_control, with
	// Anthropic's TTL (0039-MADR D4).
	if req.Cache != "" && strings.HasPrefix(model, "anthropic/") {
		body["cache_control"] = messages.CacheMarker(req.Cache)
	}
	return body, warnings
}

// reasoningFields are one call's reasoning fields (MADR 0009 §6): with
// reasoning requested, Kilo's reasoning object when the model accepts
// "reasoning" — {effort} with an effort, else {enabled: true} — else
// reasoning_effort, medium when no effort is named, when it accepts that. The effort is
// learner's, by D3's ladder over the model's refusals and facts, with its
// warnings (0062-MADR D2, D3, D6). EffortNone sends what no reasoning sends
// on the reasoning object's route, and on a model whose facts say it does
// not reason (0098-MADR EN20, rule 5); on the reasoning_effort route it is an
// effort (EN19).
func (p *provider) reasoningFields(req *llmprovider.Request, facts catalog.ModelInfo, learner *wire.Learner) (effort string,
	reasoning map[string]any, warnings []llmprovider.Warning) {
	r := req.Reasoning
	if r == nil {
		r = p.reasoning
	}
	if r == nil {
		return "", nil, nil
	}
	e := r.Effort
	// A budget-only request does not inherit WithReasoning's EffortNone
	// (0098-MADR EN5; 0099-MADR F14).
	if e == "" && p.reasoning != nil && !wire.BudgetOverridesOff(req.Reasoning, p.reasoning) {
		e = p.reasoning.Effort
	}
	if e == llmprovider.EffortNone &&
		(p.supports(paramReasoning) || (facts.Has(catalog.FieldReasoning) && !facts.Reasoning.Supported)) {
		return "", nil, nil
	}
	switch {
	case p.supports(paramReasoning):
		if e != "" {
			// By D3's ladder; none left keeps reasoning on, with no effort
			// (0062-MADR D2, D3).
			if e, warnings = learner.Effort(e, facts.Reasoning.Efforts, facts.Has(catalog.FieldReasoningEfforts)); e != "" {
				return "", map[string]any{"effort": string(e)}, warnings
			}
			return "", map[string]any{"enabled": true}, warnings
		}
		return "", map[string]any{"enabled": true}, nil
	case p.supports(paramReasoningEffort):
		if e != "" {
			e, warnings = learner.Effort(e, facts.Reasoning.Efforts, facts.Has(catalog.FieldReasoningEfforts))
			return string(e), nil, warnings
		}
		return string(llmprovider.EffortMedium), nil, nil
	}
	return "", nil, nil
}

// ListModels returns the curated gateway listing, falling back to the static
// catalog. It spends no generation on probes (MADR 0012 §1.6).
func (p *provider) ListModels(ctx context.Context) ([]string, error) {
	opts := p.listing
	if p.baseURL != "" {
		opts = append(append([]llmprovider.Option(nil), opts...), llmprovider.WithBaseURL(p.baseURL))
	}
	cat, err := catalog.List(ctx, llmprovider.ProviderKilo, p.src, opts...)
	listed := cat.Recommended
	if err != nil || len(listed) == 0 {
		listed = listlimit.Cut(catalog.Static(llmprovider.ProviderKilo), p.limit)
	}
	return listed, nil
}

// memoKey is req's key in the memo of output caps (0089-MADR D5).
func (p *provider) memoKey(req *llmprovider.Request, stream bool) limitmemo.Key {
	return limitmemo.Key{Provider: string(llmprovider.ProviderKilo), BaseURL: p.baseURL, Scope: p.org,
		Model: cmp.Or(req.Model, p.model), Stream: stream}
}

// limitRetry is req's output limit across its sends.
func (p *provider) limitRetry(req *llmprovider.Request, stream bool) *wire.LimitRetry {
	model := cmp.Or(req.Model, p.model)
	r := &wire.LimitRetry{Wire: wire.KiloLimits, Model: model,
		Observed: llmprovider.LimitObservation{Model: model, BaseURL: p.baseURL, Scope: p.org}}
	if p.learn {
		memo, key := p.limits, p.memoKey(req, stream)
		r.Keep = func(tokens int) bool { return memo.Keep(key, tokens) }
	}
	return r
}

// observe is req's memo's drop of a cap a response shows wrong (DL39).
func (p *provider) observe(req *llmprovider.Request, stream bool) func(int) {
	memo, key := p.limits, p.memoKey(req, stream)
	return func(output int) { memo.Observe(key, output) }
}

// limitInput is what req's output limit is chosen from: its own value, the
// option, and what the caches state of its model, read with the request's
// token, as its facts are (0041-MADR D1), and the window, else the input
// limit, with req's estimated input, which hold the fact (0088-MADR ST87).
// Kilo sends the chosen fact, as 0089-MADR DL65 decided (measured 2026-11-24: with
// none sent, Kilo cut one model at 128,000 of 131,072 stated), and requires none.
func (p *provider) limitInput(ctx context.Context, req *llmprovider.Request, token llmprovider.Token,
	stream bool) wire.LimitInput {
	model := cmp.Or(req.Model, p.model)
	limits := catalog.CachedLimits(ctx, llmprovider.ProviderKilo, model,
		slices.Concat(p.listing, []llmprovider.Option{llmprovider.WithAPIKey(token.Value)})...)
	out := limits.Output
	if stream {
		out = limits.StreamedOutput
	}
	in := wire.LimitInput{Request: req.MaxOutputTokens, Option: p.maxTokens, Given: p.maxGiven, Sends: true,
		Provider: string(llmprovider.ProviderKilo), Model: model,
		Window: cmp.Or(limits.Window.Tokens, limits.Input.Tokens), Estimate: wire.EstimateInput(req)}
	if out.Known {
		in.Output, in.Source = out.Tokens, out.Evidence[0].Source
	}
	return in
}
