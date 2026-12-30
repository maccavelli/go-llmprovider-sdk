# go-llmprovider-sdk

A Go library for calling LLM providers and authenticating to them: API keys,
subscription OAuth (browser and device-code login, refresh, revocation),
OpenAI's Sign in with ChatGPT for agents, a token store, model discovery, and
an interactive configuration wizard. It
depends on the standard library, `golang.org/x/term` and this repository's
own `authcontract` module only, and ships no binary.

Module: `github.com/maccavelli/go-llmprovider-sdk`

**Documentation:** [docs/](docs/README.md)

## Install

```bash
go get github.com/maccavelli/go-llmprovider-sdk
```

It requires Go 1.27.5.

## Packages

| Package | For |
| :--- | :--- |
| `llmprovider` | the contract: `Provider`, `Request`, `Response`, items, options, errors, `Registry`, `WithRetry`, `WithRetryNotify` and `WithStreamRetry`, `Stream`, `TokenSource` |
| `llmprovider/providers` | `Default()`, a registry of every built-in provider, and `New(id, opts...)` |
| `llmprovider/providers/<id>` | one built-in provider each: `openai`, `claude`, `gemini`, `grok`, `opencode`, `kilo`, `huggingface`, `together`, `ollama` |
| `llmprovider/auth` | OAuth sessions, browser and device-code logins, vendor CLI sessions, token stores |
| `llmprovider/x/signin` | experimental: one handle for a sign-in (`Start`, `Options`, `SignIn`, and the `Credential` it yields), `Methods` and `ErrorKindOf` |
| `llmprovider/catalog` | model listing, model facts, the menu, static catalogs, ranking and search |
| `llmprovider/llmtest` | the conformance suite for a provider, and `Fake` for tests |
| `wizard` | `ConfigureLLM`, the interactive configuration flow |

[docs/architecture.md](docs/architecture.md) describes how they fit
together.

## Quick start

```go
p, err := providers.New(llmprovider.ProviderClaude,
    llmprovider.WithAPIKey(os.Getenv("ANTHROPIC_API_KEY")),
    llmprovider.WithModel("claude-sonnet-5"))
if err != nil {
    return err
}
p = llmprovider.WithRetry(p, llmprovider.RetryPolicy{MaxAttempts: 3})
text, err := llmprovider.GenerateText(ctx, p, &llmprovider.Request{
    Input: []llmprovider.Item{llmprovider.MessageItem{Text: "Say hello in one word."}},
})
if errors.Is(err, llmprovider.ErrRateLimited) {
    return fmt.Errorf("try later: %w", err)
}
```

An environment variable that is unset or blank gives an empty key:
`WithAPIKey` treats a key that is empty once trimmed as no key, and Claude
refuses it at `New` with an error matching `ErrInvalidRequest`.

## LLM providers

Every provider implements one contract: `ID`, `Capabilities` and
`Generate(ctx, *Request)`. Tools, reasoning and continuation are fields of
`Request`. The sealed `Item` types (`MessageItem`, `FunctionCallItem`,
`FunctionCallOutputItem`, `ReasoningItem`) let callers switch on types
instead of parsing vendor JSON. `GenerateText` and `GenerateToolCall` are
functions over any provider, and `Stream` streams from every one.

- **Ids:** `openai`, `claude`, `gemini`, `grok`, `opencode-zen`,
  `opencode-go`, `huggingface`, `kilo`, `together` and `ollama`. Build one
  with `providers.New(id, opts...)`, or with its package's own `New`.
- **Credentials** are a `TokenSource`: `WithAPIKey(key)`, or
  `WithTokenSource` for an `auth.OAuthSession`, a vendor CLI login or a
  `CommandToken`. `WithAPIKey` and `NewStaticToken` store a key that is
  empty once trimmed as `""`, which each provider treats as it treats an
  empty key (below), and any other key as given, padding included; a
  `StaticToken` built as a struct literal is not changed.
  - A ChatGPT session uses `chatgpt.com/backend-api/codex`, never the
    API-key endpoint at `api.openai.com`.
  - A ChatGPT plan session, from `auth.LoginChatGPTPlan`, uses
    `api.openai.com/v1`, billed to the user's ChatGPT plan (see below).
  - A Grok session and a Grok key both use `api.x.ai/v1`.
  - Claude and Gemini take an API key only. Claude's is read from
    `ANTHROPIC_API_KEY`, when the caller asks for the environment. A
    Claude key that is not scoped to a workspace must name one on every
    request: pass `claude.WithWorkspace(id)`, which its listing and
    probes use too, or `catalog.WithClaudeWorkspace(id)` to a listing
    alone. The ID is in Anthropic's Console, under Settings, Workspaces.
    The wizard asks for it when the key needs one, and returns it in
    `Result.Workspace`.
  - Claude, Gemini, Grok, Hugging Face, OpenAI and Together refuse an empty
    key, or one that is empty once trimmed, at `New`, with an error matching
    `ErrInvalidRequest`.
  - Ollama needs no key, and a Chat Completions server sends none when it is
    given none. Kilo and OpenCode accept none: they then send the
    service's anonymous or public token, which free models answer and paid
    ones refuse with a typed error. The wizard still asks for a key for them
    and takes no empty one; to use them anonymously, build the provider
    without the wizard's key step.
- **Errors.** A failed response is an `*APIError`, carrying the service's
  code and message (redacted, at most 512 bytes). Test it by kind with
  `errors.Is`:
  - `ErrRateLimited`, with `ErrQuotaExhausted` beneath it;
  - `ErrAuthFailure` and `ErrNotPermitted`;
  - `ErrInvalidRequest`, with `ErrContextOverflow`, `ErrIncomplete`,
    `ErrToolSchemaRefused`, `ErrWorkspaceRequired` and `ErrWorkspaceNotFound`
    beneath it;
  - `ErrProviderUnavailable` and `ErrUnsupported`.

  A service's refusal of a tool's schema is `ErrToolSchemaRefused`, so a
  host can send the same conversation without that tool; `APIError.Tool`
  names it when the service named exactly one tool the request sent, and is
  empty otherwise. It is read by service and marker, from an HTTP error
  reply, on Grok, OpenAI (its API key and its sessions), Claude, Gemini,
  and OpenCode (Zen's Responses and Google routes were recorded). A refusal in
  any other form stays `ErrInvalidRequest`, and the SDK never rewrites,
  drops or resends a tool.

  An answer the output limit cut is reported one way on every wire: a
  response whose `FinishReason` is `FinishLength`, with its text and its
  whole tool calls; a call the limit cut is dropped and named in a
  `Warning` of kind `WarningToolCallCut`. A cut answer with nothing usable,
  only reasoning or only a cut call, is `ErrEmptyAnswer`, beneath
  `ErrIncomplete`, with the service's reason (`length`, `max_output_tokens`
  on the Responses wire, `incomplete` on Gemini's) in `APIError.Reason`
  (0088-MADR ST75 to ST81). A last call with no arguments, `{}`, is taken
  as the cut one only where a call's arguments stream in pieces (Messages,
  Responses and Chat Completions); on generateContent and a Gemini
  Interaction, whose calls arrive whole, it is returned as a call that
  takes none, except on an Interaction's stream when no non-empty piece
  of its arguments arrived (0088-MADR ST107, ST110, OQ21). On a
  `chatcompat` provider built with `chatcompat.WithResponses()`, which sends
  `Generate` and `Stream` to the server's `/responses`, a reply the server
  finishes as completed is reported cut too when its `output_tokens`
  reached the limit sent, as Ollama's `/v1/responses` hides a cut
  (0091-MADR ST55); a refusal there still finishes `content_filter`, any
  call announced and never delivered named in a `WarningToolCallCut`
  (ST70, ST74). An empty answer is `ErrEmptyAnswer` too, with
  the service's reason, such as a refusal's `content_filter`. A Responses
  answer incomplete for another reason, such as a content filter, is
  `ErrIncomplete` with that reason.
  `WithRetry(p, RetryPolicy{…})` retries only what can succeed later,
  honouring `Retry-After` with a little jitter, and keeps `p`'s
  `ListModels`. A reply lost while it was being read, which may have been
  billed, is retried once at most. A wait longer than the context's deadline
  is not begun: the error is returned at once, so the caller can
  reschedule. After a 401, an OAuth session refreshes and a
  `CommandToken` reruns its command, and the request is sent once more.
  `WithRetryNotify(p, policy, notify)` retries the same, and calls `notify`
  before each wait with a `RetryNotice`: the attempt, the wait, whether the
  service asked for it, and the error. Use it to tell your user "rate
  limited, retrying in 4 s"; `notify` must not block. Both buffer a
  stream, so that it can be retried whole. A `Generate` that names no
  output limit is read over the service's stream, and is retried only
  until its first event. `WithStreamRetry(p, policy,
  notify)` streams text as it arrives instead: it retries a failure before
  the first event as they do, and after it ends the stream with the error,
  unretried, so the caller drops the turn.
- **Transport.** The default client connects within 30 seconds and waits
  up to 300 seconds for response headers. It has no total timeout: a reply
  may take as long as it keeps sending, and is given up after 300 seconds
  with no data, as the ChatGPT client does. Set a context deadline for
  less. It honours
  `HTTP_PROXY`, `HTTPS_PROXY` and `NO_PROXY`. Every request sends
  `User-Agent: <name>/<version> (<os>; <arch>) go-llmprovider-sdk/<version>`.
  `WithClientInfo(name, version)` names the application: it leads the
  User-Agent, it is the `originator` of the ChatGPT backend (a ChatGPT
  plan session sends none), and the OpenAI and Grok providers, and
  `catalog`'s listings and lookups, give it to the OAuth session they use,
  so that the session's refresh and revocation name the application
  ([0079-MADR](docs/decisions/0079-MADR-name-the-app-on-refresh-revocation-and-the-chatgpt-originator.md)).
  `WithSessionID(id)` sets the conversation id that OpenCode
  (`x-opencode-session`) and Kilo (`X-KiloCode-TaskId`) receive.
- **Adding request headers.** Wrap the default client's transport, so the
  bounds above stay, and give the client to `WithHTTPClient`; a value the
  headers need per request, such as its model, goes in the request's
  context:

  ```go
  c := llmprovider.NewHTTPClient()
  c.Transport = headerTransport{base: c.Transport} // your RoundTripper
  p, err := providers.New(id, llmprovider.WithHTTPClient(c))
  // the wizard takes the same client as Options.HTTPClient
  ```

- **Prompt caching.** `Request.Cache` (`llmprovider.CacheShort`, or
  `CacheLong` for Anthropic's one-hour lifetime) asks the service to cache
  the prompt. Claude gets Anthropic's `cache_control` markers, OpenAI, xAI
  and Together a `prompt_cache_key`, and Kilo's Claude models the top-level
  marker. Without it, a request is sent as before. `Usage` reports the
  reads and writes.
- **Deferred tools.** A `Tool` with `Deferred` stays out of the model's
  context until the caller's search (the tool with `Search`) finds it, and
  a `ToolLoadItem` after that result loads it. Claude 4.5 and later,
  directly or through OpenCode, get Anthropic's `defer_loading` and
  `tool_reference`. OpenAI from GPT-5.4, and every ChatGPT session model,
  get a client `tool_search`. Grok runs them through one fixed `use_tool`
  wrapper. Every other wire appends each tool as it is loaded. A response
  that did not use the service's own form carries
  `WarningDeferralEmulated`.
- **No ambient state.** The library reads no environment variable by
  itself. Pass `auth.GrokFlowFromEnv()` or
  `llmprovider.ModelProbesFromEnv()` to opt in, or pass your own reader to
  `chatcompat.DiscoveryEndpointsFromEnv`, and give logging a logger
  with `WithLogger`. `auth.GrokFlowFromEnv()`'s client id and issuer take
  effect only on your own `auth.OAuthFlowOptions`, given to
  `auth.LoginBrowserOAuth` or `auth.StartDeviceOAuth`: the wizard sets no
  OAuth client id or issuer on a sign-in.
- **Listing.** `catalog.List(ctx, id, src, opts...)` lists a provider's
  models within 10 seconds (or the context `catalog.WithListingContext`'s
  function makes), curated against its static catalog, and
  `catalog.Search` matches a query against them. A provider's own
  `ListModels` returns its listing. An OpenAI ChatGPT or plan session lists
  its own account's models, with no static catalog. A session that lists
  nothing gets a live, empty listing with a nil `Catalog.Err`. A reply that
  cannot be used gets an empty listing with an `Err` matching
  `ErrIncomplete`. Any other failure gets an empty listing with its `Err`,
  or, after a timeout, a 5xx, a rate limit or a network error, the last good
  listing. A session's listing is cached by its kind and ChatGPT account,
  else its token, so a token refresh keeps it. The listing is the full
  curated catalog,
  every known model that works, ranked, with the best six first.
  `catalog.WithLimit(catalog.MaxListed)`, or `wizard.Options.ModelLimit`,
  keeps it to those six. By default OpenAI (API key), Claude, Gemini, Grok
  and Ollama send one billed generation to each of the first six and drop
  those that do not answer; `WithModelProbes(false)` turns that off.
- **Model facts and the menu.** What a request leaves to the provider, the
  model's facts decide: its thinking shape and budget bounds, the efforts
  or levels it takes, and an output limit that cuts the default. The facts
  are the caller's `catalog.WithModelLayer`, then the provider's listing,
  then the models.dev document handed to the provider's `New` (see "Model
  metadata" below), and a request reads only that document and what is
  already cached.
  Without them the request decides: its effort is sent as asked, and a
  `Budget` asks for a fixed budget. A model's refusal of an effort or a
  thinking shape outranks both: it is remembered for the process, the
  request is sent again at the nearest setting the model takes, and the
  response carries a `WarningReasoningLearned`, which
  `WithReasoningRefusals` passes back on the next start.
  `llmprovider.ProbeReasoning` finds a model's refusals before use, with one
  billed generation.
  No `Reasoning`, with no `WithReasoning`, sends no reasoning setting, so
  the service's default applies, which is not off on every model (GPT-5.6
  reasons at `medium`).
  `EffortNone` asks for the model's lowest setting: `none` where its facts
  list it, else the lowest effort they list, with a
  `WarningEffortDegraded`. Where a wire has no `none`, each provider's
  package doc says what it sends; the Messages wire sends no thinking
  unless the facts say the model cannot be off. Kilo's `reasoning` route
  and Together send nothing for `EffortNone`, and Grok sends nothing when
  the facts list no efforts, so the service's default applies there.
  `EffortMinimal` asks for
  `minimal`, else the next effort up
  ([0098-MADR](docs/decisions/0098-MADR-send-none-and-minimal-reasoning-efforts.md)).
  On Claude and OpenCode's messages route, a request's `Reasoning` that
  names a `Budget` and no `Effort` does not inherit `WithReasoning`'s
  `EffortNone`: thinking is sent, with the budget on a budget shape
  (0098-MADR EN5). OpenCode's other routes do not inherit it either, as its
  package doc says. On every other provider, whose wire sends no budget, such
  a request sends what it would with no `WithReasoning`: each wire's own
  default for a request that names no effort, as its package doc says
  (0099-MADR F14).
  - A `Catalog`'s `Menu` holds every usable model with its facts, its rank
    and its caveats: deprecated, no tools, no text output, expiring, or
    failing at request. A caveat sinks a model and never removes it.
    `Recommended` is the band, then the other models without a caveat,
    newest first.
  - `catalog.ProfileAgent` suits long sessions with prompt caching: it
    orders `ProfileCapable`'s six by the price of a cached turn.
    `catalog.WithWorkload`, or `catalog.ObservedWorkload` over your own
    responses' `Usage`, sets the shares that price uses.
  - After a transient failure (a timeout, a 5xx, a rate limit or a network
    error), a listing read in the last 24 hours is served again, with
    `Source` `ListStale`, its `FetchedAt`, and the error in `Err`. An
    authentication failure never serves it, and Ollama, which lists every
    time, returns its error. `catalog.WithLastGood` hands in a listing kept
    from an earlier run.
  - `catalog.ListRaw` returns a provider's listing exactly as it was sent,
    every page and every entry, with none of the SDK's curation.
- **Output limits.** `catalog.LookupLimits` reads every source of a
  model's output limit, window and input limit, and returns each source's
  value and time, the chosen value, and whether the model's wire requires
  an output limit; `catalog.CachedLimits` is the same without a fetch, as
  a request reads it. A request's own `MaxOutputTokens` is sent as given,
  and `WithMaxTokens` is cut to the model's stated limit. With neither,
  Claude and OpenCode's messages route, whose wire requires a limit, send
  the model's stated output limit (else the smallest of the route's current
  models, else the request is refused with a message saying how to state
  it), Kilo, Together, Hugging Face and OpenCode's chat route send the
  model's stated output limit when one is stated (Hugging Face only once
  its cached listing states a live provider's window to hold it to;
  measured on Together, Hugging Face and OpenCode Zen's chat route, while
  OpenCode Go's chat route was not measured), and
  every other wire sends none, so the service's default applies; the
  ChatGPT routes never send
  one. A limit the SDK chose is held to the room the model's stated window
  (else its stated input limit) leaves the request's input, estimated from
  its content (3.5 characters a token, an image 4,800 characters, 4,096
  spare). A `Generate` that names no limit is read over the service's stream
  and returned whole. `Response.OutputLimit` says what was sent and why. A
  refusal that states the service's cap is resent once at it, and the cap
  is kept for the process and reported in a `WarningLimitLearned`, which
  `WithLimitObservations` passes back on the next start; a call that fails
  after a cap was kept, a caller's own limit refused among them, reports it
  as its `*APIError`'s `Observed` instead, and `WithRetry` carries a retried
  attempt's to the final result; `WithoutLimitLearning` keeps and reports
  nothing.
- **Ranking.** The recommended models of every provider but Ollama are
  ranked by use case, from each model's facts. The default profile,
  `catalog.ProfileUtility`, suits short, frequent tasks such as commit
  messages. It ranks recent, paid, reasoning-capable models first, at most
  two per vendor or model family (the `gpt-*` families count as one), and
  leaves out those its catalog marks as non-reasoning, free, expiring or
  preview. When fewer than six qualify, the list is filled from the curated
  order, which can add such a model, but never one a request would fail on:
  the `-contributor` models, and on OpenCode Go the region-gated DeepSeek
  ones. Kilo's `kilo-auto/*` tiers are never added under it either. A search
  still finds all of these.
  `catalog.WithProfile(catalog.ProfileCapable)`, or `wizard.Options.Profile`,
  ranks the strongest first instead. Kilo ranks from its own listing. The
  others rank by the models.dev document the call hands in with
  `catalog.WithMetadata`; with none, the four gateways keep the curated
  order, and OpenAI, Claude, Gemini and Grok the name rules. When every
  model in a listing has a caveat, the recommendations are empty and the
  wizard asks for a search; a blank search then offers the saved model, if
  any, or a typed id, never the same prompt again. Search still covers
  every usable model. For commit-message-sized work, ask for the
  profile's effort and retry:

  ```go
  req.Reasoning = &llmprovider.Reasoning{
      Effort: llmprovider.Effort(catalog.ProfileUtility.ReasoningEffort()),
  }
  p = llmprovider.WithRetry(p, llmprovider.RetryPolicy{})
  ```

## Model metadata

The SDK fetches and caches no model metadata, and takes the caller's document
([0093-MADR](docs/decisions/0093-MADR-take-model-metadata-from-the-caller.md)).
Its only embedded models.dev data is OpenCode's route table, used when no
document is handed in (see `NOTICE`). Your
program downloads a models.dev document, such as
`https://models.dev/api.json`, keeps it as long as it likes, reads it with
`catalog.ParseMetadata`, and hands it in with `catalog.WithMetadata`: to
each `catalog.List`, lookup and limits call, and to each provider's `New`.
A provider's requests read only the document given to its `New`, never
one handed to a lookup. `catalog.WithMetadata(catalog.Metadata{})` given
last drops one an earlier option carried.

```go
doc, err := catalog.ParseMetadata(f) // f: the document you downloaded
if err != nil {
    return err
}
p, err := providers.Default().New(llmprovider.ProviderClaude,
    llmprovider.WithAPIKey(key), catalog.WithMetadata(doc))
```

Without one, the listings rank by the curated order and the name rules,
the lookups read the listing and your layers, and a request reads no
models.dev facts. A Claude request, or one on OpenCode's messages route,
whose model no source states a limit for, with nothing listed and no
`WithMaxTokens`, is refused before it is sent with an error matching
`ErrInvalidRequest`; a Kilo request in that state sends no limit.

## Caches

A listing's models and the models that answered a
probe are kept in memory, shared by every listing and provider of the
process. A `catalog.Cache` keeps them apart: the listings and providers
given `catalog.WithCache(&c)` share `c`, and no other cache. A test, or a
process with more than one configuration, gives each its own. The zero
value is ready, and a `Cache` is safe for concurrent use.

```go
var cache catalog.Cache
reg := providers.DefaultWith(catalog.WithCache(&cache))
p, err := reg.New(llmprovider.ProviderClaude, llmprovider.WithAPIKey(key))
```

`DefaultWith`'s options come before each `New`'s own, so a later option
wins. A provider the caller registers on the `Registry` is not given them.

## Signing in with a ChatGPT plan

`auth.LoginChatGPTPlan` is OpenAI's Sign in with ChatGPT for agents
([0043-MADR](docs/decisions/0043-MADR-openai-chatgpt-plan-sign-in.md)). The
user signs in in a browser, under your app's own name. At the first
sign-in OpenAI registers a client for your app under the user's account.
Pass the saved session as `Previous` to sign in to it again.

```go
session, err := auth.LoginChatGPTPlan(ctx, auth.ChatGPTPlanOptions{
    AgentName: "my-agent", // your app's own name, the same on every install
    OpenURL:   openBrowser,
})
if err != nil {
    return err
}
p, err := openai.New(llmprovider.WithTokenSource(session))
```

- **Requests.** Every request is streamed, with `store` false and no output
  limit. `PreviousResponseID`, native tool search, and a system message in
  `Input` are not supported: put system prompts in `Instructions`.
  `ListModels` lists the account's models and never sends a billed probe.
- **Consent.** OpenAI's terms ask your app for the user's express consent
  before any background use
  ([0075-MADR-chatgpt-plan-consent-host-id-and-client-reuse.md](docs/decisions/0075-MADR-chatgpt-plan-consent-host-id-and-client-reuse.md)). The plan method says
  it needs `openai.ConsentBackgroundUse` (`AuthMethod.Consent`, with
  `ConsentText` and `ConsentURL`), and its sign-in asks it before the
  browser opens, as one question that also shows where the plan's usage is
  managed; the wizard shows three choices, and the third cancels the
  sign-in. The answer is kept on the session (`OAuthSession.Consents`, read
  with `Consent`), a re-sign-in whose session has one is not asked again,
  and `auth.SetConsent(ctx, store, provider, id, granted)` changes the
  stored answer, which no refresh loses. Mark the requests your app makes on
  its own, such as a title or a compaction, with
  `llmprovider.WithBackground(ctx)`: the openai provider refuses a marked
  request on a plan session whose stored answer is not granted, or cannot be
  read, with `ErrNotPermitted`, before the network. A session saved before
  this release has no answer, so marked requests are refused until the user
  answers; unmarked requests are not affected. `llmprovider.IsBackground(ctx)`
  reports the mark, for a provider of your own that honours it.
- **Host id and client.** Pass your own host-lifetime id as
  `ChatGPTPlanOptions.HostID` (`wizard.Options.HostID`,
  `signin.Options.HostID`); without one it is the saved session's, else the
  client record's, else a new one. A `TokenStore` that also implements
  `auth.ClientStore`, as `FileTokenStore` does in `<provider>.client` with
  `LoadClient` and `SaveClient`, keeps
  the issued client and the host id apart from the session, so a sign-out or
  a switch to a Codex-id session does not register another client under the
  user's account: the next plan sign-in passes the client as
  `ChatGPTPlanOptions.ClientID`. The wizard uses its `TokenStore` when it is
  one; `signin.Options.ClientStore` is `x/signin`'s way to it.
- **Usage.** A plan's usage limit is `ErrQuotaExhausted`.
  `openai.ChatGPTUsageURL` is the page your "Manage usage" action opens.
- **Store.** A `TokenStore` keeps one OpenAI login, of either kind: a plan
  sign-in replaces a Codex-id one, and the reverse. A record saved by this
  version and read by one before `v1.15.0` fails to refresh; signing in
  again mends it. A running session does not take up a login of the other
  kind, or another application's or account's, that its store comes to
  hold: its token requests fail with `ErrAuthFailure` until the store holds
  its own sign-in again, or nothing, and the user signs in anew; its own
  refresh does not write over such a login either, and the wizard saves a
  new sign-in under the store's refresh lock: it says it is waiting when
  another process's refresh holds it (the try's error wraps
  `context.Canceled`), and at the store's limit, whatever error the store
  reports, keeps the sign-in and offers to try the save again; a try that
  fails for another reason is not called another process, and the wizard
  asks in neutral words, showing the error, whether to try again. A client
  record that exists but cannot be decoded is treated as none, with a
  notice: the wizard then registers a new client instead of signing in to a
  stored plan session again; a record file over 64 KiB, or one naming a
  client id that is not printable text, counts as corrupt too.
  Any other error reading the record fails the
  sign-in, naming the file, and leaves the record as it was; through
  `x/signin` an undecodable record is replaced silently and another read
  error fails `Wait`. A
  rotation of its own sign-in by another process is still taken up. A custom
  store must keep the fields a session names its sign-in by (`Provider`,
  `Kind`, `Issuer`, `ClientID`, `AccountID`).
- **What stays yours.** OpenAI's terms ask things of your app that this
  module cannot do for you, and no option claims to:
  - send requests only from the user's own runtime, or one only that user
    controls, and only for that user's activity;
  - decide which of your requests are background, mark them with
    `WithBackground`, and word the consent question
    (`wizard.Options.ConsentText`, `signin.Options.ConsentText`);
  - use the plan only for the app the user connected, never as
    general-purpose API access for other tools;
  - never pool, share, transfer or resell plan usage or the tokens;
  - charge nothing for this use.

## Method facts and one sign-in handle

Each `llmprovider.AuthMethod` of a built-in descriptor says what the method
is, so that a caller can decide what to offer without a list of providers
([0074-MADR](docs/decisions/0074-MADR-one-sign-in-handle-and-method-facts.md)).
The facts are `Kind`, `Completion`, `Paste`, `FirstPaste`, `Yields`,
`ClientIdentity`, `Slot`, `Refreshable` and `Revocable`, plain strings that
spell the wire values of the auth contract module below. `Interactive` and
`HeadlessOK` are deprecated, with their values unchanged. OpenAI's and
Grok's browser sign-in is `browser_paste`: the loopback or a pasted
callback URL or code completes it. The ChatGPT plan's first sign-in takes a
pasted URL only.

```go
for _, m := range desc.AuthMethods {
    fmt.Println(m.ID, m.Kind, m.Completion, m.Yields, m.Refreshable)
}
```

`auth.OAuthFlowOptions.NoLoopback` and `auth.ChatGPTPlanOptions.NoLoopback`
bind no callback listener, for a person who is not on the host: they need an
`InputCode`, and a paste alone completes the sign-in. `auth.SessionKind`
(`SessionChatGPT`, `SessionChatGPTPlan`, `SessionGrok` or
`SessionKiloDevice`) names what a stored session is, `OAuthSession.Kind`
holds it and `OAuthSession.SessionKind()` resolves it, `auth.ErrSignInDenied` and
`auth.ErrSignInExpired` name why a sign-in ended, and `auth.VendorCLIPath`
finds a vendor CLI's login file. To bind a session that is already in use,
such as one a model listing may still be refreshing, to its `TokenStore`,
call `(*auth.OAuthSession).UseStore`, which takes the session's lock, rather
than setting `Store`; `FileTokenStore` reads the session it saves under that
lock too, and a store of your own must not be given a session in use.

`llmprovider/x/signin` (experimental: it is outside the v1 promise and
`make api-check`, and may change in any release) runs one sign-in through
one handle. `Start` returns a `SignIn` whose `Steps` you show, whose
`Answer` takes the answer to a step that asks, and whose `Wait` returns the
`Credential`; it saves nothing. It drives the device, browser, ChatGPT plan
and vendor-import methods, not a value method.

```go
run, err := signin.Start(ctx, llmprovider.ProviderKilo, llmprovider.AuthDeviceCode, signin.Options{})
if err != nil {
    return err
}
go func() {
    for step := range run.Steps() {
        fmt.Println(step.Kind, step.URL, step.Code)
    }
}()
credential, err := run.Wait(ctx)
```

`signin.Options.NoLoopback` passes through to the two `auth` fields. A
pasted redirect address with no `http://`, as the address bar shows it,
such as `127.0.0.1:1455/auth/callback?code=...&state=...`, is read as the
address when it begins with the callback's host and port; `auth`'s own logins
still read such text as a bare code.
`signin.ErrorKindOf` names an error in the contract's failure kinds.

`signin.VerifyKilo(ctx, key, organization, opts...)` checks a Kilo key, or a
device token, against Kilo's profile, for a caller that drives its own
sign-in or takes a typed key: Kilo's public model listing answers every
credential with 200, so listing with a key and no organization cannot tell a
wrong key from a right one, and the profile can. It returns nil when the
profile answers; when the credential has an organization (given, or named by
a token's embedded URL or the base URL's path), whose listing is the check;
and when the profile cannot say: a 403, a 5xx, a failed connection, or no
answer in 10 seconds, its own bound. So nil means verified or cannot say; a
caller that must tell them apart reads the profile with `auth.KiloProfile`.
It returns an error matching `llmprovider.ErrAuthFailure`, the profile's 401,
when Kilo refuses the key; `ctx`'s error when your own `ctx`, a deadline
included, has ended (its own 10 seconds never give it); and an error matching
`llmprovider.ErrInvalidRequest`, with no request, when `opts` are wrong (a base
URL from which no profile URL can be built included), when the key holds a
control character, such as a pasted newline, or when the key begins as a URL
that cannot be read or is refused as below. It saves nothing.

The 10 seconds are the default. A caller that must own the bound, a test above
all, passes `signin.WithVerifyContext`, experimental, whose function makes the
context the check runs under. The profile request also carries its own 30 s
bound, which `auth.WithRequestContext` replaces; one option alone leaves the
other bound in place.

A Kilo key may name its backend as `{http or https URL}:{secret}`. A key that
begins as a URL, `{scheme}://`, and is not that form with a URL that can be
read is sent nowhere, and so is one whose URL names a user or that holds an `@`
after the first colon following `://`: `VerifyKilo`, `auth.KiloProfile`, the Kilo provider's
requests and `catalog`'s listings refuse it (`catalog.List` in `Catalog.Err`).

```go
err := signin.VerifyKilo(ctx, key, "", llmprovider.WithBaseURL(base))
switch {
case errors.Is(err, llmprovider.ErrAuthFailure):
    // Kilo refused the key: ask for another
case err != nil:
    return err // ctx ended, or opts are wrong
}
```

## The configuration wizard

`wizard.ConfigureLLM(ctx, prompter, opts)` asks for a provider, its
endpoint, a credential and a model, through a `Prompter` you implement or
`wizard.NewTextPrompter`. It never writes configuration and never logs a
key.

- A sign-in saves its session to `Options.TokenStore`: `ConfigureLLM` as
  its last step, after the model and fallback questions, and
  `ResolveCredential` once the model listing, and for Kilo its profile, has
  not refused it. It returns a `CredOAuth` `Result` with no
  token; the caller loads it from the store. A refused or cancelled sign-in,
  or an abandoned `ConfigureLLM`, leaves the store as it was: a run whose
  context ends before the save, by cancel or by its deadline, saves nothing
  and returns the context's error. Nothing the provider issued is revoked,
  and a Kilo device sign-in's token, which does not expire, stays on the Kilo
  account until the person removes it there. With `Options.Existing` naming
  such a session, the
  wizard checks it and offers to keep it before asking how to sign in; one
  that cannot be used is not offered, and a notice says why. One kept and
  then refused by the check leads to the sign-in menu, once, and the
  store keeps it until the new session is saved. Without a
  `TokenStore`, only the methods
  that save no session are offered: the API key, a vendor CLI's login, and
  a pasted Grok key.
- A typed or pasted key that is empty once trimmed is asked for again, with
  a notice, up to three asks in all for each prompt, and the third blank
  ends the run with an error; this holds for every provider, and for a
  `Prompter` that answers blank for ever. A key the provider refused,
  followed by three blanks, ends with that error too, which does not match
  `llmprovider.ErrAuthFailure`, where the run's error did. An environment
  value or an `Options.Existing` key that is empty once trimmed is not
  offered. A repeat ask checks the run's context first. Inner whitespace and
  invisible characters are not tested, and the provider's listing is left to
  refuse them; `TextPrompter` already asked again for a blank entry.
- With `Options.AgentName`, your app's own name, OpenAI also offers "Use
  your ChatGPT plan with this app" (`AuthChatGPTPlan`). Before the browser
  opens, a plan sign-in asks OpenAI's notice, "You're using your ChatGPT
  plan", and the background-use consent in one question with three choices:
  allow, do not allow (the default) or cancel the sign-in; a saved plan
  session that already holds an answer is not asked. A saved plan session is
  signed in to again, keeping the client OpenAI issued your app, and with a
  `TokenStore` that keeps the client apart (`auth.ClientStore`) so does a
  sign-in after a sign-out; a stored plan session of another client, or
  issuer, or provider is not taken for yours. `Options.HostID` is your
  host-lifetime id.
- `Options.Identity` names your app to the identity providers on every
  sign-in the wizard runs, as `auth.OAuthFlowOptions.Identity` does on your
  own: OpenAI's `originator`, Grok's `referrer`, and the User-Agent of each
  sign-in request. The session keeps that identity in memory, so its
  refresh and its revocation, and the discovery the revocation reads
  first, name your app too; a store never keeps it. The wizard's own
  requests, the listing check, the Ollama check, the Kilo profile and the
  listing of a ChatGPT session, and `wizard.Logout`, name it as well,
  unless `ProviderOptions` carry a `WithClientInfo` for another
  application, which wins. For a session you load yourself, call
  `(*auth.OAuthSession).UseIdentity` before a refresh or a revocation;
  the first name a session is given stays.

  ```go
  res, err := wizard.ConfigureLLM(ctx, prompter, wizard.Options{
      TokenStore: store,
      Identity:   auth.Identity{Name: "my-app", Version: "1.4.0"},
  })
  ```

  The wizard sets no OAuth client id or issuer on a sign-in, so
  `auth.GrokFlowFromEnv()`'s values take effect only on your own
  `auth.OAuthFlowOptions`, given to `auth.LoginBrowserOAuth` or
  `auth.StartDeviceOAuth`.
- `Options.Driver`, a `wizard.StepDriver`, is given each step of a browser, plan
  or device sign-in, for a caller with no terminal that shows them itself, a
  line of JSON each for example. With it the `Prompter` is not used for the
  sign-in's notices and paste, and `Options.ShowDeviceCode` and
  `Options.OpenURL` are not called. It is given the last step, `done` or
  `failed`, once, unless its own error ended the sign-in. An `Options.OpenURL`
  error is shown as a warning, and the sign-in goes on.
- A browser sign-in, OpenAI's, Grok's or the ChatGPT plan's, first asks where
  the browser is, once per run, with one `Prompter.Select`: "On this machine"
  (the default) keeps the callback listener and the paste race, and "On
  another device" runs the sign-in with no listener, completed by pasting
  the code the page shows or the address the browser was sent to, with or
  without its `http://`, and does not call `Options.OpenURL`.
  `Options.NoLoopback` decides that without asking, and calls `OpenURL`;
  `Options.NoBrowserQuestion` asks nothing and keeps the listener; the question
  is not asked under `Options.NoPastePrompt` or `Options.Driver` either, and
  `NoLoopback` with `NoPastePrompt` is an error matching
  `llmprovider.ErrInvalidRequest`. A caller whose scripted `Prompter` refuses
  an unexpected `Select` scripts the answer (index 0) or sets
  `NoBrowserQuestion`. When ports 1455 and 1457 are both taken the error says
  to free them and, for the browser sign-in, that the device-code login
  is another way; a host that refuses the bind is pointed to the sign-in with
  no listener.
- A vendor CLI's login is found by default under the home directory, which
  the wizard reads only through `Options.LookupEnv` (`HOME`, or
  `USERPROFILE` on Windows). Pass `LookupEnv: os.Getenv` to find it there.
  With no `LookupEnv` and no `Existing.VendorAuthPath`, that sign-in fails
  and says so.
- `TextPrompter` answers the first prompt after its input ends with that
  prompt's default; every later prompt fails, so a script that runs out of
  answers ends instead of looping. In a hidden entry, Ctrl-U clears what was
  typed and Ctrl-C cancels.
  A hidden entry ended by Enter on a terminal waits up to 50 ms for the rest
  of that Enter, so a terminal or a paste that sends CR and LF in two reads
  no longer answers the next question with its default. Within those 50 ms a
  second Enter or a Ctrl-J is not an answer of its own, Ctrl-C and Ctrl-Z
  arrive as plain bytes, and anything read ahead stays with the prompter.
- A base URL needs `http://` or `https://` and a host, and no user name,
  query or fragment. Plain `http` to a remote host asks first, or, under
  `Options.NoEndpointPrompt`, is used with a warning. A pasted
  OpenAI credential must be an `sk-` key or an unexpired ChatGPT access
  token; another vendor's key is refused.
- A provider with no default endpoint, a `chatcompat` server's, must be
  given one. Its key is optional: the wizard lists with `Existing`'s key,
  kept, or with none, and asks for the key when the server refuses the
  request without one.
- With `Options.Discover`, it lists the provider's models once, within
  10 seconds (`Options.DiscoverLimit` can shorten that, not extend it), and
  that listing checks the credential: a key the provider refuses is asked
  for again. Kilo's public listing answers every credential, so for a Kilo
  credential used with no organization the wizard first reads Kilo's
  profile, once, within `Options.DiscoverLimit` (10 seconds by default), and
  a 401 refuses the key, as a listing's does, whether it was typed, taken
  from `KILO_API_KEY` or kept, or came from a device sign-in, including
  `Options.KiloDeviceKey`'s. A profile that cannot answer (a 403, a 5xx, a
  failed connection) is one warning, by class and status, and the sign-in
  goes on. A Kilo device session whose profile cannot be read shows two
  notices, "could not read the Kilo account's organizations (...); using the
  personal account" and then that warning, and is saved on the personal
  account; without `Discover` it shows the first alone. With an organization
  the organization's listing is the check and the profile is not read. The
  organization is the one the listing is given, by its real order: the last
  `catalog.WithKiloOrganization` among the options, where `ResolveOptions`
  applies the options outside `llmprovider.For` first, then those inside
  `For(llmprovider.ProviderKilo, ...)`, and the wizard's own `For`, which
  carries a kept session's organization or a device session's choice, comes
  before any `For` in `Options.ProviderOptions`: so one you give inside a
  `For` replaces the session's, and one you give outside a `For` is replaced by
  it. With none, the organization a token's embedded URL names, then the one
  the endpoint's own path names. Four limits to know. A key valid only for an organization, typed
  with no organization entered, is read at the profile, and whether Kilo's
  profile accepts such a key was not verified live. With Kilo's other gateway
  address, `https://ai-gateway.kilo.ai/api/v1`, as the endpoint, the profile
  is read at that origin, where it answers 404, so every sign-in there warns
  "could not verify the Kilo key (invalid request, HTTP 404)" and a wrong key
  passes with that warning. The organization listing that an endpoint's own
  organization path names is sent without the organization header, and that
  listing's refusal of a wrong key was not probed live. A key that your own
  `Prompter` returns empty, or of only spaces, is asked for again and, after
  three, is an error, for every provider, so it never reaches this check
  (see the bullet above). Without `Discover` nothing is checked and the built-in catalog
  is offered: the provider's curated model ids, which carry no model facts
  since 0093-MADR; facts come only from a document handed in with
  `catalog.WithMetadata` or from a provider's listing. A provider that implements
  `catalog.Lister`, `chatcompat`'s among them, gives the menu its models'
  facts. `ResolveCredential`'s catalog tells whether the provider answered:
  `Live` false is the built-in catalog, and its `Err` holds why a listing
  failed.
- Before each model menu it asks for a search, with or without discovery.
  A blank search shows the recommendations. A glob such as `kilo-auto/*` or
  `*llama*` matches whole ids, and other queries match loosely, in the
  listing's order among equal matches. A search that matches nothing offers
  the query itself as the model id. A saved fallback the menu does not
  recommend is offered after the recommendations, marked "saved" and
  preselected. Scripts that
  drive the wizard answer one extra, blank, line before each model and
  fallback selection, and before a browser sign-in, where a blank line is
  "On this machine".
- The menu is `Options.Registry`, every built-in provider when nil, so a
  provider of your own is offered once it is registered
  ([adding-a-provider.md](docs/guides/adding-a-provider.md)).
- With `Options.LocalServers`, the menu also offers each Chat Completions
  server running on this machine, LM Studio's or llama.cpp's for example,
  as `local-<port>` with its endpoint filled in. A `Result` whose
  `Provider` your `Registry` lacks is one of them: build it with
  `chatcompat.New(chatcompat.WithID(res.Provider),
  llmprovider.WithBaseURL(res.BaseURL))`, and `llmprovider.WithAPIKey`
  when `res.Kind` is `CredAPIKey`.
- The wizard looks on seven default ports of `127.0.0.1`.
  `Options.LocalServerEndpoints` replaces them with loopback endpoints of
  yours, each `port` or `host:port`, such as `1234` or `[::1]:8080`, at most
  32. With the field empty, the `LLMPROVIDER_DISCOVERY_ENDPOINTS` variable, a
  comma-separated list, does the same, read through `Options.LookupEnv`, so
  pass `LookupEnv: os.Getenv` to honour it. A value that is not taken is
  `llmprovider.ErrInvalidRequest` before any question, never the default
  ports. A saved `local-<port>` resolves only when a later run finds its
  server, so pass the same list again.
- If your program cannot run every server that is found, say what it can run
  in `Options.LocalServerProviders`: `llmprovider.ProviderOllama` for an
  Ollama, `chatcompat.Family` for any server as a Chat Completions server,
  which you then build as above. The wizard then sends each found server one
  `GET /api/version`. An Ollama on a port of its own is offered as provider
  `ollama`, with its endpoint filled in, when the field names it and
  `Options.Providers` is empty or holds it; otherwise it is a `local-<port>`
  row under `chatcompat.Family`. A server you cannot run is listed with the
  reason and cannot be chosen: `TextPrompter` marks it "(unavailable)", your
  own `Prompter` can grey a `Choice` whose `Unavailable` is set, and the
  wizard refuses it either way. A server on the Ollama provider's port that
  is not Ollama is listed too, and one on the port of another local provider
  of your `Registry` is left out. With the field empty no probe is sent and
  every found server can be chosen.

## The auth contract module

`authcontract/` is a second Go module in this repository,
`github.com/maccavelli/go-llmprovider-sdk/authcontract`, standard library
only: the vocabulary of signing in without an API key (method facts, steps,
answers, failure kinds and session kinds), as data, with a JSON Schema
generated from its types and golden vectors, for this SDK, gobble-cli and
magic-cli-remote to share. It is versioned apart from the SDK, by
`authcontract/vX.Y.Z` tags from `authcontract/v0.1.0`, and within a major
version, v0 included, it only adds. The root module requires it, and the
method facts and `llmprovider/x/signin` below speak its types.
[authcontract/README.md](authcontract/README.md) describes its types, its
evolution rules, and how to pin it and read its schema and vectors.

## Status

The current release is `v1.38.0`. The module requires Go 1.27.5.

What each release changed, from `v1.0.0` on, is in
[CHANGELOG.md](CHANGELOG.md); the six newest tags' GitHub Releases carry
their sections. An older tag's Release page still opens, showing the tag and
its commit without notes; its notes are its section in the changelog.

## I want to…

| I want to… | Start here |
| :--- | :--- |
| see what is in this repository today | [architecture.md](docs/architecture.md) |
| see what changed in a release | [CHANGELOG.md](CHANGELOG.md) |
| know why the code is moving here from `mcplib`, and how | [0002-MADR](docs/decisions/0002-MADR-migrate-llmprovider-from-mcplib.md) |
| know why the v1 API is shaped as it is | [0015-MADR](docs/decisions/0015-MADR-canonical-sdk-api-and-module-layout.md) |
| change or add an exported API | [api-standards.md](docs/guides/api-standards.md) |
| add a provider, in this module or my own | [adding-a-provider.md](docs/guides/adding-a-provider.md) |
| move code from `mcplib`'s `llmprovider` or `wizard` | [migrating-from-mcplib.md](docs/guides/migrating-from-mcplib.md) |
| know how provider auth is built, and what it takes from `magic-cli-remote` | [0016-MADR](docs/decisions/0016-MADR-provider-auth-and-support-baseline.md) |
| sign a user in with their ChatGPT plan under my own app's name | [0043-MADR](docs/decisions/0043-MADR-openai-chatgpt-plan-sign-in.md) |
| contribute: checks, records and commit rules | [AGENTS.md](AGENTS.md) |

## License

Licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE).
