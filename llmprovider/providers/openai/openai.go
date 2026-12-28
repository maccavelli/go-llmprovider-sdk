// Package openai is the OpenAI provider (0015-MADR D2): the Responses API at
// api.openai.com with an API key, or the ChatGPT backend with a ChatGPT
// session (an OpenAI OAuth session, or the Codex CLI's login), or the
// Responses API with a ChatGPT plan session (auth.LoginChatGPTPlan).
//
// Build it with New, or providers.New(llmprovider.ProviderOpenAI, …). The
// credential decides the backend: WithAPIKey, or WithTokenSource with a
// static token, uses the platform; a ChatGPT session uses the backend at
// chatgpt.com; a plan session uses the platform, billed to the user's
// ChatGPT plan (0043-MADR D5).
//
// Capabilities: tools, forced tool choice and reasoning are Supported.
// Continuation is Supported with an API key, and Unsupported with a ChatGPT
// session, which stores no responses (MADR 0012 §4.2), and with a plan
// session, for which OpenAI says to omit previous_response_id. Native
// streaming is Supported: Stream asks the Responses API for an event stream
// and yields its events as they arrive (0031-MADR D1).
//
// Images are Supported with an API key and on a ChatGPT session, which took
// them live: an ImageItem goes as a Responses input_image, its image_url a
// data URL of its bytes or its URL, joined to the user's message before it,
// whose text becomes an input_text part. On a plan session they are
// Unsupported, refused before the network, until a live test of its own
// (Q11 (a); the amendment "Q11's live result"). A model whose facts state
// its input without image is refused before the network, with
// ErrUnsupported (0061-MADR D5).
//
// Degradations:
//   - A tool result's IsError is not sent: the Responses API has no error
//     field, so Output is sent as it is (0032-MADR D3).
//   - A tool's Strict is sent as strict (0032-MADR D2).
//   - Reasoning takes an effort. A Reasoning with only a Budget sends the
//     default effort, medium; the budget is not sent. It does so under
//     WithReasoning's EffortNone too, which it does not inherit (0099-MADR
//     F14).
//   - EffortNone is sent as none where the model's facts list it, else as
//     the lowest effort they list, with a WarningEffortDegraded; with no
//     facts it is sent as none, and a refusal learned. At none no summary
//     is asked for. A model whose facts say it does not reason is sent no
//     reasoning. EffortMinimal is sent as minimal, else the next effort
//     up (0098-MADR).
//   - The effort, max included, is sent by the model's facts and what it
//     refused (0062-MADR D2, D3): one the facts do not list, or the model
//     refused, steps to the nearest it takes, lower first, with a
//     WarningEffortDegraded naming what was sent; a model that takes no
//     effort (unsupported_parameter) is sent no reasoning.
//     A refusal of the effort sent, in a form 0062-PLAN Phase 1 recorded,
//     is remembered for the rest of the process, in memory only, and the
//     request is sent again, at most 7 times in all; the Response, or a
//     stream's done event, carries a WarningReasoningLearned whose Refused a
//     caller can keep, and pass back with WithReasoningRefusals on its next
//     start (0062-MADR D4 to D6).
//   - A ChatGPT session sends no output limit: the backend rejects
//     max_output_tokens (gate G-C, 2026-09-27), so MaxOutputTokens and
//     WithMaxTokens have no effect there. It always sends store false, so
//     WithStore has no effect there either.
//   - A plan session follows OpenAI's rules for plan usage (0043-MADR D5):
//     every request streams, Generate reading the stream; it sends store
//     false and no output limit, so WithStore, MaxOutputTokens and
//     WithMaxTokens have no effect there; and it sends no tool_search, which
//     OpenAI does not support there, so deferred tools are appended, with
//     WarningDeferralEmulated. A system message in Input is refused before
//     the network, matching llmprovider.ErrUnsupported: OpenAI rejects one
//     there, and system prompts go in Request.Instructions (0043-MADR A4).
//
// ListModels returns the curated listing. With an API key it probes each of
// the first catalog.MaxListed listed models with one short, billed
// generation (0038-MADR D4), unless
// llmprovider.WithModelProbes(false) says otherwise (0016-MADR A5); a ChatGPT
// session is never probed (MADR 0012 §1.6). A plan session lists the account's
// models from the "models" array of GET https://api.openai.com/v1/models,
// those with visibility "list", in the listing's order, and is never probed:
// each probe would spend the user's plan (0043-MADR D5).
//
// catalog.ListRaw returns the listing as OpenAI sends it: with an API key,
// GET https://api.openai.com/v1/models; with a ChatGPT session, the Codex
// backend's GET https://chatgpt.com/backend-api/codex/models?client_version=…;
// with a plan session, GET https://api.openai.com/v1/models and its "models"
// array; unsorted and unfiltered, each entry's slug as its id where the
// array is "models" (0041-MADR D9).
//
// OpenAI caches prompts on its own. Request.Cache sends the provider's
// session id (llmprovider.WithSessionID, else a random id fixed for the
// provider) as prompt_cache_key, which routes a conversation to one cache;
// CacheLong sends the same as CacheShort, since OpenAI offers no longer
// lifetime to ask for (0039-MADR D3). A ChatGPT session sends the key on
// every request, as Codex does; a plan session sends it as a key does.
//
// Deferred tools (Tool.Deferred) go out natively with a key from GPT-5.4 on,
// and in a ChatGPT session for every model (0040-MADR D3, A3), but never in
// a plan session (above): the Search tool as a client tool_search entry, and
// the deferred tools only in the
// tool_search_output that replays a search's result; that result's text is
// not sent. A load from any other result is appended to the tools. An earlier
// model, and a forced choice of the Search tool, which tool_choice cannot
// name there, append each loaded tool instead; with PreviousResponseID that
// form sends every deferred tool (D6). Each of these carries
// WarningDeferralEmulated (D7). A hosted tool_search (execution "server") in
// a reply is dropped.
//
// A refusal of a tool's schema, in the form OpenAI was recorded refusing
// with, is an *APIError of kind llmprovider.ErrToolSchemaRefused: HTTP 400,
// code invalid_function_parameters, whether the request went with an API
// key, a ChatGPT session or a plan session. Its Tool is the name in the
// message's function '<name>', when it is a tool the request's body held:
// one in its tools, the Search tool, or one a native deferral sent inside a
// tool_search_output item; param is not read.
// A failure inside a 200 body or a stream is not classified as the
// kind and keeps the kind it had, and a reply marked x-should-retry: true,
// or one that says the prompt is too long, keeps the kind those give it
// (0084-MADR D1 to D4, N4, N5).
//
// Model facts (0041-MADR D1, D2, A3). Each request reads what the caches
// already hold of its model: a caller's catalog.WithModelLayer, a listing
// that ListModels or catalog.List read, and the models.dev document given
// to New with catalog.WithMetadata (0093-MADR D2). A ChatGPT or plan
// session's request reads the listing catalog.List read for that session
// (0100-MADR FS6). A request never fetches, and never waits.
// The output limit is optional on this wire (0089-MADR D6, DL47, DL48): a
// request's own MaxOutputTokens is sent as given, and WithMaxTokens' value
// cut to the model's stated limit, never raised; otherwise none is sent,
// and the service's own default applies. The Response, and a stream's done
// event, carry the limit sent in OutputLimit.
// A refusal of a given limit is returned as it came: this wire reads no
// stated cap, so none is kept, and the error's APIError.Observed stays
// zero (0089-MADR DL68, DL84).
// A ChatGPT session and a plan session send no output limit, as before.
package openai

import (
	"cmp"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"iter"
	"log/slog"
	"net/http"
	"slices"
	"strings"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/auth"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/catalog"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/cacheref"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/chatgpt"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/listlimit"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/transport"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/wire"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/wire/deferral"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/wire/responses"
)

const (
	headerAuthorization = "Authorization"
	// headerSession carries the conversation id, as Codex sends it
	// (codex-api/src/requests/headers.rs:8).
	headerSession   = "session-id"
	headerResidency = "x-openai-internal-codex-residency"

	jsonKeyModel       = "model"
	jsonKeyInput       = "input"
	jsonKeyTools       = "tools"
	jsonKeyType        = "type"
	jsonKeyFunction    = "function"
	jsonKeyName        = "name"
	jsonKeyDescription = "description"
	jsonKeyParameters  = "parameters"
	jsonKeyToolChoice  = "tool_choice"

	// probeMaxOutputTokens is the output limit a listing probe sends: the
	// default of the old API's probe provider, kept so the probe's request
	// is unchanged (0015-MADR D1).
	probeMaxOutputTokens = 8192
	probePrompt          = "Respond with ONLY the word Hello"
)

// The OpenAI endpoints.
const (
	// PlatformBaseURL is the API-key endpoint.
	PlatformBaseURL = "https://api.openai.com/v1"
	// ChatGPTBaseURL is the ChatGPT subscription endpoint, the Codex backend.
	ChatGPTBaseURL = chatgpt.BaseURL
)

// ChatGPTUsageURL is the page where a user manages their ChatGPT plan's usage:
// what a "Manage usage" action opens when a plan session's limit is reached,
// an error matching llmprovider.ErrQuotaExhausted (0043-MADR D6). OpenAI's
// guidance names the action, not the URL; pi links this page.
const ChatGPTUsageURL = "https://chatgpt.com/settings/usage"

// storeOption is WithStore's value.
type storeOption bool

// WithStore sets whether an API key's responses are stored (MADR 0012 §6).
// Without it the service default applies, which keeps continuation working;
// callers under zero data retention pass false, after which a
// PreviousResponseID has nothing to chain from. A ChatGPT session and a plan
// session always send false.
func WithStore(store bool) llmprovider.Option {
	return llmprovider.ScopedOption(llmprovider.ProviderOpenAI, "openai.WithStore", storeOption(store))
}

type provider struct {
	src     llmprovider.TokenSource
	chatGPT bool
	// plan is a ChatGPT plan session: the platform's URL, with OpenAI's rules
	// for plan usage (0043-MADR D5).
	plan      bool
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
	// originator is the ChatGPT backend's originator: WithClientInfo's name,
	// else this module's (0079-MADR D1).
	originator string
	session    string
	logger     *slog.Logger
	probe      bool
	// cache is catalog.WithCache's, nil for the process's (0048-MADR D1).
	cache *cacheref.Value
	// refusals are WithReasoningRefusals' (0062-MADR D6).
	refusals []llmprovider.ReasoningRefusal
	// listing carries the caller's options, the session and the transport to
	// catalog's listing.
	listing []llmprovider.Option
	// limit is catalog.WithLimit's n, which cuts ListModels's static
	// fallback; zero is no limit (0038-MADR A3).
	limit int
	// listingBound is catalog.WithListingContext's function, else the 10 s
	// default: the bound of each session listing request (0105-MADR D2).
	listingBound transport.ListingContextFunc
}

// New builds the OpenAI provider. It needs a credential: WithAPIKey, or
// WithTokenSource. No credential, an empty key, and an option
// llmprovider.ResolveOptions refuses give an error matching
// llmprovider.ErrInvalidRequest; an OAuth session that is not OpenAI's, or
// another vendor's CLI session, one matching llmprovider.ErrUnsupported.
// A key that is empty once trimmed is an empty key (llmprovider.NewStaticToken).
func New(opts ...llmprovider.Option) (llmprovider.Provider, error) {
	st, err := llmprovider.ResolveOptions(llmprovider.ProviderOpenAI, opts)
	if err != nil {
		return nil, err
	}
	src := st.TokenSource()
	if src == nil {
		return nil, fmt.Errorf("%w: openai needs WithAPIKey or WithTokenSource", llmprovider.ErrInvalidRequest)
	}
	switch s := src.(type) {
	case *llmprovider.StaticToken:
		if s.Value == "" {
			return nil, fmt.Errorf("%w: openai api key is required", llmprovider.ErrInvalidRequest) // 0020-MADR F52
		}
	case *auth.OAuthSession:
		// R16: another provider's session is refused, so its token never
		// reaches OpenAI (0026-MADR F2).
		if owner := s.Owner(); owner != llmprovider.ProviderOpenAI {
			return nil, fmt.Errorf("%w: openai takes an API key, a ChatGPT sign-in or the Codex CLI's login, not a %q session (0026-MADR F2)",
				llmprovider.ErrUnsupported, owner)
		}
	case *auth.VendorCLISession:
		if s.Provider != llmprovider.ProviderOpenAI {
			return nil, fmt.Errorf("%w: openai takes an API key, a ChatGPT sign-in or the Codex CLI's login, not the %q CLI's login (0026-MADR F2)",
				llmprovider.ErrUnsupported, s.Provider)
		}
	}
	p := &provider{
		src:        src,
		chatGPT:    isChatGPTSession(src),
		plan:       chatgpt.IsPlanSession(src),
		model:      st.Model(),
		client:     st.HTTPClient(),
		maxTokens:  st.MaxTokens(),
		limitState: newLimitState(st),
		reasoning:  st.Reasoning(),
		userAgent:  st.UserAgent(),
		originator: st.ClientName(),
		logger:     st.Logger(),
		session:    st.SessionID(),
		probe:      st.ModelProbes(),
		cache:      cacheref.From(st.Values()),
		refusals:   st.ReasoningRefusals(),
		caps: llmprovider.Capabilities{
			Tools:            llmprovider.Supported,
			ForcedToolChoice: llmprovider.Supported,
			Reasoning:        llmprovider.Supported,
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
	p.baseURL = PlatformBaseURL
	if p.chatGPT {
		p.baseURL = ChatGPTBaseURL
		p.caps.Continuation = llmprovider.Unsupported
	}
	if p.plan {
		// "Omit previous_response_id over HTTP" (0043-MADR D5).
		p.caps.Continuation = llmprovider.Unsupported
	}
	if p.plan {
		// A ChatGPT session took images live; a plan session has had no live
		// test of its own (0061-MADR D5, Q11 (a), amendment "Q11's live
		// result").
		p.caps.Images = llmprovider.Unsupported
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
	p.listingBound = transport.ListingContextOf(st.Values())
	p.listing = append(append([]llmprovider.Option(nil), opts...),
		llmprovider.WithSessionID(p.session), llmprovider.WithHTTPClient(p.client), llmprovider.WithBaseURL(p.baseURL))
	return p, nil
}

func (p *provider) ID() llmprovider.ProviderID { return llmprovider.ProviderOpenAI }

func (p *provider) Capabilities() llmprovider.Capabilities { return p.caps }

// Generate sends req to the Responses API. A 401 from a session that can
// refresh is retried once with a new token.
// With an API key, when the SDK left the output limit out, it is read over
// the stream and returned whole (0088-MADR ST88); a ChatGPT session's
// request is streamed always, and read as it was.
func (p *provider) Generate(ctx context.Context, req *llmprovider.Request) (*llmprovider.Response, error) {
	if err := p.check(ctx, req); err != nil {
		return nil, err
	}
	if !p.chatGPT && !p.plan && wire.OverStream(req, p.maxGiven) {
		return wire.Collect(string(llmprovider.ProviderOpenAI), p.Stream(ctx, req))
	}
	// The tools the body holds, once, for the encoder and for naming a refused
	// one (0084-MADR D4).
	tools, held := p.tools(req)
	// A 401 renews an InvalidatingSource's token and sends once more
	// (0020-MADR F2); a refusal of the effort sent is learned, and the
	// request built again (0062-MADR D5).
	effort, limit := p.learner(req), p.limitRetry(req, false)
	resp, err := wire.Send(ctx, string(llmprovider.ProviderOpenAI), p.src,
		func(token llmprovider.Token) wire.Call { return p.call(ctx, req, token, false, effort, tools, limit) }, p.decode(req),
		wire.Retries(limit.Check, effort.Check))
	// The limit sent, and a cap learned, are reported: on the response, or on
	// the error that ends the call (0089-MADR D5, D7, DL78).
	err = limit.Finish(resp, err, p.observe(req, false))
	// A refusal of a tool's schema names the tool it refused, when the body
	// held it (0084-MADR D2, D4).
	return resp, wire.NameRefusedTool(err, held)
}

// tools is the tools req's body sends, in order, and what the body holds of
// the caller's tools (0084-MADR D4): those, and the definitions a native
// deferral sends inside the tool_search_output items of its input.
func (p *provider) tools(req *llmprovider.Request) ([]llmprovider.Tool, wire.Held) {
	form, _ := p.deferForm(req)
	tools := deferral.Tools(req, form)
	held := wire.Held{Listed: deferral.Listed(tools, form)}
	if form == deferral.ResponsesNative {
		held.Inside = responses.SearchLoaded(req.Input, req)
	}
	return tools, held
}

// Stream streams req from the Responses API as it is generated (0031-MADR
// D1): the request asks for an event stream, a ChatGPT session's as always,
// and each event is yielded as it arrives. A 401 before the first event
// renews a session's token and sends once more.
func (p *provider) Stream(ctx context.Context, req *llmprovider.Request) iter.Seq2[llmprovider.Event, error] {
	if err := p.check(ctx, req); err != nil {
		return func(yield func(llmprovider.Event, error) bool) { yield(llmprovider.Event{}, err) }
	}
	_, decoder := p.deferForm(req)
	return func(yield func(llmprovider.Event, error) bool) {
		// Each range is its own request, with its own effort learner and its
		// own list of the tools the body holds (0084-MADR D4).
		effort, limit := p.learner(req), p.limitRetry(req, true)
		tools, held := p.tools(req)
		stream := wire.StreamEventsRetry(ctx, string(llmprovider.ProviderOpenAI), p.src,
			func(token llmprovider.Token) wire.Call { return p.call(ctx, req, token, true, effort, tools, limit) },
			decoder.Events, wire.Retries(limit.Check, effort.Check))
		stream = limit.FinishStream(stream, p.observe(req, true))
		for ev, err := range wire.NameRefusedStream(stream, held) {
			if !yield(ev, err) {
				return
			}
		}
	}
}

// learner is req's effort, learned from the model's refusals of it
// (0062-MADR D2 to D6).
func (p *provider) learner(req *llmprovider.Request) *wire.Learner {
	return wire.NewLearner(p.cache.LearnedThinking(), string(llmprovider.ProviderOpenAI), p.baseURL,
		cmp.Or(req.Model, p.model), p.refusals, responses.MatchRefusal)
}

// check refuses, before the network, what the capabilities refuse, a system
// message in a plan session's input, which OpenAI rejects there (system
// prompts go in Request.Instructions; 0043-MADR A4), and a request marked
// llmprovider.WithBackground on a plan session whose user has not granted the
// background-use consent (0075-MADR D5).
func (p *provider) check(ctx context.Context, req *llmprovider.Request) error {
	if err := p.caps.Check(req); err != nil {
		return err
	}
	if err := p.checkBackground(ctx); err != nil {
		return err
	}
	if p.plan && slices.ContainsFunc(req.Input, func(item llmprovider.Item) bool {
		message, ok := item.(llmprovider.MessageItem)
		return ok && message.Role == llmprovider.RoleSystem
	}) {
		return fmt.Errorf("%w: openai: a ChatGPT plan session takes no system message in Input; "+
			"put it in Request.Instructions (0043-MADR A4)", llmprovider.ErrUnsupported)
	}
	return nil
}

// checkBackground refuses a marked request on a plan session unless the
// answer the session's store holds, else the session's own, is granted. A
// read that fails is refused as not granted: the terms ask for express
// consent, and an answer that cannot be read is not one (0075-MADR D5).
func (p *provider) checkBackground(ctx context.Context) error {
	if !p.plan || !llmprovider.IsBackground(ctx) {
		return nil
	}
	session, ok := p.src.(*auth.OAuthSession)
	if !ok {
		return nil
	}
	granted, _, err := session.StoredConsent(ctx, ConsentBackgroundUse)
	if err != nil {
		return fmt.Errorf("%w: openai: a background request on a ChatGPT plan session needs the consent %s, "+
			"and its answer could not be read: %w", llmprovider.ErrNotPermitted, ConsentBackgroundUse, err)
	}
	if !granted {
		return fmt.Errorf("%w: openai: a background request on a ChatGPT plan session needs the consent %s, "+
			"which the user has not granted (0075-MADR D5)", llmprovider.ErrNotPermitted, ConsentBackgroundUse)
	}
	return nil
}

// facts is what the caches know of req's model, read for each request and
// never waited for (0041-MADR D1). The request's own token finds the cached
// listing, so the token source is not asked again: a key's under its token,
// and a ChatGPT or plan session's under the session's key, so a session's
// request reads its listing's facts (0100-MADR FS6 to FS8).
func (p *provider) facts(ctx context.Context, req *llmprovider.Request, token llmprovider.Token) catalog.ModelInfo {
	credential := llmprovider.WithAPIKey(token.Value)
	if p.chatGPT || p.plan {
		credential = chatgpt.WithRequestSession(p.src, token)
	}
	info, _ := catalog.CachedFacts(ctx, llmprovider.ProviderOpenAI, cmp.Or(req.Model, p.model),
		slices.Concat(p.listing, []llmprovider.Option{credential})...)
	return info
}

// deferForm is req's deferred-tool form, and the decoder its reply needs: a
// ChatGPT session takes the native form for every model, a key from GPT-5.4
// on, and the native form's decoder names the Search tool (0040-MADR D1, D3).
// A plan session appends: OpenAI lists tool_search as unsupported there
// (0043-MADR D5). The decoder writes to p's logger (0092-MADR ST20).
func (p *provider) deferForm(req *llmprovider.Request) (deferral.Form, responses.Decoder) {
	if p.plan {
		return deferral.Append, responses.Decoder{Logger: p.logger}
	}
	model := req.Model
	if model == "" {
		model = p.model
	}
	route := deferral.Responses
	if p.chatGPT {
		route = deferral.ChatGPT
	}
	form := deferral.ForRequest(route, model, req)
	decoder := responses.Decoder{Logger: p.logger}
	if form == deferral.ResponsesNative {
		decoder.Search = deferral.SearchName(req.Tools)
	}
	return form, decoder
}

// body is the Responses request for req.
// includeEncryptedReasoning asks a stateless Responses request for its
// reasoning, encrypted, so the next turn can replay it.
const includeEncryptedReasoning = "reasoning.encrypted_content"

func (p *provider) body(req *llmprovider.Request, facts catalog.ModelInfo, learner *wire.Learner,
	tools []llmprovider.Tool, outLimit llmprovider.SentLimit) (map[string]any, []llmprovider.Warning) {
	model := req.Model
	if model == "" {
		model = p.model
	}
	form, _ := p.deferForm(req)
	input := responses.Input(req.Input)
	if form == deferral.ResponsesNative {
		input = responses.InputLoading(req.Input, req)
	}
	body := map[string]any{
		jsonKeyModel: model,
		jsonKeyInput: input,
	}
	if req.Instructions != "" {
		body["instructions"] = req.Instructions
	}
	if p.chatGPT {
		// The ChatGPT backend takes only Codex's shape: it rejects a
		// non-streaming request, a missing store:false and max_output_tokens
		// (gate G-C, 2026-09-27; codex core/src/client.rs:1007-1008).
		body["stream"] = true
		body["store"] = false
		body["include"] = []string{includeEncryptedReasoning}
		body["prompt_cache_key"] = p.session
	} else if p.plan {
		// OpenAI's rules for plan usage: stream, store false, and no
		// max_output_tokens, which it says to omit though M5 measured it
		// accepted (0043-MADR D5). Stateless, so reasoning comes back
		// encrypted, as with WithStore(false); the cache key goes as a key's.
		body["stream"] = true
		body["store"] = false
		body["include"] = []string{includeEncryptedReasoning}
		wire.AddPromptCacheKey(body, req.Cache, p.session)
	} else {
		if outLimit.Sent {
			// The output limit chosen (0089-MADR D6): none unless the caller
			// gives one.
			body["max_output_tokens"] = outLimit.Tokens
		}
		if p.store != nil {
			body["store"] = *p.store
			if !*p.store {
				// Stateless, so reasoning comes back encrypted to be replayed,
				// as Codex asks on every request (0021-MADR D4).
				body["include"] = []string{includeEncryptedReasoning}
			}
		}
		// The ChatGPT backend sends the key always, above (0039-MADR D3).
		wire.AddPromptCacheKey(body, req.Cache, p.session)
	}
	if form == deferral.ResponsesNative {
		wire.AddResponsesToolsNative(body, tools, req.ToolChoice)
	} else {
		wire.AddResponsesTools(body, tools, req.ToolChoice)
	}
	want, _ := p.effort(req)
	// The effort by D3's ladder, over the model's refusals and facts; none
	// left out leaves out reasoning (0062-MADR D2, D3). A request for none on
	// a model whose facts say it does not reason sends nothing (0098-MADR
	// rule 5).
	want = wire.Off(want, facts.Has(catalog.FieldReasoning) && !facts.Reasoning.Supported)
	effort, warnings := learner.Effort(want, facts.Reasoning.Efforts, facts.Has(catalog.FieldReasoningEfforts))
	if effort != "" {
		reasoning := map[string]any{"effort": effort}
		if effort != llmprovider.EffortNone {
			// The summary makes reasoning items carry text (0020-MADR F24);
			// at none there is no reasoning to summarise (0098-MADR EN18).
			reasoning["summary"] = "auto"
		}
		body["reasoning"] = reasoning
	}
	if req.PreviousResponseID != "" {
		body["previous_response_id"] = req.PreviousResponseID
	}
	return body, warnings
}

// effort is the reasoning effort to send, and false for none: the request's
// Reasoning, else WithReasoning's, with medium when neither names an effort.
func (p *provider) effort(req *llmprovider.Request) (llmprovider.Effort, bool) {
	r := req.Reasoning
	if r == nil {
		r = p.reasoning
	}
	if r == nil {
		return "", false
	}
	switch {
	case r.Effort != "":
		return r.Effort, true
	case p.reasoning != nil && p.reasoning.Effort != "" && !wire.BudgetOverridesOff(req.Reasoning, p.reasoning):
		// A budget-only request does not inherit WithReasoning's EffortNone
		// (0098-MADR EN5; 0099-MADR F14).
		return p.reasoning.Effort, true
	default:
		return llmprovider.EffortMedium, true
	}
}

// decode is req's reply decoder. A ChatGPT session's reply, and a plan
// session's, is an event stream, bounded per event rather than as a whole.
func (p *provider) decode(req *llmprovider.Request) func(io.Reader) (*llmprovider.Response, error) {
	// A failed reply is classified by OpenAI's vocabulary, as the stream's
	// is (0026-MADR F28).
	_, decoder := p.deferForm(req)
	if p.chatGPT || p.plan {
		return func(r io.Reader) (*llmprovider.Response, error) {
			return decoder.ReadStream(string(llmprovider.ProviderOpenAI), r)
		}
	}
	return decoder.DecodeFor(string(llmprovider.ProviderOpenAI))
}

// call is the Responses request for req, asking for an event stream when
// stream is set; a ChatGPT session's and a plan session's always do. Only a
// ChatGPT session sends the Codex backend's headers. effort chooses the
// effort, and tools are those p.tools gave for the request.
func (p *provider) call(ctx context.Context, req *llmprovider.Request, token llmprovider.Token, stream bool,
	effort *wire.Learner, tools []llmprovider.Tool, limit *wire.LimitRetry) wire.Call {
	facts := p.facts(ctx, req, token)
	// The output limit, none unless the caller gives one, and none on the
	// ChatGPT routes (0089-MADR D6, DL45).
	outLimit := p.chooseLimit(ctx, req, token, stream, limit)
	body, warnings := p.body(req, facts, effort, tools, outLimit)
	if stream {
		body["stream"] = true
	}
	streamed := stream || p.chatGPT || p.plan
	form, _ := p.deferForm(req)
	return wire.Call{
		Provider: string(llmprovider.ProviderOpenAI),
		Client:   p.client,
		Logger:   p.logger,
		URL:      p.baseURL + "/responses",
		Body:     body,
		Stream:   streamed,
		// Deferred tools appended, before GPT-5.4 or for a non-search load
		// (0040-MADR D7); an effort sent lower, and a refusal learned
		// (0062-MADR D3, D6).
		Warnings: append(deferral.Warnings(form, req, cmp.Or(req.Model, p.model)), warnings...),
		// A model whose facts take no image is refused before the network
		// (0061-MADR D5).
		Refusal: wire.RefuseImages(cmp.Or(req.Model, p.model), req.Input, facts.Has(catalog.FieldInput),
			slices.Contains(facts.Input, catalog.ModalityImage)),
		Prepare: func(r *http.Request, token llmprovider.Token) {
			r.Header.Set("User-Agent", p.userAgent)
			token.Apply(r, headerAuthorization, "Bearer")
			if streamed {
				r.Header.Set("Accept", "text/event-stream")
			}
			if p.chatGPT {
				r.Header.Set(headerSession, p.session)
				setChatGPTHeaders(r, p.src, p.originator)
				if residency := residency(token.Value); residency != "" {
					r.Header.Set(headerResidency, residency)
				}
			}
		},
	}
}

// ListModels returns the curated chat models this credential can use, never
// the raw /v1/models dump. An API key's models are probed unless
// WithModelProbes(false); a ChatGPT session's are not (MADR 0012 §1.6), nor
// a plan session's (0043-MADR D5).
func (p *provider) ListModels(ctx context.Context) ([]string, error) {
	// A plan session lists its account's catalog, with no static fallback,
	// since those models may not be on the plan, and no probe, which the
	// plan would pay for. A 401 renews the token and lists once more.
	if p.plan {
		return wire.Reauth(ctx, string(llmprovider.ProviderOpenAI), p.src, func(token llmprovider.Token) ([]string, error) {
			models, err := p.listPlan(ctx, token)
			return listlimit.Cut(models, p.limit), err
		})
	}
	// A ChatGPT session lists from the Codex backend, with no static catalog
	// (MADR 0008 D11), and its subscription meters every call: no generation
	// probe (MADR 0012 §1.6). A 401 renews the session's token and lists
	// once more, as Generate does (0020-MADR F2, F38).
	if p.chatGPT {
		return wire.Reauth(ctx, string(llmprovider.ProviderOpenAI), p.src, func(token llmprovider.Token) ([]string, error) {
			models, err := p.listChatGPT(ctx, token)
			return listlimit.Cut(models, p.limit), err
		})
	}
	cat, err := catalog.List(ctx, llmprovider.ProviderOpenAI, p.src, p.listing...)
	listed := cat.Recommended
	if err != nil || len(listed) == 0 {
		listed = listlimit.Cut(catalog.Static(llmprovider.ProviderOpenAI), p.limit)
	}
	if !p.probe {
		return listed, nil
	}
	healthy := wire.ProbeHealth(ctx, p.cache.ProbeStore(), llmprovider.ProviderOpenAI, p.baseURL, "", p.src, listed, catalog.MaxListed, func(ctx context.Context, model string) (string, error) {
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

// residency reads chatgpt_compute_residency from the access token for the
// residency header. Its source is OpenCode's Codex plugin
// (plugin/openai/codex.ts:83, :426), not Codex (MADR 0012 §4.4).
func residency(accessToken string) string {
	parts := strings.Split(accessToken, ".")
	if len(parts) != 3 {
		return ""
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return ""
	}
	var claims struct {
		Residency *string `json:"chatgpt_compute_residency"`
		Auth      struct {
			Residency *string `json:"chatgpt_compute_residency"`
		} `json:"https://api.openai.com/auth"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return ""
	}
	value := claims.Auth.Residency
	if value == nil {
		value = claims.Residency
	}
	if value == nil || *value == "" || *value == "no_constraint" {
		return ""
	}
	return *value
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
