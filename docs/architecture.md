# Architecture

How `go-llmprovider-sdk` is put together, as it is now. This file carries no
history and no rationale: the records under [decisions/](decisions/) hold the
argument, and [README.md](README.md) indexes them.

## What it is

The Go module `github.com/maccavelli/go-llmprovider-sdk`: a library for calling
LLM providers and authenticating to them. It has no binary. It requires Go
1.27.5, `golang.org/x/term` and `golang.org/x/sys`, and its own nested module
`authcontract` (below).

The code came from `mcplib` `v1.6.0` with its history. Its API is the v1 API
that [0015-MADR](decisions/0015-MADR-canonical-sdk-api-and-module-layout.md)
decides, and
[guides/migrating-from-mcplib.md](guides/migrating-from-mcplib.md) maps every
`mcplib` identifier to it.

## Tree

```text
README.md                   repository entry; links here
LICENSE                     Apache License 2.0
AGENTS.md                   rules for agents: records, checks, commits
go.mod, go.sum              the module and its two requirements
Makefile                    development targets (below)
.golangci.yml               golangci-lint configuration
.markdownlint-cli2.jsonc    Markdown lint configuration
.github/workflows/ci.yml    CI
.github/workflows/docs.yml  Docs: the Markdown gates, for a Markdown-only change
scripts/go-precheck.sh      the pre-add check
scripts/check_parity_map.py G-parity: the mcplib migration map is complete
scripts/check_deps.py       dep-check: only wizard leaves the standard library
scripts/check_coverage.py   coverage-check, with scripts/coverage-floors.txt
scripts/check_api.py        api-check: apidiff against the latest v1 tag
scripts/check_contract.py   contract-check: the nested module authcontract, against its own tags
scripts/check_generated.py  generate-check: go:generate outputs are current
scripts/check_records.py    records-check: the decision records and their index
scripts/check_tables.py     tables-check: the import tables, the live variables and the test-only variables match the code
scripts/check_fixtures.py   fixtures-check: recorded fixtures hold no account data
scripts/check_changelog.py  changelog-check: CHANGELOG.md has a section for every release tag, and no released section changes
scripts/check_docs.py       docs-check: the API audit's R50-R52, the examples and the concurrency and error docs
scripts/check_links.py      links-check: every relative link resolves; markdownlint's file list
scripts/check_disclosure.py disclosure-check: no file names a real home directory
scripts/test_gates.py       gate-selftest: each gate fails on a planted breach
tools/                      maintainer tools, not run by CI: the local gate
                            and its Markdown mode, plants, red and green
                            test runs, the leak finder, link check,
                            identifier scan, apidiff, edits, record status,
                            open records and lint, claims, release helpers;
                            tools/README.md
.claude/ .grok/ .opencode/  per-agent pointers to AGENTS.md
opencode.json
llmprovider/                the contract, errors, options and credential sources
llmprovider/auth/           OAuth sessions and logins, vendor CLI sessions, token stores
llmprovider/llmtest/        the conformance suite and a fake provider
llmprovider/providers/      the built-in providers, by id
llmprovider/providers/openai/  OpenAI: the Responses API, with a key or a ChatGPT plan session, and the ChatGPT backend
llmprovider/providers/claude/  Claude: the Anthropic Messages API
llmprovider/providers/gemini/  Gemini: the Interactions API
llmprovider/providers/grok/    Grok: the xAI Responses API
llmprovider/providers/opencode/ OpenCode Zen and Go: four wire formats, routed per model
llmprovider/providers/kilo/    Kilo Gateway: Chat Completions, kept on its docs and probes (0091-MADR ST1)
llmprovider/providers/huggingface/ Hugging Face Inference Providers: Chat Completions, kept on its docs and probes (0091-MADR ST3)
llmprovider/providers/together/ Together AI: Chat Completions, kept on its docs (0091-MADR ST2)
llmprovider/providers/ollama/  a local Ollama: Chat Completions, kept on probes (0091-MADR ST4)
llmprovider/providers/chatcompat/ any Chat Completions server, under the caller's id: not in Default(); Responses with WithResponses (0091-MADR ST5)
llmprovider/internal/wire/     what the shared wire formats have in common
llmprovider/internal/wire/*/   one shared wire format each: responses, chatcompletions, messages, generatecontent
llmprovider/catalog/          model listing, static catalogs, ranking, metadata, search, profiles
llmprovider/internal/transport/ the shared default transports, the client identity, Retry-After and the rate-limit resets, the listing probe and its stores
internal/kiloendpoint/      Kilo's endpoints, derived from a credential, for llmprovider and the wizard's checks (0080-MADR D4)
llmprovider/internal/listlimit/ catalog.WithLimit's value, for catalog and the providers
llmprovider/internal/cacheref/ catalog.WithCache's value, for catalog and the providers
llmprovider/internal/limitmemo/ the memo of validated output caps, one per catalog.Cache through cacheref
llmprovider/internal/nilsource/ a typed-nil TokenSource's test, for llmprovider and catalog
llmprovider/internal/compatdialect/ which server a Chat Completions listing is from, for catalog and providers/chatcompat
llmprovider/internal/chatgpt/ a ChatGPT session's headers, listing request and listing parse, and a plan session's, for catalog and providers/openai
llmprovider/internal/opencoderoute/ OpenCode's route snapshot and table, for providers/opencode and catalog's Limits.Required
llmprovider/ownerperm/       public: a directory and its files private to the current user, strictly, for callers outside the module (0103-MADR)
llmprovider/internal/filelock/ an exclusive OS lock on an open file, for the refresh lock
llmprovider/internal/wirecase/ G-wire's scenarios through the new API, for tests only
llmprovider/internal/retired/ the retired model ids, with why, for the catalog tests and the maintainer tool
llmprovider/internal/catalogtool/ the maintainer tool's proposals for the static lists
llmprovider/internal/cmd/catalogs/ the maintainer tool: go run, prints the proposals, edits nothing
llmprovider/internal/cmd/sdkaudit/ the API audit: go run, reports or checks R50–R52, edits nothing
llmprovider/x/signin/       experimental (R4): one sign-in handle (`Start`, `SignIn`, `Credential`), `Methods`, `VerifyKilo` and `ErrorKindOf`, over the auth contract
wizard/                     interactive provider configuration
internal/signinflow/        the step engine under llmprovider/x/signin: steps, answers, pastes, and Kilo's profile check
internal/recorderr/         the marker of a client record file over its size bound, shared by auth and signinflow
internal/redact/            secret redaction and masking
internal/wiretest/          G-wire's request recorder, for tests only
internal/nettest/           a refused connection and a free loopback port, for tests only
internal/localonly/         a guard that fails a test run sending a request off the machine
internal/probebound/        the bounds of Discover's asks and the wizard's probes, which a test lengthens
internal/ambientcheck/      the no-ambient-state check, a test only
authcontract/               a second module: the sign-in vocabulary, standard library only (below)
docs/
  README.md                 record index, "I want to…", migration table
  architecture.md           this file
  decisions/                MADR and PLAN records
  reports/                  numbered observations
  guides/                   API standards; adding a provider; migrating from mcplib
```

### The auth contract module

`authcontract/` is a second Go module,
`github.com/maccavelli/go-llmprovider-sdk/authcontract`, with a `go.mod` of its
own that requires nothing: the standard library only
(0073-MADR D1). It holds the sign-in vocabulary that the SDK, gobble-cli and
magic-cli-remote share (the method facts, the steps, the answers and the error
kinds), as data and no behaviour. Its releases are `authcontract/vX.Y.Z` tags,
separate from the SDK's `vX.Y.Z`; a contract tag gets no GitHub Release, so
R53's six newest Releases are the SDK's.

Its gate is `make contract-check` (`scripts/check_contract.py`, 0073-MADR D7).
It fails when the module requires or imports anything outside the standard
library and itself, when `go vet` or `go test -race` fails in the module, when
a package is under 80 % coverage, and, against the latest `authcontract/v*`
tag, on any incompatible API change, even at v0, or any break of the JSON
schema: an entry, a property or an enum value removed, a type changed, a
property newly required. Before the first tag it says there is nothing to
compare.

Its JSON Schema, `authcontract/authcontract.schema.json`, is generated from
the types by `authcontract/internal/schemagen` through the package's
`//go:generate` line, so `generate-check` holds it to them (0073-MADR D4).
Its golden vectors are in `authcontract/testdata/vectors/`, with a newer
producer's output in `forward/`; the module's tests decode and re-encode
each, and validate every one outside `forward/` against the schema with
`authcontract/internal/schemacheck` (D5).

The other gates learn the module as 0073-MADR D8 says:
`scripts/go-precheck.sh` checks a staged file of the module in the module,
`make test`, `vet`, `lint` and `vuln` run there too, `changelog-check` holds
`authcontract/CHANGELOG.md` to its tags, and CI tests the module on all three
operating systems, runs its `go mod tidy -diff` and `govulncheck` on Linux, and
runs on `authcontract/v*` tags as well as `v*` ones.

The package table below, R2's table in the standards guide and `tables-check`,
which reads `go list ./...` from the root, are the root module's: the module
has no row in either.

## Packages

The last column lists the module's own packages and `golang.org/x/term`; the
standard library is left out.

| Package | Holds | Depends on |
| :--- | :--- | :--- |
| `llmprovider` | the contract: request and response types, errors, options, `NewHTTPClient`, the bounded client a caller wraps to add headers (0066-MADR D2), the `Registry`, retry middleware, the credential sources (`Token`, `TokenSource`, `StaticToken`, `CommandToken`), and the output limit a request carried and why (`SentLimit`, `LimitBasis`, `Response.OutputLimit`), with `WithoutLimitLearning` (0089-MADR D5, D7) | `internal/transport`, `internal/redact`, `internal/nilsource`, `internal/toolschema`, `internal/limitmemo` |
| `llmprovider/auth` | OAuth sessions and their refresh and revocation, with `OAuthSession.Wait` for a detached refresh (0071-MADR D3), the browser, device and Kilo device logins, the ChatGPT plan sign-in (`LoginChatGPTPlan`, `ChatGPTPlanOptions`), `KiloProfile` and `WithRequestContext`, whose function makes that request's context in place of its 30 s bound (0107-MADR D1b), `id_token` checks, `VendorCLISession`, `VendorCLIPath`, `TokenStore` and `FileTokenStore`, and the issuers and client ids; a session's kind (`SessionKind` and `OAuthSession.Kind`), the sign-in sentinels `ErrSignInDenied` and `ErrSignInExpired`, and `NoLoopback` on `OAuthFlowOptions` and `ChatGPTPlanOptions` (0074-MADR D4, D5, D8); a session's consent answers (`OAuthSession.Consents`, `Consent`, `StoredConsent`, `SetConsent`) and the issued-client record (`ClientRecord`, `ClientStore`, `ChatGPTPlanOptions.ClientID`) (0075-MADR D2, D3, D5, D7) | `llmprovider`, `internal/transport`, `internal/kiloendpoint`, `internal/redact`, `internal/recorderr`, `llmprovider/ownerperm`, `internal/filelock` |
| `llmprovider/x/signin` | experimental (R4, 0074-MADR D9): `Methods`, a descriptor's methods as the contract's `Method` values; `Start`, `Options` and `SignIn`, one handle for a device, browser, plan or vendor-import sign-in; `Credential` and its five types; `ErrorKindOf`; `VerifyKilo`, one read of Kilo's profile that checks a Kilo key, which a caller of its own sign-in uses where the wizard does (0080-MADR D10); `WithVerifyContext`, whose function makes that check's context in place of its 10 s bound (0107-MADR D1); its `NoLoopback` option, experimental, which passes through to `auth`'s two | `llmprovider`, `auth`, `authcontract`, `internal/signinflow` |
| `internal/signinflow` | the step engine under `llmprovider/x/signin` (0074-MADR D3, D4): `Start`, `Spec` and `Run` emit the contract's steps in order, take the answers, check a pasted callback (state, code, `client_id`; three pastes), and return the result; `ErrorKindOf` and `Failure`; `VerifyKilo`, `KiloVerdict`, `Refused`, `CheckKiloOptions` and `DefaultCheckLimit`, Kilo's profile check, the refusal rule and the limit the wizard's checks and `signin.VerifyKilo` share (0080-MADR D10) | `llmprovider`, `auth`, `authcontract`, `internal/redact`, `internal/recorderr`, `internal/kiloendpoint` |
| `wizard` | the configuration flow and its `Prompter` seam, `Choice.Unavailable` included; under `Options.LocalServers`, the menu rows of the servers found on this machine, at the endpoints of `Options.LocalServerEndpoints` or `LLMPROVIDER_DISCOVERY_ENDPOINTS`, and, under `Options.LocalServerProviders`, their `GET /api/version` identification (0102-MADR) | `llmprovider`, `auth`, `catalog`, `providers`, `providers/chatcompat`, `providers/openai`, `authcontract`, `internal/signinflow`, `internal/redact`, `internal/probebound`, `golang.org/x/term`, `golang.org/x/sys/unix`, `golang.org/x/sys/windows` |
| `internal/recorderr` | `Oversize`, the error type that marks a client record file over its size bound as corrupt: `auth`'s `FileTokenStore.LoadClient` returns it and `internal/signinflow`'s `Undecodable` matches it with `errors.As`; it is in an internal package so that no store of another module can return it (0082-MADR sixth amendment, F-1) | the standard library |
| `internal/redact` | `Redact` and `String` (hide a secret completely), `MaskSecret` (show a suffix for identification), `StripControl` (remove terminal control characters) and `Field` (strip and bound a service's code or reason) | the standard library |
| `internal/wiretest` | an `httptest` server that records requests as normalised JSON, and golden-file comparison; a whole JSON reply written as its wire's event stream for a request that asks for one (`StreamReply`, `StreamReplies`, `StreamBody`; 0088-MADR ST88e); imported only by tests | the standard library |
| `internal/nettest` | `Refusing`, a client whose every dial is refused, with `RefusedURL`; `Port`, a loopback port outside every ephemeral range; so that no test depends on a freed port (0045-MADR); imported only by tests | the standard library |
| `internal/localonly` | `Main`, which a `TestMain` calls: the package's tests run behind a proxy that refuses every request off the machine, and the run fails, naming each host, when one was sent; `Start`, `Guard.Stop`, `Report` and `ExitCode` (0065-MADR D2); imported only by tests, in `catalog`, `wizard` (0066-MADR V13) and the `claude`, `gemini`, `grok`, `openai` and `chatcompat` providers | the standard library |
| `internal/probebound` | `Discover` and `Identify`, the bounds of `chatcompat.Discover`'s asks and of the wizard's identification probes, 300 ms (`Production`); `Lengthen`, with which a test sets both to 30 s (`Lengthened`) and restores them, so that no wall-clock deadline decides a test (0102-MADR DE56); read by `providers/chatcompat` and `wizard` | the standard library |
| `llmprovider/llmtest` | `Run`, the conformance suite, and `Fake`, a scriptable provider | `llmprovider` |
| `llmprovider/providers` | `Default()`, a new `Registry` of the built-in providers, `DefaultWith(opts...)`, that `Registry` with `opts` given to every built-in (0048-MADR D1), and `New(id, opts...)`; it holds all ten provider ids, not `chatcompat`'s | `llmprovider`, `providers/claude`, `providers/gemini`, `providers/grok`, `providers/huggingface`, `providers/kilo`, `providers/ollama`, `providers/openai`, `providers/opencode`, `providers/together` |
| `llmprovider/providers/openai` | OpenAI through the new contract: `New`, `WithStore`, `ListModels`, `Stream`, and `ChatGPTUsageURL` | `llmprovider`, `auth`, `catalog`, `internal/listlimit`, `internal/chatgpt`, `internal/wire/responses`, `internal/wire`, `internal/wire/deferral`, `internal/cacheref`, `internal/transport`, `internal/limitmemo` |
| `llmprovider/providers/claude` | Claude through the new contract: `New`, `WithWorkspace`, `ListModels` and `Stream` | `llmprovider`, `auth`, `catalog`, `internal/listlimit`, `internal/wire`, `internal/wire/messages`, `internal/wire/deferral`, `internal/cacheref`, `internal/limitmemo` |
| `llmprovider/providers/gemini` | Gemini through the new contract: `New`, `WithStore`, `ListModels`, and `Stream`, with the Interactions wire's decoders and its refusal matcher (0062-MADR D4) | `llmprovider`, `auth`, `catalog`, `internal/listlimit`, `internal/wire`, `internal/wire/deferral`, `internal/cacheref`, `internal/limitmemo` |
| `llmprovider/providers/grok` | Grok through the new contract: `New`, `WithStore`, `ListModels`, and `Stream` | `llmprovider`, `catalog`, `internal/listlimit`, `internal/wire/responses`, `auth`, `internal/wire`, `internal/wire/deferral`, `internal/cacheref`, `internal/transport`, `internal/limitmemo` |
| `llmprovider/providers/opencode` | OpenCode Zen and Go through the new contract: `NewZen`, `NewGo`, `WithRoute`, `ListModels` and `Stream` (native on every route), with the route table of `internal/opencoderoute`, built from its embedded `routes_snapshot.json` (0089-PLAN deviations 2 and 4) | `llmprovider`, `auth`, `catalog`, `internal/opencoderoute`, `internal/listlimit`, `internal/wire`, `internal/wire/responses`, `internal/wire/chatcompletions`, `internal/wire/messages`, `internal/wire/generatecontent`, `internal/wire/deferral`, `internal/cacheref`, `internal/limitmemo` |
| `llmprovider/providers/kilo` | Kilo through the new contract: `New`, `WithOrganization`, `WithCapabilities`, `WithDataCollection`, `ListModels` and `Stream` | `llmprovider`, `auth`, `catalog`, `internal/listlimit`, `internal/wire/chatcompletions`, `internal/kiloendpoint`, `internal/wire`, `internal/wire/deferral`, `internal/wire/messages`, `internal/cacheref`, `internal/limitmemo` |
| `llmprovider/providers/huggingface` | Hugging Face through the new contract: `New`, `ListModels` and `Stream` | `llmprovider`, `auth`, `catalog`, `internal/listlimit`, `internal/wire/chatcompletions`, `internal/wire`, `internal/wire/deferral`, `internal/cacheref`, `internal/limitmemo` |
| `llmprovider/providers/together` | Together AI through the new contract: `New`, `ListModels` and `Stream` | `llmprovider`, `auth`, `catalog`, `internal/listlimit`, `internal/wire/chatcompletions`, `internal/wire`, `internal/wire/deferral`, `internal/cacheref`, `internal/limitmemo` |
| `llmprovider/providers/ollama` | Ollama through the new contract: `New`, `ListModels` and `Stream` | `llmprovider`, `auth`, `catalog`, `internal/wire/chatcompletions`, `internal/wire`, `internal/wire/deferral`, `internal/cacheref`, `internal/limitmemo` |
| `llmprovider/providers/chatcompat` | any Chat Completions server under the caller's id (0061-MADR D4): `New`, `WithID`, `Descriptor`, `ListModels` and `Stream`; a caller registers it, `providers.Default()` does not; it lists through `catalog.List` (0061-MADR E1); `Discover` and `Server`, the local servers on their documented ports (0061-MADR E5), or on the loopback endpoints of `WithDiscoveryEndpoints` or `DiscoveryEndpointsFromEnv`, which `New` refuses, and `Family`, the id by which `wizard.Options.LocalServerProviders` declares any Chat Completions server (0102-MADR); `WithResponses`, which sends `Generate` and `Stream` to `{base}/responses` and reads the reply with the shared Responses decoder (0091-MADR ST50 to ST52) | `llmprovider`, `auth`, `catalog`, `internal/cacheref`, `internal/compatid`, `internal/compatdialect`, `internal/wire`, `internal/wire/chatcompletions`, `internal/wire/responses`, `internal/wire/deferral`, `internal/limitmemo`, `internal/probebound` |
| `llmprovider/internal/wire` | the JSON keys, `ToolArguments` and `SystemPrompt` that the shared formats use; `Post`, `Reauth` and `DecodeError`, the request path every provider sends through; `Send` and `StreamEventsRetry`, the openers that build a request again and send it once more while a `Retry` check says so, at most `MaxSends` (7) times (0062-MADR D5), a stream also when it fails before yielding any event, as a first payload's error inside a 200 (0088-MADR A5, ST88d); `Retries`, which joins checks; `OpenStream` and `Stream`, a reply held open while its events are read; `ReadEvents`, the server-sent-events reader every wire's stream decoder uses, with its `EventLimit`, which marks a decoder's error as after the reply (0053-MADR D3) and does not dispatch an event the stream ends inside (0069-MADR D1); `StreamIndex` and `MaxStreamIndex` (4096), the bound on every index a stream sends, past which the stream ends with `ErrIncomplete` (0053-MADR D2); `StreamEvents` and `StreamEventsFor`, the native stream every provider's `Stream` runs; the shared tool lists; `RemapCallIDs`, which fits another wire's call ids to a wire's rule; `ProbeHealth`, a listing's probes through a probe store; `Arena`, which holds the strings a request body points to; `Ladder`, the efforts a request may be sent at, and `DegradedWarning` (0062-MADR D3), `none` and `minimal` below `low` and stepping up only, with `AboveMinimal`, `Off` and `CannotTurnOff` (0098-MADR); `Learned`, the memo of refused thinking settings, `Learner`, one request's effort and its `Retry` check, and whether its last build sent thinking (0098-MADR EN22), `Matcher` and `Refusal`, what a wire's matcher reads, with `QuotedEfforts` and `PlainEfforts` (0062-MADR D4, D5); `Held`, `NameRefusedTool` and `NameRefusedStream`, which set `APIError.Tool` on a refusal of a tool's schema, from the tools the request's body held (0084-MADR D2, D4); `ReadLimitRefusal`, the validator of a refusal of an output limit, with `LimitForms` and its seven forms, Kilo's range form the seventh (0089-MADR DL95), `LimitWire` and each route's (`MessagesLimits`, `KiloLimits`, `ChatCompletionsLimits`, `ResponsesLimits`, `GenerateContentLimits`, `InteractionsLimits`), `LimitAsk` and `LimitReading` (0089-MADR D4, DL68); `ChooseLimit` and `LimitInput`, the request rule every provider calls, which holds a limit the SDK chose to the room a stated window (else input limit) leaves `EstimateInput`'s estimate of the request's content, pi's count (0088-MADR ST87, ST105; 0089-MADR DL56), and `LimitRetry`, one request's limit across its sends, its resend once at a validated stated limit outside `MaxSends`, its report and its warning, and `Finish`, which sets a kept cap on the `*APIError` that ends a failed call (0089-MADR DL78), with `Optional` and `DropLimit` for the wires where the limit is optional (0089-MADR D4 to D7); `OverStream` and `Collect`, a plain `Generate` whose limit the SDK chose or left out read over the provider's own `Stream` and returned whole, a failure after its first event marked `transport.AfterEvent` and not retried, the answer bounded by `StreamAnswerLimit`, 32 MiB of text, reasoning and call arguments, twice `ReplyLimit` (0088-MADR ST88, ST88a to ST88d; 0091-MADR ST71), though a Responses answer stays at about 16 MiB when its terminal event repeats it, one event being bounded by `EventLimit`, and reaches 32 MiB only when the terminal's `output` is empty (0091-MADR ST72); `CutAnswer`, `CutAnswerLast` (the last item given, a Responses stream's in the server's order, 0092-MADR ST37), `CutCall` and `ToolCallCut`, an answer the output limit cut on every wire, its cut calls dropped and named, and `HeldCalls`, the calls a stream holds back until it knows none is the cut one (0088-MADR ST75 to ST81, ST94, ST107, ST109, ST110) | `llmprovider`, `internal/transport`, `internal/redact`, `internal/toolschema` |
| `llmprovider/internal/wire/responses` | the OpenAI Responses wire: `Input`, `Decode`, `DecodeFor`, `ReadStream`; `MatchRefusal`, its refusals of an effort (0062-MADR D4); `Events`, which yields a stream's events as they arrive; for deferred tools, `InputLoading` (the native form), `SearchLoaded`, the tools it sends inside `tool_search_output` items (0084-MADR D4), `InputDispatch` (Grok's wrapper) and `Decoder`, which names the Search tool and the dispatched ones, and holds the provider's logger for the one line a stream that took items from its terminal response writes (0092-MADR ST20), and the limit sent, which only `chatcompat`'s `WithResponses` path sets: a reply finished as completed whose `output_tokens` reached it is read as cut, a refusal excepted (0091-MADR ST33, ST55, ST69, ST70); a reasoning item whose summary holds no text is read from its `reasoning_text` content (0091-MADR ST10, ST63) | `llmprovider`, `internal/wire`, `internal/redact`, `internal/wire/deferral`, `internal/transport` |
| `llmprovider/internal/wire/chatcompletions` | the Chat Completions wire: `Opts`, `Body`, `Decode`, `DecodeFor`, `Events`; `MatchRefusal`, its refusals of an effort (0062-MADR D4) | `llmprovider`, `internal/wire` |
| `llmprovider/internal/wire/messages` | the Anthropic Messages wire, with its thinking shape: `FromItems`, `Decode`, `Events`, `AddThinking`, and from a model's facts `Thinking`, `FactsThinking`, `PreferredShape` and `AddThinkingFor`; deferred tools: `FromItemsLoading`, `ClaudeVersion`; forced tool choice per model: `Policy`, `Forcing`, `CheckForcing`, `AddToolChoice`, `StructuredCall`, `StructuredStream`, `RefusalRetry`, `ToolChoiceWarning`; `MatchRefusal`, its refusals of a thinking shape or an effort (0062-MADR D4) | `llmprovider`, `internal/wire` |
| `llmprovider/internal/wire/generatecontent` | Gemini's generateContent wire, with its thinking shape: `SystemInstruction`, `Contents`, `Decode`, `Events`, `ThinkingConfig`, and from a model's facts `Thinking`, `FactsThinking`, `PreferredShape` and `ThinkingConfigFor`; `MatchRefusal`, its refusal of a level (0062-MADR D4, amendment "Phase 3's google-route levels, and 0013's B9") | `llmprovider`, `internal/wire` |
| `llmprovider/internal/wire/deferral` | how a request's deferred tools are sent, decided once for every encoder: `Wire`, `Form`, `Of`, `ForRequest`, `Deferring`, `Tools`, `Listed`, `Loaded`, `SearchLoads`, `SearchName`; `Warning` and `Warnings`, the `WarningDeferralEmulated` a form earns; and Grok's dispatch: `UseTool`, `DispatchTool`, `Dispatched`, `Loads` and `CheckDispatch` (0040-MADR D1 to D7) | `llmprovider`, `internal/wire/messages` |
| `llmprovider/catalog` | `List`, `Catalog`, its `Menu` of `MenuEntry` with each `Caveat` (0041-MADR D3), `ListRaw` with its `RawListing` and `RawModel` (0041-MADR D9), `Static`, `Rank`, `SortByRank` (0070-MADR D1), `Search`, `Match` and its `Why`, `Catalog.Search` (0061-MADR, amendment "Model search, rebuilt"), `Label`, `LabelName` and `LabelNote` (0070-MADR D2), `Profile`, `Metadata` and `WithMetadata`, the models.dev document a caller hands in (0093-MADR D1), `KiloModelCapabilities`, `ValidateOllamaURL`, `ObservedWorkload`, `ListSource` (`ListLive`, `ListStale`, `ListStatic`), `Catalog.Source` and `Catalog.FetchedAt`, and the options `WithProfile`, `WithWorkload`, `WithLastGood`, `WithKiloOrganization` and `WithClaudeWorkspace`; model metadata (0033-MADR D1, D3): `ModelInfo`, `ModelReasoning`, `ModelCost`, `ModelRates`, `ModelCostTier`, `Field`, `Modality`, `ModelStatus`, `ParseMetadata`, and `Metadata`'s `Model`, `Models`, `Encode` and `Name`; the resolver: `Layer`, `LookupModel`, `CachedModel`, `CachedFacts` and the option `WithModelLayer`; `Cache`, its `Close` (0071-MADR D1, D2) and the option `WithCache` (0048-MADR D1), shared as `WithModelLayer` is; a model's limits with every source's evidence (0089-MADR D1 to D3): `Limits`, `Fact`, `Evidence`, `LookupLimits` and `CachedLimits`, read from the caller's layers, the listing, Claude's one-model read, Ollama's `/api/ps`, the ChatGPT backend's listing, the models.dev document the call hands in (0093-MADR D2, D7), `Limits.Required` from OpenCode's route table in `internal/opencoderoute`, and a cap passed back with `llmprovider.WithLimitObservations` as the evidence "remembered" (0089-MADR D5), a cap the memo keeps as "observed", bounding `Limits.Output` and, for a streamed call, `Limits.StreamedOutput` (DL76), and the Messages route's fallback, carried in the call's own `Limits.RouteFallback` (0093-MADR D7), the smallest limit a current model on the route is stated to take, the retired list excluded (DL51, DL77); a `chatcompat` provider's listing and lookups, by its `WithID` (0061-MADR E1), with a recorded dialect's details (`dialect.go`) and models.dev's facts by canonical id (`canonical.go`) (0061-MADR E2) | `llmprovider`, `auth`, `internal/chatgpt`, `internal/kiloendpoint`, `internal/listlimit`, `internal/transport`, `internal/cacheref`, `internal/nilsource`, `internal/compatid`, `internal/compatdialect`, `internal/opencoderoute`, `internal/limitmemo`, `internal/retired` |
| `internal/kiloendpoint` | `Resolve`, `Route`, `Organization` and Kilo's base URL, and the refusal (`CheckToken`, `ErrEmbeddedURL`) of a key that begins as a URL it embeds none of, or that names a user or holds `@` after the first colon following `://`, so that it is sent nowhere (0107-MADR VB47, VB48), for `catalog`, `providers/kilo`, the Kilo device login and `internal/signinflow`; it is in the module's own `internal` directory, not `llmprovider`'s, so that `internal/signinflow`, and through it `wizard` and `llmprovider/x/signin`, decide whether a credential has an organization by the rule the listing's URL is built by (0080-MADR D4) | the standard library |
| `llmprovider/internal/toolschema` | `Form` (`None`, `Grok`, `OpenAI`, `Anthropic`, `Google`, `Gemini`), `Read`, `References` and its result `Refs`: whether a reply is a service's refusal of a tool's schema in one of the five forms recorded (Grok's tag, OpenAI's code, Anthropic's `tools.N.` path, the Google route's phrase, Gemini's `function tool '<name>'`), and the names and positions its message gives, for `llmprovider`'s classification and `internal/wire`'s `NameRefusedTool` (0084-MADR D3; 0095-MADR FU11) | the standard library |
| `llmprovider/internal/nilsource` | `Is`, which tells a typed-nil `TokenSource`, a nil pointer, map, slice, func, chan or interface held in a non-nil interface, from a value, for `ResolveOptions` and the catalog's entry points (0050-MADR D1, D2) | the standard library |
| `llmprovider/internal/listlimit` | `Value`, `catalog.WithLimit`'s option value, `Of`, which reads it from a provider's options, and `Cut`, for `catalog` and the providers that cut their own fallback listings with it (0038-MADR A3) | the standard library |
| `llmprovider/internal/compatdialect` | `Entry`, `Dialect`, `Table`, `Threshold`, `Score` and `Of`: which server a `GET {base}/models` reply is from, by its entries' marks, for `catalog`'s details readers and `chatcompat.Discover`'s labels (0061-MADR E2, E5) | the standard library |
| `llmprovider/internal/compatid` | `Value`, `chatcompat.WithID`'s option value, `Of` and `For`, which read it from options' values, for `catalog` and `providers/chatcompat`, so that neither imports the other (0061-MADR E1) | the standard library |
| `llmprovider/internal/cacheref` | `Value`, `catalog.WithCache`'s option value: a `catalog.Cache`'s store, its `transport.ProbeStore`, its `messages.Refusals`, its `wire.Learned` and its `limitmemo.Memo`; `New`, a whole one; `From`, which reads it from a listing's or a provider's options; `ProbeStore`, `LearnedRefusals`, `LearnedThinking` and `LimitMemo` (0048-MADR D1; 0049-MADR D3; 0062-MADR D5; 0089-MADR D5) | `internal/transport`, `internal/wire`, `internal/wire/messages`, `internal/limitmemo` |
| `llmprovider/internal/limitmemo` | `Memo`, the memo of validated output caps: `New`, `Keep`, `Cap` and `Observe`, which drops a cap a response's output passed; `Key` (provider, base URL, scope, model, and stream or plain); `Bound` (256), oldest dropped; never on disk; a nil `Memo` is the process's; one per `catalog.Cache`, through `internal/cacheref` (0089-MADR D5, DL38, DL39); per model, the id a one-model read resolved it to (V6) and the route's fallback (DL51, DL77), which the catalog writes and a provider reads; `Off`, `WithoutLimitLearning`'s value (DL73) | the standard library |
| `llmprovider/internal/chatgpt` | a ChatGPT session's `BaseURL`, `IsSession`, `SetHeaders` and its header names, `ClientVersion`, and `ModelsRequest`, the Codex backend's listing request; a plan session's `IsPlanSession` and `PlanModelsRequest`; for `catalog`'s `ListRaw` and `providers/openai` (0041-MADR D9; 0043-MADR D5). Both listings' parsing, `CatalogModel`, `PlanSlugs` and `CodexSlugs`, with `ErrPlanListedNone` and `ErrCodexListedNone` for a listing that keeps no entry, for `providers/openai` and `catalog`'s `List` (0100-MADR D2) | `llmprovider`, `auth`, `internal/transport` |
| `llmprovider/internal/opencoderoute` | OpenCode's route snapshot, `Snapshot` (the embedded `routes_snapshot.json`), and its table, `Table`, `BuildTable`, `Heuristic`, `ForNPM` and `Of`: the wire format the Zen and Go gateways expect for a model without the models.dev document; for `providers/opencode`'s routing and `catalog`'s `Limits.Required` (0089-MADR DL74) | `llmprovider` |
| `llmprovider/ownerperm` | public and stable (0103-MADR X7): `EnsureDir`, `SecureFile`, `CurrentUser`, `User`, `ForeignOwnerError`, `ErrLink`, `ErrWrongKind`, `Option` and `WithSystem`, for `auth`'s `FileTokenStore` (0103-MADR D5) and callers outside the module (gobble-cli): modes 0700 and 0600 on Unix, where an existing directory must be the user's and not a symlink, and loses every group and other bit; on Windows the user as owner and a protected DACL, checked and written through handles opened without following a reparse point, an Administrators-owned leaf taken over only with no link in its path, a converged path not written, through `syscall` bindings that `mkwinsyscall` generates into `zsyscall_windows.go` (0103-MADR D1 to D6) | the standard library |
| `llmprovider/internal/filelock` | `TryLock`, `Unlock` and `ErrLocked`, for `FileTokenStore`'s refresh lock: `flock` on Unix, `LockFileEx` on Windows through `syscall` bindings that `mkwinsyscall` generates into `zsyscall_windows.go`; the operating system releases a lock when its file is closed or its process ends | the standard library |
| `llmprovider/internal/transport` | `DefaultClient` and `Config`, over the transports the process keeps; `Identity` and its User-Agent, `BuildVersions`, `ParseRetryAfter`, `RetryAfter`, `RateLimitReset`, and `RetryAfterAt` and `RateLimitResetAt`, which also return the instant a header named; `ProbeGenerateHealth`, and `ProbeGenerateHealthCached` with its `ProbeStore`, `NewProbeStore`, `ProbeKey` and `Fingerprint`; `Unsendable`; `ReplyReader`, the idle and size limits on a reply, and `AfterReply`, the mark `WithRetry` retries once; `AfterEvent`, the mark of a `Generate` read over the stream that failed after its first event, which `WithRetry` does not retry (0088-MADR ST88a) | the standard library |
| `llmprovider/internal/wirecase` | G-wire's scenarios and canned replies through the new API, shared by the provider packages' tests | `llmprovider`, `internal/wiretest` |
| `llmprovider/internal/retired` | `IDs`, the retired model ids by provider, each with why (0033-MADR D4) | `llmprovider` |
| `llmprovider/internal/catalogtool` | `Propose`, the maintainer tool's proposals: ids to remove from a static list, and models to add | `llmprovider`, `catalog`, `internal/retired` |
| `llmprovider/internal/cmd/catalogs` | the maintainer tool's command, `go run ./llmprovider/internal/cmd/catalogs`: it reads the models.dev document `-doc` names, required (0093-MADR D6), and each keyed listing, and prints the proposals; `-snapshot` records the ranked listings, and `-firstparty` the first-party listings, every page, redacted | `llmprovider`, `catalog`, `internal/catalogtool`, `internal/transport` |
| `llmprovider/internal/cmd/sdkaudit` | the API audit, `go run ./llmprovider/internal/cmd/sdkaudit`: the measures of 0048-MADR as JSON, or with `-check` the violations of R50–R52, from the source by `go/ast`; it changes nothing | the standard library |
| `internal/ambientcheck` | `TestNoAmbientState`, which parses every non-test source for environment reads and global logging; no package API | the standard library |

## Package graph

Each package imports only packages on a lower row. Every package may also use
the standard library; only `wizard` uses anything else, `golang.org/x/term` and
`golang.org/x/sys`, and
`wizard`, `llmprovider/x/signin` and `internal/signinflow` may also import the
nested module `authcontract`.

```text
wizard
providers                     Default(), New(id, …)
providers/<id>                one package per provider or gateway family
catalog   internal/wire/<format>   llmtest
internal/chatgpt              a ChatGPT session's headers and listing request, and a plan session's
llmprovider/x/signin          experimental: Methods, Start, SignIn, Credential, VerifyKilo, ErrorKindOf
internal/signinflow           the step engine under x/signin: steps, answers, pastes, Kilo's profile check
auth
internal/wire
llmprovider                   the contract
internal/transport   internal/redact   internal/kiloendpoint   internal/listlimit   internal/filelock
ownerperm                     public: a directory and its files private to the user (0103-MADR)
```

`internal/wiretest`, `llmprovider/internal/wirecase` and
`internal/ambientcheck` serve tests only, and nothing else imports them.

## Data flow

### A generation

1. **Construction.** The caller builds a provider with `providers.New(id,
   opts...)`, a `Registry`'s `New`, or the provider package's own `New`. It
   resolves its options with `ResolveOptions(id, opts)` into read-only
   `Settings`, and refuses a foreign or malformed option with
   `ErrInvalidRequest`. Construction makes no network call.
2. **Checks.** `Generate(ctx, req)` first runs `Capabilities.Check(req)`. An
   unsupported need fails with `ErrUnsupported`, and an invalid value with
   `ErrInvalidRequest`, before anything is sent.
3. **The request.** The provider encodes `req` in its wire format, from
   `internal/wire/<format>` or its own package. It asks its `TokenSource` for
   a `Token`, sets it with `Token.Apply`, and sends the request with the
   `Settings` client and `User-Agent`.
4. **The reply.** A failure status becomes an `*APIError` through
   `ClassifyHTTPError`. A failure inside a 200 event stream becomes one
   through `ClassifyStreamFailureBody`, which reads the stream's error object
   with the same parser (0072-MADR D3). After a 401, an `InvalidatingSource` is invalidated,
   by the refused token when it is a `TokenInvalidator`, and the request sent
   once more. A success is decoded into a `Response`:
   `Output`, `FinishReason` and `Usage`.
5. **Around it.** `WithRetry` wraps a provider and retries by the error's
   kind, and `WithRetryNotify` also reports each wait to a callback; a
   provider that lists models still does, through it, and it does
   not stream natively: `Stream` over it runs its `Generate`, so a failure
   is retried whole. `WithStreamRetry` streams natively over a provider
   that does: it retries a failure before the first event, and passes
   every event after it through, a failure there ending the stream
   (0051-MADR). `Stream` uses a provider's own `Streamer`: every
   built-in provider asks its wire for an event stream and yields each event
   as it arrives (0031-MADR). A provider without one runs `Generate` and
   emits its result as events.

### A listing

`catalog.List(ctx, id, src, opts...)` resolves the same options, fetches the
provider's model list, and curates it into a `Catalog`. Every provider ranks
by `Profile`, with the models.dev document the call hands in with
`WithMetadata`, if any (0093-MADR D2);
OpenAI, Claude, Gemini and Grok rank by their name curators only with no
document (0041-MADR D4). A listing read in the last ten minutes, for the
same provider, base URL, Kilo organization or Claude workspace, and
credential, is ranked again with no request, and callers at once share one
fetch, and its result, a
failure included; a caller that is cancelled ends only its own wait
(0053-MADR D4). A transient failure
(a timeout, a 5xx, a rate limit, a network error) serves the last good
listing, at most 24 hours old, or one the caller kept and hands in with
`WithLastGood`: `Source` is `ListStale`, `Live` stays true, `Err` is the
failure, and `FetchedAt` says when it was read. Any other failed fetch
gives the static catalog (`ListStatic`), with the failure in `Err`. Ollama
lists every time, and returns its errors (0041-MADR D6, A6). A
listing in which every model has a caveat stays live (on Ollama, a caveat
other than `CaveatNoTools`), with an empty `Recommended` and the listing in
`Usable` to search. A provider's own
`ListModels` (`ModelLister`) returns its listing, probed by default where the
provider probes.

An OpenAI ChatGPT session lists the Codex backend, and a ChatGPT plan
session the platform's `models` array, with the requests and the parser of
`internal/chatgpt`, which the openai provider's `ListModels` uses too. No
static catalog stands in for a session: a valid listing of nothing is live
and empty, a reply that cannot be used is an empty catalog with an `Err`
matching `ErrIncomplete`, and any other failure is an empty catalog with
its `Err`, or the last good listing after a transient one. A session's
listing is cached under its kind and ChatGPT account, else its token, so a
refresh keeps it, and so are its limits reads. The slugs the metadata
document covers rank by their facts; the rest keep the session's order
(0100-MADR D2 to D4, D6). A session's entries state their display name,
window (`context_window`, else `max_context_window` when `context_window` is
absent or null), input modalities and
the reasoning efforts the SDK defines as listing facts, hidden entries
included. `CachedModel` and `CachedFacts` find them under the session's key.
A field absent or of another shape states nothing, and a session's limits
do not count the listing's window, so of the service's sources only the
backend read states it (0100-MADR FS1 to FS5).

`catalog.ListRaw(ctx, id, src, opts...)` sends the same requests through
the same code, with a recording transport over the caller's, and returns
the listing as the provider sent it: every page byte for byte, and each
entry of the pages' model arrays with the provider's own id (0041-MADR D9).
It filters, ranks and caveats nothing, reads no metadata document,
neither reads nor writes the listing cache, and never falls back: a failed
page is its error. It renews a refused credential once, as `List` does.
A ChatGPT session lists the Codex backend, with the request the openai
provider sends (`internal/chatgpt`); a ChatGPT plan session reads the
`models` array of the platform's `/models`; Ollama's listing is `/api/tags`
alone.

Listing pages are read up to 8 MiB. The SDK fetches no metadata document
(0093-MADR D6): a caller downloads one, such as
`https://models.dev/api.json`, reads it with `ParseMetadata`, up to 32 MiB,
decoded as it streams in, and hands it in with `WithMetadata`.

### Model metadata

`catalog.LookupModel(ctx, id, src, model, opts...)` returns a `ModelInfo`.
That holds the model's limits, modalities, capabilities, reasoning
descriptor, prices in USD per million tokens (with a list of tiers), and
lifecycle. It is merged field by field from three kinds of layer, a later one
winning (0033-MADR D1 to D3):

1. **models.dev's document,** the one the call hands in with
   `WithMetadata` (0093-MADR D2); with none, this layer is empty. Nine
   sections are read: the four open catalogs', and `openai`, `anthropic`,
   `google`, `xai` and `kilo`.
   - A parsed document keeps each section's bytes.
   - `canonical_model_id` is `CanonicalID`. A gateway model's missing
     `cache_read` comes from its canonical model's first-party entry
     (0041-MADR D1).
   - `ParseMetadata` reads a document the caller downloaded or persisted,
     decoding every section now; it is the only way to make one.
   - `Metadata.Encode` writes the sections back as they were read,
     losslessly.
2. **The provider's listing,** when a `TokenSource` is given: the fields
   each listing is authoritative for, decoded from the replies `List`
   already reads.
   - Anthropic: limits, capabilities and release date, never its lifecycle.
   - Gemini: limits and thinking.
   - xAI: window, efforts, prices, from cents per 100 million tokens, and
     release date.
   - Kilo: window, output cap, prices from per-token strings, expiration
     and release date.
   - Together: window and prices.
   - OpenAI: shutdown date and release date.
   - Hugging Face: release date.

   A listing's date is read only where it was measured to be a release
   date, and never when every dated row shares one, or from a zero
   (0041-MADR D1; 0041-PLAN Phase 2).
   - Ollama: window, capabilities and what it writes, from one model's
     `/api/show`; what it writes from `/api/tags` when that reply fails
     (Ollama v0.30.0 on).
3. **The caller's layers,** given with `WithModelLayer`. Any `Layer` is
   one, `Metadata` among them.

`ModelInfo.Has` says whether a layer set a field, so a known zero, such as a
free price, is told apart from an unknown value. `SourceOf` names the layer.
`Known` is how a layer marks the fields it sets. `ModelCost.RatesFor` picks
the highest tier the input exceeds. `Cost.Tiers` merges as a whole.

A listing's metadata is cached for ten minutes, keyed by provider, the base
URL the listing reads, the Kilo organization or Claude workspace, and a
fingerprint of the credential, never the credential itself (0064-MADR D2).
No base URL is the provider's default, so a `List` with none and a
provider's request, which names its default, share an entry.
Claude's lister reads `/v1/models` under a base with or without `/v1`
(0041-MADR A8). `List` fills the cache too. `CachedModel` answers from the caches, the caller's
layers and its document without waiting, and starts a refresh where one is missing or stale.
`CachedFacts` is what a request reads (0041-MADR D1, A3): the same merge,
from the caches, the layers and the document given to the provider's `New`
(0093-MADR D2, Q4), starting no fetch. A provider passes its request's
own token, so its token source is asked once per request. The openai
provider passes an API key's token as a key, and a ChatGPT or plan
session's with the session, through `internal/chatgpt`'s
`WithRequestSession`. So a session's request reads its listing's facts under
the session's key: its efforts, and for a ChatGPT session its input
(0100-MADR FS6 to FS8). Every built-in
provider reads it once per request for its output limit and the efforts
the model takes; Claude and OpenCode's messages and google routes for the
thinking shape; and Together, Hugging Face and Ollama for the replay field,
`ModelReasoning.ReplayField`. A
refusal the model returned outranks the facts: the effort and the thinking
shape sent are those it has not refused, then those its facts list, then
the request's (0062-MADR D2, D3). With no facts, the request decides.

These caches, and the probes', are the
process's, shared by every listing and provider, unless a caller gives
`catalog.WithCache(&c)` (0048-MADR D1). A `catalog.Cache` holds its own
listings, probe results, learned forced-choice
refusals (0049-MADR D3) and refused thinking settings (0062-MADR D5), shared
only by the listings and providers given it;
`providers.DefaultWith(catalog.WithCache(&c))` gives it to every built-in a
`Registry` builds. `c.Close(ctx)` ends its life. It stops the listing
fetches and probe runs that the cache would start,
cancels those in flight, and waits for them. After it, `List` and the
lookups refuse, and the cached reads answer from what the cache holds
(0071-MADR D1, D2). An `OAuthSession`'s refresh is the session's, so a
caller that owns both calls `Close`, then the session's `Wait` (0071-MADR
D3). `internal/cacheref` carries it in the option's value: the
catalog's store, a `transport.ProbeStore`, which each provider reads in `New`
and passes to `wire.ProbeHealth`, a `messages.Refusals`, which Claude and
OpenCode give to their forced-choice policy, and a `wire.Learned`, which
every provider gives to each request's `wire.Learner`.
A model no layer knows is not an error; a failed source is joined into
`LookupModel`'s error, beside what the other layers set.

### The wizard

`ConfigureLLM` reads the menu from `Options.Registry`'s descriptors. It takes
the credential from the `Prompter`, from `Options.LookupEnv`, or from a
sign-in. A sign-in's session is saved to `Options.TokenStore` once the
listing, and for Kilo with no organization its profile (below), has not
refused it and the run's context has not ended, after any refresh the
listing left running: right after that check for `ResolveCredential`, and as
the last step of `ConfigureLLM`, after its model and fallback questions
(0081-MADR D5). A refused sign-in, a cancelled one and an abandoned
`ConfigureLLM` leave the store as it was. The save binds the session to
the store with `(*auth.OAuthSession).UseStore`, under the session's lock,
because a refresh the listing started may still be using it. It lists the
models with `catalog.List`, adding `Options.ProviderOptions`. Two cases go through
a provider's own `ListModels` instead, built from the registry: a ChatGPT
session, through `openai`, and an id that `catalog` does not list, such as a
third party's. The menu recommends the whole curated list, best six first,
cut on every path to `Options.ModelLimit` when it is positive; the wizard
passes it to `catalog.List` as `catalog.WithLimit`. It then asks for the
model and fallbacks, and returns a `Result`. A model search on a listing
`List` built is `Catalog.Search`, facts and all; its matches show ten at a
time, each with its facts and why it matched, under a title that counts
them (0061-MADR, amendment "Model search, rebuilt", S4). The caller builds its provider from that `Result` and,
for a session, from the store.

## The contract

`llmprovider` holds the generation contract (0015-MADR D3–D10):

- `Provider` is `ID`, `Capabilities` and `Generate(ctx, *Request)
  (*Response, error)`. `GenerateText`, `GenerateToolCall` and
  `ProbeReasoning`, one generation at `EffortMax` that returns the refusals
  the provider learned from it (0062-MADR D7), are functions over any
  `Provider`.
- `Capabilities` gives each of `Tools`, `ForcedToolChoice`, `Reasoning`,
  `Continuation`, `NativeStreaming` and `Images` as `Unsupported`,
  `BestEffort` or `Supported`. `Capabilities.Check(req)` validates a request
  and refuses an unsupported need before any network call, with
  `ErrUnsupported`.
- Two tool flags are sent only where a wire has the field (0032-MADR
  D1–D3). Each provider's package doc names the wires that do not send
  them.
  - `Tool.Strict` is a `*bool`; nil sends nothing.
    - Set, it is `strict` on Responses (`openai`, `grok`, OpenCode's
      `responses` route).
    - It is the tool's `strict` on Messages (`claude`, OpenCode's
      `messages` route; 0034-MADR D4).
    - It is `function.strict` on Chat Completions for `huggingface`,
      `kilo`, `together` and OpenCode's `chat_completions` route.
    - Interactions, generateContent and `ollama` do not send it.
  - `FunctionCallOutputItem.IsError` marks a failed call's result.
    - It is `is_error` on Messages and on an Interactions `function_result`.
    - On generateContent, the result is sent as `response: {"error": …}`
      in place of `{"output": …}`.
    - Responses and Chat Completions have no such field, so the `Output`
      is sent as written. No wire rewrites it.
- `Request.Cache` (`CacheShort`, `CacheLong`; zero asks for nothing) asks
  the service to cache the prompt (0039-MADR). An unknown value is refused
  before the network. Each wire asks in its service's way, and a request
  without it is sent unchanged:
  - Messages (`claude`, OpenCode's `messages` route): the top-level
    `cache_control` and one breakpoint, on the system prompt (then one text
    block) or else the last tool, both with `ttl` `5m` or `1h`.
  - Responses (`openai` with an API key, `grok`, OpenCode's `responses`
    route) and `together`: `prompt_cache_key`, the provider's session id.
    The ChatGPT backend sends it on every request.
  - `kilo`: OpenRouter's top-level `cache_control` for an `anthropic/`
    model.
  - Interactions, generateContent, `huggingface`, `ollama` and OpenCode's
    `chat_completions` route send nothing for it.
- `Stream(ctx, p, req)` streams from every provider: a provider's own
  `Streamer`, or `Generate`'s result as events. Only `EventDone` carries a
  `Response`, and it comes last; what a native stream yielded before a
  failure is not a response. Every built-in provider declares
  `NativeStreaming` `Supported`, except both OpenCode gateways, which
  declare `BestEffort`: their `google` route was measured on Google's own
  endpoint, and Zen's routes stand on Go's measurements. Each wire's
  decoder yields text deltas (a refusal's included) as `EventTextDelta`
  and, where the wire streams them, reasoning deltas as
  `EventReasoningDelta`: Responses' reasoning summary and reasoning text
  (0091-MADR ST67), Messages'
  `thinking_delta`, Chat Completions' `reasoning_content` or `reasoning`;
  generateContent and Interactions stream none. It yields each item as
  `EventItem`, and `EventDone` carries the `Response` that wire's `Decode`
  returns for the same answer. A call's arguments arrive only in its item
  (0031-MADR D2, E3). Each text delta and the `EventItem` of the message
  item it builds carry one `Event.ItemKey`, opaque and per stream: from the
  item's id or `output_index` on Responses, the content block's index on
  Messages, the step's index on Interactions, the joined part's place on
  generateContent, the one choice on Chat Completions, and the message's
  place in the output on `Stream`'s fallback; every other event carries
  none (0097-MADR D1 to D3). A Chat Completions stream asks for its usage
  (`stream_options.include_usage`, E5). A Responses stream also takes, at
  its terminal event, completed or cut, each item the terminal response
  carries that no `output_item.done` delivered, paired by id, then by
  `output_index` within one type, then in order within one type, and
  yields it after the delivered items, before `EventDone`; a completed
  stream that announced a message, a call or a client tool search and
  delivered it neither way is `ErrProviderUnavailable`, naming
  `item_not_finished` (0092-MADR D1, D2, ST11). Past `MaxStreamIndex`
  items, it takes nothing, keeps what the `.done` events gave, and does
  not run the `item_not_finished` check (ST33). An item announced twice
  is counted once: the same id, else the same call id, else the same
  `output_index` and type (ST34, ST38). On a cut, the item the limit fell
  on is the terminal `output`'s last, the server's order (ST37), and a
  call announced and never finished is named in a `WarningToolCallCut`,
  matched to a finished item by its call id, else its id (0088-MADR
  ST115, ST116). On `chatcompat`'s
  `WithResponses` path, a reply finished as completed whose `output_tokens`
  reached the limit sent is a cut, decided before that check (0091-MADR
  ST55, ST65); a refusal there finishes `content_filter`, any call
  announced and never delivered named (ST70, ST74).
- `Response.Warnings` holds typed, non-fatal notes, nil when the request
  was sent as asked: `WarningForcedChoiceDegraded` when a forced tool choice
  went as `auto`; `WarningForcedChoiceLearned` when a model's refusal of
  forcing was learned (0034-MADR D7); `WarningDeferralEmulated` when
  deferred tools were not sent in the service's own form (0040-MADR D7);
  `WarningEffortDegraded` when an effort was not sent as asked, because the
  model's facts do not list it or the model refused it (0061-MADR D3;
  0062-MADR D3); `WarningReasoningLearned` when a model's refusal of a
  thinking setting was learned, its `Refused` the value a caller passes back
  with `WithReasoningRefusals` (0062-MADR D6); and `WarningImageDropped`
  when an image was not sent, `ollama` and OpenCode's `google` route
  dropping an image by URL (0061-MADR D5). A provider sets the last
  four on the request it builds (`wire.Call.Warnings`),
  and `Post` and the stream add it to the response. A stream carries them
  on its `EventDone` response. Errors stay errors.
- An `ImageItem` is sent in each wire's form, joined to the user's turn
  just before it (0061-MADR D5): Messages' `image` block (`claude`,
  OpenCode's `messages` route); Chat Completions' `image_url` part, an
  object, or for `ollama` a string, as Ollama documents it (`chatcompat`,
  `huggingface`, `kilo`, `together`, `ollama`, OpenCode's
  `chat_completions` route); Responses' `input_image` (`openai` with a key,
  `grok`, OpenCode's `responses` route); Interactions' `image` block
  (`gemini`); generateContent's `inline_data`, an image's bytes only
  (OpenCode's `google` route). `Capabilities.Images` is `Supported`, except
  `ollama` and both OpenCode gateways, `BestEffort`, and an OpenAI plan
  session, `Unsupported` until a live test of its own; a ChatGPT session
  took images live (0061-MADR, amendment "Q11's live result"). A model whose facts state its input without image is
  refused before the network, with `ErrUnsupported`; `grok` refuses a GIF
  or a WebP, which xAI does not take.
- A model that refuses a forced tool choice is known by layer: the
  caller's `WithModelForcedChoice`, then the providers' dated table matched
  on a normalised id, then a refusal learned this process (0034-MADR D9).
  `ToolChoiceRequired` on such a model fails before the network, with
  `ErrUnsupported`, unless `WithForcedChoiceFallback(ForcedChoiceDegrade)`
  opts in to sending it as `auto` (D10). A forced named tool, and so
  `GenerateToolCall`, goes to such a model as structured outputs, with the
  tool's schema as `output_config.format`, its open objects closed in a
  copy, and comes back as its `FunctionCallItem`: not degraded (D8, Q9).
  A refusal from a model no layer knows is learned in `wire.Send` and
  `wire.StreamEventsRetry`, the openers beside `wire.Reauth`, through
  `messages.RefusalRetry`. The request is built again and sent once more for
  a named tool, or for `ToolChoiceRequired` under `ForcedChoiceDegrade`.
  Otherwise the refusal is returned as `ErrUnsupported`. A stream is resent
  only when it fails to open, before any event (D3).
- A request's thinking settings are decided in order by what the model
  refused, the memo's and the caller's `WithReasoningRefusals`, then its
  facts, then the request, and no rule of model names (0062-MADR D2; R56):
  the effort along `wire.Ladder`; and on the Messages wire and
  generateContent the shape, the facts' or the request's, else the other
  when the model refused it (`Learner.Shape`, D3). A refusal of the effort
  or the shape sent is read by its wire's matcher, built from the refusals
  0062-PLAN recorded, learned by `wire.Learner` in `wire.Send` and
  `wire.StreamEventsRetry`, and the request built again, at most
  `wire.MaxSends` (7) sends in all, a forced-choice refusal counted in them;
  a stream is sent again only before its first event (D4, D5). Ollama has
  no matcher, no refusal of an effort it can send having been recorded, and
  learns nothing; a refusal passed back still steers it (0062-MADR,
  amendment "Phase 5's Ollama cases").
- The memo, `wire.Learned`, is a `catalog.Cache`'s, or the process's: keyed
  by provider, base URL without a trailing slash and the model in lower
  case, it holds at most 256 models, the oldest dropped, and is never
  written to disk, so a restart forgets it. A caller keeps what it wants as
  each `WarningReasoningLearned`'s `Refused`, and passes it back on its next
  start; `llmprovider.ProbeReasoning` learns a model's refusals ahead of
  use, with one generation at `EffortMax` (0062-MADR D5 to D7).
- `Response.Usage` is decoded from every wire format that reports it. A
  total holds its part: `InputTokens` includes `CachedTokens`, and
  `OutputTokens` includes `ReasoningTokens`. Anthropic's cache reads and
  writes are added to the input, and Gemini's thoughts to the output.
  Anthropic's reasoning count is `output_tokens_details.thinking_tokens`,
  which a stream sends on its last `message_delta` (0037-MADR). Chat
  Completions reads the cache read from
  `prompt_tokens_details.cached_tokens`, `prompt_cache_hit_tokens`, a
  top-level `cached_tokens`, then a top-level `cache_read_input_tokens`,
  the first present.
  `CacheWriteTokens`, the part of the input written to the cache, does not
  overlap `CachedTokens` (0036-MADR):
  - **Messages:** `cache_creation_input_tokens`, with
    `cache_creation.ephemeral_1h_input_tokens` as `CacheWrite1hTokens`;
  - **Responses:** `input_tokens_details.cache_write_tokens`;
  - **Chat Completions:** `prompt_tokens_details.cache_write_tokens`, else
    Kilo's top-level `cache_creation_input_tokens`;
  - **generateContent** and **Interactions** report no write, so both
    counts stay zero there.
- `Option` configures construction. A provider package's `New` resolves its
  options with `ResolveOptions(id, opts)`, which refuses an option scoped to
  another provider (`ScopedOption`). A shared option (`SharedOption`), such
  as `catalog.WithCache`, every provider takes; its value is in
  `Settings.Values` for a provider that reads it (0061-MADR, amendment
  "Phase 4's options"). `For(id, opts...)` scopes options to
  one provider: they apply after the rest when building `id`, and are
  skipped for any other, so one list can build every provider. The resolved
  `Settings` are read-only. `chatcompat.New` resolves twice: under its own
  scope, to read `WithID`, then under that id.
- `APIError` carries a `Kind`, one of the sentinels. `ErrContextOverflow`
  sits beneath `ErrInvalidRequest`; it is classified from the service's
  error type, or from a message table taken from pi's `overflow.ts`
  (`context_overflow.go`). An overflow whose completion alone fills the
  context is `ErrInvalidRequest`: shortening the input cannot help. A 403
  is `ErrNotPermitted`, a refusal of what the key may do, so it is neither
  renewed nor resent; every provider refuses a key with a 401 or a 400.
  Grok's 400 `invalid-argument` naming an API key is `ErrAuthFailure`.
  Anthropic's 400 for a key not scoped to a workspace that names none is
  `ErrWorkspaceRequired`, and its 400 for a malformed workspace ID and 404
  for one the key may not use are `ErrWorkspaceNotFound`, both beneath
  `ErrInvalidRequest`, matched by type and phrase for Claude alone
  (0064-MADR D3). A failure inside a 200 with no known code is classified
  by its OpenAI- or Anthropic-style error type.
  `ErrToolSchemaRefused` is a service's refusal of a tool's schema, beneath
  `ErrInvalidRequest` and terminal: sending the conversation without that
  tool can succeed, which is the host's decision, and the SDK drops,
  rewrites and resends nothing (0084-MADR D1, D5). It is matched by service
  and marker, on every route of the service whose reply carries the marker,
  in an HTTP error reply only: Grok's 400 `invalid-argument` holding the tag
  `[invalid_client_tool_schema]`; the code `invalid_function_parameters` on
  OpenAI (its API key, its ChatGPT session and its plan session) and on
  OpenCode, recorded on OpenAI's and on OpenCode Zen's Responses routes;
  Anthropic's `invalid_request_error` whose message begins `tools.N.` and
  holds `input_schema`, for Claude alone, since OpenCode's Messages route was
  recorded with no refusal; and OpenCode Zen's Google route's
  `INVALID_ARGUMENT` naming a `functionDeclaration parameters schema`; and,
  on Gemini, the Interactions API's `invalid_request` whose message holds
  `Invalid schema in function tool '<name>'` (0095-MADR FU11). The other
  recorded refusal, OpenCode Zen's Google route's of `additionalProperties`,
  which names no tool, is not read (0095-MADR FU12).
  A refusal a service has reworded, or one in another route's form, stays
  `ErrInvalidRequest`; a failure inside a 200 or a stream keeps today's kind; a reply marked
  `x-should-retry: true` is `ErrProviderUnavailable`, and one that says the
  prompt is too long is `ErrContextOverflow`, as before. `APIError.Tool` is
  the refused tool's name when the service named exactly one tool the
  request sent, read only from the tools the request's body held after
  deferral (Anthropic's position is into the list as sent, and a tool a
  native deferral sent inside `tool_search_output`, or the Search tool, is
  held), and is empty when it named none, several, or one not sent
  (0084-MADR D2 to D4, and the rulings on N2 to N6).
- `WithRetry(p, RetryPolicy{…})` retries what `Retryable` allows, waiting as
  long as the service asks with up to a tenth more, up to a cap. It is not a
  `Streamer`: a stream through it is buffered so that it can be retried, and
  a caller that wants text as it arrives streams from the provider itself
  (0031-MADR D6). A 429
  whose headers and body name no delay waits for the longest rate-limit
  reset header the service sent. A failure while reading a reply, a
  failure the service reports inside a stream (0053-MADR D3), or one
  after the request was written, is retried at most once per call
  (0021-MADR D1, 0028-MADR D-H1); one before the request was written, as
  often as the policy allows. A wait past the context's deadline returns the error at once.
  A TLS certificate the client refuses, and HTTP 501 and 505, are not
  retried: the same request meets the same answer (0068-MADR D2).
  A cap a retried attempt's `*APIError` carried in `Observed` goes to the
  final result: a `WarningLimitLearned` on the response unless one for the
  same model, base URL and scope is there, else the final `*APIError`'s
  `Observed` where zero (0089-MADR DL88); `WithStreamRetry` does the same.
- `WithRetryNotify(p, policy, notify)` is the same wrapper, which calls
  `notify` with a `RetryNotice` on the caller's goroutine, with its `ctx`,
  each time a wait is about to begin, and at no other time (0044-MADR).
- `WithStreamRetry(p, policy, notify)` is a `Streamer` over a provider that
  is one, with its `Capabilities`: a failure before the first event is
  retried as `WithRetryNotify` retries it, through the same decision, and
  after the first event every event passes through, a failure ending the
  stream with no `EventDone` and no retry. Over a provider that does not
  stream it is `WithRetryNotify`'s result (0051-MADR).
- `Registry` holds `Descriptor` and `Factory` pairs and refuses a duplicate
  id. There is no global registry.
- `llmprovider/llmtest` has `Run`, the conformance suite every built-in
  provider passes, and `Fake`, a scriptable provider for tests. A `Harness`
  may switch on five more checks, and every built-in provider's does:
  - `Fidelity`: a request's `Model`, `Instructions` and a tool's output
    reach the wire, and a failed result's output reaches it unchanged.
    With `SendsStrict` or `SendsIsError` set, the flag it names must
    change the request (0032-MADR D4);
  - `Garbled`: an undecodable 200 is `ErrIncomplete`, sent once through
    `WithRetry`;
  - `Truncated`, with `TruncatedReason`: a cut answer with only a partial
    call is `ErrIncomplete` (`ErrEmptyAnswer`, the cut call dropped), with
    the reason the wire reports; with `TruncatedCallWhole`, on a wire whose
    calls arrive whole, its call with `{}` is kept in a response finishing
    `length`, with no warning (0088-MADR ST107, ST111);
  - `StrictTools`: a call reply finishes `tool_calls`, with non-empty,
    valid JSON arguments;
  - `ReasoningCut`: an answer cut while the model was still reasoning, with
    no text or call, is `ErrIncomplete`, with the reason the wire reports.

  Two more fit a service that has the reply: `AuthFailure`, the service's
  own refusal of a key, for the renewal check (Gemini's 400), and
  `NotPermitted`, a refusal of a request the key may not make, which must
  be `ErrNotPermitted` (Kilo, OpenCode, OpenAI). `StreamText` and
  `StreamFailure` switch on the native stream check for a `Streamer`: one
  `EventDone`, last, whose `Response` is `Generate`'s and holds the text the
  deltas carried; a failure that ends the stream with no `EventDone`; and
  every reply body closed, after a stream that completes, stops early or
  fails (0031-MADR D7). They also switch on the check through
  `WithStreamRetry`: a 503 before the first event retried, with one
  notice; a failure after a delta not; the stream live, shown by holding
  back the part of `StreamText` after the one that gives the provider's
  own first delta; and the provider's own events, in order (0051-MADR D5).
  `StreamText` needs one delta, and two are preferred, since one cannot
  show that none is merged; a check that cannot be made, such as liveness
  for a script in one part, goes to the test log. Every built-in
  provider's harness sets them, in its wire's format, its text in two
  deltas, which each package's `TestStreamTextDeltas_0051` holds. A
  harness that sets none passes as before. Every harness also gets checks with no field: each HTTP
  failure an `*APIError`, a 429's `Retry-After` in `RetryAfter`, a token
  that names its own `Header` sent there, and, for a provider that lists,
  the listing's identity and cancellation (0026-MADR F57).

## Providers and items

- **Ten provider ids,** `ProviderID` constants in `llmprovider`: `openai`
  (API key; a ChatGPT subscription through the Codex backend; or a ChatGPT
  plan session on the platform), `claude`,
  `gemini`, `grok`, `opencode-zen`, `opencode-go`, `huggingface`, `kilo`,
  `together` and `ollama`. A label that may carry a route, such as
  `APIError.Provider`, stays a `string`.
- **Five wire formats:** OpenAI Responses (`openai`, `grok`, and `chatcompat`
  with `WithResponses`, 0091-MADR ST5), Anthropic Messages
  (`claude`), Gemini Interactions (`gemini`), Chat Completions (`huggingface`,
  `kilo`, `together`, `ollama`), and, per model, all of those plus Gemini
  `generateContent` for the two OpenCode gateways.
  The four Chat Completions providers stay there for stated reasons, not by
  default (0091-MADR ST1 to ST4), from a docs read and probes of 2026-11-23.
  Docs: Kilo's `/responses` is undocumented, and Together's page lists four
  models only. Probes: Kilo's returned no encrypted reasoning when asked (round
  1) and reported a tool call cut inside its arguments as `completed` (round
  2); the Hugging Face router answered a bad key with HTTP 200 `failed` and a
  reply cut at the limit as `completed` (rounds 1 and 2); Ollama's ignored an
  effort a model cannot take (round 6) and reported a text reply cut at the
  limit as `completed` (rounds 1 and 3). Together's probes found no such loss
  (its cuts came back `incomplete` and it returned `encrypted_content`), so
  its reason is the docs alone. The facts are in
  [0091-REPORT-responses-api-across-providers.md](reports/0091-REPORT-responses-api-across-providers.md).
- **`Provider`** is the contract above. Tools, reasoning and continuation are
  fields of `Request`, and `Capabilities` says which a provider supports.
  Listing (`ModelLister`) and native streaming (`Streamer`) are the only
  optional interfaces.
- **`Item`** is sealed. Its types are `MessageItem`, `FunctionCallItem`,
  `FunctionCallOutputItem` and `ReasoningItem`, and `Response.Output` holds
  them. A fifth, `ToolLoadItem`, is only ever in a request's `Input`: it
  loads one deferred tool (`Tool.Deferred`) from the result of the call it
  names, and no response holds one (0040-MADR D1, A5). A sixth, `ImageItem`,
  is also only in `Input`: an image in a user turn, by its `Data` or an
  `https` `URL`. `Check` refuses an invalid one with `ErrInvalidRequest`, and
  any one where `Capabilities.Images` is `Unsupported` with `ErrUnsupported`
  (0061-MADR D5).
  - A call's `Arguments` are the JSON the service sent, compacted, never
    decoded and re-encoded; no arguments are `"{}"`.
  - A `ReasoningItem`'s `Format` names the wire that produced it. Its
    `Signature` and `Encrypted` are replayed only to that wire, or from an
    item with no `Format` (0021-MADR D5).
  - A Responses request sent with `store: false` asks for encrypted
    reasoning, so a tool loop keeps it (0021-MADR D4). Kilo's
    `reasoning_details` are kept and replayed as they came (0021-MADR W9).
- **Request bodies:** each shared wire encodes its messages as typed
  structs, with fields in the wire's key order and optional ones omitted
  when unset. Messages, Responses and generateContent use one union struct
  per item, block or part, whose strings are held in a per-request
  `wire.Arena`. The body around the messages is a map.
- **Answers:** every wire maps its finish reason the same way. A value with
  no constant is kept as sent, and a reply with a call finishes
  `tool_calls`. An answer with nothing usable is `ErrEmptyAnswer`, which
  also matches `ErrIncomplete`, with the service's reason (`content_filter`,
  a refusal) in `APIError.Reason`; so is an answer cut while the model was
  still reasoning (0061-MADR D1). An answer the output limit cut is one
  `wire.CutAnswer` finishes on every wire: `FinishLength`, its text and its
  whole calls, each call the limit cut dropped and named in a
  `WarningToolCallCut`, and `ErrEmptyAnswer` with the service's reason when
  nothing usable is left; on Messages a `tool_use` that is the last block is
  the cut call, and the Messages and Responses streams hold back a call a
  cut could drop (`wire.HeldCalls` on Responses, its own hold on
  Messages), so none is yielded (0088-MADR ST75 to ST81, ST93, ST94,
  ST103). On Messages, once a call is held, the item of each later block
  waits behind it, its text deltas still yielded as they arrive, and at
  `message_stop` the items not yet yielded come out in block order, so the
  `EventItem`s follow `Response.Output` (0099-MADR F17). A last call with `{}` is the cut one only where
  a call's arguments arrive in pieces, Messages, Responses and Chat
  Completions; on generateContent and an Interaction's plain reply, whose
  calls arrive whole, it is a call that takes none and is kept, and on an
  Interaction's stream it is kept when an `arguments_delta` delivered a
  non-empty piece for it, not only empty, white space or `null` (0088-MADR
  ST107, ST110, OQ21). A call id another
  wire made, such as Gemini's `name#index`, goes to the Messages wire in a
  form Anthropic accepts, unique in the request, with each result paired to
  its call.
- **Construction:** `providers.New(id, opts...)`, or the provider package's
  own `New` (`opencode.NewZen` and `NewGo`); every provider is in its own
  package. Options are `Option` values: the common ones in `llmprovider`
  (`WithBaseURL`, `WithHTTPClient`, `WithReasoning`, …), and a provider
  package's own, scoped to it. `WithRetry` retries by the error's kind.
- **Transport:** without `WithHTTPClient`, each provider instance gets its
  own client from `internal/transport`'s `DefaultClient`, over the one
  transport the process keeps for each transport configuration, so
  instances share connections, up to 16 idle per host. Closing one
  client's idle connections leaves the shared ones open. The bounds are
  30 s to connect, 300 s to the first byte, no total timeout, HTTP/2 kept,
  an HTTP/2 connection silent for 30 s pinged and closed when the ping goes
  unanswered for 15 s, so a dead pooled connection fails its request
  within 45 s (0068-MADR D1), and `HTTP_PROXY`, `HTTPS_PROXY` and
  `NO_PROXY` honoured. `catalog`'s own
  calls use one such client. Every generation goes through `internal/wire`'s
  `Post`, which reads the reply under a 300 s idle limit and, unless it is
  an event stream, a 16 MiB limit, whatever client the caller gave
  (0021-MADR D2). Auth requests carry their own 30 s bound; `KiloProfile`'s
  alone can be replaced, with `auth.WithRequestContext` (0107-MADR D1b). It carries the provider's requests, its listing
  and probes, and its OAuth session's refreshes when the session has no
  client of its own.
- **Errors:** one structured error, `*APIError`, whose `Kind` is a sentinel
  such as `ErrRateLimited`, `ErrQuotaExhausted`, `ErrAuthFailure` or
  `ErrIncomplete`; a rate limit carries its `RetryAfter`, the instant the
  service named for it to lift in `ResetAt`, and what the service stated
  about the limit in `Limit`: its name, a window given as a number, the
  plan, Gemini's quotas, a link to add credits. A window is never inferred
  from how long the wait is (0072-MADR D1, D2). A cut-short response carries
  its `Reason`. A refusal of a tool's schema is `ErrToolSchemaRefused`, beneath
  `ErrInvalidRequest`, and carries the refused tool's name in `Tool` when the
  service named exactly one tool the request sent (0084-MADR D1, D2). A call
  that fails after the service refused its output limit and stated a cap the
  provider kept carries that cap in `Observed`, the value a
  `WarningLimitLearned` carries; `Error()` does not print it (0089-MADR DL78
  to DL91). An answer with nothing usable is
  `ErrEmptyAnswer`, beneath `ErrIncomplete`; a request that could not be
  sent for want of a network, a name that did not resolve or a dial timed
  out, refused or unreachable, is `ErrOffline`, beneath
  `ErrProviderUnavailable`, on every send path: generation, listing,
  refresh and sign-in (`transport.Offline`; 0061-MADR D1, D2).
  `Retryable()` says whether to try again. Every
  sentinel's message starts `llmprovider:`; a wrapped error keeps its
  package's or provider's prefix, such as `oauth:`. An error reply is read to
  1 MiB, up to which its body is parsed whole, for every provider (0084-MADR
  ST86; it was 64 KiB). Error bodies pass through
  `redact.String`: the first 2 KiB of a message, cut back to a separator
  so no secret is split, control characters removed, is redacted, and 512
  bytes of it kept; a service's error code is stripped the same way and kept
  to 128 bytes. Each redaction pattern runs
  only when the text holds one of its literal anchors. Redaction masks each
  vendor's published key and token shapes, reads `ſ` and the Kelvin sign
  as `s` and `k`, and keeps a `code` value made of letter-only words, such
  as `invalid-argument`.

## Credentials

- **`TokenSource`** returns a `Token` for each request. `StaticToken` wraps an
  API key. `NewStaticToken`, which `WithAPIKey` builds on, stores a key that is
  empty once trimmed as `""` and any other key as given, so every provider
  meets a blank key as it meets an empty one: Claude, Gemini, Grok, Hugging
  Face, OpenAI and Together refuse it at `New` with `ErrInvalidRequest`; Kilo
  and the OpenCode gateways send their anonymous or public key, keeping the
  source's `Header`; Ollama and a Chat Completions server send no
  `Authorization`; a caller's registered constructor receives `""`. No
  constructor falls back to another source of a key. A `StaticToken` built as
  a struct literal, `signin.VerifyKilo`, `catalog.KiloModelCapabilities` and
  `auth.KiloProfile` are not changed (0085-MADR D9). `openai.New` takes a source with `WithTokenSource`; a ChatGPT
  session selects the ChatGPT backend, and a plan session the platform with
  OpenAI's rules for plan usage. `grok.New` takes any source: a key,
  an xAI OAuth session or the Grok CLI's login.
- **Where a token goes.** A token with no `Header` goes in the service's own
  header: `Authorization: Bearer` for OpenAI, Grok, Kilo, Hugging Face and Together, `x-api-key` for
  Claude, `x-goog-api-key` for Gemini, and on OpenCode the header of the
  request's route. Ollama has no header of its own, so it sends only a
  token that names one. One
  naming a `Header` goes there instead, prefixed `Bearer` only for a
  `TokenBearer`. Key sources (`StaticToken`, `CommandToken`) are
  `TokenAPIKey`; sessions are `TokenBearer` and name no `Header`. Every
  provider applies this to generation and listing through `Token.Apply`.
- **The shared wire formats** are in `internal/wire`, one package per format
  that more than one provider speaks; the Interactions wire is Gemini's
  alone. A Responses stream's failure is classified by
  `ClassifyStreamFailure`, beside `ClassifyHTTPError`: both are part of
  `llmprovider`'s error model.
- **The ChatGPT session** is `openai`'s concern. It lists the Codex
  catalog, and sets the originator, account and FedRAMP headers, reading
  `Account()` on an `OAuthSession` or `VendorCLISession`. `catalog` lists
  only the other providers' catalogs.
- **The ChatGPT plan session** (`OAuthSession.PlanUsage`, 0043-MADR) is
  `openai`'s concern too. Its requests go to `api.openai.com/v1` with none
  of the Codex backend's headers: always streamed, with `store` false and
  no output limit. It has no continuation, appends deferred tools, and
  refuses a system message in the input before the network. It lists the
  account's `models` array and is never probed. Its four
  `subscription_sharing_*` codes are classified by code, in a reply or a
  stream.
- **The plan's consent** (0075-MADR). `AuthMethod.Consent`, `ConsentText` and
  `ConsentURL` state it; the engine asks it as a `confirm` step before the
  browser and puts the answer on the session it returns, which carries it as
  `OAuthSession.Consents` (a string, so the struct stays comparable) and
  `FileTokenStore` saves it. `SetConsent` rewrites it under the refresh lock,
  and the refresh keeps the stored answer: `loadRotated` reports a record it
  passes over, and `persistRotation` and `complete` carry its consents. A
  request marked with `llmprovider.WithBackground` is checked by the openai
  provider's `check`, before the network: it reads the answer through
  `OAuthSession.StoredConsent`, which takes `Store` under the session's lock
  (a refresh rewrites it), and refuses, as `ErrNotPermitted`, a marked
  request not granted, or whose read fails. Other sessions, keys and
  providers ignore the mark.
- **The issued client** (0075-MADR D6, D7). `auth.ClientStore`, which
  `FileTokenStore` implements in `<provider>.client` beside the session, with
  the session's durable, owner-only write (`writeDurable`), keeps the client
  OpenAI issued and the host id apart from the session. `Delete` of the
  session leaves it. The engine, given a `ClientStore`, loads the record
  before a plan sign-in with no `Previous` and passes its client
  (`ChatGPTPlanOptions.ClientID`: the request names it, with no agent name
  and no ID token hint) and its host id, and saves both as the login returns,
  before anything else the caller does. The host id is `Options.HostID`, else
  `Previous`'s, else the record's, else a new one. The wizard hands a stored
  plan session over as `Previous` only when it is OpenAI's own plan session
  of OpenAI's issuer with an issued client and, when the store is a
  `ClientStore` with a record, that client (`signsInAgainTo`; 0082-MADR
  amendment of 2026-11-17, R-3); otherwise the record's client is reused as
  after a sign-out. A client record that exists but cannot be decoded is no
  record, in the wizard, with one notice, and in the engine, which reports it
  in `Result.ClientLoadErr`: no stored plan session is handed over as
  `Previous`, the sign-in registers a new client, and the save replaces the
  undecodable record (0082-MADR third amendment, R-9). A decode failure is told
  from any other read error by `encoding/json`'s typed error, found with
  `errors.As` through the store's wrapping (`signinflow.Undecodable`; no text is
  compared, and `ClientStore` documents it), and any other read error, a
  permission refused or an input or output error, fails the sign-in before the
  login, naming the store's error, with no notice, no registration and the
  record untouched. The wizard reads the record once and gives the read to the
  engine (`Spec.Client`); the engine reads it itself for a caller without the
  wizard, `x/signin` among them, which is told nothing of a replaced record
  (0082-MADR fourth amendment, R-12). A record file over 64 KiB, which a real
  one, about a hundred bytes, never is, is corruption too: `FileTokenStore`
  reports it with an error of the type `internal/recorderr.Oversize`, which
  `signinflow.Undecodable` also matches with `errors.As`, so it is replaced with
  the same one notice; a session file over the bound is still refused as a read
  error (0082-MADR fifth amendment, R-14). So is a record that decodes but names
  a client id that is not printable text, such as bytes that were not UTF-8,
  which JSON decoding turns into replacement characters: `FileTokenStore` marks
  it `internal/recorderr.Implausible`, which `signinflow.Undecodable` matches
  too (0095-MADR FU10). The marker is a type of an internal
  package, so no store of another module can return it, and an error type of its
  own with a method of any name is not a second route: a custom `ClientStore`
  has the one, encoding/json's error (sixth amendment, F-1). A record that
  decodes to the zero record, such as the JSON `null`, is no record, as an absent
  file is, with no notice. A record that decodes but names a garbage client id
  is used and saved as it is, which the fifth amendment states as a limit.
  OpenAI accepts the client
  with no hint after the last session was revoked: the owner-run probe of
  0075-PLAN's Phase 6 showed it on 2026-11-14, with the client and host id
  unchanged.
- **After a 401** a provider invalidates any `InvalidatingSource` and retries
  once: a `CommandToken` reruns its command, and an `OAuthSession` refreshes.
  A source that is also a `TokenInvalidator`, as both are, is told which
  token was refused, and ignores a 401 on a token it has already replaced,
  so concurrent 401s renew it once (0021-MADR D5). Every built-in provider
  does it through `internal/wire`'s `Reauth`, and `llmtest` checks it
  (0020-MADR F2).
- **Sessions are `auth`'s.** A provider gives a session with no HTTP client
  its own, so refreshes share the provider's transport: a caller's
  `WithHTTPClient` client through `OAuthSession.UseHTTPClient`, its default
  through `UseDefaultHTTPClient`. A caller's client replaces a default,
  never another caller's, and only a caller's `WithLogger` logger is shared
  (`Settings.HTTPClientGiven` and `LoggerGiven`; 0026-MADR F37).
- **`OAuthSession`** (`auth`) is a refreshable `TokenSource` for ChatGPT and
  Grok.
  - **Creating one:**
    - `LoginBrowserOAuth` uses PKCE on a loopback redirect.
    - `LoginChatGPTPlan` is OpenAI's Sign in with ChatGPT for agents. It
      runs the same loopback flow under the consumer's app name, through
      endpoints read from discovery that must be on the issuer's origin, and
      keeps the client OpenAI issued, the resource, the scopes, the ID token
      and the host id. Its session refreshes and revokes with forms and the
      resource.
    - `StartDeviceOAuth` returns a `DeviceLogin` handle: the user code, the
      verification URI and the expiry, then `Wait` and `Cancel`. `Wait`
      polls through transport errors, 429 and 5xx, backing off up to 60 s,
      until the code expires.
    - `LoginDeviceOAuth` is the same flow in one call.
  - **Checked before use.** Every login verifies its `id_token` before any
    claim is used:
    - the signature against the issuer's published keys, fetched from
      discovery's `jwks_uri`, cached, and refetched once for an unknown `kid`;
    - the issuer, the audience and the expiry, and the Grok nonce.

    A missing or failing `id_token` fails the login. A caller's issuer whose
    discovery fails is an error; only the built-in issuers fall back to
    built-in endpoints and keys.
  - **Refresh.** The session refreshes before expiry and once after a 401:
    - a token is due five minutes before it expires, or at half its
      lifetime when that is shorter;
    - an early refresh that fails, other than with `ErrAuthFailure`, keeps
      the current token while it has more than 30 s left, logs the failure,
      and waits 10 to 30 s before the next;
    - each attempt is bounded at 15 s, or by the context that
      `(*OAuthSession).UseRefreshAttemptContext`'s function makes for it, and
      a reply is read up to 1 MiB;
    - a rotated refresh token is kept even when the rest of the reply cannot
      be decoded.

    A rotation is kept even when saving it fails: the failure goes to the
    session's `Logger`, and the save is retried at most every 30 s, trying
    the lock once without waiting. Before a refresh, and again after a
    rejected one, the session re-reads the store, and adopts a rotation
    another process saved of the same sign-in (provider, kind, issuer,
    client, and account when both name one; an empty issuer is the kind's
    built-in issuer); a record of another sign-in, with a refresh token or
    without one, is refused with an error matching `ErrAuthFailure` that
    names the field that differs and no value, before anything is sent or
    saved, and the session keeps its own and resumes once the store holds
    its sign-in again, or nothing. The refresh's own save re-reads the store
    under the lock and writes only if it still holds this sign-in's token or
    nothing, by the test the retried save uses (`storeMovedOn`); otherwise
    the rotation stays in memory and the next due refresh is refused.
    A record is the session's own, and is not judged, when it carries one of
    the session's refresh tokens, or has no refresh token and carries one of
    its access tokens (the one it held, or the one the store is known to hold
    after a failed save): a store that keeps neither the refresh token nor the
    client still serves its one process. A record with a refresh token of its
    own, a blank one included, is judged by its labels whatever access token
    it carries. `StoredConsent` counts another sign-in's record as unanswered
    (0082-MADR D1 to D3 and its amendments of 2026-11-17, R-5, R-11). Two
    limits are stated (fourth amendment, N-2, N-3): after a failed save the
    access token the store still holds may be a sibling's rotation that the
    refresh's first read took up, so the session's access tokens are not only
    ones it itself held or saved; and a writer of the store can plant an
    access-only record that carries a stale access token of the session, which
    is taken as its own, whose consent is read as the session's, and which its
    next save overwrites. That needs write access to the session's own record,
    and before 0082 the consent read trusted any record. A session loaded from
    `FileTokenStore` knows the stored refresh token only: it learns the stored
    access token at its first save or adoption (N-1).
  - `RevokeOAuthSession` ends it.
- **`TokenStore`** persists sessions. `FileTokenStore` keeps one `0600` JSON
  file per provider:
  - it writes through a temp file, with `fsync`, rename and a directory
    `fsync`;
  - it keeps its directory and files private to the user through the public
    `llmprovider/ownerperm`, the module's one implementation of that rule:
    `EnsureDir` for the directory at `NewFileTokenStore`, `SecureFile` for
    each file and for `<provider>.oslock`. On Unix an existing directory
    that is not `0700` is made so; on Windows a directory or lock file that
    is a reparse point, or that another account owns, is refused
    (0103-MADR D5, D7);
  - it refuses a session file over 64 KiB, and replaces a client record file
    over it as corrupt (0082-MADR fifth amendment, R-14), as it does one
    naming a client id that is not printable text (0095-MADR FU10);
  - its `Save` reads the session under the session's lock, so it can save a
    session that a refresh on another goroutine is adopting into. A store
    outside `auth` cannot take that lock, so `TokenStore`'s doc says it must
    not be given a session in use (0074-PLAN Phase 7 step 6);
  - as a `RefreshLocker`, it holds an exclusive OS file lock on
    `<provider>.oslock` across processes for each refresh, so a refresh
    token is never spent twice. The operating system releases the lock when
    its holder closes it or dies, so nothing stale is left behind. A waiter
    gives up after 60 s, past the longest a refresh may hold the lock,
    45.6 s (0068-MADR D3). The wizard's save of a new sign-in takes the same
    lock, when the store has one: it tries once, says it is waiting through
    the prompter when another process holds it, waits, and ends, saving
    nothing, with its context; at the store's limit, whatever error it
    reports, it keeps the completed sign-in and asks whether to try again (an
    answer it cannot get, or a refusal, returns the store's error). The lock is
    held only when the first try's error wraps `context.Canceled`, as
    `RefreshLocker` documents and `FileTokenStore` and gobble's locker do; any
    other failed try, with the sign-in's context alive, gets no wait and no
    claim of another process, but one neutral question that shows the error
    with its control characters removed, and yes repeats the try (0082-MADR
    fourth amendment, R-13). It gives the new
    session its store only under the lock, just before the save. No `Save`
    takes the lock itself, since a refresh saves while it holds it, and no
    session lock is held while a store's lock is taken (0082-MADR amendments
    of 2026-11-17, R-1, R-7).
- **Formatting never shows a secret.** `Token`, `StaticToken` and
  `*OAuthSession` print `[redacted]` for every secret, under `fmt` and `slog`.
- **Kilo device login.** `StartDeviceOAuth(ctx, "kilo", …)` runs Kilo's
  device flow on the same handle. The approved token never refreshes. It is
  stored as a session with no refresh token and no expiry, and the session
  is the Kilo credential. `KiloProfile` lists the account's organizations.
  It is also the check of a Kilo credential, which Kilo's public listing
  cannot make since it answers every credential: it answers 401 to a token
  Kilo does not know. The wizard, under `Options.Discover`, and
  `signin.VerifyKilo` read it, and treat a 401 as a refusal and any other
  failure as the profile not being able to say (0080-MADR D1, D5).
- **`CommandToken`** takes the token from a command the caller names, like
  Claude Code's `apiKeyHelper`:
  - the command runs without a shell, with a 10 s timeout;
  - its output is trimmed, capped at 8 KiB and cached for 5 minutes;
  - concurrent callers share one run;
  - a failure names the command, never its output, and is returned for 5 s
    without a new run, unless `Invalidate` is called;
  - once its output is four fifths of its TTL old, the next call returns it
    and starts one run in the background, detached from the caller and
    bounded by its timeout (0068-MADR D4).

  It is an `InvalidatingSource` and a `TokenInvalidator`: a provider that
  gets a 401 on its current output invalidates the source and retries
  once.
- **`VendorCLISession`** reads the Codex or Grok CLI's own login on every
  request and never refreshes it.
- **A `Descriptor`** lists a provider's `AuthMethod`s, among what a menu
  shows. Each provider package declares its own (`Descriptor()`, or
  `DescriptorZen()` and `DescriptorGo()`), and `providers.Default()`
  registers them in menu order. `wizard` builds its menu from
  `Options.Registry`, `providers.Default()` when nil. It offers OpenAI's
  ChatGPT plan sign-in (`AuthChatGPTPlan`) only with `Options.AgentName`
  and a `TokenStore`.

## Discovery and ranking

- `catalog.List(ctx, id, src, opts...)` lists a provider's models within a
  10 s bound, or the context that `catalog.WithListingContext`'s function
  makes; a `Catalog` carries the recommended list, the full usable list
  and, on failure, `Err`. The recommended list is the band, the profile's
  six, then every other usable id without a caveat, newest first by
  release date, then by id; `catalog.WithLimit(n)` cuts it to `n`, and
  `WithLimit(catalog.MaxListed)` to the band. A static fallback is cut in
  both views. Its options are `llmprovider`'s common ones, with
  `catalog.WithProfile`, `catalog.WithWorkload`, `catalog.WithLimit`,
  `catalog.WithLastGood`, `catalog.WithKiloOrganization` and
  `catalog.WithClaudeWorkspace`, which sends Anthropic's
  `anthropic-workspace-id` on each page. It lists the ten
  built-in ids. For any other id it returns an error matching
  `ErrUnsupported`, before it reads the options.
- **`Catalog.Menu`** is every usable model as a `MenuEntry`: its id, its
  facts (`ModelInfo`, merged as `CachedFacts` merges them), its rank in the
  band (1 to 6, or 0) and its caveats (0041-MADR D3, A4):
  - the band by rank, then the uncaveated, then the caveated, each newest
    first, then by id; `Recommended` is the menu less the caveated (Ollama keeps its
    tool-less models: 0042-MADR D2);
  - a `Caveat` sinks a model, and never drops it: `CaveatDeprecated` (a
    deprecated or retired status), `CaveatNoTools`, `CaveatNoTextOutput`,
    `CaveatExpiring` (a retirement date within 30 days) and
    `CaveatUnavailable` (measured to fail at request);
  - the band is ranked from the uncaveated models only; the profile's
    exclusions and Together's ids models.dev does not list are never in
    it, and follow it;
  - a static catalog's menu is the static ids, in order, each ranked by
    its place;
  - Ollama's, and a `chatcompat` listing's, have no ranking: each is the
    default rank, the uncaveated first, then the larger context window,
    then the newer `created` (Ollama's `/api/tags` `modified_at`), then the
    listing's order, each model's variants together, the plainest first;
    a `chatcompat` listing's band is its first six uncaveated (0061-MADR,
    amendment "E2 and E4's menu, made exact before Phase 4c"). Ollama's
    has no band. `List` asks
    `/api/show` for each installed model not cached, four at a time, and
    caches the replies, each for ten minutes from when it was fetched, and
    asks again at once when its model's digest in `/api/tags` changes
    (0053-MADR D5); a model it marks as taking no tools follows the
    others, and stays in `Recommended` (0042-MADR D2). A model Ollama says writes no text,
    such as an embedding model, is not listed (0042-MADR D1).
- `catalog.Search` matches a query against a list, highest tier first: the
  id exactly, as a prefix or a substring, then without separators (`gpt41`
  finds `gpt-4.1`), then a label's display name, then token prefixes, then
  every query word an id or label word or a prefix of one. Only when none
  matches is each fallback tried, in turn: every word matched, one at least
  within the edit bound (one edit for a word of four to seven runes, two
  from eight); some words; and, for three or more characters, a
  subsequence of the id. Inside a tier, BM25F orders, then fzf's score, then
  the list's order. A glob scores an id match above a label-only one.
  `Catalog.Search` does the same over a listing's `Usable`, with `Menu`'s
  facts as words (`vision`, `tools`, `128k`, `free`, the family, the year),
  on the index `List` builds once; each `Match.Why` says how it matched
  (`catalog/search.go`; 0061-MADR, amendment "Model search, rebuilt"). The
  static catalogs are the fallback. `catalog.Static(provider)` returns a copy, and
  `llmprovider.ProviderEnvVars()` a copy of the variable names.
  `catalog.Label` is per provider, so an id two providers offer can be
  labelled differently. `catalog.LabelName` and `catalog.LabelNote` give a
  label's name and note apart, unpadded, and without the star `Label` puts
  on a provider's first static id. `catalog.Rank` reads a family's
  two-digit minor, such as `grok-4.20`'s, as an integer or a decimal, from
  the family's dates, else its siblings, else as an integer, and
  `catalog.SortByRank` sorts a whole list that way, with the caller's dates
  ([0070-MADR](decisions/0070-MADR-place-grok-4-20-by-date-and-split-model-labels.md)
  D1, D2).
- **Two guards keep the static catalogs current** (0033-MADR D4):
  - a unit test's table of retired ids, taken from the providers'
    deprecations pages;
  - a live test, run before each release, which fails on an id the
    provider's listing lacks or marks stale.
  `catalog.Rank(provider, model)` scores a model by the provider's own
  ranking.
- A provider's `ListModels`, through `llmprovider.ModelLister`, returns the
  listing, cut by `catalog.WithLimit` given to `New`, its static fallback
  included. By default, OpenAI (API key), Claude, Gemini, Grok and Ollama
  also send one billed generation to each of the first `catalog.MaxListed`
  candidates and drop those that do not answer; the later ones are returned
  unprobed. The models that answered are cached in
  memory, the process's or a `catalog.Cache`'s, for 10 minutes, keyed by provider, base URL, the SHA-256 of
  the credential and, for Claude, the workspace (0064-MADR, amendment
  "the probe cache"), so a listing within that time sends no probe, and
  listings that miss the cache at once share one run of probes (0053-MADR
  D6).
  `WithModelProbes(false)` turns that off. `ModelProbesFromEnv()` reads
  `LLMPROVIDER_PROBES` (`true` or `false`) for a caller who passes it; the
  package reads the variable nowhere else.
- `catalog.Profile` (`ProfileUtility`, `ProfileCapable`, `ProfileAgent`),
  passed with `catalog.WithProfile`, ranks every provider's catalog,
  using the models.dev document the caller downloads, such as
  `https://models.dev/api.json`, and hands in with `catalog.WithMetadata`;
  the SDK fetches none and reads no variable for it (0093-MADR D6, D10).
- **`ProfileAgent`** (0041-MADR D5) is for long agent sessions with prompt
  caching on. Its band holds `ProfileCapable`'s six, reordered by signal,
  bench, preferred index, release quarter (90 days), then the cheaper
  cached turn, `(1 − o)(h × read + (1 − h) × write) + o × output`, an
  unknown price last, then id. `read` is the cache read price, else the
  canonical model's, else the input price; `write` is the cache write
  price, else the input price. `h` and `o` default to 0.90 and 0.01;
  `catalog.WithWorkload(h, o)` sets them, each within (0, 1), and
  `catalog.ObservedWorkload(usages...)` measures them from a caller's own
  responses, `ok` false when there is nothing to measure or a share is
  0 or 1. Its reasoning effort is the provider's default, as
  `ProfileCapable`'s is.
- **The band** (0041-MADR D4):
  - a model is small when its 3:1 blended price, `(3 × input + output) / 4`,
    is $1 or less per million tokens; the name decides only with no
    positive price;
  - a model that takes no tools, or writes no text, is never recommended,
    and stays in `Usable`;
  - on OpenAI, Claude, Gemini and Grok, the per-group cap counts models.dev's
    `family`; the gateways keep the vendor prefix.
- **No ambient state.** Library code reads the environment only in
  exported `…FromEnv` helpers a caller opts into (`ModelProbesFromEnv`,
  `auth.GrokFlowFromEnv`); `chatcompat.DiscoveryEndpointsFromEnv` reads
  through the reader the caller passes. The default transport
  also reads the proxy settings. Nothing logs to the global logger. The test
  in `internal/ambientcheck` fails on any other read.

## The wizard

`ConfigureLLM(ctx, p, opts)` walks provider → base URL → credential → model →
fallbacks and returns a `Result`; it writes no configuration. On a `ctx`
that has already ended it returns that error before asking anything, as
`ResolveCredential` does (0059-MADR W8). It renders
nothing itself: everything goes through the `Prompter` interface (`Select`,
`MultiSelect`, `Confirm`, `Input`, `Secret`, `Notify`). `TextPrompter`
implements it over a terminal with `golang.org/x/term`. OAuth and other
non-API-key methods are offered only when `Options.TokenStore` is set.

- **`ResolveCredential(ctx, p, opts, id)`** runs the same steps up to the
  model and stops there, for a consumer with its own model picker
  (0056-MADR D1). It asks the provider only when `id` is empty, and no
  model, fallback or model id. It returns the `Result`, with no `Model`, and
  the catalog its listing checked the credential with: the refusal loop, the
  ChatGPT plan sign-in and every other method are `ConfigureLLM`'s own.
  The catalog's `Live` is true for a listing from the provider, answered
  with this credential now or within 10 minutes, or its last good one
  after a passing failure (`ListStale`, `Err` the failure). `Live` false is
  the static catalog: `Err` says why a listing failed, on every path, and
  is nil when there was no listing or it listed no usable model (0066-MADR
  V6, and its amendment "what `Live` says").

- **One copy of a session.** A sign-in saves its session to
  `Options.TokenStore` and returns a `CredOAuth` `Result` with no token; the
  consumer loads the session from the store. Keeping an existing session
  reads it there too (0016-MADR D11, A7, A10).
- **When a session is saved.** A new session is saved once the check, the
  model listing and, for Kilo with no organization, its profile, has not
  refused it and the run's context has not ended, after any refresh the
  listing left running, so a refused or cancelled sign-in leaves the store as
  it was and the store gets rotated tokens, never spent ones. A refresh the
  issuer refuses saves nothing and ends the run (0059-MADR W2; 0080-MADR D3).
  `ResolveCredential` saves right after its check, and its `Result` means the
  session is saved. `ConfigureLLM` saves as its last step, after the model and
  fallback questions, so an error from it means nothing was saved, except when
  the store's own `Save` fails after it has written (`FileTokenStore`'s
  directory sync after the rename): that error comes back with the new session
  in the store (0081-MADR S53). An abandoned run keeps the session the store
  held. A context that ends, by
  cancel or by its deadline, before the save saves nothing and gives the
  context's error; one that ends during or after the write does not take it
  back. Two runs saving to one store leave the session of the last to commit.
  What stays open: the write itself, which a process killed during it leaves
  as the store's old file or its new one, and a process killed during the
  model questions, which loses a sign-in already completed (0081-MADR D2, D5).
  Nothing the provider issued is revoked: an unsaved session lapses at the
  provider by its own expiry, except that an abandoned Kilo device sign-in
  leaves a token that does not expire and that the SDK cannot revoke, which
  the person removes in the Kilo account's settings. The earlier grant was
  measured kept on 2026-11-19, that is, a second sign-in did not end the first
  session, for the ChatGPT browser sign-in, the ChatGPT plan, Grok's browser
  sign-in and Kilo's device sign-in; the OpenAI and Grok device sign-ins were
  not probed (0081-MADR D12).
- **Keeping a saved session.** With `Options.Existing` naming one, the
  session is checked before it is offered. One that cannot be used, such
  as an expired one with no refresh token, is not offered: a notice says
  why, and the sign-in menu follows (0059-MADR W6). One kept and then
  refused by the check gives a notice, then the sign-in menu, once,
  without it. The store keeps it until a new session is saved, and a
  refusal of the new one ends the run (0066-MADR V7).
- **Kilo.** A Kilo device login saves its token the same way, offers the
  account's organizations, and puts the choice in `Result.Organization`.
  With `Options.KiloDeviceKey` it returns the token as a `CredAPIKey`
  instead, needing no store, saving nothing and asking no organization: one
  copy, in the `Result` (0056-MADR D2). Kilo's public listing answers every
  credential, so with no organization it checks nothing. Under
  `Options.Discover` the wizard therefore reads Kilo's profile, once and
  before the listing, for each Kilo credential used with no organization: a
  typed, environment or saved key, a device key, a device session and a
  kept session. The profile's 401 is a refusal, handled as the listing's is:
  a typed key is asked again, up to three, any other source ends the run
  naming it, and a kept session leads to the sign-in menu, once. A device
  session's read, which the organization menu needs anyway, is its check,
  with no second request. Anything else, a 403, a 5xx, a body that does not
  decode, a refused connection or a stall past `Options.DiscoverLimit`, is
  one warning by class and status, "could not verify the Kilo key (...);
  going on without verifying it", and the sign-in goes on. A device session's failure is
  two notices, in this order: the organization menu's, "could not read the
  Kilo account's organizations (...); using the personal account", since the
  personal account is used, then that one; without `Discover` the first
  stands alone (0080-MADR D6, amended 2026-11-17). With an organization the
  organization's listing, which authenticates, is the check and the profile is
  not read; without `Discover` nothing is checked (0080-MADR D1 to D8). The
  organization is the one the listing is given, in the listing's real order:
  the last `catalog.WithKiloOrganization` among the options, an empty one
  included, where `ResolveOptions` applies the options outside a `For` first,
  in order, then those inside `For(Kilo, ...)`, in order; the wizard's own
  `For`, which carries `Result.Organization` (a kept session's, or a device
  session's choice), is built with the listing's other options in
  `listingOptions`, before any `For` in `Options.ProviderOptions`, so one the
  caller gives inside a `For` replaces it and one outside a `For` is replaced
  by it; else the one a token's embedded URL names, else the one the base
  URL's path names (`kiloendpoint.Organization`). The check is given the
  listing's options, built in that one place, and reads the organization from
  them (`kiloendpoint.OrganizationOption`, shared by `catalog` and
  `internal/signinflow`), so the two cannot disagree. A key that a caller's
  own `Prompter` returns empty, or of only spaces, is asked for again and,
  after three, is an error, for every provider, so no blank key reaches this
  check (0085-MADR). With Kilo's other gateway address
  as the endpoint the profile is read at that origin and answers 404, so the
  warning is shown at every sign-in (D7).
- **Claude's workspace.** A Claude key not scoped to a workspace is refused
  by the listing as `ErrWorkspaceRequired`; the wizard says so by class and
  status, asks for the workspace ID, and lists again with it, up to three
  answers, then returns the last refusal and saves nothing. An existing
  Claude `Result.Workspace` is listed with first, and asks nothing when it
  lists; refused, it is the first prompt's default, else
  `ANTHROPIC_WORKSPACE_ID` under `Options.AllowEnv`. The workspace that
  lists is in `Result.Workspace`, for `claude.WithWorkspace` (0064-MADR
  D4, amendment "D4's pre-fill").
- **A device sign-in's code.** It is shown as a notice, or, with
  `Options.ShowDeviceCode`, given to the caller as a `DeviceCode`: the
  provider, URL, code and expiry, for a caller that reports it as data. An
  error from the hook ends the sign-in before any poll (0057-MADR D1).
- **`Options.SkipMethods`** leaves sign-in methods out of every menu, and
  a provider it leaves with none is an error. **`Options.NoEndpointPrompt`**
  asks no endpoint: `Existing`'s, else the default, is checked and used, and
  a failure is returned (0056-MADR D4). A plain-`http` URL to a remote host
  is used there with a warning notice, since nobody is asked (0059-MADR W9).
  A run whose context ends during the Ollama endpoint check, by a cancel or
  its deadline, shows no notice and asks no question, in either mode: the
  error is the context's, as `enter base URL: ...` when the endpoint was
  asked for and `wizard: endpoint check ended: ...` under
  `NoEndpointPrompt`; the check's own five-second bound, with the run alive,
  is still told as an outage and asked about (0090-MADR S78).
  **`Options.NoPastePrompt`**, for a
  caller with no terminal, starts no paste prompt in a browser sign-in: the
  URL is shown and opened, and the loopback alone completes it, the ChatGPT
  plan's included (0057-MADR D2). **`Options.NoLoopback`** binds no listener in a
  browser sign-in, the plan's included, and asks no question: only a pasted
  code or address completes it, in words that do not say the browser may
  return, and `OpenURL` is still called. With `NoPastePrompt` it is an error
  matching `llmprovider.ErrInvalidRequest`, before any question (0083-MADR D1,
  D4).
- **Where the browser is.** A browser sign-in whose paste the wizard renders
  itself asks once per run, through `Prompter.Select`, after the method is
  chosen and, for the plan, after the reads of its saved session and client
  and before its consent: "On this machine", the default, which keeps the
  listener and the paste race, or "On another device", which runs the
  sign-in with no listener and does not call `OpenURL`. By caller setting:
  nothing set, the question, then the listener or none by the answer;
  `NoLoopback`, no question and no listener; **`NoBrowserQuestion`**, no
  question and the listener; `NoPastePrompt`, no question and the listener;
  a `Driver`, no question and the listener, or none with `NoLoopback`, the
  `Driver`'s paste completing it. The answer is held by the run and stored
  nowhere. Without a listener, a `Prompter` that answers the paste with nothing
  three times at once ends the sign-in with an `ErrInvalidRequest` error, since
  only a paste could finish it; a pasted address that begins with the
  callback's host and port and no scheme is read as that address
  (0083-MADR D3, D5, D6, D7, D11, ST38).
- **The paste prompt.** A browser sign-in otherwise races the loopback
  against a paste prompt. An empty paste is asked again; when the loopback
  wins, a read still waiting is finished by one Enter, which the wizard asks
  for, before any other prompt, in words that say how the sign-in ended: it
  finished, it was cancelled or it timed out (0008-MADR's amendment;
  0057-MADR D4; 0083-MADR ST72). A
  `Prompter` that answers at once with nothing is asked three times, each
  answer within 50 ms; then a notice says so, and the wizard waits for the
  browser or the sign-in's limit, while a person's slower Enter is still
  asked again (0059-MADR W5). A
  `Prompter` that can give up a read implements **`InputerContext`**: the
  paste prompt, and no other, goes to its `InputContext`, whose context the
  wizard ends when the loopback wins, and no Enter is asked for unless the
  read is still running after a short grace. `TextPrompter` does not
  implement it, since a read of stdin cannot be given up, and keeps the
  Enter (0057-MADR D3).
- **`Logout(ctx, p, opts, id)`** revokes the stored session (OpenAI and
  Grok), reports a failure, and deletes it.
- **`Result`** prints `[redacted]` for its API key under `fmt` and `slog`.
  Its JSON keeps the key, for the consumer to persist (0016-MADR A9).
- **What it accepts.** A remote provider's base URL must be `http` or
  `https` with a host, and carry no userinfo, query or fragment; plain
  `http` to a host that is not loopback is used only once confirmed, except
  under `NoEndpointPrompt`. A
  pasted OpenAI credential that is another vendor's key, or not a JWT, or
  an expired one, is refused before anything is saved. A typed key's shape
  is not checked before the listing, which decides, nor, for Kilo, the
  profile: only a key that is plainly another vendor's is named then, with
  the check promised only under `Options.Discover` (0059-MADR S1, W1, W3).
- **An optional key, and no default endpoint.** A remote provider with no
  `RequiresAPIKey`, such as a Chat Completions server
  (`chatcompat.Descriptor`), is offered `Existing`'s key to keep; otherwise
  it is listed with none, and when the server refuses that, its key is
  asked for as a typed key is, up to three. A local one, Ollama, sends no
  key, so none is asked, and its refusal is worded as a request that
  carried none. A remote provider with no default endpoint takes no blank
  one, and under `NoEndpointPrompt`, with none in `Existing`, is an error
  (0066-MADR V2, V3). The key it is asked for is a typed key in every
  respect: a blank answer is asked for again, never listed with, and an
  `Existing` key that is empty once trimmed is not offered (0085-MADR D2,
  D5). Kilo, OpenCode Zen and OpenCode Go accept an empty key at their
  constructors and then send the service's anonymous or public token, but
  the wizard asks for a key for them and takes no empty one; a caller wanting
  them anonymous builds the provider without the wizard's key step.
- **The servers on this machine.** With `Options.LocalServers`, the
  wizard calls `chatcompat.Discover` once, before the menu, with
  `Options.HTTPClient` and the run's endpoints only, and runs over a registry
  of its own: the caller's descriptors, each built by the caller's
  `Registry`, then each server found, as a `chatcompat` provider,
  `local-<port>`, its endpoint default its `BaseURL`. A server on the port of
  a local provider the `Registry` holds, Ollama's, is that provider and is
  not added; of two servers with one port the first is offered. Found ids
  join `Options.Providers` for the run when it is set; the caller's
  `Options` are not changed. `ResolveCredential` looks only when its id is
  empty or not in the `Registry`. A `Result` whose `Provider` the caller's
  `Registry` lacks is a found server, which the caller builds with
  `chatcompat.New` (0066-MADR V5, Q2 (a)).
  - **Where it looks** (0102-MADR): `Options.LocalServerEndpoints`, else
    `LLMPROVIDER_DISCOVERY_ENDPOINTS` read through `Options.LookupEnv`, else
    `Discover`'s seven default ports. An endpoint is a loopback IP literal
    and a port, or a port alone, at most 32. `Discover` follows no redirect.
    A value it does not take ends the run with `ErrInvalidRequest` before any
    question.
  - **What the consumer can run** (0102-MADR): with
    `Options.LocalServerProviders` empty, the rows are as above. With it set,
    each found server is sent one `GET /api/version`, all at once, with no
    key, within 300 ms, following no redirect; a 200 JSON object of at most
    4 KiB whose `version` starts as `0.13.1` does is Ollama. An Ollama is the
    provider `ollama` at its own endpoint, labelled "Ollama (host:port)",
    when the field names `ollama`, the `Registry` holds it and
    `Options.Providers` is empty or holds it. Otherwise, as any other server,
    it is `local-<port>` when the field names `chatcompat.Family`, else a row
    with a `Choice.Unavailable` reason. The Ollama provider's port is probed:
    an Ollama there is not listed again, another server is; a server on any
    other local provider's port is neither probed nor listed. The menu holds
    the `Registry`'s rows, then the `local-<port>`, `ollama` and unavailable
    rows.
  - **A row that cannot be chosen** is never the default; a saved one gives
    a warning that names it. A `Prompter` that returns one is told why and
    asked again, and the third such answer is an error, as is a menu with no
    row that can be chosen. `ResolveCredential` with the id of a found server
    the field does not cover as `chatcompat.Family` is `ErrInvalidProvider`.
- **A provider's whole catalog.** A provider that is a `catalog.Lister` is
  listed through `ListCatalog`, whose catalog keeps its menu, facts and
  `Source`; the wizard cuts its `Recommended` to `ModelLimit`, which `List`
  takes only for a built-in. Any other lists its ids through `ListModels`
  (0066-MADR Q1; its amendment "the Lister's options").
- **A refused key.** When the listing, or for a Kilo credential used with
  no organization the profile, refuses a typed key, the wizard asks
  for another, up to three keys, then returns an error. Each refusal of a
  typed key without the provider's usual shape names that shape, the last
  included, and never the key (0059-MADR S1). A typed or pasted key that is
  empty once trimmed, which is a Prompter's answer and not the provider's, is
  asked for again with a notice, up to three asks for each call of the
  prompt, and the third ends the run with a plain error that matches no
  sentinel: a refused key followed by three blanks therefore ends with that
  error and not `ErrAuthFailure`. One helper, `secretKey`, asks for every key,
  so the rule holds for the typed prompt and the pasted credential alike, and
  a repeat ask first checks the run's context (0085-MADR D2, D3, D10). A
  refused key from
  the environment or `Options.Existing`, or a refused session or CLI login,
  is an error naming that source. Any other listing failure falls back to
  the built-in catalog, the provider's curated model ids, which carry no
  facts since 0093-MADR, with a warning. Every notice that reports a service's
  error, the refusal, the three listing warnings, Kilo's profile (read for
  its organizations or to verify the key) and a
  failed revocation, shows its class and HTTP status, never its text: a
  service can echo a key it has masked itself, which redaction leaves as it
  is. A returned error keeps its text, for `errors.Is` (0056-MADR D3).
- **`TextPrompter`** marks a choice with a `Choice.Unavailable` reason
  "(unavailable)", refuses its number with the reason and never takes it as
  the default. It strips control characters from what `Notify` writes.
  Its masked entry redraws only when its input has caught up, pads rather
  than erasing the line, ignores a lone Escape, clears on Ctrl-U, and
  cancels on Ctrl-C with an error matching `context.Canceled`. A cursor or
  function key, or a paste's bracket marker, adds nothing, even when its
  escape sequence is split across reads (0059-MADR W4). A hidden entry ended
  by a CR, on a terminal, waits up to 50 ms in raw mode for the LF of the
  same Enter and drops it, so a CR+LF Enter or paste whose LF comes in a
  later read does not answer the next question; a later LF, such as the
  next Enter, still does. The wait is `select(2)` on Unix and the console's
  pending key events on Windows, and it reads nothing after `Secret`
  returns (0087-MADR A1 to A7).
- **Fallbacks.** The fallback round preselects the saved fallbacks it
  offers. A saved one that the menu does not recommend is offered too,
  after the recommendations, marked "saved", so a blank answer keeps it
  (0020-MADR F50; 0059-MADR W7).

## Sign-in steps

A sign-in is a sequence of numbered steps in the vocabulary of the auth
contract module, whether a person reads them off a handle or the wizard
renders them (0074-MADR D2, D3, D6). Nothing in it saves a credential: the
caller saves, as the wizard does after its listing.

- **Method facts.** Each `llmprovider.AuthMethod` carries nine facts, plain
  strings and booleans that spell the contract's wire values, so that the
  root imports no v0 module: `Kind`, `Completion`, `Paste`, `FirstPaste`,
  `Yields`, `ClientIdentity`, `Slot`, `Refreshable` and `Revocable`. The
  built-in descriptors of OpenAI, Grok and Kilo set them, and
  `AuthMethod.Interactive` and `HeadlessOK` are deprecated, their values
  unchanged. `signin.Methods(d)` returns a descriptor's methods as the
  contract's `Method` values, and one `api_key` method for a descriptor that
  requires a key and lists none. OpenAI's and Grok's `browser_oauth` are
  `browser_paste` with `Paste` `url_or_code`; the plan's first sign-in takes
  `FirstPaste` `url_only`.
- **The engine.** `internal/signinflow` runs one sign-in. It takes `auth`'s
  login functions as values, emits the steps in order with `Seq` from 1
  (`open_url` then a `paste`, or `show_code` then `waiting`, and last `done`
  or `failed`), takes the answer to a step that asks, and returns the result.
  A browser sign-in has a `paste` step only when the method's `Paste` (or
  `FirstPaste` for a first plan sign-in) is set and the caller has not set
  `NoPaste`. A pasted value is checked before it reaches `auth`: the state,
  a code, and a `client_id` where only a URL is accepted. A bad paste is
  asked again with a reason that never holds it, and the third bad one ends
  the sign-in as `invalid_request`. A pasted URL with this sign-in's state
  and an `error` passes to `auth`, which ends it as `denied`. An address
  pasted with no scheme, as the address bar shows it until it is tapped, is
  read as the address when it begins with the callback's exact host and port
  (`127.0.0.1:1455/auth/callback?...`): the engine hands `auth` the text with
  `http://` in front and every check above applies; one that does not parse is
  refused and asked again, and a paste with any other beginning is read as it
  was. `auth` itself reads a schemeless text as a bare code, for a caller of
  its own logins (0083-MADR D11).
- **`NoLoopback`.** `OAuthFlowOptions.NoLoopback` and
  `ChatGPTPlanOptions.NoLoopback` bind no callback listener, so a paste
  alone completes a browser sign-in. A sign-in with it and no `InputCode` is
  `ErrInvalidRequest`, before any request. OpenAI's redirect names its first
  registered port. Grok's names `http://127.0.0.1:<port>/callback`, a random
  port in 49152 to 65535 that nothing binds. A device sign-in ignores it.
- **The handle.** `llmprovider/x/signin` (experimental, R4) puts the engine
  behind one type. `Start(ctx, provider, method, Options)` drives eight
  pairs: `device_code` (OpenAI, Grok, Kilo), `browser_oauth` (OpenAI, Grok),
  `chatgpt_plan` and `import_vendor_cli` (OpenAI, Grok); any other pair is
  `ErrUnsupported`. `Start` takes no registry, and the package may import
  neither the providers nor a `Registry` (R2), so it holds its own table of
  those pairs' facts, copied from the descriptors, and
  `TestMethods_StartFactsAreTheDescriptors_0074` fails when a descriptor
  changes and the table does not follow. A `SignIn`'s `Steps` channel is
  closed after the last step, `Answer` answers a step by its `Seq`, `Wait`
  returns a `Credential` (`APIKey`, `Session`, `AccessOnly`, `DeviceKey` or
  `ReadThrough`) or the sign-in's error, and `Cancel` ends it with kind
  `canceled`. `ErrorKindOf` maps an error to the contract's failure kinds,
  most specific first; `ErrSignInDenied` and `ErrSignInExpired` give it
  `denied` and `expired`. `VerifyKilo(ctx, key, organization, opts...)`
  reads Kilo's profile once, through the check in `internal/signinflow` that
  the wizard uses, to say whether Kilo accepts a key: nil when it answers,
  when the credential has an organization and when it cannot say, a stall
  past its own bound of `signinflow.DefaultCheckLimit` (10 s, the wizard's
  default discovery limit) included; the profile's 401 `*APIError`, matching
  `ErrAuthFailure`, when it refuses; the caller's ctx's error when that ctx
  has ended; `ErrInvalidRequest`, with no request, for options that cannot
  be used, for a key holding an ASCII control character and for a key that
  begins as a URL that cannot be read, or one VB48 refuses. It saves nothing (0080-MADR D10).
  `WithVerifyContext`, experimental, makes the context the check runs under
  in place of the 10 s, and `auth.WithRequestContext` the profile request's in
  place of its 30 s; one alone leaves the other bound (0107-MADR D1, D1b,
  VB41 to VB48). The wizard reads neither.
- **The wizard.** Its browser, plan and device sign-ins run on the same
  engine, with their notices, prompts and paste text as before. A paste the
  engine refuses is asked again with a warning that gives its reason, where
  `auth` once received it. `Options.Driver`, a `wizard.StepDriver` whose
  method `SignInStep` is called once per step, replaces the `Prompter`'s
  sign-in notices and paste, `Options.ShowDeviceCode` and `Options.OpenURL`,
  for a caller with no terminal. It is given the sign-in's last step, `done`
  or `failed`, exactly once and last, unless its own error ended the
  sign-in: then it is given none, and the error is returned as it is. An
  error on the last step is one warning notice and changes nothing. An
  `Options.OpenURL` error is a warning notice, and the sign-in goes on. The
  vendor import has no step.
- **The consent step and the client store in the engine** (0075-MADR D4,
  D7). A plan sign-in whose method states a consent starts with a `confirm`
  step, the consent's id, its text (the app's, from `Spec.ConsentText`, else
  the method's), the usage link and `default` false, unless the session
  being signed in to again holds an answer, which is carried; an answer with
  no `Confirm` is a no, the sign-in goes on either way, and a failed sign-in
  records none. The answer is put on the returned session through
  `auth.SetConsent`, on a one-session store of the engine's own, so the
  entries' format stays `auth`'s. `Spec.ClientStore` loads and saves the
  issued client; a load that fails ends the sign-in before the login, and a
  save that fails is `Result.ClientSaveErr`, which the wizard shows as a
  warning and the sign-in survives. The wizard shows the consent as a
  `Select` of "Allow background use", "Do not allow background use" (the
  default) and "Cancel the sign-in", titled with the step's text and the
  usage page, and a `Driver` is given the plain step and answers with
  `Answer.Confirm`. `wizard.Options.HostID`, `signin.Options.HostID` and
  `signin.Options.ClientStore` reach the engine; the wizard uses its
  `TokenStore` when it implements `auth.ClientStore`.

## Identity

Every request names this module and the calling application:
`User-Agent: <app>/<version> (<os>; <arch>) go-llmprovider-sdk/<version>`.
`WithClientInfo` names the application and `WithSessionID` the conversation.
The ChatGPT `originator` header is `WithClientInfo`'s name, and the Grok
OAuth `referrer` is the sign-in's `auth.Identity`; each is
`go-llmprovider-sdk` without one. A ChatGPT plan session sends no
`originator`. The trailer, `go-llmprovider-sdk/<version>`, stays on every
User-Agent.

A session carries its sign-in's identity in memory, and its refresh and
revocation, with the discovery the revocation reads first, lead their
User-Agent with that name (0079-MADR D2, D3). A store keeps none, so a
session loaded from one has none until it is given one with
`(*auth.OAuthSession).UseIdentity`, in which the first non-zero name wins.
The OpenAI and Grok providers, `catalog`'s listings and its `CachedModel`,
`LookupModel` and `CachedFacts` lookups give a session `WithClientInfo`'s
name and `Settings.ClientVersion` before they read its token, when the name
is not this module's; the wizard names its own requests (the listing check,
the Ollama check, the Kilo profile and the listing of a ChatGPT session) and
its logout with `Options.Identity`, which a `WithClientInfo` in
`ProviderOptions` overrides (D4, D5).

## The dependency rule

The standard library, `golang.org/x/term` and `golang.org/x/sys` only, and the
nested module `authcontract`, which is standard library only; any other module needs a
MADR (AGENTS.md). Nothing imports `mcplib` or the MCP go-sdk.

## Tooling

- **`make` targets:** `test`, `test-sum`, `fmt`, `vet`, `lint`, `tidy`,
  `vuln`, `pre-add-check`, `parity-check`, `dep-check`, `coverage-check`,
  `api-check`, `contract-check`, `generate-check`, `records-check`,
  `tables-check`, `fixtures-check`, `changelog-check`, `docs-check`,
  `gate-selftest`, `tools-test`, `help`.
  `lint` runs golangci-lint twice: for the host and with `GOOS=windows`, so the
  `_windows.go` files are linted. Its `nolintlint` requires every `//nolint`
  to name its linter and still be needed.
- **`dep-check`** (`scripts/check_deps.py`) reads every package's
  dependencies with `go list -deps`, and again with `-test` for its tests,
  for the host and with `GOOS=windows`, so an import in a `_windows.go` file
  or in a test is checked too. It fails when a package other than `wizard`
  reaches beyond the standard library and this module, or `wizard` beyond
  `golang.org/x/term` and the `golang.org/x/sys` it needs, and when `go.mod`
  requires any module but `golang.org/x/term`, `golang.org/x/sys` and `authcontract`.
- **`coverage-check`** (`scripts/check_coverage.py`) measures each package
  with `go test -cover` against its floor in `scripts/coverage-floors.txt`:
  - `llmprovider` (95.9 %) and `wizard` (86.4 %), two points below their
    measure on 2026-10-05 (0021-PLAN step 6.3);
  - `internal/redact` (100.0 %);
  - `llmprovider/ownerperm` (87.7 %), and, on a Windows host only,
    its `llmprovider/ownerperm@windows` row (82.6 %): a `package@goos` row
    replaces the plain row when the gate runs under that GOOS, and CI has no
    Windows coverage leg, so a Windows host runs
    `python -B scripts/check_coverage.py` (0103-MADR X7);
  - 80 % for every other package.

  `llmprovider/internal/wirecase` (89.5 %), which has no tests of its own,
  is measured by the provider packages' tests, with `-coverpkg`. A package
  with no statements has no floor.
- **`api-check`** (`scripts/check_api.py`) runs `apidiff`, at the version
  pinned in the script, with `go run`, against the latest `v1.X.Y` tag. It
  fails on an incompatible change outside `llmprovider/x/` and the internal
  packages. Before the first such tag it reports that there is nothing to
  compare, and passes.
  *(2026-11-24: one recorded exception. Against `v1.32.0` it accepts
  exactly the eight removals of
  [0093-MADR](decisions/0093-MADR-take-model-metadata-from-the-caller.md)
  D10 and Q1, each by name in `ACCEPTED`, printed as accepted with the
  record; any other incompatible change still fails.)*
- **`generate-check`** (`scripts/check_generated.py`) reruns each
  `//go:generate` line that names `-output` (as `-output X` or `-output=X`),
  into a temporary file, and fails when the committed file differs, or when
  it checks no file at all. Today that is `mkwinsyscall` for
  `llmprovider/ownerperm` and `llmprovider/internal/filelock`, each
  pinned in its `doc.go`, whose generator is not a module requirement, and
  `authcontract`'s own `internal/schemagen` for `authcontract.schema.json`
  (`authcontract/doc.go`): three files.
- **`scripts/check_parity_map.py`** (G-parity) fails when an identifier in
  `docs/guides/migrating-from-mcplib.ids`, the exported identifiers of
  `mcplib` `v1.6.0` `llmprovider` and `wizard`, has no row in
  `docs/guides/migrating-from-mcplib.md`, a row names one that is not in
  the list, or a row's "SDK equivalent" is empty, names an identifier the
  SDK does not export, or names nothing that resolves and is not one of the
  markers `none`, `removed` or `Here`. `make parity-check` runs it.
- **`records-check`** (`scripts/check_records.py`) checks the records
  under `docs/decisions/` and `docs/reports/`:
  - names and directories;
  - statuses by kind;
  - that each PLAN has its number's MADR and names it;
  - that `docs/README.md`'s Records table has one row per record, with the
    file's status, and a count that matches.

  `--next` prints the next record number.
- **`changelog-check`** (`scripts/check_changelog.py`, 0048-MADR D5,
  0094-MADR) holds `CHANGELOG.md` to the `v*` tags and
  `authcontract/CHANGELOG.md` to the `authcontract/v*` tags: a section for
  each tag, newest first, dated by its tag's commit. It compares each
  released section's body, and its tag's compare link, with their text in
  the first tag's file that carries them (v1.16.0's for v1.0.0 to v1.15.0,
  v1.24.1's for v1.24.0), so a new entry goes under `[Unreleased]`. A
  released heading may carry a `[YANKED]` suffix; a needed fix is an `ACCEPTED`
  entry, a tag and the reviewed commit whose text becomes the section's,
  with its record. It reads the tags' files with two `git cat-file`
  processes per file and fetches nothing. A shallow clone, a tag or
  accepted commit the clone does not hold, two or more untagged sections
  above the newest tag, or a changelog that is not UTF-8 exits 2. A
  missing middle tag exits 1, as a section with no tag, and a missing
  newest tag reads as the release being prepared. A stale `ACCEPTED`
  entry fails. `--section TAG` prints a section for the release job.
- **`markdownlint`**, **`links-check`** and **`disclosure-check`**
  (0063-MADR) are the documentation gates both workflows run.
  `markdownlint` runs `markdownlint-cli2` at the `Makefile`'s one pin on
  `scripts/check_links.py --lint-files`, every Markdown file but the
  records, which keep their own conventions (0047-MADR A2).
  `scripts/check_links.py` checks every relative link.
  `scripts/check_disclosure.py` fails on a macOS, Linux or Windows home
  path in any file git tracks or would add, `<user>` exempt, and reads no
  account name, host name or deny list.
- **`gate-selftest`** (`scripts/test_gates.py`, standard-library
  `unittest`) copies the tree, plants breaches of each gate (dep-check,
  generate-check, parity-check, coverage-check, api-check, contract-check, records-check,
  tables-check, fixtures-check, docs-check, changelog-check, links-check,
  disclosure-check, and markdownlint's file list and target), and requires
  each to fail, then every gate to pass on a clean copy. Its changelog
  cases anchor on old tags or find the newest tagged section at run time,
  and tag the release being prepared before they tag or add a section, so
  none depends on which tag is newest (0094-MADR RS17). Its workflow
  contract reads both workflows' lines: `ci.yml` keeps its triggers and
  gains no `paths` filter, `docs.yml` runs for every path `ci.yml`
  ignores, each gate is a Markdown gate, run by both, or a code gate, run
  by `ci.yml` alone, `ci.yml` runs every code gate, and `docs.yml` uses
  `ci.yml`'s actions and pins.
- **G-wire** is `TestWireGoldens` in each provider package, part of
  `go test`. Through `llmprovider/internal/wirecase` it drives 21 provider
  and gateway-route cases through 14 scenarios (text, forced tool,
  thinking, thinking tool, items, continuation where the provider continues,
  flags, the two cache retentions, the deferral's offer and load,
  `effort-max`, `image`, listing): 280 golden files, as `go test -v`
  counted them on 2026-10-26 (0061-MADR F16, D11). 0098-MADR EN28 adds two
  scenarios, `effort-none` and `effort-minimal`, for every case: 44 files,
  360 in all under `testdata/wire` on 2026-11-28. It runs them against
  `internal/wiretest`, and
  compares each recording with
  `llmprovider/providers/<id>/testdata/wire/<case>/<scenario>.json`. The files were
  recorded at the end of 0002-PLAN Phase 7, except `together`'s, added with
  the provider (0017-PLAN U1). `-update` rewrites them, and is used only for
  a difference a record explains.
- **`scripts/go-precheck.sh`** runs `gofmt` on the given Go files,
  `golangci-lint run -c .golangci.yml --build-tags live_gateways ./...` for
  the host and with `GOOS=windows` (so the live-tagged tests and the
  `_windows.go` files are linted too), `go vet` and `go test -race` on their
  packages, `go mod tidy -diff`, and `govulncheck ./...`. `make pre-add-check` runs it, and so does
  the machine-wide agent gate before an agent `git commit` that stages Go
  files. A file of the nested module `authcontract` is checked in that
  module, with `go -C`: `go vet` and `go test -race` on all its packages,
  `golangci-lint` from its directory with the root's configuration, and
  `go mod tidy -diff`; with no files, every module is checked (0073-MADR
  D8).
- **`tools/`** (0035-MADR) holds the maintainer tools, in Python on the
  standard library. `tools/gate.py` runs every local check on a scratch
  clone of the working tree, once the load average is below the CPU count:
  the checks above, `go vet` for three platforms with and without
  `live_gateways`, the suite shuffled and again with every package run
  twice in one process (`test-repeat`, which fails on a test that reads what
  its own first run left in a process-wide cache; 0058-MADR's amendment of
  2026-10-24), `make markdownlint`, `links-check` and
  `disclosure-check`, the identifier scan, and
  `tools-test`. `tools/cachecensus.py` reports the tests that write the
  process's catalog caches, `--any-url` at any URL and with the keys two
  tests share (0058-MADR D5, D7). `make tools-test`
  (`tools/test_tools.py`) proves each tool fails on a planted input. CI
  runs neither. 0047-MADR added `records.py` (a record's status and index
  row), `recordlint.py` (an edit's new markdownlint findings) and
  `claims.py --plants`, and the CI gate
  `fixtures-check` (`scripts/check_fixtures.py`). 0067-MADR added
  `redgreen.py` (named tests, each red or each green, at a revision),
  `leakfind.py` (the tests behind a `localonly` leak), `records.py open`
  (the records still open) and `gate.py --markdown` (the checks a
  Markdown-only change needs).
- **CI** (`.github/workflows/ci.yml`) runs on Linux, macOS and Windows, with
  the Go version read from `go.mod`, on each push to `main`, each pull
  request, and weekly: `go test -shuffle=on`. On Linux it also runs:
  - `go test -race -shuffle=on`;
  - `govulncheck`, pinned in the workflow;
  - `go vet`, `gofmt`, `go mod tidy -diff` and `make lint`;
  - `go vet -tags live_gateways`;
  - `make parity-check dep-check coverage-check api-check contract-check
    generate-check records-check tables-check fixtures-check changelog-check docs-check
    markdownlint links-check disclosure-check gate-selftest`.

  It checks out the full history, so that `api-check` and `changelog-check`
  see the tags; without them `changelog-check` exits 2 (0094-MADR D4). A
  job stops after 30 minutes, and a newer push to a pull request cancels
  its older run. On a `v*` tag, once every `validate` job
  has passed, the `release` job, the only one that may write, creates the
  tag's GitHub Release with its `CHANGELOG.md` section as the notes, each
  relative link pointed at its file at the tag (0048-MADR D5; 0048-PLAN
  Phase 5 step 7). Only the six newest tags keep a Release: each release
  deletes the seventh-newest's, leaving its tag and section (0055-MADR,
  amendment of 2026-11-10).

  A push to `main` or a pull request that changes only Markdown skips it
  (`paths-ignore: ['**.md']`). **Docs** (`.github/workflows/docs.yml`) runs
  instead, on one Linux runner, with `ci.yml`'s checkout of the full
  history, its Go version and its pinned golangci-lint, which the
  self-test's precheck test runs: `make parity-check records-check
  tables-check changelog-check markdownlint links-check disclosure-check
  gate-selftest`, the gates that read Markdown, the documentation gates of
  0063-MADR, and the gates' self-test, whose plants replace exact strings
  in the docs. `markdownlint` runs through `npx`, at the `Makefile`'s pin.
  A test in the self-test fails when `docs.yml` lacks a tool `ci.yml`
  installs before its own self-test. A
  change to anything else runs CI, and Docs too when it also changes
  Markdown or `docs.yml`. GitHub does not filter a tag push, and the weekly
  run is not a push, so both always run CI in full, and a Release still
  follows a full `validate`
  ([0052-MADR](decisions/0052-MADR-skip-full-ci-for-docs-only-pushes.md)).

## What is not here

- **Streamed reasoning on the Gemini wires.** generateContent and
  Interactions send no thought-summary delta in their streams, as measured,
  so their reasoning arrives only as an item.
- **`llmprovider/x/`.** One experimental package exists, `llmprovider/x/signin`
  (R4): it is outside `make api-check` and may change in any release until a
  record promotes it (0074-MADR D9).
