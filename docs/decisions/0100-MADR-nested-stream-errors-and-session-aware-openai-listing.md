---
status: accepted
date: 2026-12-01
decision-makers: repository owner
consulted: "GitHub issue maccavelli/go-llmprovider-sdk#14 (its live evidence of 2026-12-01/02, read in full); the consumer tracker maccavelli/gobble-cli#20; this repository at a100a97 (v1.35.1 plus one records commit), read only; gobble-cli at 83f4f1f, its llm/provider/list.go and its auth.json store, read only; xAI's documentation, read 2026-12-01 (More Information); the owner's rulings of 2026-12-01, relayed by the coordinator and quoted below; the coordinator's missing-cases review of the first draft"
informed: "gobble-cli, which pins v1.35.2 and adds its boundary tests, and the error and actions it shows for both providers, under a record of its own once this ships"
---

<!-- markdownlint-disable MD013 MD024 -->

# Plan-Session Fixes: Classify a Nested Stream Error Event, List an OpenAI Session's Own Models in `catalog.List`, and Classify xAI's Quota

Associated PLAN: [0100-PLAN-nested-stream-errors-and-session-aware-openai-listing.md](0100-PLAN-nested-stream-errors-and-session-aware-openai-listing.md)

*(2026-12-01, first draft. The tree was clean at `a100a97` on `main`, one records commit after `v1.35.1`. `python3 -B scripts/check_records.py --next` printed `0100`.)*

*(2026-12-01, second draft, before any commit. The owner ruled OQ1 to OQ3, accepted D3 and D4, and folded Grok's quota into this record (the rulings are quoted in "Owner rulings"). The coordinator's missing-cases review found seven gaps and three factual errors. This draft decides the rulings as rows, rewrites D3 for OQ3, and adds D6 (the session's cache key), D7 (the live check), D8 (xAI's quota) and D9 (the Grok probe). It adds rows NE11, SL6b, SL9b, SL13b, SL23 to SL25, LC1 to LC4 and GQ1 to GQ8, and corrects the Neutral consequence. One question is open, OQ4, on the xAI quota shapes that xAI's documentation does not give. The record stays `proposed` until it is ruled; every other row is decided.)*

*(2026-12-01, amendment 1: the owner ruled OQ4, "Nothing xAI-specific until the capture (Recommended)", and approved the PLAN, "Approve; build phases 0–5 (Recommended)". Both are quoted in "Owner rulings". GQ2, GQ3's second case and GQ4's body field are decided as ruled: nothing xAI-specific until the owner's probe capture, whose rows come by a later dated amendment. Every row is decided, so the record is `accepted`.)*

*(2026-12-01, amendment 2: Phase 0's markdown gate found that `scripts/test_gates.py:372` expects `--next` to print the literal `0100`, so this record's own number fails `gate-selftest`. The owner ruled "Fix the test to plant 9998 and expect 9999 (Recommended)" (quoted in "Owner rulings"); row RL5 records it.)*

*(2026-12-01, amendment 3, from Phase 1's code review. NE2 as written, "`RetryAfter` is above zero in both", cannot hold for `server_error` or `subscription_sharing_user_not_eligible`. The classifier sets a delay only from headers, a reset time, a Google RetryInfo, or a rate limit's "try again in" (`llmprovider/api_error.go:440` to `:454`), and those two objects carry none. NE2 now reads: `RetryAfter` is above zero in both, and within 1 s, for the objects that state a delay (`rate_limit_exceeded` with "try again in", and the `resets_at` quota object); it is zero in both for the two that state none. The test asserts each object's own expectation. Its plant, `RetryAfter` zeroed on both paths, is caught. NE1's "the stream ends at the first event" gains an assertion: the error event followed by `response.completed` still gives the quota error and no response. Its plant, the nested error event falling through, is caught. Neither changes D1 or the code.)*

*(2026-12-02, amendment 4, from Phase 2's code review. A ChatGPT session's reply with no `models` array was a case no row decided. `chatgpt.CodexSlugs(nil)` returns `ErrCodexListedNone`, as the provider always has, so D3 would have shown that reply as a valid empty listing. The owner ruled "Treat it as unreadable, like a plan reply (Recommended)" (quoted in "Owner rulings"). D3's "Unreadable" list now covers both session kinds: `catalog` checks for a missing array before calling `CodexSlugs` and returns `ErrIncomplete` with exactly `model listing: the chatgpt catalog has no "models" array`. The provider's `ListModels` is unchanged. Row SL5b records it.)*

*(2026-12-02, amendment 5, from Phase 3's build. These findings change how the decisions are built and tested; no decision changes. They wait for the coordinator's acceptance before the commit.*

* *D4 as written cannot be built inside `discovery.go`. `metadataCurate` makes every usable id a candidate, so an uncovered slug was sorted by id among the candidates (`model_ranking.go:247`, `capableOrder`'s last key), not filled in the session's order. And `agentBand` reordered the band's uncovered ids by id. Building D4 therefore takes two changes outside the PLAN's file list:*
  * *`model_metadata.go` gains `metadataCurateCovered`, which leaves an uncovered id out of the candidates;*
  * *`model_ranking.go`'s `agentBand` sorts stably, with a non-candidate after the candidates and in the fill's order.*

  *Every existing caller makes every id a candidate, so neither change alters any other provider's ranking. Plants of both are caught by SL10's test.*
* *SL23 as written ("`CachedModel` keys under D6's key, so a second call … sends nothing") is not observable. A session's listing emits no per-model facts (SL21), so `CachedModel`'s and `CachedFacts`' reads under any key find nothing. And the background fetch goes through `listAndRecord`, which keys and fetches as `List` does, so a second call is served by the listing cache whatever key `CachedModel` reads. Three plants of a session key in `lookup.go` went uncaught, and so `lookup.go` is left unchanged. SL23 now reads: `LookupModel` and `CachedModel` list a session through `listAndRecord`'s session listing; a key's `data` reply to `LookupModel` on a plan session is `ErrIncomplete`; a second `CachedModel` after a token refresh sends no request. Its plants (the session branch removed, `listAndRecord` without the session) are caught. Keying the lookups is a follow-up with SL21.*
* *SL25 gains `TestCachedLimits_Session_0100`: a backend read kept by `LookupLimits` for a plan session is found by `CachedLimits` after a token refresh. Its plant, `CachedLimits` keyed without the session, is caught.)*

*(2026-12-02, amendment 6: the owner's rulings on amendment 5 and on Phase 3's review questions, quoted in "Owner rulings".*

* *The deviations: "Accept all three (Recommended)". Amendment 5 stands, and the Phase 3 commit proceeds.*
* *Shared fetch: "Accept it; record it under SL22 (Recommended)". Two sessions of one account share one in-flight fetch under D6's key. If the leader's token is stale, the follower receives the leader's 401, and `renewRefused` spends one extra refresh. SL22 records it as a consequence of D6.*
* *Raw token: "Note it for gobble's adoption record (Recommended)". A caller that hands `CachedLimits` or `CachedFacts` a session's token through `WithAPIKey`, rather than the session, misses the session-keyed reads. The openai provider does not do so. The PLAN's hand-off to gobble-cli's adoption record names the check.*
* *`CachedModel`: "Emit per-model facts for sessions now". SL23's session keying becomes a target again, under PLAN Phase 3b. That phase first drafts its rows from the facts each session listing actually carries. Its rows are added to this record by a later amendment, before any code.)*

*(2026-12-02, amendment 7: Phase 3b's rows, FS1 to FS5, and the owner's three rulings on them, quoted in "Owner rulings".*

* *The evidence for each session listing's per-model facts.*
  * *Codex backend: the recorded fixture `llmprovider/catalog/testdata/rawlistings-2026-10-15/chatgpt.json`, 6 entries, agrees with upstream Codex's `ModelInfo` (`codex-rs/protocol/src/openai_models.rs:426` to `:528`). Each entry carries `display_name`, `context_window` (272000) and `max_context_window` (872000); upstream's window is `context_window`, else `max_context_window` (`:564`). It also carries `input_modalities` and `supported_reasoning_levels[].effort` (`low` to `max`, and `ultra`).*
  * *No session listing states a maximum output, tool use, a release date or a cost.*
  * *The plan's `/v1/models` entries are evidenced only as far as `slug` and `visibility`. Issue #14 elides the rest, and SL1's fixture is synthetic.*
* *Ruled: "Hold Phase 3b until a plan capture exists". No per-model facts are emitted for either session kind until a plan `/v1/models` capture exists. Phase 3b then builds Codex and plan facts together.*
* *Ruled: "Drop efforts the SDK doesn't know (Recommended)". FS1 emits only the efforts `llmprovider` defines; `ultra` is skipped until the SDK defines it.*
* *Ruled: "Window in the listing facts; limits keep only the backend read (Recommended)". FS1 emits the window as a listing fact. For a session, `assembleLimits` takes its window only from the backend read, so each fact has one source of evidence.*
* *The capture comes from the owner's Phase 4 live check: LC1 also writes each plan entry's field names and JSON types, with no values, to `tmp/live-0100/plan-fields.txt`.*
* *SL23 stays restored, as Phase 3b's target (FS5).)*

*(2026-12-02, amendment 8, from Phase 5's build. Two facts this record asserted were wrong; each is corrected to what the code does. Neither changes a decision.*

* *GQ4 and D8 said a `Retry-After` header "sets `RetryAfter` and `ResetAt`, as on every service". `transport.RetryAfterAt` (`llmprovider/internal/transport/transport.go:253` to `:272`) sets `ResetAt` only for an HTTP-date value. A value in seconds sets `RetryAfter` alone. GQ4 now reads: a seconds value sets `RetryAfter`; an HTTP-date value sets both. `TestGrok_RateLimit429_0100` has a case for each.*
* *D9's redaction said "any run of 20 or more token characters" becomes `REDACTED`. That would also remove the error codes the capture exists to record, such as `subscription_sharing_usage_limit_exceeded` (41 characters). The rule is now: a run of 20 or more token characters that holds both a letter and a digit, as a key, a JWT segment or a hex id does. A code holds no digit and is kept; `test_redaction` asserts both.)*

*(2026-12-02, amendment 9, from Phase 5's code review. It waits for the coordinator's acceptance before the commit. D9's redaction by name pattern left identifiers through, and dropped evidence the capture needs. D9 is built as follows; its intent, a probe that writes no identifier, is unchanged.*

* *An error object is written by an allowlist. A member keeps its value when its name is `type`, `code`, `message`, `param`, `error` or `status`, or names a reset, retry, limit, window, quota, remaining, plan, tier or time. Any other member keeps its name, and its value, at any depth and in any list, becomes `REDACTED`.*
* *Kept text is scrubbed: every token-character run that holds any 8 characters of the session's token goes whole, as do UUIDs, e-mail addresses, and 20-character runs holding a letter and a digit.*
* *The rate-limit headers keep their values when they are well formed: `retry-after` in seconds or as an HTTP date; `x-ratelimit-*` as a number, a duration such as `6m0s`, or an RFC 3339 time. Every other header is written by its name alone.*
* *A stream is told by its content type or any SSE field line, a leading comment included. An error event is told by its type, its `event:` line, or an `error` member.*
* *The probe follows no redirect: a 3xx is recorded, and the token is sent once, to one URL.*
* *It refuses a token outside the token alphabet. Any unexpected exception prints only its type name.*

*A stated limit: an identifier inside a kept message, shorter than 20 characters or holding no digit, survives. So the capture goes through `tools/denyscan.py` and `make fixtures-check` on a scratch copy before a fixture is cut from it (PLAN step 5.4). Plants of each rule are caught by `TestGrokProbe`.)*

*(2026-12-03, amendment 10: Phase 4b, a plan grant left live after a failed check. Phase 4's review found a pre-existing defect in `llmprovider/auth/oauth_plan.go:169` to `:174`. When the browser sign-in has exchanged its code, but the grant lacks plan usage or the ID token is refused, `LoginChatGPTPlan` returns an error and no session. The grant it was issued stays live, and the caller holds nothing to revoke it with. The owner ruled "Fold into SDK 0100 as a Phase 4b before the v1.35.2 tag (Recommended)", quoted in "Owner rulings". Rows PB1 to PB5 decide it:*

* *After a failed check, the sign-in revokes the grant it was issued, as a sign-out does.*
* *The check's error still wins.*
* *A failed revocation is reported in the error's text, never its kind.*

*A failed revocation is not logged: `ChatGPTPlanOptions` has no logger, and adding one is an exported change, which a patch release cannot carry (R48). The text names the failure's kind alone, never its message.)*

*(2026-12-04, amendment 11: Phase 3b's plan capture exists, and FS1 to FS5 are no longer held. The owner's plan run (LC1, 2026-12-04) wrote `plan-fields.txt`. It shows the plan's `/v1/models` entries carrying the same fields as the Codex backend's and upstream Codex's `ModelInfo`, each on all 12 entries:*

* *`display_name` (string), `context_window` (number) and `max_context_window` (number);*
* *`input_modalities` (array) and `supported_reasoning_levels` (array);*
* *besides these, `default_reasoning_level`, `priority`, `supported_in_api`, `visibility` and `slug`.*

*No entry states a maximum output, tool use, a release date or a cost, as FS3 says. The capture records top-level types alone, so an array's elements are read in upstream Codex's shape, as the Codex fixture's are. An array holding an element of another shape states nothing for that field (FS2), since stating part of an efforts list would narrow what requests may ask for.*

*FS1 to FS5 stand as drafted, with the efforts rule and the window's single evidence as amendment 7 rules them; each is now decided and built in Phase 3b. No case is open. FS1's "else `max_context_window`" reads as upstream Codex's `context_window.or(max_context_window)` (`codex-rs/protocol/src/openai_models.rs:565`): the fallback applies when `context_window` is absent or null. A present `context_window` that is zero, negative or of another shape states no window (FS2), and `max_context_window` is not read. A session's Codex slugs are trimmed, as its plan slugs and its facts' IDs are, so a slug and its facts agree.*

*Observation, not a row of this record: plan entries carry `supported_in_api` and `priority`, which `chatgpt.PlanSlugs` (0043-MADR D5) does not read. That is put to the owner as a follow-up.*

*Correction to amendment 6, found by Phase 3b's review: "The openai provider does not do so" is false. Its request-time `facts` (`providers/openai/openai.go:463`) hands `CachedFacts` the session's token through `WithAPIKey`, which replaces the session's token source (`settings.go:111`), so a session's requests find none of FS1's facts. Requests behave as they did before Phase 3b. `CachedLimits` in `limit.go` is not reached for a ChatGPT or plan session. Whether requests should use session facts, which would narrow efforts and refuse images by those facts, is not a row of this record. It is put to the owner.)*

*(2026-12-04, amendment 12: a session's requests read its listing's facts. The owner ruled "Pass the session through to requests in a new row now" (option text: "Requests start enforcing efforts and image support; more build."), quoted in "Owner rulings". The openai provider's request-time `facts` hands `CachedFacts` the session and the request's own token, not a raw key, so a ChatGPT or plan session's request finds FS1's facts under D6's key. The source is not asked for a token again (0041-MADR D1). The API-key path decides every case, and a session's request follows it, as rows FS6 to FS8 state:*

* *An effort the facts do not list is stepped to the nearest effort they list, lower first, and sent with a `WarningEffortDegraded`. `EffortNone`, unlisted, is sent as the lowest effort listed, with the same warning. Never refused, never dropped while the facts list one. Sources: `providers/openai/openai.go:36` to `:45`, `:562`; `internal/wire/learn.go:280` to `:298`.*
* *An image input to a model whose facts state its input without image is refused before the network, with `ErrUnsupported`. Source: `internal/wire/images.go:23` to `:28`; 0061-MADR D5. A plan session's images are already refused before the network (0043, Q11), so this changes a ChatGPT session alone.*
* *A request with no session, an API key's, takes the same path as before. It hands `CachedFacts` `WithAPIKey(token)`, unchanged.)*

*(2026-12-07, amendment 13: the Grok quota capture exists. The owner approved the agent running the probe ("no run the online test for me. approved", quoted in "Owner rulings"), and it ran the same day. xAI answered HTTP 402 with the flat body `{"code":"personal-team-blocked:spending-limit","error":"You have run out of credits or need a Grok subscription. Add credits at https://grok.com/?_s=usage or upgrade at https://grok.com/supergrok."}`: no `Retry-After`, no `x-ratelimit-*` values (their names alone), no reset time in the body, and no stream, the quota being refused before the stream starts. The body passed `tools/denyscan.py` and `scripts/check_fixtures.py` and is committed as `llmprovider/providers/grok/testdata/quota-402-0100.json`, pinned by `TestGrok_QuotaCapture_0100` (`llmprovider/providers/grok/quota_0100_test.go`). The owner then ruled on the rows ("proceed", quoted in "Owner rulings"):*

* *GQ2 is decided: not observable. A spent Grok subscription is refused before the stream, so there is no `error` event and no `response.failed` carrying a quota object to classify. D1 and xAI's table stand, unobserved; nothing xAI-specific is built for the stream.*
* *GQ3's second case is decided: xAI answers a spent subscription with 402, not 429, and its documentation names 429 only as the rate limit. No quota-429 handling is added; a 429 stays a retryable `ErrRateLimited`.*
* *GQ4's body field is decided: there is none. xAI gives no reset time in any form, header or body, so nothing is parsed and `ResetAt` stays zero. GQ4's `Retry-After` case stands as built (amendment 8).*
* *OQ4's question is answered by evidence: the spent subscription's marker is the 402 carrying `code` `personal-team-blocked:spending-limit`. v1.35.2 already classifies this reply as terminal `ErrQuotaExhausted` (E38) with xAI's message, delivered from the flat string `error` field. The capture adds the fixture and the guard that pins it; the rows ship in the next patch under this record (D5).)*

## Context and Problem Statement

Issue #14 reports two defects on the OpenAI ChatGPT plan-session path (`auth.SessionChatGPTPlan`). Both were found while diagnosing a gobble 0.12.0 sign-in that worked in the browser and failed in the agent, and both were reproduced live against api.openai.com with this module at `a100a97`. The affected code is the same at v1.35.0 and v1.35.1.

**Finding 1: a nested stream `error` event loses its code and message.** A plan session whose Subscription Sharing limit is spent gets HTTP 200, then `event: error` with the error nested under `error{}`, then `response.failed` carrying the same object. `streamEvent` reads `code` and `message` from the top level only (E1, E2). `case "error":` passes those empty fields to `ClassifyStreamFailureBody` (E3). That function wraps the raw payload as `{"error": <event>}` (E7), so the real error sits two levels deep and is never read. The result is a retryable `ErrProviderUnavailable` with no code and no message. The caller retries a terminal quota failure, and OpenAI's message is never shown. `response.failed`'s object classifies correctly through `failed` (E4 to E6), and `subscription_sharing_usage_limit_exceeded` is already quota (E8, E9). The stream ends on the `error` event, though, so `response.failed` is never read. The flat form `{"type":"error","code":…,"message":…}` that 0020-MADR F39 fixed must keep working. It is pinned by `TestReadStream_ErrorEventIsClassified` (E10) and by `TestReadStream_FailureReturnsNoResponse`'s `"error"` case (E11). *(The issue cites `decode_0021_test.go` as F39's pin. That file holds only the W14 case; F39's classification test is in `answer_test.go`.)*

**Finding 2: `catalog.List` ignores the OpenAI session kind.** `fetchOpenAIUsable` always decodes the platform's API-key shape `{"data":[…]}` (E12, E13). A plan session's `GET /models` answers `{"models":[{"slug":…,"visibility":…}]}`, so the listing has no usable id and no error. `listingResult.catalog` then substitutes the static catalog with a nil `Err` (E15, E16). The caller sees `Live=false, Source=static, Err=nil`. gobble lists through `catalog.List` (G1), offers the static menu, and the plan refuses those models with `model_not_found`. The same path cannot list a ChatGPT (Codex) session either. The module already lists both sessions correctly elsewhere:

* `providers/openai`'s `listPlan` and `listChatGPT` (E19 to E22);
* the request builders in `internal/chatgpt` (E23, E24);
* `catalog`'s own `ListRaw` (E25) and the limits reads (E26, E27).

0043-MADR D5 and M6 covered `ListModels` and `ListRaw`, but `catalog.List` was not covered. Nor were `LookupModel` and `CachedModel`, which list through the same `listAndRecord` (E33 to E35).

The listing cache keys a listing by the token's fingerprint (E30) and by the base `listingBaseURL` gives, which for OpenAI is the platform's (E36), whatever the session reads. So a session's last good listing is lost when its token refreshes, and a ChatGPT session's key names a base it never reads.

**Grok (folded in by the owner).** gobble's sign-in also offers xAI's Grok OAuth session (`auth.SessionGrok`, E39), which streams over the same Responses wire at `api.x.ai` (E40). A Grok subscription whose quota is spent must also reach the user as terminal quota with xAI's message. Today a 402 is quota on every service (E38). A 429 is a retryable rate limit (`classifyAPIError`), and the table names no xAI quota code. xAI's documentation, read 2026-12-01, gives 429 as "the rate limit" and no error body, no reset header, and no quota, credit or subscription shape (More Information). So which bodies are xAI's quota is not known from evidence.

### The OpenAI credentials `catalog.List` can be given

`catalog.List(ctx, id, src, opts...)` receives a `llmprovider.TokenSource`. `listAndRecord` reads one token from it (E28). Everything below `listOnce` sees only that token, never `src` (E14). The kind is known only from `src`'s concrete type, through `internal/chatgpt`:

| Credential | How it is recognised | Listing it needs |
| :--- | :--- | :--- |
| API key: `llmprovider.NewStaticToken`, a `CommandToken`, or any source that is not one of the two below | neither predicate holds | the platform's `GET {base}/models`, `data[].id` (today's path) |
| ChatGPT session for the Codex backend: an `*auth.OAuthSession` of kind `chatgpt` from OpenAI's issuer, or the Codex CLI's `*auth.VendorCLISession` | `chatgpt.IsSession` (E24) | `chatgpt.ModelsRequestAs` against `chatgpt.BaseURL`: `models[]`, visibility `list` or empty, `supported_in_api` not false, by `priority` (E21, E22; 0008-MADR D11) |
| ChatGPT plan session: an `*auth.OAuthSession` of kind `chatgpt_plan` | `chatgpt.IsPlanSession` (E23) | `chatgpt.PlanModelsRequest` against the platform: `models[]`, visibility `list`, in listing order (E19, E20; 0043-MADR D5, M6) |

Both session kinds know their ChatGPT account through `Account()` (E37). A source that wraps a session hides its kind, and is listed as a key. That is the rule `ListRaw`, the limits reads and the provider already follow (SL18).

### Owner rulings

Each ruling was made on 2026-12-01 and relayed by the coordinator. Each is quoted exactly with its option text, and recorded as the rows named.

| Question | Ruling, quoted | Option text, quoted | Rows |
| :--- | :--- | :--- | :--- |
| The record | "SDK record + v1.35.2, then gobble adopts (Recommended)" | "SDK MADR/PLAN fixing both findings as the issue proposes (local fixes, regression tests incl. the live-captured fixtures), patch release v1.35.2; then a gobble record to pin it and add the boundary tests; runs alongside P5a." | the record; RL1 |
| OQ1, live confirmation | "Hold the tag until you run the live check" | "On both session kinds." | D7; LC1 to LC4; RL4 |
| OQ2, the session's cache key | "Key a session's listing by account and kind (Recommended)" | "Falls back to the token fingerprint when no account is known; one row and test." | D6; SL9b, SL24, SL25 |
| OQ3, a valid listing with no models | "Valid but empty is a successful, live, empty listing (Recommended)" | "Live, no error, no models; unreadable replies stay 'incomplete'; gobble can say 'your plan lists no models'." | D3; SL6, SL6b, SL13b |
| D3 and D4 | "Accept both (Recommended)" | "Matches your gobble ruling (no static menu for session logins); MADR moves to accepted after the amendments." | D3, D4 |
| Grok scope | "Fold into SDK 0100; one release v1.35.2 (Recommended)" | "0100 gains Grok rows: xAI subscription-quota responses classify as terminal quota with xAI's message (and reset time if given); gobble's adoption record shows the error plus actions for both providers." | D8; GQ1 to GQ4 |
| Grok evidence | "I provide a probe script; you run it when quota is out (Recommended)" | "A small redacting script (no tokens or account ids written) that records the status and error body; the fixture comes from your run. Ship on xAI's documented shapes meanwhile, recorded as not live-verified." | D9; GQ5 to GQ8; OQ4 |
| OQ4, xAI's quota shapes | "Nothing xAI-specific until the capture (Recommended)" | "v1.35.2 ships 402→quota, the documented 429 rate-limit handling, and the redacting probe; rows from your capture land in v1.35.2 if before the tag, else the next patch." | D5, D8; GQ2 to GQ4 |
| The PLAN | "Approve; build phases 0–5 (Recommended)" | "Each phase gated and committed as it passes; phase 6 waits for your live-check results." | the PLAN's status, `in-progress` |
| The self-test's fixed number (amendment 2) | "Fix the test to plant 9998 and expect 9999 (Recommended)" | "Never depends on the tree's highest number; seen failing on a plant; its own commit right after the records commit, before any push." | RL5 |
| A ChatGPT reply with no `models` array (amendment 4, 2026-12-02) | "Treat it as unreadable, like a plan reply (Recommended)" | "Returns ErrIncomplete with a named reason; one row and test under SL5; provider unchanged." | D3; SL5b |
| Phase 3b's plan evidence (amendment 7, 2026-12-02) | "Hold Phase 3b until a plan capture exists" | "No per-model facts for either session kind yet." | Phase 3b's entry condition; LC1 |
| Efforts the SDK does not define (amendment 7) | "Drop efforts the SDK doesn't know (Recommended)" | "Only known efforts are emitted; `ultra` is skipped until the SDK defines it." | FS1 |
| A session's window evidence (amendment 7) | "Window in the listing facts; limits keep only the backend read (Recommended)" | "Each fact has one source of evidence." | FS1 |
| Amendment 9, the probe's redaction (2026-12-02) | "Accept amendment 9; commit Phase 5 (Recommended)" | "Stated limit: a short identifier inside a kept message could survive, so the capture still goes through denyscan before any fixture is cut." | D9; GQ5 to GQ8; amendment 9 |
| A plan grant left live after a failed check (amendment 10, 2026-12-02) | "Fold into SDK 0100 as a Phase 4b before the v1.35.2 tag (Recommended)" | "Same sign-in path; revoke on that error with a test and plant; ships in the same release." | PB1 to PB5; PLAN Phase 4b |
| A re-sign-in's revocation and the `Previous` session (amendment 10, 2026-12-03) | "Accept it; document it in a row and the doc comment (Recommended)" | "A failed re-sign-in may sign you out of the old session too; you just sign in again." | PB6 |
| Phase 3's deviations (amendment 6, 2026-12-02) | "Accept all three (Recommended)" | "Recorded as amendment 5; commit proceeds." | amendment 5 |
| The shared fetch under D6's key (amendment 6) | "Accept it; record it under SL22 (Recommended)" | "Rare (same account, simultaneous, stale token); costs one extra refresh." | SL22 |
| A session's token passed as a raw key (amendment 6) | "Note it for gobble's adoption record (Recommended)" | "gobble's #20 record checks it uses session credentials, not raw tokens." | the PLAN's hand-off |
| `CachedModel` on a session (amendment 6) | "Emit per-model facts for sessions now" | "Larger change; needs data the session listing doesn't carry." | SL23; PLAN Phase 3b |
| A session's requests and its facts (amendment 12, 2026-12-04) | "Pass the session through to requests in a new row now" | "Requests start enforcing efforts and image support; more build." | FS6 to FS8 |
| The Grok quota probe runs (amendment 13, 2026-12-07) | "no run the online test for me. approved" | the agent runs the owner's probe once, against the spent subscription | D9; amendment 13 |
| The capture's rows (amendment 13, 2026-12-07) | "proceed" | the fixture is cut from the capture; GQ2 closed as not observable at the pre-stream refusal; GQ3's quota-429 closed as not existing on the evidence; GQ4's body field closed as no reset time given; a dated amendment and the guard test | amendment 13; GQ2 to GQ4; `TestGrok_QuotaCapture_0100` |

## Decision Drivers

* A terminal quota failure must not be retried, and the provider's message must reach the user (MADR 0012 §1.1; 0043-MADR D6). That holds for OpenAI's plan and for xAI's Grok subscription.
* The 0020-MADR F39 flat form must classify exactly as today.
* A session's listing is the account's: the static catalog is not available to it (0008-MADR D11, E18; the wizard's rule, E29). gobble rules "no static menu for session logins", so the SDK reports a failed session listing distinctly from a valid one that lists nothing.
* No shape is guessed: a classification rests on a capture or on the provider's documentation.
* Reuse the module's session requests and parsing; add no exported name; keep the API-key path byte-for-byte.
* A patch release, v1.35.2, held until the owner reports both live checks passing.

## Considered Options

* A. Local fixes, as the issue proposes, with the rulings' additions.
* B. Teach `parseAPIErrorBody` to descend a second `error` level, and leave listing to the caller (`ListModels`).
* C. Leave both, and document that plan sessions list through `providers/openai.ListModels` and retry quota themselves.

## Decision Outcome

Chosen option: "A. Local fixes", because each change stays inside the reader or the lister that has the defect. B changes error classification for every wire and leaves Finding 2 in place. C leaves a terminal failure retried, and leaves every `catalog.List` caller with the silent static fallback the issue measured.

### D1. A nested `error` event classifies as `response.failed` does

`streamEvent` gains the event's `error` member, kept as raw JSON. In `case "error":`, the event is classified from the nested object, by `failed(provider, e)`, exactly as `response.failed`'s object is, when all of these hold:

* the member is a JSON object;
* it decodes as `responseError`, whose `code`, `type` and `message` are strings (E41);
* it carries a non-empty `code`, `type` or `message`.

Otherwise the event is classified as today, from its top-level `code` and `message` with the payload as raw (F39). That covers a member that is absent, `null`, not an object, an empty object, or one that does not decode, such as one with a numeric `code` (NE11). None of these is a decode failure of the stream. The nested object wins over top-level fields when both are present. The rule is the reader's, so every provider on the Responses wire gets it (`openai`, `grok`, `opencode`, `chatcompat`), each through its own classification table.

Reading a numeric nested `code` as an HTTP status is a follow-up (More Information), not part of this record.

### D2. `catalog.List` lists an OpenAI session from the session's own catalog

When `id` is OpenAI, `List` reads the session kind from `src` once, with `chatgpt.IsSession` and `chatgpt.IsPlanSession`, the predicates `ListRaw` uses. It carries the kind, the account (D6), and `src` for the Codex headers, in the listing's private `config`. The same helper sets them for `LookupModel` and `CachedModel` (SL23) and for the limits reads' key (SL25). `fetchOpenAIUsable` then branches:

* **Plan session:** `chatgpt.PlanModelsRequest` at `cmp.Or(cfg.BaseURL, openAIListingBase)`.
* **ChatGPT session:** `chatgpt.ModelsRequestAs` at `cmp.Or(cfg.BaseURL, chatgpt.BaseURL)`, with `cfg.clientName` as originator. These are the bases `ListRaw` and the limits reads use (E25 to E27).
* **API key:** unchanged.

The reply is classified with `ClassifyHTTPError`, so a 401 renews `src` once and lists again (0026-MADR F36). Its `models` array is read within the page bound (`decodeLimited`).

The parsing moves from `providers/openai` to `internal/chatgpt`, so the provider and the catalog share one implementation:

* `CatalogModel` is the entry type;
* `PlanSlugs` keeps visibility `list`, in order, once each;
* `CodexSlugs` keeps visibility `list` or empty with `supported_in_api` not false, by priority then order, once each;
* `ErrPlanListedNone` and `ErrCodexListedNone` are the two "listed no models" errors, with today's texts, each wrapping `llmprovider.ErrIncomplete`.

The provider's `listPlan` and `listChatGPT` call them, and their errors keep today's texts. None of these names is exported from the module.

A session listing is the account's: no name filter (`isUsableOpenAIChatModel`) applies to its slugs. Control characters are still dropped (0066-MADR V1).

### D3. A session listing never falls back to the static catalog; a valid empty one is live

*(Rewritten for OQ3 and accepted by the owner's "Accept both (Recommended)".)*

For a plan or ChatGPT session, `listingResult.catalog` never substitutes the static catalog (0008-MADR D11, E18; 0043-MADR D5). There are three outcomes:

* **Valid but empty.** The reply holds a `models` array, and no entry is usable: none is visible, the array is `[]`, or a ChatGPT listing keeps none. `PlanSlugs` and `CodexSlugs` return their listed-none error, and `catalog` takes it as a valid listing of nothing. The result is `Live` true, `Source` `ListLive`, `FetchedAt` set, `Err` nil, and `Recommended`, `Usable` and `Menu` empty. gobble can say "your plan lists no models". It is not kept as a last good listing, as no empty listing is (E42).
* **Unreadable.** Each of these is `ErrIncomplete`, as the provider classifies it (0026-MADR F34):
  * the reply has no `models` array (a `data` body, or `"models": null`): `the plan catalog has no "models" array`;
  * the reply is over the page bound, or does not decode;
  * every slug the listing keeps holds a control character (SL13b): `model listing: every listed slug holds a control character`. The reply was readable, but no id in it can be shown, so it is not a listing of nothing.

  The result is `Live` false, `Source` `ListStatic` (as a failed chatcompat listing already reports, `List`'s doc), `Err` the error, and every view empty.
* **Failed.** An HTTP failure keeps its classified kind, with every view empty, `Live` false and `Err` set. A transient failure serves the last good listing (the cache's under D6's key, or `WithLastGood`'s) as `ListStale`, as on every provider (0041-MADR D6).

So `Catalog.Err`'s promise of a nil error for a successful listing that yields nothing (MADR 0013 C2, E17) holds for sessions too. What changes for a session is that no failure substitutes the static ids. `List`'s and `Catalog.Err`'s doc comments say so.

### D4. Ranking slugs that models.dev does not know

*(Accepted by the owner's "Accept both (Recommended)".)*

The plan's listing is authoritative for what the account can run, so no listed slug is dropped from `Usable`, and none for lack of facts. For a session, the fallback curator `metadataCurate` is given is the session's own order: listing order for a plan, priority order for a ChatGPT session. It replaces `curateOpenAI`'s static-catalog-first name rank, which knows nothing of plan slugs.

So, under every profile:

* with no document, or none covering the slugs, the band is the first six uncaveated slugs in the session's order;
* with partial coverage, the covered eligible slugs rank first by the profile's order (MADR 0009 §2), and `rankRecommended`'s fill (E31) adds the uncovered in the session's order;
* the rest of `Recommended` follows `menuOf`'s rule (0041-MADR D3): newest first, then by id.

An id `excludedAtRequest` names is still caveated `CaveatUnavailable` and kept in `Usable` (E32); the rule names no OpenAI id today.

### D5. Release

Every decided row ships as v1.35.2, a patch. No exported name changes. **Fixed** entries go under `[Unreleased]`, and the date step follows 0094-MADR. The Release of the tag that falls to seventh, v1.31.0, is deleted (R53). The tag waits for D7's two live checks, reported passing by the owner (RL4). OQ4's rows ship with it only if they are ruled and built before the tag; otherwise they ship in the next patch under this record.

### D6. A session's listing is keyed by its account and kind

*(The owner's "Key a session's listing by account and kind (Recommended)".)*

For a plan or ChatGPT session, `listingKeyFor` keys the listing as follows:

* **Credential:** `transport.Fingerprint` of the session kind and its account id (`Account()`, E37), never the id itself. When no account is known, the token's fingerprint, as today.
* **Base:** the one the session reads: `cmp.Or(cfg.BaseURL, chatgpt.BaseURL)` for a ChatGPT session, which today is keyed under `openAIListingBase` (E36), and the platform's for a plan.

So a token refresh keeps the session's cached and last good listing (SL9b). Two accounts never share one (SL24). The limits reads' key, which `discoverService` takes from `listingKeyFor` (E26), moves with it (SL25). An API key's and every other provider's key is unchanged.

### D7. A live check of each session's listing holds the tag

*(The owner's "Hold the tag until you run the live check", "On both session kinds.")*

`checkCatalogList(ctx, t, src, out)` goes in `llmprovider/live_checks_test.go`, so its offline twin can run it (0046-MADR D3). It calls `catalog.List(ProviderOpenAI, src, WithProfile(ProfileCapable))` and `catalog.ListRaw` on the same source, and requires all of these:

* `Live` true, `Source` `ListLive`, `Err` nil;
* `Usable` non-empty, and every id in it among the raw listing's entries.

It writes allowlisted lines only to `out`: the kind, `Live`, `Source`, the error's kind word, the counts of `Usable`, `Recommended` and raw entries, whether the subset holds, and a verdict `pass` or `fail`. It never writes a token, an account id, a client id, a URL or a model id.

`TestLive_SessionCatalogList_0100`, built with `live_gateways`, is switched on by `LLMPROVIDER_LIVE_0100`:

* `chatgpt` borrows the Codex CLI's login read-only, as `liveChatGPTSession` does (E43). It cannot refresh.
* `plan` signs in with `auth.LoginChatGPTPlan` as `TestLive_ChatGPTPlan` does, printing the sign-in URL to the terminal only, and revokes the session at the end.

Each writes `tmp/live-0100/<kind>.txt` (git-ignored). Listing spends no generation, so a plan whose limit is spent still lists. The owner runs both. The tag waits for both verdicts to read `pass`.

### D8. xAI's quota: what the documentation settles, and what waits

*(The owner's Grok rulings.)*

Settled, and built on documented or recorded shapes, recorded as not live-verified for a Grok session:

* An HTTP 402 from xAI is terminal `ErrQuotaExhausted` with xAI's message, by the module's status rule (E38).
* A nested or flat stream `error` event, and `response.failed`, from xAI classify by D1 and `failed` through xAI's table. Whatever xAI's quota code is, it is classified as the same object would be in an HTTP reply.
* A 429 is "the rate limit" in xAI's documentation, so a 429 that names no quota stays a retryable `ErrRateLimited`. Its `Retry-After`, when sent, sets `RetryAfter` and `ResetAt` as on every service.

Not settled: which xAI codes, types, statuses or fields mark a spent subscription quota, and where a reset time is given in a body. xAI documents none. That is OQ4, and the probe (D9) is how the answer is captured. *(Settled by amendment 13: the owner's capture answered it. The spent subscription is a pre-stream 402 carrying `code` `personal-team-blocked:spending-limit`; xAI gives no reset time in any form, and no quota-429 exists on the evidence. GQ2, GQ3's second case and GQ4's body field are decided there.)*

### D9. A redacting Grok probe in `tools/`

*(The owner's "I provide a probe script; you run it when quota is out (Recommended)".)*

`tools/grokprobe.py` is Python 3.12, standard library only. It reads the stored Grok session the way the SDK's sessions are stored, from either:

* gobble's `auth.json` (`--gobble-auth PATH`), its `grok` entry of type `oauth`, taking `access` and `expires`, the fields gobble writes (G3); or
* an SDK `FileTokenStore` directory (`--sdk-store DIR`), its `grok.json`, taking `access`, `expiry` and `kind` (E44).

It refuses a session whose kind is not `grok`, and one with less than five minutes left. That refusal exits 2, sends nothing, and asks the owner to let gobble refresh the session first. The script never refreshes, so it never spends a refresh token.

It then sends one minimal streamed request, `POST {base}/responses` with `stream: true`, `store: false`, `max_output_tokens: 16`, a one-word prompt, and model `grok-4.6` by default (E45). The base is `https://api.x.ai/v1` (E40), and `--base-url` exists for its tests.

It writes one JSON file, by default `tmp/grokprobe-0100/result.json`. The file holds:

* the HTTP status;
* allowlisted headers: `retry-after`, and `x-ratelimit-*` with numeric values;
* the stream's event types, in order;
* each error object, from an error reply's body, a stream `error` event, or `response.failed`'s `response.error`.

Before it is written, every value is redacted:

* a member whose name holds `id`, `account`, `user`, `org`, `team`, `email` or `key` becomes `REDACTED`;
* UUIDs become the nil UUID, and e-mail addresses `user@example.com`;
* any run of 20 or more characters from the token alphabet `[A-Za-z0-9_-.]` becomes `REDACTED`;
* the session's own token, and every 8-character piece of it, is removed wherever it appears.

The run prints the file's path and the status, nothing else. The redaction is tested on a body planted with each kind of identifier (GQ5). The fixture OQ4 needs is cut from the owner's result file and checked by `make fixtures-check`.

### Consequences

* Good, because a spent plan limit is terminal `ErrQuotaExhausted` with OpenAI's code and message, so gobble stops retrying and shows the reason. The same holds for a Grok 402 and for any Grok stream error xAI classifies.
* Good, because `catalog.List`, `LookupModel` and `CachedModel` read a plan or ChatGPT session's own catalog. A valid empty listing is live and empty, and a failure carries a named reason, never static ids.
* Good, because a session's listing survives a token refresh (D6).
* Good, because one parser serves `ListModels` and `catalog.List`.
* Neutral, because an API key's listing and key, and every non-OpenAI provider's listing, are unchanged, as are `ListRaw` and the wizard (which lists sessions through `ListModels`). The limits reads' key for a session moves with D6, and their requests are unchanged.
* Bad, because a session listing that fails now returns no ids where it returned the static catalog. That is the intent (D11), and gobble's own record decides its menu.
* Bad, because the tag waits on two live runs by the owner, and xAI's quota rows wait on a probe the owner can run only when the quota is spent.
* Bad, because a wrapped session source is still listed as a key (SL18).

### Confirmation

* Each decided row's test, red at `a100a97` where the row changes behaviour, green after. Each plant is caught by its row's test on a scratch clone.
* `tools/apidiff.py v1.35.1` prints no change, and `make api-check` passes.
* `make tools-test` holds the probe's tests.
* The owner's two live verdicts read `pass` before the tag.
* An independent `code-reviewer` review finds no blocker.
* After the tag, `tools/consumer.py v1.35.2` against a clean clone of gobble-cli, and `tools/offline.py v1.35.2`.

## State Table

Ids:

* NE: nested error;
* SL: session listing;
* LC: live check;
* GQ: Grok quota and probe;
* RL: release.

Tests named "new" are added by the PLAN. A plant is one production change on a scratch clone, caught by its own row's test. A guard passes at the base and takes its red from its plant alone.

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| NE1 | The live-captured stream: `event: error` with the error nested, then `response.failed` (issue #14, verbatim; `response` cut to its `error`) | decided | `ErrQuotaExhausted`, `Retryable()` false, `Code` `subscription_sharing_usage_limit_exceeded`, `Message` OpenAI's text; no response; the stream ends at the first event | new `TestReadStream_NestedErrorEvent_0100` (fixture `testdata/nested-error-0100/plan-usage-limit.sse`); red at the base: `provider unavailable`, code "" | the nested branch removed (today's code) |
| NE2 | A nested error of each class: `server_error`, `rate_limit_exceeded` with "try again in 11.054s", `subscription_sharing_user_not_eligible`, and a quota error with `resets_at` | decided | Equal to the same object under `response.failed` in `Kind`, `Code`, `Message`, `Retryable()` and `ResetAt`, compared exactly. `RetryAfter` is above zero in both, and the two differ by at most 1 s, since each is computed from the clock when read | new `TestReadStream_NestedErrorMatchesFailed_0100`; red at the base on every case | the nested branch passes the whole payload as raw, not the object's own (`ResetAt` lost) |
| NE3 | The flat F39 form: the issue's probe line (`insufficient_quota`, `quota`), and a flat event with `resets_at` | decided | Unchanged: quota, not retryable, code, message and `ResetAt` kept | existing `TestReadStream_ErrorEventIsClassified`, `TestReadStream_FailureReturnsNoResponse`'s `error` case; new `TestReadStream_FlatErrorEventUnchanged_0100` (a guard) | the flat path's raw argument dropped (`payload` to nil): only the `resets_at` case fails; NE4 to NE8, F39's and W14's tests assert nothing the raw carries, so none fails |
| NE4 | `"error": null` with top-level `code` and `message` | decided | The flat path | new `TestReadStream_ErrorEventShapes_0100/null` (a guard) | `null` taken as a nested object |
| NE5 | `"error": "text"` (not an object) with top-level fields | decided | The flat path; never a decode failure | `…ErrorEventShapes_0100/string` (a guard) | the member typed `*responseError`: `decode stream event` |
| NE6 | `"error": {}` with top-level fields | decided | The flat path | `…ErrorEventShapes_0100/empty-object` (a guard) | any object taken as nested |
| NE7 | A non-empty nested object and different top-level fields | decided | The nested object wins | `…ErrorEventShapes_0100/both`; red at the base | the top-level fields preferred when present |
| NE8 | An `error` event with neither | decided | As today: retryable `ErrProviderUnavailable`, empty code and message | `…ErrorEventShapes_0100/neither` (a guard) | the empty case sent to `failed(provider, nil)` (its message becomes `response.failed event received`) |
| NE9 | A nested error on another Responses provider: `grok`, `opencode-zen`, and a chatcompat id | decided | That provider's table, the same as its `response.failed` | `…NestedErrorMatchesFailed_0100`, its per-provider cases | the nested branch gated on `openai` |
| NE10 | `Events` (the streamed path) given NE1's stream | decided | The same error as `ReadStream`; no `EventDone` | new `TestEvents_NestedErrorEvent_0100` | none of its own: one dispatch serves both; NE1's plant is caught here too |
| NE11 | A nested object with a numeric `code` (`{"code":429,"message":…}`) and top-level fields | decided | It does not decode as `responseError`, so the flat path classifies it, as today; never a decode failure of the stream. Using the number as a status is a follow-up | `…ErrorEventShapes_0100/numeric-code` (a guard) | the nested decode's error returned as the stream's (`decode stream event`) |
| SL1 | Plan session, `GET /models` answers a `models` array: 12 entries, 10 visible, `gpt-6.2-sol` first. The fixture is synthetic: the issue gives only the count and the first slug | decided | `Live` true, `Source` `ListLive`, `Err` nil, `Usable` the 10 in listing order. One `GET /models` with the bearer token, no `client_version`, no Codex headers | new `TestList_PlanSession_0100` (fixture `testdata/session-listing-0100/plan-models.json`); red at the base: static, `Err` nil | `fetchOpenAIUsable` not session-aware (today's code) |
| SL2 | ChatGPT session (`OAuthSession`, kind `chatgpt`) | decided | Listed from `{base}/models?client_version=…` with `originator` and `ChatGPT-Account-Id`; list or empty visibility, `supported_in_api` not false, by priority | new `TestList_ChatGPTSession_0100`; red at the base | the ChatGPT session sent the plan request |
| SL3 | The Codex CLI's `VendorCLISession` (OpenAI) | decided | As SL2 | `TestList_ChatGPTSession_0100/vendor` | the kind read from `*auth.OAuthSession` alone |
| SL4 | API key; a reply with both `data` and `models` | decided | Unchanged: `data[].id`, name-filtered, ranked as today | new `TestList_APIKeyUnchanged_0100` (a guard); existing OpenAI listing tests | an API key routed to the plan parse |
| SL5 | Plan reply with no `models` array (a `data` body; `"models": null`); over the page bound; not JSON | decided | Unreadable: empty views; `Live` false; `Source` `ListStatic`; `Err` `ErrIncomplete` naming the cause | new `TestList_SessionUnusableReply_0100`; red at the base (static ids) | a session failure substitutes the static catalog (today's `catalog`) |
| SL5b | A ChatGPT session's reply with no `models` array: a `data` body, `"models": null`, and a body with no `models` key (amendment 4) | decided | Unreadable, as SL5: empty views; `Live` false; `Source` `ListStatic`; `Err` `ErrIncomplete` with exactly `model listing: the chatgpt catalog has no "models" array`. The provider's `ListModels` is unchanged | `TestList_SessionUnusableReply_0100/{chatgpt-data,chatgpt-null,chatgpt-missing}`; red at the base (the reply is sent to the API-key parse) | the check for a missing array removed, so `CodexSlugs(nil)` makes a live empty listing. All three cases decode to the same nil array and take one branch, so one plant serves the three, recorded as a family |
| SL6 | Plan `models` with no visible entry, or `[]` | decided | Valid but empty: `Live` true, `Source` `ListLive`, `Err` nil, empty views. On the same body, `PlanSlugs` returns `ErrPlanListedNone`, whose text is exactly `llmprovider: incomplete response: model listing: the plan catalog listed no models`, and the provider's `ListModels` returns it | new `TestList_SessionListsNothing_0100`; red at the base (static, not live) | `catalog` returns the listed-none error as `Err` (not live) |
| SL6b | A ChatGPT listing that keeps no entry (each hidden or `supported_in_api` false) | decided | As SL6, with `ErrCodexListedNone` (`… chatgpt catalog listed no models`) | `TestList_SessionListsNothing_0100/chatgpt` | `catalog` recognises only the plan's listed-none error |
| SL7 | A plan or a ChatGPT listing answers 401 once, `src` an `InvalidatingSource` | decided | Renewed once and listed again: live | new `TestList_SessionRenewsOnce_0100`, a case per kind | the session fetch's reply not classified (a plain error): no renewal |
| SL8 | Plan listing answers 403 `subscription_sharing_user_not_eligible` | decided | Failed: empty, `Err` `ErrNotPermitted`; no stale | `TestList_SessionUnusableReply_0100/not-eligible` | none distinct: its kind comes from the classification SL7's plant removes, and SL5's plant also fails it |
| SL9 | Plan listing answers 503: with a last good listing (cache, or `WithLastGood`), and without | decided | With: `ListStale`, `Live` true, `Err` the failure, the last good ids. Without: empty, `Err` `ErrProviderUnavailable` | new `TestList_SessionTransient_0100/{cache,last-good,none}` | a session failure skips the last good listing |
| SL9b | The session's token rotates (a refresh) between a good listing and a 503 | decided | The cached listing under D6's key is served `ListStale` | `TestList_SessionTransient_0100/rotated`; red at the base | the key's credential taken from the token's fingerprint (today's key) |
| SL10 | None of the 10 slugs in the handed-in document; `ProfileCapable`, `ProfileUtility`, `ProfileAgent`; no limit and `WithLimit(6)` | decided | No slug dropped. The band is the first six in listing order, and the rest follows by `menuOf`'s rule. `WithLimit(6)` gives the first six in listing order | new `TestList_SessionRanking_0100`; red at the base (static) | the session's fallback curator is `curateOpenAI` |
| SL11 | Two of the slugs covered, with facts | decided | The covered eligible rank first by the profile's order, then the uncovered in listing order | `TestList_SessionRanking_0100/partial`, its fixture ordered so that listing order and id order differ | the fill taken in id order |
| SL12 | A plan slug `isUsableOpenAIChatModel` refuses (`codex-sol-mini`) | decided | Kept in `Usable` and ranked | `TestList_SessionRanking_0100/unfiltered` | `filterIDs(isUsableOpenAIChatModel)` applied to session slugs |
| SL13 | One slug holding a control character, among others | decided | That slug dropped, as on every listing (0066-MADR V1) | `TestList_PlanSession_0100/control` (a guard) | the session fetch returned outside `fetchListing` |
| SL13b | Every visible slug holding a control character | decided | Unreadable: `Live` false, empty, `Err` `ErrIncomplete` with exactly `model listing: every listed slug holds a control character` | `TestList_SessionUnusableReply_0100/all-control`; red at the base (static) | the check removed: a live empty listing |
| SL14 | Default bases, no `WithBaseURL` | decided | Plan: `openAIListingBase`; ChatGPT: `chatgpt.BaseURL` | new `TestList_SessionDefaultBase_0100`, with a recording `RoundTripper` that answers in-process and dials nothing | the ChatGPT session's default base set to `openAIListingBase` |
| SL15 | A plan listing, then an API-key listing, one cache, one base | decided | Two fetches; neither served the other's ids | new `TestList_SessionCacheKey_0100/key-and-session` (a guard) | the session kind dropped from the key |
| SL16 | `ListModels` on a plan and a ChatGPT session after the parse moves to `internal/chatgpt` | decided | Unchanged, errors' texts included | existing `TestPlan_Listing_0043`, the `chatgpt_listing` tests; new `TestPlanSlugs_0100`, `TestCodexSlugs_0100` (`internal/chatgpt`) | `PlanSlugs` keeps an empty visibility |
| SL17 | `List`'s and `Catalog.Err`'s doc comments; `docs/architecture.md`'s listing paragraph; the README listing bullet | decided | Each states D3's three outcomes and D6's key | review, and a claims row added at the build | that claims row planted false |
| SL18 | A wrapped source that hides the session | out of scope | Listed as a key, as `ListRaw`, the limits reads and the provider do; gobble passes the session itself (G2) | none | none |
| SL19 | An OpenAI `OAuthSession` of kind `chatgpt` from another issuer | out of scope | Not `IsSession` (0026-MADR F2's guard); listed as a key, unchanged | existing | none |
| SL20 | `ListRaw` and the wizard's session listing | out of scope | Unchanged; each already branches on the session | existing | none |
| SL21 | The session's `context_window` emitted as listing facts | out of scope | A follow-up: the limits reads already read it (0089-MADR D3) | none | none |
| SL22 | Concurrent callers and a cancelled caller | out of scope | The shared fetch per key applies unchanged (0053-MADR D4). *(Amendment 6, as ruled: under D6's key, two sessions of one account share one in-flight fetch, so a stale leader token gives the follower the leader's 401 and costs one extra refresh. Accepted.)* | existing | none |
| SL23 | `LookupModel` and `CachedModel` on a plan session (`lookup.go:109`, `:144`; `listing_cache.go:288`) | decided | `LookupModel` lists through the session's catalog: one plan request, the document's facts, `err` nil. A failed listing is its error, as for any listing. `CachedModel` keys under D6's key, so a second call after the background fetch finds it and sends nothing | new `TestLookupModel_Session_0100`; red at the base (the `data` request is sent) | `CachedModel` computes its key without the session (the token's fingerprint): the second call starts another fetch. *(Amendment 5 restated this row for Phase 3. Amendment 6 makes the session keying of `CachedModel` and `CachedFacts` a target again, once sessions emit per-model facts: PLAN Phase 3b.)* |
| FS1 | A session listing's entry, Codex or plan (amendment 7; held until a plan capture exists) | decided, held | Emits its slug, `display_name` as Name, the window (`context_window`, else `max_context_window`), `input_modalities` as Input, and the efforts `llmprovider` defines from `supported_reasoning_levels` (`ultra` skipped). For a session, `assembleLimits` does not count the listing's window, so of the service's sources only the backend read states it | Phase 3b: from the recorded Codex fixture and the plan capture | the window dropped; an unknown effort emitted; the listing window counted beside the backend read |
| FS2 | A field an entry does not carry (amendment 7, held) | decided | That fact stays unknown, never zero; no upstream default is applied | Phase 3b, a guard | an absent field read as 0 or as the upstream default |
| FS3 | Maximum output, tool use, release date and cost (amendment 7, held) | decided | Unknown for every session entry, as no session listing states them | Phase 3b, a guard | any of them set |
| FS4 | A hidden or unsupported entry with a slug (amendment 7, held) | decided | Emits its facts too, as the `data` listers do, though it is not usable | Phase 3b | facts emitted for listed entries only |
| FS5 | SL23's target: `CachedModel` and `CachedFacts` with a refreshed token on the same account, after a `List` (amendment 7, held) | decided | The listing's window and name, found under D6's session key | Phase 3b | the lookups keyed by the token's fingerprint |
| FS6 | A ChatGPT or plan session's request for an effort its listing's facts do not list, after a `List` (amendment 12) | decided | Stepped to the nearest listed effort, lower first, with a `WarningEffortDegraded`; `EffortNone` sent as the lowest listed. The API-key path's rule (`openai.go:36` to `:45`; `wire/learn.go:280`) | Phase 3b addition | the request reads facts by a raw key; `CachedFacts` ignoring the request's session, which the source then answers or, expired, does not; the key built without the session; a plan session left on the raw key |
| FS7 | A ChatGPT session's image input to a model whose listing's facts state text input alone (amendment 12) | decided | Refused before the network with `ErrUnsupported`, as an API key's is (`wire/images.go:23`; 0061-MADR D5). A plan session's images stay refused as 0043 decides | Phase 3b addition | the image sent |
| FS8 | An API key's request (amendment 12) | decided | Unchanged: its facts are read with `WithAPIKey(token)` under its token's key, and a session's listing never reaches it | Phase 3b addition, a guard | the API key's facts lookup dropped; a plan session's listing keyed as its token alone, which then reaches a key equal to that token at the same base |
| SL24 | Two plan sessions: one account with two tokens; two accounts; a session with no account | decided | One account shares one listing; two accounts never do; with no account, the token's fingerprint keys it | `TestList_SessionCacheKey_0100/{same-account,other-account,no-account}` | the account dropped from the key (the token's fingerprint only) |
| SL25 | The limits reads' key for a session (`discoverService`, E26), and a ChatGPT session's key base | decided | Both come from D6's `listingKeyFor`; the reads survive a refresh, and the base is `chatgpt.BaseURL` | existing `TestDiscover_ReadsSurviveRefresh_0089` stays green; new `TestListingKey_SessionBase_0100` (internal) | the ChatGPT key base left at `openAIListingBase` |
| LC1 | `LLMPROVIDER_LIVE_0100=plan`, the owner signed in | decided | `checkCatalogList` passes; `tmp/live-0100/plan.txt` ends `verdict pass`. *(Amendment 7:)* it also writes each plan entry's field names and JSON types, with a count of the entries that carry each, and no value, to `tmp/live-0100/plan-fields.txt`. That is Phase 3b's plan capture | `TestLive_SessionCatalogList_0100` (live, the owner's run); the field writer on the twin, `TestCatalogListTwin_0100/plan-fields` | caught on the twin (LC3); the field writer writing a value, caught by `/plan-fields` |
| LC2 | `LLMPROVIDER_LIVE_0100=chatgpt`, the Codex CLI signed in | decided | As LC1, `tmp/live-0100/chatgpt.txt` | the same test | caught on the twin |
| LC3 | `checkCatalogList`'s offline twin against a fake plan server: a good listing, and a fake that answers 503 | decided | The good fake passes; the failing one fails the check. *(Phase 4 build: the check returns an error naming the failed checks, which the twin reads and the live test passes to `t.Fatal`. That needs no stand-in `testing.TB`, and lets the twin assert which check failed. A valid empty listing fails it, naming "no model". A listing whose models are not all in the raw listing fails it, naming the subset alone.)* | new `TestCatalogListTwin_0100` (`llmprovider/live_twins_test.go`), with `/pass`, `/unavailable`, `/lists-nothing` and `/not-subset` | the verdict ignoring the failed checks; the no-model check dropped; the subset loop dropped. *(The `Live` check alone was not a plant any case catches: every session listing that is not live also fails another check, so it was replaced.)* |
| LC4 | The result file's content | decided | Allowlisted lines only; the fake session's token and account id appear nowhere in it | `TestCatalogListTwin_0100/redacted` | the account id written in the kind line |
| GQ1 | xAI answers HTTP 402 to a Grok request | decided | Terminal `ErrQuotaExhausted` with xAI's message, by the status rule; not live-verified for a Grok session | new `TestGrok_Quota402_0100` (`providers/grok`; a guard) | the 402 row excluded for `grok` |
| GQ2 | A Grok stream `error` event or `response.failed` carrying xAI's subscription-quota object | decided (amendment 13) | Not observable: the spent subscription is refused before the stream, so no such event is produced. Classified by D1 and xAI's table, unobserved; nothing xAI-specific is built | none | none |
| GQ3 | A Grok 429: one that names no quota, and one that marks a spent subscription | decided (amendment 13 for the second) | The first stays retryable `ErrRateLimited`, as xAI documents 429. The second does not exist on the evidence: the spent subscription is the 402 of amendment 13; no quota-429 row is added | new `TestGrok_RateLimit429_0100` (a guard) for the first | the 429 row made terminal for `grok` |
| GQ4 | A reset time: a `Retry-After` header, and a reset field in xAI's body | decided (amendment 13 for the body) | The header sets `RetryAfter` and `ResetAt`, as on every service. The body carries none: xAI gives no reset time in any form (amendment 13), so `ResetAt` stays zero and nothing is parsed | `TestGrok_RateLimit429_0100/retry-after` (a guard), `TestGrok_QuotaCapture_0100` (the captured body) | the header ignored for `grok`; the 402 row off, and the string-error branch dropped, both caught by `TestGrok_QuotaCapture_0100` |
| GQ5 | The probe's redaction | decided | A body planted with a token, a 32-character id, a UUID, an e-mail, `account_id`, `user_id`, `team_id` and the session's token cut in two places comes out with none of them | new `TestGrokProbe.test_redaction` (`tools/test_tools.py`) | the name-based rule disabled: `team_id`'s value survives |
| GQ6 | The probe end to end against a loopback server: an HTTP 402 body, a stream with an `error` event, and a stream with `response.failed` | decided | The file holds the status, the event types in order and the error objects, redacted; nothing else; stdout names only the path and the status | `TestGrokProbe.test_end_to_end` | the token-substring rule disabled: a planted echo of the token survives |
| GQ7 | A session with under five minutes left, one of another kind, and a missing entry | decided | Exit 2, no request sent (the loopback server counts none), a message naming the cause | `TestGrokProbe.test_refuses_stale_session` | the expiry check removed: one request sent |
| GQ8 | Both session sources, gobble's `auth.json` and an SDK `FileTokenStore` | decided | The same request from each | `TestGrokProbe.test_sources` | the `FileTokenStore` reader takes `expires` (gobble's field) |
| RL1 | The next tag | decided | `v1.35.2`, a patch: no exported change | `tools/apidiff.py v1.35.1` prints nothing; `make api-check` | none |
| RL2 | The changelog | decided | **Fixed** entries under `[Unreleased]`, then the date step; `[v1.35.1]` and older byte-identical | `make changelog-check`; the scratch freeze check | none |
| RL3 | GitHub Releases | decided | v1.35.2's Release makes seven; v1.31.0's Release is deleted, its tag kept (R53) | `gh release list` shows six | none |
| RL4 | The tag's gate | decided | No tag until the owner reports LC1 and LC2 at `verdict pass` | the two result files' last lines, as the owner reports them | none |
| RL5 | `gate-selftest`'s `test_records_check_record_outside_its_directories` (`scripts/test_gates.py:372`) once a record numbered 0100 exists (amendment 2) | decided | The test plants a stray `docs/guides/9998-MADR-stray-record.md` and expects `--next` to print `9999`, whatever the tree's highest number; its own commit, right after the records commit and before any push | the same test, in `make gate-selftest` | `--next` made to skip `docs/guides/`: the test fails |
| PB1 | A plan sign-in whose grant lacks `chatgpt.tokens.use.direct`, after the code exchange (amendment 10) | decided | `LoginChatGPTPlan` returns `ErrNotPermitted` and no session, as before. First it revokes the grant: one RFC 7009 form request to the discovery document's `revocation_endpoint`, with the refresh token and the issued client id, as `RevokeOAuthSession` sends for a plan session | new `TestLoginChatGPTPlan_GrantWithoutPlanUsage_Revokes_0100` (`llmprovider/auth`); red at the base: no revocation request | the revocation removed from the scope check's path |
| PB2 | A plan sign-in whose ID token is refused, after the code exchange (amendment 10) | decided | `errIDToken` and no session, as before; the grant revoked as PB1 | new `TestLoginChatGPTPlan_IDTokenRefused_Revokes_0100`; red at the base | the revocation removed from the ID token's path |
| PB3 | The revocation itself fails: an HTTP error, no `revocation_endpoint`, or a transport error (amendment 10) | decided | The check's error wins: `errors.Is` matches the check's kind, not the revocation's. Its text adds "the grant it issued could not be revoked (<kind>), and lasts until it expires"; the kind is a word, never the revocation error's text. Not logged: no logger exists on this path, and adding one is an exported change | `…_Revokes_0100/revoke-fails`, `/transport-error` and `/no-endpoint`. Each asserts the kind word, and that the error holds neither the revocation reply's body nor its status, the issuer's address or a token | the revocation's failure dropped silently; its error joined, so that `errors.Is` matches it; its error's text appended |
| PB4 | The revocation's context (amendment 10) | decided | Detached from the sign-in's context, so that a sign-in cancelled just after the exchange still revokes, and bounded by 10 s (a variable, which a test shortens); a revocation past the bound gives the word "timed out" | new `TestRevokeUnreturned_Detached_0100` (internal): a cancelled context still sends the request. `…_Revokes_0100/timed-out`: a revocation endpoint that never answers, against a 200 ms bound | the revocation run under the sign-in's context; the time bound removed |
| PB5 | A sign-in that succeeds (amendment 10) | decided | No revocation request; the session is returned, as before | `TestLoginChatGPTPlan_FirstSignIn_0043` stays green; `…_Revokes_0100/success` counts no revocation (a guard) | the revocation run on every exchange |
| PB6 | A re-sign-in with `Previous` whose new grant is refused after the exchange (amendment 10; the owner's ruling of 2026-12-03) | decided, accepted | The new grant is revoked as PB1 and PB2 say. If OpenAI revokes by client and user rather than by grant, which the source cannot tell, the still-live `Previous` session may end with it, and the user signs in again. Stated in `LoginChatGPTPlan`'s doc comment | none: a stated consequence, which no offline test can observe | none |

Counts: 68 rows. *(Amendment 10 adds PB1 to PB5, decided, and PB6, a stated consequence the owner accepted.)* Before amendment 10: 62 rows, 57 decided, 5 of them (FS1 to FS5) held until a plan capture exists; 5 out of scope; none open. *(Amendment 7 adds FS1 to FS5.)* *(Amendment 4 adds SL5b.)* *(Amendment 2 adds RL5.)* *(Amendment 1: GQ2, GQ3's second case and GQ4's body field were open under OQ4; the owner's ruling decides them.)*

## Decisions Needed

### OQ4. xAI's subscription-quota shapes, before the probe's capture

*(Ruled 2026-12-01: option 1, "Nothing xAI-specific until the capture (Recommended)". The options stay as history. Settled 2026-12-07 by amendment 13: the capture happened; see there.)*

xAI's documentation (More Information) gives 429 as the rate limit and documents no error body, no reset header, and no quota, credit or subscription shape. The SDK has no recorded xAI quota reply. GQ2, GQ3's second case and GQ4's body field cannot be decided from evidence.

1. **(Recommended)** Build nothing xAI-specific until the owner's probe captures a spent quota. Then a dated amendment decides GQ2 to GQ4 from that fixture, and their rows are built with it. v1.35.2 ships GQ1 and the documented rows, and the probe. The capture's rows ship in v1.35.2 if they land before the tag, otherwise in the next patch under this record. Cost: until then, a Grok quota that is not a 402 is retried as a rate limit.
2. Classify by message on `grok` only: a 429, a stream `error` or a `response.failed` whose message names a usage, subscription, credit or quota limit becomes terminal `ErrQuotaExhausted`, recorded as not live-verified. Cost: a text heuristic, which can stop a real rate limit or miss a quota worded otherwise.
3. Treat every 429 and every stream rate-limit error on a `SessionGrok` request as terminal quota. Cost: it contradicts xAI's documentation of 429, and a real rate limit on a session stops instead of retrying.

## Pros and Cons of the Options

### A. Local fixes

* Good, because each change is confined to the code with the defect, and the API-key and flat-error paths are untouched.
* Good, because it reuses `internal/chatgpt`'s requests and moves one parser there.
* Bad, because a session listing that fails no longer returns the static ids (D3, by D11).

### B. A second level in `parseAPIErrorBody`

* Good, because one change could recover nested errors on every wire.
* Bad, because it changes classification for every provider's HTTP and stream errors, which no evidence asks for.
* Bad, because it does nothing for Finding 2.

### C. Leave both

* Good, because no change.
* Bad, because a spent limit is retried, and every `catalog.List` caller with a session gets static ids the account cannot run.

## More Information

* Issue #14's classifier probe and listing measurements are the evidence for NE1 and SL1. No new live run was made for this record.
* xAI's documentation, read 2026-12-01:
  * [Debugging errors](https://docs.grok.com/docs/key-information/debugging), reached from `docs.x.ai/docs/key-information/debugging` by a 301: status codes 400 to 429; 429 is "You are sending requests too frequently and have reached the rate limit"; no error body, no reset header, no 402, no quota or subscription limit, no stream error event.
  * [Consumption and rate limits](https://docs.grok.com/docs/key-information/consumption-and-rate-limits): "Exceeding any limit returns a `429 Too Many Requests` error"; no body, no headers, no reset time; tiers by cumulative spend.
  * [Rate limits](https://docs.grok.com/developers/rate-limits.md): the same, with no JSON example and no header named.
  * A web search found no official xAI example of a quota or credits body. A third-party mirror shows a 429 body with a numeric `code`. It is not evidence for a row here, but it is why NE11 is a row.
* The 2026-12-07 capture (amendment 13): xAI answered the spent subscription with HTTP 402 and `{"code":"personal-team-blocked:spending-limit","error":"You have run out of credits or need a Grok subscription. Add credits at https://grok.com/?_s=usage or upgrade at https://grok.com/supergrok."}`; no `Retry-After`, no `x-ratelimit-*` values, no reset in the body, no stream. The body is committed at `llmprovider/providers/grok/testdata/quota-402-0100.json`; `tools/denyscan.py` and `scripts/check_fixtures.py` report no hit on it.
* Follow-ups, not part of this record: a numeric nested `code` read as a status (NE11); a session's `context_window` as listing facts (SL21).
* The record that follows is gobble-cli's: it pins v1.35.2, adds the boundary tests, decides gobble's menu for a failed session listing, and shows the error with actions for both providers.
* The changelog freeze (0094-MADR) and R53 bind the release; the PLAN's "Rollout and Rollback" says how.

### Missing-cases review (2026-12-01)

The first draft's own review:

* A ChatGPT session's 401 was missing; SL7 has a case per kind.
* A caller's `WithLastGood` listing kept from an API key and handed in for a plan session would be served stale on a transient failure. The SDK cannot tell whose listing a caller kept, so that is noted for gobble's record, with no row here.
* A `WithBaseURL` that points a ChatGPT session at the platform is a caller error, listed and failed as given, as in `ListRaw`. No row.
* A nested error's message holding a secret is redacted by `ClassifyStreamFailureBody`, as every stream error is, and is covered by the existing redaction tests. No row.

The coordinator's review, each closed here:

1. `LookupModel` and `CachedModel` list through `listAndRecord`: SL23. The first draft's Neutral consequence wrongly called the limits reads unchanged; it is corrected.
2. A listing whose every slug is a control character: SL13b, unreadable. SL6 asserts the listed-none text exactly.
3. A transient failure after a token change: SL9b, under D6's key.
4. NE2 compares `ResetAt` exactly; `RetryAfter` is above zero and within 1 s.
5. A numeric nested `code`: NE11, with its follow-up. NE9 has a chatcompat case.
6. OQ1's check: LC1 to LC4 and RL4.
7. NE3's plant failed NE4 to NE6, NE8, F39 and W14. It is narrowed to dropping the flat path's raw, which only NE3's `resets_at` case reads.

The three factual errors are corrected: the status was `proposed` until OQ4 was ruled (amendment 1 makes it `accepted`); SL1 says its fixture is synthetic; the Neutral consequence.

Guards, whose red is their plant alone: NE3's new test, NE4 to NE6, NE8, NE11, SL4, SL13, SL15, GQ1, GQ3's first case, GQ4's header case.

Plants that overlap, each still run alone and caught by its own row's test:

* NE1's plant also fails NE2, NE9 and NE10. NE10 has no plant of its own, because one dispatch serves both paths.
* SL1's plant also fails SL2, SL3, SL10 to SL12 and SL23.
* SL5's plant also fails SL8, SL9's case without a last good listing, and SL13b.
* SL8 has no distinct plant.
* SL9b's and SL24's plants both reduce the key to the token's fingerprint. SL9b's is the whole credential change, and SL24's drops only the account, so `/no-account` still passes under SL24's plant. They are recorded as one family: both rows pin one decision, D6.

### Evidence index

<!-- claims: self=a100a97 gobble-cli=83f4f1f go-llmprovider-sdk=55cc0d1 -->

| Id | Claim | Where | Text |
| :--- | :--- | :--- | :--- |
| E1 | the event struct | `llmprovider/internal/wire/responses/responses.go:666` | `type streamEvent struct {` |
| E2 | top-level code and message only | `llmprovider/internal/wire/responses/responses.go:668` | `// Code and Message are a top-level error event's (0020-MADR F39).` |
| E3 | the error case classifies from the top-level fields | `llmprovider/internal/wire/responses/responses.go:803` | `return false, llmprovider.ClassifyStreamFailureBody(provider, event.Code, "", event.Message, payload)` |
| E4 | the nested error is read only under `response` | `llmprovider/internal/wire/responses/responses.go:679` | `Error             *responseError` |
| E5 | `response.failed` classifies through `failed` | `llmprovider/internal/wire/responses/responses.go:815` | `return false, failed(provider, event.Response.Error)` |
| E6 | `failed` | `llmprovider/internal/wire/responses/responses.go:715` | `func failed(provider string, e *responseError) error {` |
| E7 | the raw payload is wrapped one level | `llmprovider/api_error.go:425` | `body := parseAPIErrorBody(append(append([]byte(` |
| E8 | the plan's limit is quota | `llmprovider/api_error.go:583` | `"subscription_sharing_usage_limit_exceeded"}` |
| E9 | quota on OpenAI | `llmprovider/api_error.go:615` | `service == string(ProviderOpenAI) && has(openAIQuotaTypes...),` |
| E10 | F39's flat fixture | `llmprovider/internal/wire/responses/answer_test.go:53` | `You exceeded your current quota` |
| E11 | W14's flat error case | `llmprovider/internal/wire/responses/decode_0021_test.go:51` | `data: {"type":"error","code":"server_error","message":"boom"}` |
| E12 | the OpenAI usable fetch | `llmprovider/catalog/discovery.go:832` | `func fetchOpenAIUsable(ctx context.Context, token llmprovider.Token, cfg config) ([]string, error) {` |
| E13 | it reads the `data` shape | `llmprovider/catalog/discovery.go:838` | `ids, err := fetchDataIDs(ctx, baseURL+"/models", header, value, cfg, llmprovider.ProviderOpenAI)` |
| E14 | the dispatch sees only the token | `llmprovider/catalog/discovery.go:591` | `return fetchOpenAIUsable(ctx, token, cfg)` |
| E15 | an empty listing degrades | `llmprovider/catalog/discovery.go:554` | `len(usable) == 0 {` |
| E16 | to the static catalog | `llmprovider/catalog/discovery.go:557` | `cat := staticMenu(id, l.static, factsOf(id, cfg, l.static, cached, doc), cfg.limit, now)` |
| E17 | `Err` is nil when a listing yields nothing | `llmprovider/catalog/discovery.go:147` | `// on a listing read now or cached, and when a listing that succeeded` |
| E18 | D11: no static substitute for a ChatGPT session | `docs/decisions/0008-MADR-repair-oauth-loopback-and-session-wiring.md:309` | `model id. Delete` |
| E19 | the provider's plan listing | `llmprovider/providers/openai/chatgpt_listing.go:55` | `func (p *provider) listPlan(ctx context.Context, token llmprovider.Token) ([]string, error) {` |
| E20 | its empty-listing error | `llmprovider/providers/openai/chatgpt_listing.go:79` | `the plan catalog listed no models", llmprovider.ErrIncomplete)` |
| E21 | the Codex ranking | `llmprovider/providers/openai/chatgpt_listing.go:127` | `func rankChatGPTModels(models []chatGPTCatalogModel) ([]string, error) {` |
| E22 | the Codex entry filter | `llmprovider/providers/openai/chatgpt_listing.go:162` | `func chatGPTCatalogModelListed(model chatGPTCatalogModel) bool {` |
| E23 | the plan predicate | `llmprovider/internal/chatgpt/chatgpt.go:57` | `func IsPlanSession(src llmprovider.TokenSource) bool {` |
| E24 | the ChatGPT predicate | `llmprovider/internal/chatgpt/chatgpt.go:46` | `func IsSession(src llmprovider.TokenSource) bool {` |
| E25 | `ListRaw` branches on the session | `llmprovider/catalog/raw.go:117` | `plan := id == llmprovider.ProviderOpenAI && chatgpt.IsPlanSession(src)` |
| E26 | the limits reads branch on it | `llmprovider/catalog/limits.go:230` | `chatgpt.IsPlanSession(src)) {` |
| E27 | and pick the base per kind | `llmprovider/catalog/limits_reads.go:280` | `if chatgpt.IsSession(src) {` |
| E28 | `List` reads one token | `llmprovider/catalog/discovery.go:259` | `token, err := listingToken(ctx, src, cfg)` |
| E29 | the wizard lists a session with no static fallback | `wizard/configure.go:1152` | `// A ChatGPT session lists only from the Codex backend (MADR 0008 D11):` |
| E30 | the cache key holds the token's fingerprint | `llmprovider/catalog/listing_cache.go:41` | `credential: transport.Fingerprint(token.Value)}` |
| E31 | the ranking fills from the fallback, then every usable id | `llmprovider/catalog/model_metadata.go:491` | `return rankRecommended(profile, provider, cands, append(fallback(usable, limit), usable...), limit)` |
| E32 | the measured exclusions name no OpenAI id | `llmprovider/catalog/model_ranking.go:182` | `func excludedAtRequest(provider llmprovider.ProviderID, id string) bool {` |
| E33 | `LookupModel` lists through the listing | `llmprovider/catalog/lookup.go:109` | `lst, lstOK, err = listingModel(ctx, id, src, model, cfg)` |
| E34 | `CachedModel` starts a fetch under its key | `llmprovider/catalog/lookup.go:144` | `cfg.store.startListingFetch(ctx, id, src, model, cfg, key)` |
| E35 | which lists through `listAndRecord` | `llmprovider/catalog/listing_cache.go:288` | `cat, models, err := listAndRecord(ctx, id, src, cfg)` |
| E36 | an OpenAI key's base is the platform's | `llmprovider/catalog/discovery.go:66` | `return openAIListingBase` |
| E37 | a session's account | `llmprovider/internal/chatgpt/chatgpt.go:41` | `Account() (id string, fedRAMP bool)` |
| E38 | a 402 is quota on every service | `llmprovider/api_error.go:616` | `status == http.StatusPaymentRequired:` |
| E39 | the Grok session kind | `llmprovider/auth/tokenstore.go:123` | `SessionGrok        SessionKind = "grok"` |
| E40 | Grok's endpoint, for keys and sessions | `llmprovider/providers/grok/grok.go:143` | `const BaseURL = "https://api.x.ai/v1"` |
| E41 | `responseError`'s code is a string | `llmprovider/internal/wire/responses/responses.go:694` | `Code    string` |
| E42 | the cache keeps no empty listing as last good | `llmprovider/catalog/listing_cache.go:49` | `// listing is nil until a listing with a usable id is fetched.` |
| E43 | the ChatGPT live suite borrows the Codex CLI's login | `llmprovider/live_chatgpt_session_test.go:29` | `home := os.Getenv("CODEX_HOME")` |
| E44 | the SDK's store keeps one file per provider | `llmprovider/auth/tokenstore_file.go:60` | `return filepath.Join(fs.Dir, string(provider)+".json")` |
| E45 | Grok's lead model | `llmprovider/catalog/models_catalog.go:18` | `grokModel46 = "grok-4.6"` |
| G1 | gobble lists through `catalog.List` | `gobble-cli:llm/provider/list.go:137` | `cat, err := catalog.List(ctx, llmprovider.ProviderID(id), src, opts...)` |
| G2 | gobble passes the stored login itself | `gobble-cli:llm/provider/list.go:117` | `src = login` |
| G3 | gobble keeps logins in its config directory's `auth.json` | `gobble-cli:internal/cli/credentials.go:34` | `return filepath.Join(dirs.Config, "auth.json")` |
| G4 | which follows `XDG_CONFIG_HOME`, else `.config` | `gobble-cli:internal/appdirs/dirs.go:150` | `Config: xdg("XDG_CONFIG_HOME", ".config"),` |
| E46 | SL17: `Catalog.Err` says a session's failed listing is never the static catalog, at the Phase 3 commit | `go-llmprovider-sdk:llmprovider/catalog/discovery.go:150` | `is an empty catalog with its failure here, never the static catalog` |
