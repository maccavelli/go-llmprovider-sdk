---
status: complete
date: 2026-12-27
associated-madr: "0100-MADR-nested-stream-errors-and-session-aware-openai-listing.md"
decision-makers: repository owner
---

<!-- markdownlint-disable MD013 MD024 -->

# Implement: Plan-Session Fixes: Classify a Nested Stream Error Event, List an OpenAI Session's Own Models in `catalog.List`, and Classify xAI's Quota

Associated MADR: [0100-MADR-nested-stream-errors-and-session-aware-openai-listing.md](0100-MADR-nested-stream-errors-and-session-aware-openai-listing.md)

*(2026-12-01, second draft, before any commit: Phases 4 and 5 are added for the owner's rulings on the live check and on Grok. The release becomes Phase 6, gated on the owner's two live verdicts. Phase 3 gains D6's key, SL6b, SL9b, SL13b and SL23 to SL25.)*

*(2026-12-01, approved. The owner's ruling, relayed by the coordinator, quoted exactly: "Approve; build phases 0–5 (Recommended)" (option text: "Each phase gated and committed as it passes; phase 6 waits for your live-check results."). OQ4 is ruled "Nothing xAI-specific until the capture (Recommended)", so Phase 5 step 5.4 waits for the owner's capture. Each phase hands back to the coordinator, who gates and commits it before the next starts. Plants run through go-shared's `plant.py` at `9b49120` from a clean clone, or this repository's `tools/plant.py`.)*

## Goal

* Build the MADR's decided rows (NE1 to NE11, SL1 to SL17, SL23 to SL25, LC1 to LC4, GQ1, GQ3's and GQ4's decided cases, GQ5 to GQ8), each with its test and its plant.
* Hold the tag until the owner reports both live checks at `verdict pass` (RL4).
* Release v1.35.2 (RL1 to RL3), and hand gobble-cli a tag to pin.
* Give the owner the Grok probe and its command; build OQ4's rows as ruled.

## Scope

In scope:

* `llmprovider/internal/wire/responses/responses.go` (D1);
* `llmprovider/internal/chatgpt/chatgpt.go`, which gains `CatalogModel`, `PlanSlugs`, `CodexSlugs`, `ErrPlanListedNone` and `ErrCodexListedNone` (D2);
* `llmprovider/providers/openai/chatgpt_listing.go`, which calls them (D2);
* in `llmprovider/catalog/`, `discovery.go`, `listing_cache.go`, `lookup.go`, `limits.go` (its key only) and the private `config` (D2 to D4, D6);
* `llmprovider/live_checks_test.go`, `llmprovider/live_twins_test.go` and a new live test file (D7);
* `llmprovider/providers/grok`'s tests (GQ1, GQ3, GQ4);
* `tools/grokprobe.py`, its tests in `tools/test_tools.py`, and its row in `tools/README.md` (D9);
* the tests and fixtures the rows name;
* the docs each phase lists;
* `CHANGELOG.md` and `README.md:746` for the release.

No exported name of the module is added, changed or removed (R55). The internal names are added to `internal/chatgpt` for two callers:

* `catalog`'s `fetchOpenAIUsable`;
* `providers/openai`'s `listPlan` and `listChatGPT`.

Out of scope: the MADR's SL18 to SL22, `ListRaw`, the wizard, and gobble-cli, which follows under its own record. OQ4's rows (GQ2, GQ3's second case, GQ4's body field) are built only once ruled.

## Rules for Every Phase

* **Re-ground first.** Each phase starts with `python3 -B tools/claims.py docs/decisions/0100-MADR-nested-stream-errors-and-session-aware-openai-listing.md --rev self=<phase base>` and reads each line the phase's rows cite. A line that moved with its text unchanged is recorded. A line whose text changed is a stop.
* **Red, then green.** A row that changes behaviour has a test that fails at `a100a97` on its assertion, not on a build error: `tools/redgreen.py SPEC.json --expect fail --rev a100a97`. A guard (the MADR's list) and a test of a new internal name take their red from their plant.
* **Plants.** Each plant is one production change on a scratch clone, made through `tools/plant.py`, run alone, and caught by its own row's test. The failing line is quoted in the execution record. Nothing is planted in the tree. The overlaps the MADR names are expected; any other overlap is recorded.
* **Fixtures.** NE1's fixture is issue #14's two events, verbatim. SL1's is synthetic: the issue gives only the count, 12 entries with 10 visible, and the first slug, `gpt-6.2-sol`. Every other fixture is made up. Each is redacted to the repository's rule (`AGENTS.md`, "Recorded fixtures"): no token, account id, user id, e-mail or URL with an identifier. `make fixtures-check` passes.
* **Heavy runs, one at a time per host.** These are `go test ./...`, any `-race`, `make pre-add-check`, `make tools-test` and `tools/gate.py`. Each runs as `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- <command>` on this Mac. The Linux race run goes through `~/.agents/skills/available-dev-hosts/scripts/run-on-host --need linux --race -- <command>`, and a fallback to this Mac does not count for Linux.
* **Live runs.** No agent runs a live test or the probe: the sign-ins and the stored sessions are the owner's. Agents run only the offline twins and the probe's tests.
* **Output.** Long output goes to a scratch file under `<scratch>/sdk-0100/`, and each exit code is captured before any filter.
* **Staging.** The coordinator stages; the owner commits, tags and pushes. No commit, stash, checkout, restore, reset or clean in the tree.
* **Stops.** Each stop comes with evidence and three options, the recommended first, none a workaround. A stop is any of these:
  * a cited line changed;
  * an existing test, golden or fixture needs a change no row names;
  * an exported name changes;
  * a row cannot be met as written;
  * a lint finding can be fixed only by a suppression;
  * the same step fails twice;
  * a phase needs a third build pass.

## Implementation Steps

### Phase 0: the records

1. Write this pair. Index both with `python3 -B tools/records.py add` on the two files. Check the MADR with `tools/claims.py`, which must pass 49 of 49 at `self=a100a97 gobble-cli=83f4f1f`.
2. Run the gates on copies:
   * `run-heavy -- python3 -B tools/gate.py --markdown --out <scratch>/sdk-0100/gate-md`;
   * `tools/denyscan.py --changed` and `python3 ~/.global-git-hooks/github-disclosure.py redact` (a dry run), on a scratch clone with the records marked intent-to-add there.
   * Each gate is seen failing once on a planted fault in a scratch copy: an index status mismatched, a record lint fault, a claims row made false, a real home path.
3. Put OQ4 to the owner, with its three options, recommended first. Record the answer, quoted exactly with its label, as a dated MADR amendment. Then `tools/records.py status` sets the MADR `accepted`, and on the owner's approval this PLAN `in-progress`.

4. *(2026-12-01, deviation: the markdown gate failed `gate-selftest`, because `scripts/test_gates.py:372` expects `--next` to print the literal `0100`. The owner ruled "Fix the test to plant 9998 and expect 9999 (Recommended)"; MADR amendment 2, row RL5.)* Change `test_records_check_record_outside_its_directories` to plant `docs/guides/9998-MADR-stray-record.md` and expect `9999`. Its plant is `--next` made to skip `docs/guides/`, run on a scratch copy. Rerun the markdown gate on a scratch clone holding the records and the fix. It lands as its own commit, right after the records commit and before any push.

Exit: no blocker; records-check, markdownlint, claims and the identifier scan exit 0; the markdown gate passes 11 of 11; each gate's plant was caught.

### Phase 1: the nested error event (D1)

| Step | Row | Change | Test, and its red | Plant |
| :--- | :--- | :--- | :--- | :--- |
| 1.1 | NE1, NE10 | Fixture `llmprovider/internal/wire/responses/testdata/nested-error-0100/plan-usage-limit.sse`. It holds issue #14's two events verbatim, `event:` lines included, with `response.failed`'s `response` cut to its `error` object (the issue elides the rest) | `TestReadStream_NestedErrorEvent_0100`: `errors.Is(err, ErrQuotaExhausted)`, `Retryable()` false, `Code`, `Message`, `res == nil`. `TestEvents_NestedErrorEvent_0100`: the same error, no `EventDone`. Red at the base: `provider unavailable`, code "" | NE1: the nested branch removed |
| 1.2 | NE2, NE9 | none beyond 1.3 | `TestReadStream_NestedErrorMatchesFailed_0100`. For each nested object (`server_error`; `rate_limit_exceeded` with "try again in 11.054s"; `subscription_sharing_user_not_eligible`; a quota error with `resets_at`) and each provider (`openai`, `grok`, `opencode-zen`, a chatcompat id), the `*APIError` of `{"type":"error","error":X}` matches that of `{"type":"response.failed","response":{"error":X}}`. `Kind`, `Code`, `Message`, `Retryable()` and `ResetAt` are equal. `RetryAfter` is above zero in both, and the two differ by at most 1 s. Red at the base on every case | NE2: raw passed as the whole payload. NE9: the branch gated on `provider == "openai"` |
| 1.3 | NE1 to NE9, NE11 | `streamEvent` gains `Error json.RawMessage` with tag `error`. A helper, `nestedError(raw) *responseError`, returns nil unless all of these hold: the trimmed raw starts with `{`, it decodes as `responseError` without error, and it has a non-empty `Code`, `Type` or `Message`. `case "error":` calls `failed(provider, e)` when the helper's result is non-nil, and otherwise keeps `:803`'s call. The comment at `:668` and `Events`' and `ReadStream`'s doc comments name 0100-MADR D1 | NE3: `TestReadStream_FlatErrorEventUnchanged_0100`, the issue's probe line and a flat event with `resets_at` (`ResetAt` asserted); the existing F39 and W14 tests stay green. NE4 to NE8 and NE11: `TestReadStream_ErrorEventShapes_0100` with cases `null`, `string`, `empty-object`, `both`, `neither` and `numeric-code` | NE3: the flat path's raw dropped (`payload` to nil); only NE3's `resets_at` case may fail. NE4: `null` taken as nested. NE5: the member typed `*responseError`. NE6: any object taken as nested. NE7: the top-level fields preferred. NE8: the empty case sent to `failed(provider, nil)`. NE11: the helper's decode error returned as the stream's |
| 1.4 | NE1 | `CHANGELOG.md` `[Unreleased]`, **Fixed**: the Responses wire classifies a stream `error` event whose error is nested, as a ChatGPT plan session sends, as it classifies `response.failed`, so a spent plan limit is `ErrQuotaExhausted` with its code and message; the flat form is unchanged (0100-MADR D1) | `make changelog-check` | none |

Exit: no blocker; NE1 to NE11 tested; the ten plants caught, NE3's by its `resets_at` case alone; Phase 1's gates (Verification) exit 0.

### Phase 2: one session parser (D2, SL16)

| Step | Row | Change | Test, and its red | Plant |
| :--- | :--- | :--- | :--- | :--- |
| 2.1 | SL16, SL6, SL6b | `internal/chatgpt` gains `CatalogModel` (slug, visibility, priority, `supported_in_api`), `PlanSlugs([]CatalogModel) ([]string, error)` and `CodexSlugs([]CatalogModel) ([]string, error)`. It also gains `ErrPlanListedNone` and `ErrCodexListedNone`, whose texts are today's, wrapping `llmprovider.ErrIncomplete`. The logic of `listPlan`'s loop, `rankChatGPTModels` and `chatGPTCatalogModelListed` is moved, not rewritten. `PlanSlugs(nil)` is `no "models" array`. The doc comments cite 0043-MADR D5, 0008-MADR D11 and 0100-MADR D3 | `TestPlanSlugs_0100`: list only, order, once each, nil, empty, none visible, an empty visibility excluded, and `ErrPlanListedNone`'s `Error()` exactly `llmprovider: incomplete response: model listing: the plan catalog listed no models`. `TestCodexSlugs_0100`: priority, then order; empty and `list` kept; `supported_in_api` false dropped; `ErrCodexListedNone`. Red from the plants: the names are new | `PlanSlugs` keeps an empty visibility; `CodexSlugs` ignores priority |
| 2.2 | SL16 | `providers/openai/chatgpt_listing.go`'s `listPlan` and `listChatGPT` call them. `chatGPTCatalogModel` becomes `chatgpt.CatalogModel`; `fetchCatalog` and its 8 MiB bound stay | existing `TestPlan_Listing_0043` and the `chatgpt_listing*` tests, unchanged and green; `tools/goldendiff.py --rev <phase base>` finds 0 findings | none: a move |
| 2.3 | SL16 | `docs/architecture.md:189`'s `internal/chatgpt` row names the additions | `make docs-check links-check` | none |

Exit: no blocker; SL16 tested; two plants caught; no provider test or golden changed.

### Phase 3: the session-aware listing and its key (D2 to D4, D6)

| Step | Row | Change | Test, and its red | Plant |
| :--- | :--- | :--- | :--- | :--- |
| 3.1 | SL1, SL13 | Fixture `llmprovider/catalog/testdata/session-listing-0100/plan-models.json`, synthetic: 12 entries of `slug` and `visibility`, 10 `list` and 2 `hide`, `gpt-6.2-sol` first. The issue gives only the count and that slug; the others are made up. A case adds a slug holding `\u001b` | `TestList_PlanSession_0100`: live, `ListLive`, `Err` nil, `Usable` the 10 in order; one `GET /models`, bearer only, no query, no `originator` or `ChatGPT-Account-Id`. `/control`: the slug is dropped. Red at the base: static, `Err` nil | SL1: `fetchOpenAIUsable` not session-aware. SL13: the session branch returns outside `fetchListing` |
| 3.2 | SL2, SL3, SL14 | A helper, `withSession(cfg, id, src) config`, sets the private session kind, account and `src` when `id` is OpenAI and `chatgpt.IsSession` or `chatgpt.IsPlanSession` holds. `listAndRecord`, `CachedModel`, `listingModel` and `discoverService` call it. `fetchOpenAIUsable` sends `chatgpt.PlanModelsRequest` or `chatgpt.ModelsRequestAs` at the MADR's bases, classifies with `ClassifyHTTPError`, reads `models` with `decodeLimited` (an error wrapped `ErrIncomplete`), and calls `PlanSlugs` or `CodexSlugs` | `TestList_ChatGPTSession_0100`, with `chatGPTSession()` (`raw_0041_test.go:106`) and a `/vendor` case, a `VendorCLISession` over a temporary `auth.json` holding placeholder values. `TestList_SessionDefaultBase_0100`, through a recording `RoundTripper` that answers in-process and dials nothing. Red at the base | SL2: the ChatGPT session sent the plan request. SL3: the kind read from `*auth.OAuthSession` alone. SL14: the ChatGPT default base set to `openAIListingBase` |
| 3.3 | SL15, SL24, SL25, SL9b | `listingKeyFor`, for a session: `credential` is `transport.Fingerprint` of the kind and account, or of the token when no account is known; `baseURL` is the base the session reads | `TestList_SessionCacheKey_0100/{key-and-session,same-account,other-account,no-account}`. `TestListingKey_SessionBase_0100` (internal). `TestList_SessionTransient_0100/rotated`. Existing `TestDiscover_ReadsSurviveRefresh_0089` stays green. Red at the base: `same-account` and `rotated` | SL15: the session kind dropped. SL24: the account dropped. SL25: the ChatGPT key base left at `openAIListingBase`. SL9b: the credential the token's fingerprint |
| 3.4 | SL4 | the API-key branch unchanged | `TestList_APIKeyUnchanged_0100`: a body with both `data` and `models` under a static key reads `data`, name-filtered. A guard | an API key routed to the plan parse |
| 3.5 | SL5, SL6, SL6b, SL8, SL9, SL13b | `listingResult.catalog`, for a session: D3's three outcomes. `ErrPlanListedNone` and `ErrCodexListedNone` give the valid empty listing. A listing whose every slug `withoutControl` dropped gives `ErrIncomplete` `model listing: every listed slug holds a control character`. Any other error gives empty views with `Err` | `TestList_SessionUnusableReply_0100`: a `data` body, `"models": null`, over the page bound, not JSON, `/all-control`, and `/not-eligible` (a 403, `ErrNotPermitted`). `TestList_SessionListsNothing_0100`: none visible and `[]` give live, `ListLive`, `Err` nil, empty; the same body through `PlanSlugs` gives `ErrPlanListedNone`'s exact text; `/chatgpt`. `TestList_SessionTransient_0100/{cache,last-good,none}`. Red at the base | SL5: the static catalog substituted. SL6: the listed-none error returned as `Err`. SL6b: only the plan's listed-none error recognised. SL9: the last good listing skipped. SL13b: the all-control check removed |
| 3.6 | SL7 | none beyond 3.2 | `TestList_SessionRenewsOnce_0100`: one case per kind, with a fake `InvalidatingSource` whose first token gets 401. Red at the base | the reply wrapped as a plain error, not classified |
| 3.7 | SL10, SL11, SL12 | `buildListing`: for a session, `metadataCurate`'s fallback is the session's order (`listlimit.Cut(usable, limit)`), not `curateOpenAI`; no `filterIDs` | `TestList_SessionRanking_0100`, with a document handed in with `catalog.WithMetadata` whose OpenAI section covers none of the slugs, under the three profiles, with no limit and `WithLimit(6)`. `/partial`: two slugs covered, the fixture ordered so that id order and listing order differ. `/unfiltered`: `codex-sol-mini` kept. Red at the base (static) | SL10: the fallback `curateOpenAI`. SL11: the fill sorted by id. SL12: `filterIDs(isUsableOpenAIChatModel)` applied |
| 3.8 | SL23 | none beyond 3.2 and 3.3 | `TestLookupModel_Session_0100`: `LookupModel` on a plan session sends one plan request and returns the document's facts with `err` nil. `CachedModel` called twice, with the background fetch awaited between, sends one request. Red at the base (the `data` request) | `CachedModel`'s key computed without the session |
| 3.9 | SL17 | Docs. `List`'s doc (`discovery.go:194` to `:229`) and `Catalog.Err`'s (`:145` to `:149`) state D3's three outcomes, that a session never gets the static ids, and D6's key. `docs/architecture.md`'s listing paragraph (`:270` to `:284`) and `README.md`'s listing bullet (`:208`) say the same. `CHANGELOG.md` `[Unreleased]`, **Fixed**: `catalog.List`, `LookupModel` and `CachedModel` list a ChatGPT plan or ChatGPT session from the session's own catalog. A valid empty listing is live and empty; a failed one is empty with its reason in `Err`, never the static catalog. A session's listing is kept across a token refresh (0100-MADR D2, D3, D6) | a claims row in the MADR's index for the new `Catalog.Err` sentence, pinned at the build commit; `make docs-check links-check markdownlint changelog-check` | that row planted false, caught by `tools/claims.py --plants` |
| 3.5b | SL5b | *(2026-12-02, added by MADR amendment 4.)* `fetchOpenAIUsable`, for a ChatGPT session, checks for a missing `models` array before calling `CodexSlugs`, and returns `ErrIncomplete` `model listing: the chatgpt catalog has no "models" array` | `TestList_SessionUnusableReply_0100/{chatgpt-data,chatgpt-null,chatgpt-missing}`; red at the base | the check removed: one plant for the three cases, which share a branch |

Exit: no blocker; SL1 to SL17 and SL23 to SL25 tested; every plant caught; `tools/apidiff.py v1.35.1` prints no change.

Docs rows to return (`path:line — fixed` or `— open: <reason>`): `llmprovider/catalog/discovery.go` (`List`, `Catalog.Err`), `docs/architecture.md` (the listing paragraph and the `internal/chatgpt` row), `README.md` (the listing bullet), `CHANGELOG.md`. Search `AGENTS.md`, `docs/guides/` and `tools/README.md` too.

### Phase 3b: per-model facts for sessions, and SL23's keying (amendment 6)

*(Added 2026-12-02 by the owner's ruling, "Emit per-model facts for sessions now".)* The target is SL23's session keying of `CachedModel` and `CachedFacts`. It is testable only once a session's listing emits per-model facts.

1. **Rows first.** Find, with evidence, which per-model facts each session listing carries: the plan `/v1/models` `models[]` entries and the Codex backend's list. The evidence is the committed fixtures, issue #14's capture, and upstream Codex's model types, read only. Draft the rows, each with its outcome, test and plant, and put each open case to the owner with three options. They go into the MADR by a dated amendment, and no code is written before it.
2. **Build.** Build the rows as ruled, under the same rules as every phase: red first, plants, a branch audit, the gates, a docs step and one `code-reviewer` pass.

Exit: no blocker; every Phase 3b row tested; every plant caught.

*(2026-12-02, MADR amendment 7.)* Step 1 is done: the rows are FS1 to FS5. Phase 3b is **held** by the owner's ruling, "Hold Phase 3b until a plan capture exists".

* **Entry condition:** a plan `/v1/models` capture exists, which is `tmp/live-0100/plan-fields.txt` from the owner's Phase 4 plan run (LC1).
* **Once it holds:** Phase 3b builds the Codex and plan facts together, FS1 to FS5, with SL23's keying (FS5) as its target. The capture's field names are checked against FS1's fields first; a field FS1 reads that the plan does not carry stays unknown (FS2).

* **Addition (2026-12-04, amendment 12):** the openai provider's request-time `facts` hands `CachedFacts` a session and the request's token, through an internal option that `catalog` reads, so a session's request reads FS1's facts. FS6 to FS8: red first, plants alone, a delta review. The CHANGELOG states the change for session sign-ins.

### Phase 4: the live check and its twin (D7)

| Step | Row | Change | Test, and its red | Plant |
| :--- | :--- | :--- | :--- | :--- |
| 4.1 | LC3, LC4 | `checkCatalogList(ctx, t testing.TB, src, out io.Writer)` in `llmprovider/live_checks_test.go`, as D7 says. It writes allowlisted lines (`kind`, `live`, `source`, `err_kind`, `usable`, `recommended`, `raw`, `subset`, `verdict`) and never an id, token, URL or model id | `TestCatalogListTwin_0100` in `live_twins_test.go`, against a fake plan server: a good listing passes; a 503 makes the check fail on a recording `testing.TB`. `/redacted`: the fake session's token and account id appear nowhere in `out`. Red from the plants: the check is new | LC3: the `Live` assertion dropped. LC4: the account id written in the `kind` line |
| 4.1b | LC1 (amendment 7) | `writePlanFields(out io.Writer, raw catalog.RawListing) error` in `live_checks_test.go`: for each entry of a plan `ListRaw`, its top-level field names, each with its JSON types and the count of entries that carry it, sorted; never a value | `TestCatalogListTwin_0100/plan-fields`: a raw listing whose entries hold planted values (a slug, an account-like id, a number) yields the field names and types only, and none of the values. Red from the plant: the writer is new | the writer appends each field's first value |
| 4.2 | LC1, LC2 | `llmprovider/live_0100_catalog_test.go`, `//go:build live_gateways`: `TestLive_SessionCatalogList_0100`, switched on by `LLMPROVIDER_LIVE_0100` (`plan` or `chatgpt`; anything else skips). `chatgpt` uses `liveChatGPTSession`; `plan` signs in as `TestLive_ChatGPTPlan` does and revokes at cleanup. It writes `tmp/live-0100/<kind>.txt` through `checkCatalogList`, and logs only the sign-in URL | `go vet -tags live_gateways ./...`; `make tables-check` (the variable is named by this record, whose number it carries) | caught on the twin (4.1) |

The owner's two commands, run from the repository root after Phase 4 is committed. Each prints nothing secret; the plan run prints the sign-in URL. Each result file's last line is the verdict:

```bash
# ChatGPT session: needs the Codex CLI signed in (~/.codex/auth.json, or $CODEX_HOME). No sign-in, no generation.
mkdir -p tmp/live-0100 && LLMPROVIDER_LIVE_CHATGPT=1 LLMPROVIDER_LIVE_0100=chatgpt go test -tags live_gateways ./llmprovider -run '^TestLive_SessionCatalogList_0100$' -count=1 -v -timeout 15m > /dev/null; tail -n 1 tmp/live-0100/chatgpt.txt
# (2026-12-04, corrected: this command first said -timeout 5m, which the test's own guard,
# live_0100_catalog_test.go:38, refuses; it needs at least 13m.)

# ChatGPT plan session: open the URL it prints and sign in within ten minutes; the session is revoked at the end.
mkdir -p tmp/live-0100 && LLMPROVIDER_LIVE_0100=plan go test -tags live_gateways ./llmprovider -run '^TestLive_SessionCatalogList_0100$' -count=1 -v -timeout 15m 2>&1 | grep -F 'open this URL'; tail -n 1 tmp/live-0100/plan.txt

# Phase 3b's plan capture, written by the plan run above: field names, JSON types and counts only, no values.
cat tmp/live-0100/plan-fields.txt
```

The owner reports each `tail` line, `verdict pass` or `verdict fail`, and sends `plan-fields.txt`, which holds no value. Each run first removes its earlier files, so `tail: … No such file or directory` means the run skipped or failed before it listed: the Codex CLI's login has under ten minutes left or is missing, the sign-in failed, or the plan's raw listing failed. Such a run is run again. A `fail` is a stop: the coordinator reads the file's allowlisted lines with the owner's consent and brings three options.

Exit: no blocker; LC3 and LC4 tested; two plants caught; the commands checked on a scratch clone with `LLMPROVIDER_LIVE_0100` unset, where the test must skip.

### Phase 4b: revoke a plan grant the sign-in does not return (PB1 to PB5, amendment 10)

*(Added 2026-12-03 by the owner's ruling, "Fold into SDK 0100 as a Phase 4b before the v1.35.2 tag (Recommended)".)*

| Step | Row | Change | Test, and its red | Plant |
| :--- | :--- | :--- | :--- | :--- |
| 4b.1 | PB1, PB2, PB5 | `llmprovider/auth/oauth_plan.go`: on the scope check's and the ID token's failure after the exchange, `revokeUnreturned` revokes the grant through `RevokeOAuthSession`, on a plan session built from the token response, the issuer, the issued client and the sign-in's client and identity | `TestLoginChatGPTPlan_GrantWithoutPlanUsage_Revokes_0100` and `TestLoginChatGPTPlan_IDTokenRefused_Revokes_0100`: one revocation, with the refresh token and the issued client id. `/success`: none. Red at the base: no revocation request | the revocation removed from each path; the revocation run on every exchange |
| 4b.2 | PB3, PB4 | the revocation's failure is added to the error's text as a kind word, with the check's error kept as the wrapped one; the revocation runs on a detached context, bounded by 10 s | `/revoke-fails` (500 with a marker body), `/transport-error` (connection closed), `/no-endpoint` (discovery names none) and `/timed-out` (no answer, 200 ms bound): the check's kind, the added word, and nothing of the revocation's error. `TestRevokeUnreturned_Detached_0100` | the failure dropped; the failure joined; the failure's text appended; the revocation under the sign-in's context; the time bound removed |
| 4b.3 | PB1 to PB3 | Docs: `LoginChatGPTPlan`'s doc comment; `CHANGELOG.md` `[Unreleased]`, **Fixed** | `make changelog-check docs-check markdownlint` | none |

Exit: no blocker; PB1 to PB5 tested; every plant caught.

### Phase 5: Grok's documented rows and the probe (D8, D9)

| Step | Row | Change | Test, and its red | Plant |
| :--- | :--- | :--- | :--- | :--- |
| 5.1 | GQ1, GQ3, GQ4 | none: guards of the module's rules on xAI's documented statuses | `TestGrok_Quota402_0100` (`providers/grok`): a 402 with an xAI-shaped body gives terminal `ErrQuotaExhausted` with its message. `TestGrok_RateLimit429_0100`: a 429 that names no quota is retryable `ErrRateLimited`; `/retry-after`: `Retry-After: 7` sets `RetryAfter` and `ResetAt` | GQ1: the 402 row excluded for `grok`. GQ3: the 429 row made terminal for `grok`. GQ4: the header ignored for `grok` |
| 5.2 | GQ5 to GQ8 | `tools/grokprobe.py`, as D9 says. Its functions are `load_session`, `redact`, `probe` and `main`, each testable. It writes only through `redact`, uses `urllib.request` with an argument list, and has no shell, `eval` or third-party import | `TestGrokProbe` in `tools/test_tools.py`: `test_redaction` (GQ5), `test_end_to_end` against a loopback `http.server` (GQ6), `test_refuses_stale_session` (GQ7) and `test_sources` (GQ8). Red from the plants: the script is new | GQ5: the name-based rule disabled. GQ6: the token-substring rule disabled. GQ7: the expiry check removed. GQ8: the `FileTokenStore` reader takes `expires` |
| 5.3 | GQ5 to GQ8 | `tools/README.md` gains `grokprobe.py`'s row; `AGENTS.md`'s "Tools" list gains one line. The probe reads a stored session and writes only redacted fields to `tmp/` | `make tools-test docs-check markdownlint links-check` | none |
| 5.4 | GQ2 to GQ4 | OQ4's ruling, built as ruled: under option 1, after the owner's capture, the fixture cut from `tmp/grokprobe-0100/result.json`, a dated MADR amendment deciding the rows, and their tests, red at the base | per the amendment | per the amendment |

The owner's probe command, run when the Grok quota is spent. First let gobble use Grok once, so its stored session is fresh; the probe never refreshes. It prints the result file's path and the HTTP status only:

```bash
python3 -B tools/grokprobe.py --gobble-auth "${XDG_CONFIG_HOME:-$HOME/.config}/gobble/auth.json"
```

The owner sends `tmp/grokprobe-0100/result.json`, which holds no token, account id or other identifier. Before a fixture is cut from it, `tools/denyscan.py` and `make fixtures-check` run on a scratch copy.

Exit: no blocker; GQ1, GQ3's and GQ4's decided cases and GQ5 to GQ8 tested; seven plants caught; `make tools-test` exit 0.

### Phase 6: release v1.35.2 (RL1 to RL4)

Runs after Phases 1 to 5 are committed and reviewed, and after the owner reports both Phase 4 verdicts as `verdict pass` (RL4). OQ4's rows are in it only if built before then (MADR D5). The steps are listed under "Rollout and Rollback".

## Verification

**Phase 0** (this Mac): `tools/claims.py` on the MADR; `run-heavy -- python3 -B tools/gate.py --markdown`; the identifier scan and the redact dry run on a scratch clone; each gate seen failing on its plant.

**Phases 1 to 5**, each:

* `run-heavy -- make pre-add-check FILES="<changed Go files>"`;
* `run-heavy -- go test -count=1 ./...` on this Mac;
* `run-on-host --need linux --race -- go test -race -shuffle=on -count=1 ./...` on the Linux machine, not a fallback;
* `go vet -tags live_gateways ./...`;
* `run-heavy -- make tools-test` (Phase 5);
* `make fixtures-check records-check changelog-check tables-check`;
* `run-heavy -- python3 -B tools/gate.py`, the full gate, on its own scratch clone;
* `tools/plant.py` per plant; `tools/redgreen.py --expect fail --rev a100a97` for the red tests, and `--expect pass` in the tree;
* `tools/claims.py --changed`, `tools/recordlint.py --changed`, `tools/denyscan.py --changed`, and the redact dry run.

**Review.** An independent `code-reviewer` review of Phases 1 to 5 finds no blocker.

## Rollout and Rollback

**The changelog freeze (0094-MADR; R53).**

* `[v1.35.1]` and every earlier section, with its compare link, are frozen, and `make changelog-check` fails an edit.
* Every entry goes under `[Unreleased]`.
* The date step turns `[Unreleased]` into `## [v1.35.2] - <date>` under a new empty `[Unreleased]`, with the compare links `v1.35.1...v1.35.2` and `v1.35.2...HEAD`. A scratch check shows `[v1.35.1]`'s body and link byte-identical to the `v1.35.1` tag's.
* The heading's date must equal `git log -1 --format=%cs` of the commit the tag names. A commit on another day changes the heading first.
* `README.md:746` reads "The current release is `v1.35.2`".
* `tools/releasewindow.py` runs only if `scripts/check_changelog.py` or its cases change; nothing here changes them.
* `scripts/check_changelog.py --section v1.35.2 --repo maccavelli/go-llmprovider-sdk` exits 0 on a tagged scratch clone. It names the section's record links rewritten to `blob/v1.35.2/`.

**The tag's gate (RL4).** No tag until the owner has reported both Phase 4 verdicts as `verdict pass`, each recorded in the execution record with its date.

**The owner's steps.** Commit the prep. Run `git tag -a v1.35.2 -m v1.35.2 HEAD`. Push `main`, then the tag; the tag's CI validates on three systems and its `release` job publishes the Release. Then run `gh release delete v1.31.0 --repo maccavelli/go-llmprovider-sdk --yes`, without `--cleanup-tag`.

**The checks after the tag**, each recorded here:

* the tag's CI run and its Release (`gh run list`, `gh release view v1.35.2`); `gh release list` shows six, v1.35.2 to v1.32.0; the v1.31.0 tag stays on origin;
* `go list -m github.com/maccavelli/go-llmprovider-sdk@v1.35.2`, run outside any module;
* `run-heavy -- python3 -B tools/consumer.py v1.35.2 --dependent <scratch>/sdk-0100/gobble-cli-clean`, a fresh clone of gobble-cli at its HEAD;
* `python3 -B tools/offline.py v1.35.2`;
* then `tools/records.py status` sets this PLAN `complete` once OQ4's rows are built and shipped, and the coordinator hands gobble-cli the tag.

**Hand-off to gobble-cli's adoption record (gobble-cli#20).**

* *(Added 2026-12-02 by the owner's ruling, "Note it for gobble's adoption record (Recommended)".)* gobble must list, look up and read limits with the session credential itself: the `auth.OAuthSession`, or the Codex CLI's session. It must never pass a session's raw token as `WithAPIKey`. A raw token is keyed as a key, so it misses the session-keyed listing and limits reads (MADR amendment 6).

**Rollback.** Before the tag, revert the phase commits. After it, a later patch reverts the change. A published tag is never moved or deleted.

## Execution Record

### 2026-12-01: Phase 0, passes 1 and 2

Base `a100a97`. Passes of this phase: 2.

**Pass 1.** Wrote the pair, indexed both with `tools/records.py add`, and recorded the rulings: OQ1 to OQ3, D3 and D4, Grok's scope and evidence, OQ4, and the PLAN's approval. Then `tools/records.py status` set the MADR `accepted` and this PLAN `in-progress`. Checks on a scratch clone, files `git add`ed:

* records-check: 211 records, 0 problems;
* claims: 49 of 49 pass;
* recordlint: no rule rose;
* denyscan: 0 hits;
* plants: a mismatched index status gave records-check exit 1, and 2 of 2 false claims rows were caught.

`run-heavy -- python3 -B tools/gate.py --markdown` gave "gate: 10 of 11 passed". `gate-selftest` failed at `scripts/test_gates.py:372`: `AssertionError: '0101' != '0100'`. That is a latent fixed number, which this record's own number trips; it was not caused by the records' content. A stop, ruled as step 4.

**Pass 2.** Step 4, as ruled (MADR amendment 2, RL5):

* The test now plants `docs/guides/9998-MADR-stray-record.md` and expects `9999`. It is green in the tree.
* Its plant, `--next` skipping `docs/guides/` (`tools/plant.py`), was caught: `AssertionError: '0101' != '9999'`.
* `gate.py --markdown` refused the change ("scripts/test_gates.py is not Markdown; a change to it needs the full gate"). So its checks ran one by one on a scratch clone holding both changes:
  * `run-heavy -- make parity-check records-check tables-check changelog-check markdownlint links-check disclosure-check gate-selftest`: exit 0, with `gate-selftest` "Ran 106 tests ... OK";
  * denyscan: 0 hits in 4 files;
  * recordlint: no rule rose;
  * claims: 49 of 49 pass.

**Commits.** The owner committed and pushed `b383656` (the records) and `8e88961` (the self-test fix) on `main`. The coordinator's clean-clone run of the eight Markdown gates, 106 self-tests included, exited 0. Phase 0 is complete.

### 2026-12-02: Phase 1, build pass 1 (D1, NE1 to NE11)

Base `8e88961`. Passes of this phase: 1, with the review's in-row fixes. Re-grounded first: `tools/claims.py --rev self=HEAD` passed 49 of 49, and no cited line moved.

**What changed.**

* `llmprovider/internal/wire/responses/responses.go`:
  * `streamEvent.Error`, a `json.RawMessage`;
  * `nestedError`;
  * the nested branch of `case "error":`;
  * the doc comments of `streamEvent`, `ReadStream` and `Events`, citing 0100-MADR D1.
* New `nested_error_0100_test.go`, and the fixture `testdata/nested-error-0100/plan-usage-limit.sse`. The fixture is issue #14's error event verbatim; its `response.failed` is cut to its `error`. `scripts/check_fixtures.py` on it: 0 hits.
* `CHANGELOG.md`: one **Fixed** entry under `[Unreleased]`.

**Red at the base.** `tools/redgreen.py --expect fail --rev 8e88961`: 4 of 4 fail as expected. The failures:

* `TestReadStream_NestedErrorEvent_0100`: `ReadStream = <nil>, llmprovider: provider unavailable: openai stream (code "", message "", retryable true)`;
* `TestEvents_NestedErrorEvent_0100`: the same error;
* `TestReadStream_NestedErrorMatchesFailed_0100`: all 16 cases;
* `TestReadStream_ErrorEventShapes_0100/both`: `provider unavailable: openai stream server_error: flat`.

The guards passed at the base: `TestReadStream_FlatErrorEventUnchanged_0100`, and the `null`, `string`, `empty-object`, `neither` and `numeric-code` cases. `--expect pass` in the tree: 7 of 7, the existing F39 and W14 tests included.

**Plants** (`tools/plant.py`; each run alone, all caught):

| Plant | Caught by |
| :--- | :--- |
| NE1: the nested branch removed | NE1, NE10 and NE2's tests, the expected overlap |
| NE2: raw passed as the whole payload | only the `quota_reset_at` cases: `RetryAfter 0s, response.failed's 59m59.7s` |
| NE3: the flat path's raw dropped | only `FlatErrorEventUnchanged_0100`'s `resets_at` case: `reset 0001-01-01` |
| NE4: `null` taken as nested | only the `null` case |
| NE5: a non-object member fails the decode | only the `string` case: `decode stream event` |
| NE6: any object taken as nested | only the `empty-object` case |
| NE7: the top-level fields preferred | only the `both` case |
| NE8: the empty case sent to `failed(provider, nil)` | only the `neither` case: `message "response.failed event received"` |
| NE9: the branch gated on `openai` | only the non-`openai` providers' cases |
| NE11: the nested decode error returned as the stream's | only the `numeric-code` case: `cannot unmarshal number` |
| NE2, amendment 3: `RetryAfter` zeroed on both paths | the `rate_limit` and `quota_reset_at` cases: `want both positive, within 1s` |
| NE1, amendment 3: the nested error event falls through | `NestedErrorEvent_0100`'s `response.completed` case: a response returned |

The ten were run again after the review's fixes, and all ten were caught.

**Branch audit.** `nestedError` has four branches, and each has a test:

* empty, or not starting with `{`: `null`, `string`, `neither`;
* a decode failure: `numeric-code`;
* an object naming nothing: `empty-object`;
* a nested error returned: NE1 and NE2.

`case "error":` has two branches, each tested: nested (NE1) and flat (NE3). No branch is untested.

**Review.** One `code-reviewer` pass returned FIX REQUIRED: one Important finding and two Minor, with nothing to fix in the production code. Each was fixed in its row:

* **Important.** NE2 promised a positive `RetryAfter` that the classifier never gives `server_error` or `subscription_sharing_user_not_eligible` (`api_error.go:440` to `:454`), and the test had weakened the check. NE2 is restated by MADR amendment 3. Each object now carries its own `wantDelay`, and the new plant is caught.
* **Minor.** NE1's "the stream ends at the first event" was not asserted. A case was added: the error event followed by `response.completed`. Its plant is caught.
* **Minor.** The changelog named `chatcompat` without qualification. It now says "a `chatcompat` provider built with `WithResponses`".

**Gates** (each exit taken before any filter):

| Gate | Host | Result |
| :--- | :--- | :--- |
| `run-heavy -- make pre-add-check FILES="responses.go nested_error_0100_test.go"` | this Mac | 0: "2 file(s) clean (gofmt, golangci-lint, go vet, go test, govulncheck)" |
| `run-heavy -- go test -count=1 ./...` | this Mac | 0, 46 packages ok |
| `run-on-host --need linux --race -- go test -race -shuffle=on -count=1 ./...` | the Linux machine, not WSL and not a fallback | 0, 46 packages ok, `internal/wire/responses` included |
| `go vet -tags live_gateways ./...` | this Mac | 0 |
| `run-heavy -- python3 -B tools/gate.py` | this Mac, its own clone | 0, "gate: 30 of 30 passed" |
| `make fixtures-check records-check changelog-check tables-check markdownlint` | this Mac | 0 problems each |
| `tools/claims.py --changed`; `tools/recordlint.py --changed`; `tools/denyscan.py --changed` | this Mac | 49 of 49; no rule rose; 0 hits in 6 files |

A first race run was stopped before it started, because it had copied the tree before the review's test fixes; the run above is the one that counts.

**Docs rows.**

* `CHANGELOG.md` `[Unreleased]`: fixed (the **Fixed** entry).
* `responses.go`, the doc comments of `streamEvent`, `ReadStream` and `Events`: fixed.
* `README.md:427`, "A plan's usage limit is `ErrQuotaExhausted`": now true of a streamed limit too; no edit.
* `docs/architecture.md`, `docs/guides/` and `AGENTS.md`: nothing states the error event's classification; no edit.

Phase 1 exit: no blocker; NE1 to NE11 tested; every plant caught.

**Commit.** The owner committed and pushed `3de4246` on `main`, after the coordinator's clean-clone `tools/gate.py` (30 of 30). Phase 1 is complete.

### 2026-12-02: Phase 2, build pass 1 (D2, SL16)

Base `3de4246`. Passes of this phase: 1, with the review's comment fixes.

**Re-grounded first.** `tools/claims.py --rev self=HEAD` passed 44 of 49. Five rows had moved, all in `responses.go`, each with its text unchanged; Phase 1's own lines moved them:

* E3 to `:831`;
* E4 to `:683`;
* E5 to `:843`;
* E6 to `:719`;
* E41 to `:698`.

None is a line Phase 2 cites. Phase 2's rows (E19 to E24, E37) passed.

**What changed.**

* `llmprovider/internal/chatgpt/chatgpt.go` gains `CatalogModel`, `PlanSlugs`, `CodexSlugs`, `codexListed`, `ErrPlanListedNone` and `ErrCodexListedNone`. The logic of `listPlan`'s loop, `rankChatGPTModels` and `chatGPTCatalogModelListed` was moved; the texts are unchanged.
* `llmprovider/providers/openai/chatgpt_listing.go` calls them and drops its own copies.
* New `slugs_0100_test.go`.
* `docs/architecture.md`: the `internal/chatgpt` row and the layout line.

**Red.** The names are new, so the red comes from the plants (`tools/plant.py`, each run alone, both caught):

* "`PlanSlugs` keeps an empty visibility": `PlanSlugs = ["gpt-b" "gpt-a" "gpt-blank"], <nil>; want [gpt-b gpt-a]`. The existing `TestPlan_Listing_0043` failed too, which shows that the provider runs the moved code.
* "`CodexSlugs` ignores priority": `CodexSlugs = ["gpt-low" "gpt-top" "gpt-tie"]; want [gpt-top gpt-tie gpt-low]`. So did the existing `TestListModels_ChatGPTListsCodexCatalog`.

**Branch audit.**

* `PlanSlugs`: nil, a kept slug, a dropped slug (blank, hidden, duplicate) and none kept are each tested.
* `CodexSlugs` and `codexListed`: a blank slug, `supported_in_api` false, a `list` or empty visibility kept, another visibility dropped, a priority tie, a duplicate and none kept are each tested.

**Unchanged behaviour.**

* The existing provider tests pass unchanged.
* `tools/goldendiff.py --rev 3de4246`: "total: changed 0, unchanged 360, new 0", 0 findings.
* `tools/apidiff.py v1.35.1` printed no change.

**Review.** One `code-reviewer` pass returned PASS WITH NOTES.

* It found the move token for token, and the texts, wrapping, nil and empty handling all as before.
* One Minor finding, fixed: two doc comments and the architecture row said `catalog`'s `List` shares the parser, which is not true until Phase 3. They now say only what holds at this commit; Phase 3's docs step names `List`. After the fix, gofmt, golangci-lint on both packages ("0 issues"), both packages' tests and `make docs-check links-check markdownlint` were run again, all clean.
* An open question for Phase 3, outside the rows: a ChatGPT session's reply with no `models` array. `CodexSlugs(nil)` returns `ErrCodexListedNone`, as `rankChatGPTModels(nil)` did. Under D3, `catalog` would then show such a reply as a valid empty listing, but SL5's "unreadable" covers only a plan reply. It goes to the owner before Phase 3.

**Gates** (each exit taken before any filter):

| Gate | Host | Result |
| :--- | :--- | :--- |
| `run-heavy -- make pre-add-check FILES="chatgpt.go slugs_0100_test.go chatgpt_listing.go"` | this Mac | 0: "3 file(s) clean (gofmt, golangci-lint, go vet, go test, govulncheck)" |
| `run-on-host --need windows -- go test -count=1 ./...` | the Windows laptop, the coordinator's routing while this Mac's queue was full | 0, 46 packages ok |
| `run-on-host --need linux --race -- go test -race -shuffle=on -count=1 ./...` | the Linux machine, not WSL and not a fallback | 0, 46 packages ok |
| `run-heavy -- python3 -B tools/gate.py` | this Mac, its own clone | 0, "gate: 30 of 30 passed" |
| `make docs-check links-check markdownlint tables-check` | this Mac | 0 problems each |

The Linux race run copied the tree before the comment fixes. Those fixes change comments and one docs row only, and were checked as listed above. The local `go test ./...` entry waited 39 minutes in this Mac's queue, so it was stopped before it started, and the suite ran on Windows instead.

**Docs rows.**

* `docs/architecture.md:189`, the `internal/chatgpt` row: fixed.
* `docs/architecture.md:79`, the layout line: fixed.
* `CHANGELOG.md`: none, since no behaviour changes.
* `README.md`, `AGENTS.md` and `docs/guides/`: nothing names the moved functions; no edit.

Phase 2 exit: no blocker; SL16 tested; two plants caught; no provider test or golden changed.

**Commit.** The owner committed and pushed `e8daaa6` on `main`, after the coordinator's clean-clone `tools/gate.py` (30 of 30). Phase 2 is complete. The open question was ruled on 2026-12-02, "Treat it as unreadable, like a plan reply (Recommended)", and is recorded as MADR amendment 4, row SL5b and step 3.5b.

### 2026-12-02: Phase 3, build pass 1 (D2 to D4, D6; SL1 to SL17, SL5b, SL23 to SL25)

Base `e8daaa6`. Passes of this phase: 1, with the review's in-row fixes. Re-grounded first: Phase 3's cited lines (E12 to E17, E25 to E36) passed at HEAD. MADR amendment 4 (SL5b, the owner's ruling) came before any code.

**Deviations, dated 2026-12-02, recorded as MADR amendment 5; they wait for the coordinator's acceptance.**

* D4 could not be built inside the PLAN's files. Two changes go outside them:
  * `model_metadata.go` gains `metadataCurateCovered`, which makes no candidate of an uncovered id;
  * `model_ranking.go`'s `agentBand` sorts stably, with a non-candidate after the candidates and in the fill's order.

  No existing caller's ranking changes, because each makes every id a candidate. Plants of both are caught.
* SL23 as written was not observable. Three plants of a session key in `lookup.go` went uncaught, so `lookup.go` is unchanged, and SL23 is restated.
* SL25 gains `TestCachedLimits_Session_0100`.

**What changed.**

* `llmprovider/catalog/discovery.go`:
  * `withSession`, `listingSession`, `sessionKind` and `fetchSessionUsable` (with SL5b's missing-array check);
  * `sessionCurate`;
  * the session branch of `fetchOpenAIUsable`, of `catalog()` (D3) and of `buildListing`;
  * the all-control check in `fetchListing`;
  * `withSession` in `listAndRecord`;
  * the doc comments of `List`, `Catalog.Err`, `catalog`, `fetchListing` and `listAndRecord`.
* `config.go`: `listingSession`.
* `listing_cache.go`: `listingKey.session`, and `listingKeyFor`'s session key (D6).
* `limits.go`: `discoverService` and `CachedLimits` key through `withSession`.
* `model_metadata.go` and `model_ranking.go`, as above.
* New `session_listing_0100_test.go` (14 tests), and the synthetic fixture `testdata/session-listing-0100/plan-models.json`.

**Red at the base.** `tools/redgreen.py --expect fail --rev e8daaa6`: 10 of 10 fail as expected. `TestListingKey_SessionBase_0100` was dropped there, because its subject is new. Examples:

* `TestList_PlanSession_0100`: `List = {Recommended:[gpt-6-luna gpt-5.6-luna gpt-4.1-mini …]}`, the static ids;
* `TestList_SessionDefaultBase_0100`: `requests ["https://api.openai.com/v1/models"]; want one to https://chatgpt.com/backend-api/codex/models`;
* `TestList_SessionCacheKey_0100/same-account`: `2 requests; want 1`.

`TestList_APIKeyUnchanged_0100` passes at the base, a guard.

**Plants** (`tools/plant.py`, each run alone): 24 of 24 caught, after the review's fixes. They are:

* the rows' own plants: SL1 to SL7, SL9, SL9b/SL24 (one family), SL10 to SL15 and SL25 (its base and `CachedLimits`);
* D4's two out-of-list changes, caught by SL10's agent and doc cases;
* SL23's `listAndRecord` without the session, caught by `TestLookupModel_Session_0100`'s `data` case and its cached case;
* the page bound removed, caught only by the `oversized` case's `the reply is larger than`.

The overlaps are those the MADR names.

**Branch audit.** Each branch has a case:

* `withSession`: nil, a key, ChatGPT, plan, the Codex CLI;
* `fetchSessionUsable`: Codex or plan, the transport error (through the shared code), a classified failure (401, 403, 503), an undecodable reply, an oversized reply, a missing array (both kinds), listed-none (both kinds), slugs;
* `catalog()`: error, empty, slugs;
* `listingKeyFor`: account or none, Codex base.

**Unchanged behaviour.**

* The existing catalog, openai and wizard tests pass.
* `tools/goldendiff.py --rev e8daaa6`: "total: changed 0, unchanged 360, new 0", 0 findings.
* `tools/apidiff.py v1.35.1` printed nothing.

**Review.** One `code-reviewer` pass returned FIX REQUIRED: 2 Important, 3 Minor and 3 open questions. Each finding was fixed in its row:

* **Important.** golangci-lint `unlambda` at `sessionCurate`: it now passes `listlimit.Cut` itself, and lint reports "0 issues".
* **Important.** SL17's README bullet missed the unreadable outcome, the last good listing and the key. It now states all of D3's outcomes and D6's key. SL17's claims row is deferred: it pins the new `Catalog.Err` sentence at the build commit, so it is added, with its plant, after the commit, as 0099-PLAN did. Recorded here as a deviation.
* **Minor.** Three doc comments still promised the static fallback for every listing. Each now excepts a session.
* **Minor.** The `oversized` case passed even with the page bound removed. Its body is now a valid oversized array, and it asserts `the reply is larger than`; the new plant is caught.
* **Minor.** D3's `FetchedAt` for a valid empty listing was not asserted. It now is.

The open questions are put to the coordinator in the hand-back, outside the rows:

* the shared in-flight fetch under an account key, with a stale leader token;
* callers that pass a session's token as `WithAPIKey` to `CachedLimits`;
* `CachedModel` on a session always starting a background fetch, which the listing cache answers.

**Gates** (each exit taken before any filter):

| Gate | Host | Result |
| :--- | :--- | :--- |
| `run-heavy -- make pre-add-check FILES="<the seven catalog files>"` | this Mac | 0: "7 file(s) clean (gofmt, golangci-lint, go vet, go test, govulncheck)" |
| `run-on-host --need windows -- go test -count=1 ./...` | the Windows laptop | 0, 46 packages ok (before the review's fixes, which were a lint form, comments, docs and tests) |
| `run-on-host --need linux --race -- go test -race -shuffle=on -count=1 ./...` | the Linux machine, not WSL and not a fallback | 0, 46 packages ok, after the fixes |
| `run-heavy -- python3 -B tools/gate.py` | this Mac, its own clone | 0, "gate: 30 of 30 passed", after the fixes |
| `go vet -tags live_gateways ./...`; `make fixtures-check records-check changelog-check tables-check docs-check links-check markdownlint` | this Mac | 0; 0 problems each |
| `tools/claims.py --changed`; `tools/recordlint.py --changed`; `tools/denyscan.py --changed` | this Mac | 49 of 49; no rule rose; 0 hits in 13 files |

**Docs rows.**

* `llmprovider/catalog/discovery.go`, the docs of `List` and `Catalog.Err`: fixed.
* `docs/architecture.md`, a new listing paragraph and the `internal/chatgpt` row: fixed.
* `README.md`, the listing bullet: fixed.
* `CHANGELOG.md` `[Unreleased]`, a **Fixed** entry: fixed.
* `AGENTS.md`, `docs/guides/` and `tools/README.md`: nothing states the session listing; no edit.

Phase 3 exit: no blocker; SL1 to SL17, SL5b and SL23 to SL25 tested; every plant caught. Pending: SL17's claims row, after the commit.

**Rulings, 2026-12-02 (MADR amendment 6), each quoted there with its option text:**

* the three deviations: "Accept all three (Recommended)";
* the shared fetch: "Accept it; record it under SL22 (Recommended)", recorded in SL22;
* the raw token: "Note it for gobble's adoption record (Recommended)", recorded in the hand-off under "Rollout and Rollback";
* `CachedModel`: "Emit per-model facts for sessions now", which adds Phase 3b with SL23's keying as its target.

**Commit.** The owner committed and pushed `55cc0d1` on `main`, after the coordinator's clean-clone `tools/gate.py` (30 of 30). Phase 3 is complete.

**SL17's deferred claims row, landed after the commit.** E46 pins the new `Catalog.Err` sentence at `go-llmprovider-sdk:llmprovider/catalog/discovery.go:150`, and the marker gains `go-llmprovider-sdk=55cc0d1`.

* `tools/claims.py --repo go-llmprovider-sdk=<this checkout>`: 50 of 50 pass.
* `tools/claims.py --plants`, with E46 made false: caught (`FAIL E46 … line 150 is '// is an empty catalog with its failure here, never the static catalog'`).

### 2026-12-02: Phase 4, build pass 1 (D7; LC1 to LC4)

Base `55cc0d1`. Passes of this phase: 1, with the review's in-row fixes.

**Records first.** MADR amendment 7 came before any code. It records the rulings and Phase 3b's rows, FS1 to FS5, held until a plan capture exists, and LC1's plan capture.

**What changed.**

* `llmprovider/live_checks_test.go`:
  * `checkCatalogList`, which returns an error naming the failed checks (LC3's in-row change);
  * `errorKindWord`;
  * `writePlanFields`, which quotes a field name holding a space or a control character;
  * `jsonKind`.
* `llmprovider/live_twins_test.go`: `TestCatalogListTwin_0100`, with `/pass`, `/unavailable`, `/lists-nothing`, `/not-subset`, `/redacted` and `/plan-fields`.
* New `llmprovider/live_0100_catalog_test.go` (`live_gateways`). Before it lists, it:
  * refuses a go test deadline under 13 minutes;
  * removes the earlier run's files;
  * logs only an error's kind, never its text.

**Red.** The names are new, so each red comes from a plant (`tools/plant.py`, each run alone): 6 of 6 caught.

* the verdict ignoring the failed checks;
* the no-model check dropped;
* the subset loop dropped, caught by `/not-subset`;
* the account id written in the kind line (LC4);
* the field writer writing each value (LC1);
* a field name written unquoted (LC1).

The `Live` check alone was planted first and went uncaught, because every listing that is not live also fails another check. LC3's row records that in place.

**Branch audit.**

* `checkCatalogList`: every one of the seven checks that can fail alone has a case: no model, the subset, and the list error with its listing error and not-live and not-read-now in `/unavailable`. The kind label is tested too.
* `writePlanFields`: an object entry, a non-object entry (an error), a new and a repeated field, and a quoted name each have a case.
* `jsonKind`: string, number, null, array; bool and object are not exercised.
* The live test's paths are the owner's run. Its skip was checked on a scratch clone with `LLMPROVIDER_LIVE_0100` unset: `--- SKIP`.

**Review.** One `code-reviewer` pass returned PASS WITH NOTES: 2 Important and 3 Minor (one pre-existing). Each was fixed in its row:

* **Important.** A re-run could show an earlier run's verdict or capture. Each run now removes its files first, and the PLAN says what a missing file means.
* **Important.** No twin case tested the subset check. `/not-subset` added; its plant is caught.
* **Minor.** Two log lines printed SDK error text. They now print the kind only.
* **Minor.** No guard on go test's deadline. One added.
* **Minor, pre-existing (`auth/oauth_plan.go:169` to `:174`).** A plan grant is left live when its scope check fails after the token exchange. Not this record's to fix; it is reported to the coordinator as a follow-up.

The review's open questions:

* LC3's stated reason is corrected in the row: the check returns an error so that the twin asserts which check failed.
* Control characters in field names are quoted.
* LC2's Codex route has no twin case. The check is the same for both kinds; the route is covered by `TestList_ChatGPTSession_0100`.

**Gates** (each exit taken before any filter, after the fixes):

| Gate | Host | Result |
| :--- | :--- | :--- |
| `run-heavy -- make pre-add-check FILES="<the three test files>"` | this Mac | 0: "3 file(s) clean (gofmt, golangci-lint, go vet, go test, govulncheck)" |
| `run-on-host --need windows -- go test -count=1 ./...` | the Windows laptop | 0, 46 packages ok |
| `run-on-host --need linux --race -- go test -race -shuffle=on -count=1 ./...` | the Linux machine, not WSL and not a fallback | 0, 46 packages ok |
| `run-heavy -- python3 -B tools/gate.py` | this Mac, its own clone | 0, "gate: 30 of 30 passed" |
| `go vet -tags live_gateways ./...`; `golangci-lint` with `--build-tags live_gateways`; `make tables-check records-check markdownlint` | this Mac | 0; 0 issues; 0 problems each |
| `tools/claims.py`; `tools/recordlint.py --changed`; `tools/denyscan.py --changed` | this Mac | 50 of 50; no rule rose; 0 hits in 5 files |

The first Windows and race runs, and the first local gate, were stopped before the review's fixes and run again.

**Docs rows.**

* `AGENTS.md`'s "Live tests": `LLMPROVIDER_LIVE_0100` is named by this record, whose number it carries, so no edit (`make tables-check`: 0 problems).
* No user-facing doc changes; this phase adds tests only.

Phase 4 exit: no blocker; LC3, LC4 and LC1's capture writer tested; every plant caught. The owner's two live runs (LC1, LC2) gate Phase 6.

**Commit.** The owner committed and pushed `081f1b4` on `main`, after the coordinator's clean-clone `tools/gate.py` (30 of 30) and `go vet -tags live_gateways`. Phase 4 is complete. The review's pre-existing finding at `auth/oauth_plan.go:169` to `:174` is on the coordinator's follow-ups list for the owner to place; this record leaves it alone.

**The owner's live runs, 2026-12-04 (LC1, LC2 and the capture): passed.** The owner ran both through a runner the coordinator built. It ran the compiled test binary from a clean clone of `main` at `57850e7`, and the results are the owner's own files.

* LC2, ChatGPT session: `kind chatgpt`, `live true`, `source live`, `err_kind none`, `usable 2`, `recommended 2`, `raw 6`, `subset true`, `verdict pass`.
* LC1, plan session: `kind plan`, `live true`, `source live`, `err_kind none`, `usable 8`, `recommended 8`, `raw 12`, `subset true`, `verdict pass`.
* LC1's plan capture: `plan-fields.txt`, `entries 12`, field names and JSON types only, no value. Phase 3b's entry condition now holds.
* LC3, the twin, passed in Phase 4's gates. With the live runs, LC1 to LC3 have passed.

**Correction.** The ChatGPT command first said `-timeout 5m`, which the test's own guard (`live_0100_catalog_test.go:38`) refuses: it needs at least 13 minutes. The command now says `-timeout 15m`.

**The release.** The owner ruled on 2026-12-04, quoted exactly: "we will hold off on tagging and releasing the SDK for now. proceed." Phase 6 stays held: no tag and no release.

### 2026-12-02: Phase 5, build pass 1 (D8, D9; GQ1, GQ3 and GQ4's decided cases, GQ5 to GQ8)

Base `081f1b4`. Passes of this phase: 1, with the review's in-row fixes. Step 5.4 waits for the owner's capture (OQ4, as ruled).

**What changed.**

* New `llmprovider/providers/grok/quota_0100_test.go`: `TestGrok_Quota402_0100` (GQ1), and `TestGrok_RateLimit429_0100` with `/retry-after` and `/retry-after-date` (GQ3, and GQ4 as amendment 8 states it).
* New `tools/grokprobe.py`, built to D9 as amendment 9 states it.
* `tools/test_tools.py`: `TestGrokProbe`, six tests: `test_redaction`, `test_end_to_end`, `test_reset_headers`, `test_no_redirect`, `test_refuses_stale_session` and `test_sources`; and `_ProbeServer`, a loopback server.
* `tools/README.md`: a row. `AGENTS.md`: one "Tools" line.
* MADR amendments 8 (two asserted facts corrected) and 9 (D9's redaction built as an allowlist), each before the code it describes.

**Red.**

* The Grok tests are guards of existing rules. Their red is their plants, 3 of 3 caught (`tools/plant.py`):
  * the 402 row excluded for `grok`;
  * the 429 row made terminal for `grok`;
  * the Retry-After header ignored for `grok`.
* The probe is new. Its red is its plants, 8 of 8 caught:
  * the allowlist disabled;
  * the token-piece rule disabled;
  * the expiry check removed;
  * the token alphabet check removed;
  * the `FileTokenStore` reader taking `expires`;
  * a redirect followed;
  * an HTTP-date Retry-After dropped;
  * a typeless error event's name ignored.
* The expiry plant first went uncaught. Two of the test's stores shared one directory, so the stale case was refused for its kind instead. The test was fixed, giving each store its own directory, and the plant is caught.

**Branch audit.** Every branch of `load_session`, `redact`, `_scrub`, `_headers`, `_is_stream`, `_read_events` and `probe` has a case, except:

* a non-object `grok.json`;
* an undecodable `data:` line;
* a transport error (`URLError`).

Each of these refuses or records without writing an identifier.

**Review.** One `code-reviewer` pass returned FIX REQUIRED: 3 Important and 4 Minor. Each was fixed in its row, and amendment 9 records the design points; they wait for the coordinator's acceptance.

* **Important.** The name rule missed values in lists and objects, and over-matched names such as `valid_until` and `provider`. Replaced by the allowlist.
* **Important.** Evidence was dropped:
  * an HTTP-date Retry-After;
  * a compound duration in `x-ratelimit-*`;
  * a typeless error event;
  * a stream opening with a comment.

  Each is now kept, and each has a case.
* **Important.** urllib followed a redirect with the bearer token. Redirects are now refused and recorded.
* **Minor.** Token fragments survived. Whole runs holding any 8 characters of the token now go, and no 6-character piece of the token remains (asserted).
* **Minor.** A token with a CR or LF printed itself. It is now refused, and any unexpected exception prints its type name only.
* **Minor.** The refusals did not assert their cause, and a missing `grok` entry had no case. Both added.
* **Minor.** A nil `e` dereference in the Go test. It now uses `t.Fatalf` first.

The review's open questions:

* The corrections live in amendments, as amendments 3 and 5 did.
* Tool file modes follow the other tools, 644.
* Error text no longer names the path.

**Gates** (each exit taken before any filter, after the fixes):

| Gate | Host | Result |
| :--- | :--- | :--- |
| `run-heavy -- make pre-add-check FILES="llmprovider/providers/grok/quota_0100_test.go"` | this Mac | 0: "1 file(s) clean (gofmt, golangci-lint, go vet, go test, govulncheck)" |
| `run-heavy -- make tools-test` | this Mac | 0: "Ran 140 tests … OK" |
| `run-on-host --need windows -- go test -count=1 ./...` | the Windows laptop | 0, 46 packages ok |
| `run-on-host --need linux --race -- go test -race -shuffle=on -count=1 ./...` | the Linux machine, not WSL and not a fallback | 0, 46 packages ok |
| `run-heavy -- python3 -B tools/gate.py` | this Mac, its own clone | 0, "gate: 30 of 30 passed" |
| `python3.12 -B -m unittest test_tools.TestGrokProbe` | this Mac | OK, 6 tests: the floor version |
| `go vet -tags live_gateways ./...`; `make markdownlint docs-check links-check tables-check records-check` | this Mac | 0; 0 problems each |
| `tools/claims.py`; `tools/recordlint.py --changed`; `tools/denyscan.py --changed` | this Mac | 50 of 50; no rule rose; 0 hits in 7 files |

The first gates were stopped before the review's fixes and run again.

**Docs rows.**

* `tools/README.md`, the `grokprobe.py` row: fixed.
* `AGENTS.md`'s "Tools": fixed.
* `CHANGELOG.md`: none, since the probe is a maintainer tool and the Grok tests are guards; no behaviour changes.

Phase 5 exit: no blocker; GQ1, GQ3's and GQ4's decided cases, and GQ5 to GQ8 tested; every plant caught. Step 5.4 waits for the owner's capture.

The owner's probe command, run when the Grok quota is spent and after letting gobble use Grok once:

```bash
python3 -B tools/grokprobe.py --gobble-auth "${XDG_CONFIG_HOME:-$HOME/.config}/gobble/auth.json"
```

**Commit.** The owner ruled on 2026-12-02, "Accept amendment 9; commit Phase 5 (Recommended)", recorded in the MADR's "Owner rulings". The owner committed and pushed `f451ae2` on `main`, after the coordinator's clean-clone `tools/gate.py` (30 of 30) and `make tools-test`. Phase 5 is complete, but for step 5.4, which waits for the owner's capture.

### 2026-12-03: the 0084 timing fix, and Phase 4b, build pass 1 (PB1 to PB5)

The 0084 timing fix is recorded in 0084-PLAN's deviation entry, and was committed as `f6db542`. Phase 4b's base is `f6db542`. Passes: 1, with the review's in-row fixes.

**Records first.** MADR amendment 10 and rows PB1 to PB5, and this PLAN's Phase 4b, came before any code.

**What changed.**

* `llmprovider/auth/oauth_plan.go`:
  * `revokeUnreturned`, called on the scope check's failure and the ID token's failure after the exchange;
  * `revokeUnreturnedLimit`, a variable;
  * `LoginChatGPTPlan`'s doc comment.
* New `plan_revoke_0100_test.go`.
* `CHANGELOG.md` `[Unreleased]`, **Fixed**.

**Red at the base.** `tools/redgreen.py --expect fail --rev f6db542`: 2 of 2 fail as expected (`TestRevokeUnreturned_Detached_0100` dropped there; its subject is new). The failure: `revocations []; want one of the refresh token, by the issued client`.

**Plants** (`tools/plant.py`, each run alone): 8 of 8 caught.

* PB1: the revocation removed from the scope check's path.
* PB2: the revocation removed from the ID token's path.
* PB3: the failure dropped; the failure joined; the failure's text appended.
* PB4: run under the sign-in's context; the time bound removed.
* PB5: the revocation run on every exchange.

**Branch audit.**

* `revokeUnreturned`: no token (an empty response); a revocation that succeeds; and one that fails for each kind word (failed, no revocation endpoint, timed out). Each has a case except the empty response, which the exchange's own check refuses before this is reached.

**Review.** One `code-reviewer` pass returned FIX REQUIRED: 1 Important and 2 Minor. The production code was found correct on every point. Each finding was fixed in its row:

* **Important.** PB3's "never the revocation's text" and PB4's bound had no assertion that could fail. Now:
  * the 500 reply carries a marker body, and the error is asserted to hold neither the marker, the status, the issuer's address nor a token;
  * `/timed-out` shortens the bound to 200 ms against an endpoint that never answers.

  Both new plants are caught.
* **Minor.** A vacuous `ErrProviderUnavailable` clause. Replaced by the `ErrUnsupported` check every failure case now makes.
* **Minor.** PB3's transport error had no case. `/transport-error` closes the connection unanswered.

The docs now say that the revocation outlasts a cancelled sign-in by at most 10 s.

The review's open question, put to the coordinator: on a re-sign-in with `Previous`, revoking the new grant's refresh token could also end the live `Previous` session, if OpenAI revokes per client and user rather than per grant. That is not verifiable from source.

**Gates** (each exit taken before any filter, after the fixes):

| Gate | Host | Result |
| :--- | :--- | :--- |
| `run-heavy -- make pre-add-check FILES="oauth_plan.go plan_revoke_0100_test.go"` | this Mac | 0: "2 file(s) clean" |
| `run-on-host --need windows -- go test -count=1 ./...` | the Windows laptop | 0, 46 packages ok |
| `run-on-host --need linux --race -- go test -race -shuffle=on -count=1 ./...` | the Linux machine, not WSL and not a fallback | 0, 46 packages ok |
| `run-heavy -- python3 -B tools/gate.py` | this Mac, its own clone | 0, "gate: 30 of 30 passed" |
| `make changelog-check docs-check markdownlint records-check`; claims; recordlint; denyscan | this Mac | 0 problems; 50 of 50; no rule rose; 0 hits |

**Docs rows.**

* `CHANGELOG.md` `[Unreleased]`, **Fixed**: fixed.
* `LoginChatGPTPlan`'s doc comment: fixed.
* README, `docs/architecture.md` and the guides: nothing states the plan sign-in's failure handling; no edit.

Phase 4b exit: no blocker; PB1 to PB5 tested; every plant caught.

**The owner's ruling on the open question (2026-12-03), quoted exactly:** "Accept it; document it in a row and the doc comment (Recommended)" (option text: "A failed re-sign-in may sign you out of the old session too; you just sign in again."). It is recorded as MADR row PB6, a stated consequence with no test, and in the doc comments of `LoginChatGPTPlan` and `revokeUnreturned`. These are comments and records only; `make pre-add-check` on `oauth_plan.go`, records-check, claims and recordlint were run again.

**Commit.** The owner committed and pushed `57850e7` on `main`, after the coordinator's clean-clone `tools/gate.py` (30 of 30). Phase 4b is complete.

### 2026-12-04: Phase 3b, build pass 1 (FS1 to FS5)

Base: `57850e7`. Passes: 1, with the review's in-row fixes.

**Records first.** MADR amendment 11 came before any code. It records that the plan capture carries FS1's fields on all 12 entries, that FS1 to FS5 stand and are built, and that no case is open. The review's fixes added to it: FS1's window fallback, the trimmed Codex slugs, the element-shape wording, and a correction to amendment 6.

**What changed.**

* `llmprovider/internal/chatgpt/chatgpt.go`:
  * `CatalogModel` keeps `display_name`, `context_window`, `max_context_window`, `input_modalities` and `supported_reasoning_levels` as raw JSON, so a value of another shape never fails a listing;
  * `CodexSlugs` trims each slug, as `PlanSlugs` does.
* `llmprovider/catalog/discovery.go`:
  * `fetchSessionUsable` emits `sessionInfo` for every entry with a slug, hidden entries included;
  * `sessionInfo` and `sessionEfforts`;
  * `List`'s doc comment.
* `llmprovider/catalog/lookup.go`: `CachedModel` and `CachedFacts` key by `withSession` (FS5).
* `llmprovider/catalog/limits.go`: `assembleLimits` drops a session listing's window.
* New `session_facts_0100_test.go`, and the synthetic fixture `testdata/session-listing-0100/plan-facts.json`, which is in the capture's shape.
* `slugs_0100_test.go`: a padded Codex slug.
* `CHANGELOG.md` `[Unreleased]` and `docs/architecture.md`.

A `withSession` change to `listingModel` was tried and reverted, because the listing cache answers either way and no test could observe it.

**Red at the base.** `tools/redgreen.py --expect fail --rev 57850e7`: 4 of 4 fail as expected:

* `TestList_SessionFacts_0100`, `TestList_CodexSessionFacts_0100` and `TestCachedFacts_Session_0100`, whose failures include `gpt-6.2-sol: {... Name: ... ContextWindow:0 ...}`;
* `TestCodexSlugs_0100`, whose failure is `CodexSlugs = [... " gpt-low "]`.

`TestLookupLimits_SessionWindowOnce_0100` passes at the base. It is a guard, and its red is its plant.

**Plants** (`tools/plant.py`, each run alone): 14 of 14 caught.

* FS1:
  * the window dropped;
  * an unknown effort emitted;
  * the listing's window counted beside the backend read;
  * `max_context_window` not read;
  * `max_context_window` read beside a present zero `context_window`;
  * a null `context_window` not falling back;
  * a repeated effort kept twice;
  * the Codex slugs left untrimmed.
* FS2: an absent input read as upstream's default; an empty name stated.
* FS3: a maximum output stated.
* FS4: facts for listed entries only.
* FS5: `CachedFacts` keyed by the token; `CachedModel` keyed by the token.

**Branch audit.** `sessionInfo` has these branches, and each has a fixture case:

* name present, empty or of another shape;
* window present, zero, null or absent with `max_context_window`, or of another shape;
* input present, absent or of another shape;
* efforts known, unknown (`ultra`), repeated, or of another shape.

**Review.** One `code-reviewer` pass returned FIX REQUIRED: 1 Important and 3 Minor. Each was fixed in its row:

* **Important.** The repeated-effort branch had no case. `gpt-6.2-dup` now carries one, and its plant is caught.
* **Minor.** A padded Codex slug was listed untrimmed while its facts were trimmed. `CodexSlugs` now trims it.
* **Minor.** The window fell back to `max_context_window` on a zero or odd `context_window`, where upstream falls back only on absence. It now falls back on absent or null only (amendment 11).
* **Minor.** The changelog and architecture text said the backend read is the window's only evidence. Caller layers and the document still count; the text now says only the listing's window is dropped.

The review's open questions:

* Request-time facts: the openai provider hands `CachedFacts` a raw token, so a session's requests see no FS1 fact. Amendment 6's claim is corrected in amendment 11, and the question goes to the owner.
* The backend limits read decodes `context_window` strictly, with no `max_context_window` fallback, so one odd entry fails the read, and a max-only entry's limits window stays unknown. This is pre-existing (0089) and a follow-up.
* Session facts now add facet words to the search index of usable models, as other providers' facts do. No row states this.

**Follow-ups:** listed in "Follow-ups" below.

**Gates** (each exit taken before any filter, after the fixes):

| Gate | Host | Result |
| :--- | :--- | :--- |
| `run-heavy -- make pre-add-check FILES="<the six changed Go files>"` | this Mac | 0: "6 file(s) clean" |
| `run-on-host --need linux -- go test -count=1 ./...` | WSL on the Windows laptop | 0, 46 packages ok |
| `run-on-host --need linux --race -- go test -race -shuffle=on -count=1 ./...` | the Linux machine, not WSL | 0, 46 packages ok |
| `run-heavy -- python3 -B tools/gate.py` | this Mac, its own clone | 0, "gate: 30 of 30 passed" (a first try ran nothing: the load stayed above 10 for 1500 s) |
| `make changelog-check docs-check markdownlint records-check links-check tables-check fixtures-check`; claims; recordlint; denyscan | this Mac | 0 problems; 50 of 50; no rule rose; 0 hits |

**Docs rows.**

* `CHANGELOG.md` `[Unreleased]`, the catalog's **Fixed** entry: fixed.
* `docs/architecture.md`, the listing paragraph: fixed.
* `List`'s and `sessionInfo`'s doc comments: fixed.
* README and the guides: nothing states a session's per-model facts; no edit.

Phase 3b exit: no blocker; FS1 to FS5 tested; every plant caught.

### 2026-12-04: Phase 3b addition, build pass 1 (FS6 to FS8, amendment 12)

**The ruling.** The owner ruled on 2026-12-04, quoted exactly: "Pass the session through to requests in a new row now". The option text: "Requests start enforcing efforts and image support; more build." Amendment 12 and rows FS6 to FS8 came before any code. The API-key path decides each case (effort: `openai.go:36` to `:45`, `wire/learn.go:280`; image: `wire/images.go:23`), so no case went back to the owner.

**What changed.**

* `internal/chatgpt`: `RequestSession` and `WithRequestSession`, an internal option, so no exported API is added.
* `catalog`: `configFor` reads the option. `CachedFacts` reads a session's request's listing with the request's token under D6's key, without asking the source.
* `providers/openai`: `facts` passes a ChatGPT or plan session with `WithRequestSession`, and an API key, as before, with `WithAPIKey`.
* Tests: the new `providers/openai/session_facts_0100_test.go`, and `TestCachedFacts_RequestSession_0100`.
* `CHANGELOG.md` `[Unreleased]`, **Changed**; `docs/architecture.md`; the package's doc comment.

**Red at the base.** `tools/redgreen.py --expect fail --rev 57850e7`: 2 of 2 fail as expected. Both kinds give `medium: sent medium, warnings []; want low, with a WarningEffortDegraded`, and the image test gives `Generate = <nil>; want ErrUnsupported`. `TestKeyRequest_Unchanged_0100` passes at the base; it is a guard. `TestCachedFacts_RequestSession_0100`'s subject, the option, is new.

**Review.** One delta `code-reviewer` pass returned PASS WITH NOTES: 0 Critical, 0 Important, 2 Minor. Each was fixed in its row:

* **Minor.** FS8's "never reaches it" half could not fail: the key's request went to a test server's base, not the plan listing's. The key's requests now go through a transport at the platform's base, and the leak plant is caught.
* **Minor.** `CachedFacts`' doc comment named only `WithAPIKey`. It now names the session's request.

The review's open question: no test drives FS6 through a `VendorCLISession`. Both the provider and `catalog` use the shared `chatgpt.IsSession` check, which accepts it, and the source keys it by its account. A dedicated test is left to the owner.

**Plants** (`tools/plant.py`, each run alone): 6 of 6 caught.

* FS6 and FS7: a session's request reads facts by a raw key.
* FS6:
  * `CachedFacts` ignores the request's session. This plant was first missed, because the source answered. The expired-source test now catches it.
  * The key is built without the session.
  * A plan session is left on the raw key.
* FS8:
  * the API key's facts lookup dropped;
  * a plan session's listing keyed as its token alone. Run against `TestKeyRequest_Unchanged_0100` alone, it fails with `a key with no facts: sent low`.

**Branch audit.** `facts` has two cases, a session and a key, and each has a test. `CachedFacts` has three cases: a request's session, a token source, and neither. The third is unchanged, and the existing 0041 tests cover it.

**Gates** (each exit taken before any filter, after the review's fixes; they cover all of Phase 3b):

| Gate | Host | Result |
| :--- | :--- | :--- |
| `run-heavy -- make pre-add-check FILES="<the nine changed Go files>"` | this Mac | 0: "9 file(s) clean" |
| `run-on-host --need linux -- go test -count=1 ./...` | WSL on the Windows laptop | 0, 46 packages ok |
| `run-on-host --need linux --race -- go test -race -shuffle=on -count=1 ./...` | the Linux machine, not WSL | 0, 46 packages ok |
| `run-heavy -- python3 -B tools/gate.py` | this Mac, its own clone | 0, "gate: 30 of 30 passed" |
| `make changelog-check docs-check markdownlint records-check links-check tables-check`; claims; recordlint; denyscan | this Mac | 0 problems; 50 of 50; no rule rose; 0 hits |

**Docs rows.**

* `CHANGELOG.md` `[Unreleased]`, **Changed**: added, for session sign-ins.
* `docs/architecture.md`, the `CachedFacts` paragraph: fixed.
* The doc comments on `CachedFacts` and the openai package's model facts: fixed.

Phase 3b addition exit: no blocker; FS6 to FS8 tested; every plant caught.

### 2026-12-06: Phase 6, release prep for v1.35.2 (RL1 to RL4)

Base `87d3f1b` (= `origin/main`), clean tree, latest tag `v1.35.1`, 11 commits since. Docs and records only; no Go file changes. Nothing is committed, tagged or pushed. Passes of this phase: 1.

**The owner's ruling, 2026-12-06,** lifting the hold of 2026-12-04 ("we will hold off on tagging and releasing the SDK for now. proceed.", above): "Lift it; I prepare, you tag (Recommended)". So the prep is made and staged by the agent; the owner commits, tags and pushes.

**Entry conditions (re-grounded).**

* RL4: both Phase 4 verdicts are recorded `verdict pass`, dated 2026-12-04 (LC2, ChatGPT session; LC1, plan session), in "The owner's live runs, 2026-12-04" above.
* Phases 1 to 5, and Phase 4b, are committed (`3de4246` to `87d3f1b`); CI and Docs are green on `87d3f1b`.
* Step 5.4 (OQ4, the Grok capture) is **not built**. As this PLAN (Phase 5, step 5.4) and 0100-MADR D5 provide, its rows ship in a later patch under this record. This PLAN stays `in-progress` until then.

**What changed.**

* **The date step (0094-MADR; R53).** `CHANGELOG.md`: `[Unreleased]`'s two **Changed** and **Fixed** sections are now `## [v1.35.2] - 2026-12-06` under a new empty `[Unreleased]`. The compare links are `v1.35.1...v1.35.2` and `v1.35.2...HEAD`. `[v1.35.1]` and its link are untouched.
* **The heading's date.** `scripts/check_changelog.py` holds a tagged section's date to `git log -1 --format=%cs <tag>`. The heading reads 2026-12-06, so the owner's commit must carry a 2026-12-06 committer date, and the tag must name it. A commit made on another day needs the heading changed to that day first.
* **Version strings.** `README.md:754`: "The current release is `v1.35.2`" (the PLAN's `README.md:746` is the line's old number). No other doc outside the records and the changelog names v1.35.1.
* **RL1.** `tools/apidiff.py v1.35.1` exit 0, nothing printed: no exported change, a patch.

**Gates** (each exit taken before any filter, on this Mac, on the final tree):

| Gate | Exit |
| :--- | :--- |
| `tools/apidiff.py v1.35.1` | 0, nothing printed |
| `make records-check` | 0: 211 records, 0 problems |
| `make disclosure-check` | 0: 0 hits in 2032 files |
| `run-heavy -- python3 -B tools/gate.py`, the full gate (`make all` only prints the help) | 0: "gate: 30 of 30 passed" |

**Not needed.** `tools/releasewindow.py`: `scripts/check_changelog.py` and its cases did not change. `docs/README.md`: no record is added and no status changes.

**The owner's steps after the commit.**

1. `git log -1 --format=%cs HEAD` prints `2026-12-06`. If not, the heading changes first.
2. `git tag -a v1.35.2 -m v1.35.2 HEAD`.
3. `git push origin main`, then `git push origin v1.35.2`. The tag's CI validates on three systems, and its `release` job publishes the Release.
4. Once that Release is published, `gh release delete v1.31.0 --repo maccavelli/go-llmprovider-sdk --yes`, without `--cleanup-tag` (R53, RL3).

**The checks after the tag** are those under "Rollout and Rollback". This PLAN is not set `complete` by this release.

### 2026-12-06: v1.35.2 tagged and post-tag checks

The owner committed, tagged and pushed. Tag `v1.35.2` names `71742d6ff840b0e37e9cfde0f0cc3fa337e4f95b` (= `origin/main`). Passes of this entry: 1. This PLAN stays `in-progress`: OQ4's rows remain (step 5.4).

| Check | Result | Exit |
| :--- | :--- | :--- |
| Tag CI, run 47726601229 (headBranch `v1.35.2`) | `completed`, `success`: `validate` on ubuntu-24.04, windows-2025 and macos-15 all `success`, and the `release` job `success`. The Docs run 47725680932 on `main` at the same commit is `success` | 0 |
| `gh release view v1.35.2` | published 2026-12-07T01:15:34Z, not a draft; `gh release list` marks it Latest (`isLatest` is not a `gh` field; the first query naming it exited 1 and was repeated without it) | 0 |
| `gh release list --limit 10` | seven Releases, `v1.35.2` to `v1.31.0` | 0 |
| `git ls-remote --tags origin v1.31.0` | still lists `refs/tags/v1.31.0` (`6127b41`) | 0 |
| Proxy: `go list -m github.com/maccavelli/go-llmprovider-sdk@v1.35.2` from an empty directory | resolves `v1.35.2` | 0 |
| `run-heavy -- python3 -B tools/consumer.py v1.35.2 --dependent <fresh gobble-cli clone at main>` | "consumer: every step passed" (17 packages linked; dependent `go get`, tidy, build, vet on three systems, test, lint, all rc 0); 604 s | 0 |
| `python3 -B tools/offline.py v1.35.2` | "offline: every step passed" (its planted case prints a caught FAIL by design) | 0 |
| `scripts/check_changelog.py --section v1.35.2 --repo maccavelli/go-llmprovider-sdk` on a clone checked out at the tag | no output | 0 |

**Owner's pending step — done 2026-12-18.** The owner said "delete that release"; the agent ran `gh release delete v1.31.0 --repo maccavelli/go-llmprovider-sdk --yes`, without `--cleanup-tag`. The Release is deleted; six remain (`v1.32.0` through `v1.35.2`); the `v1.31.0` tag stays at `6127b41`, and `gh release view v1.31.0` reports "release not found".

*(2026-12-18: R53 and RL3 are closed; the 2026-12-06 text above is kept as it was written that day.)*

### 2026-12-18: Phase 5, step 5.4 — the Grok capture, amendment 13, and the guard test

Base `ee0cbe4` (= `origin/main`), clean tree apart from the files named here. Passes of this entry: 1. The owner approved the agent running the probe for this one run ("no run the online test for me. approved", recorded in the MADR's owner rulings); it is otherwise the owner's to run.

**The capture.** `python3 -B tools/grokprobe.py --gobble-auth "${XDG_CONFIG_HOME:-$HOME/.config}/gobble/auth.json"` printed `tmp/grokprobe-0100/result.json: HTTP 402`, exit 0. xAI answered with the flat body `{"code":"personal-team-blocked:spending-limit","error":"You have run out of credits or need a Grok subscription. Add credits at https://grok.com/?_s=usage or upgrade at https://grok.com/supergrok."}`: no `Retry-After`, no `x-ratelimit-*` values (their names alone), no reset time in the body, and no stream. The quota is refused before the stream starts. The capture passed `tools/denyscan.py` (0 hits) and `scripts/check_fixtures.py` (0 problems) before any fixture was cut.

**What was built (step 5.4).**

* Fixture `llmprovider/providers/grok/testdata/quota-402-0100.json`: the captured body, redacted by the probe, checked by both scans.
* `TestGrok_QuotaCapture_0100` (`llmprovider/providers/grok/quota_0100_test.go`): the captured body served as the provider's reply; terminal `ErrQuotaExhausted`, `Code` `personal-team-blocked:spending-limit`, xAI's message intact, `Retryable()` false, `RetryAfter` zero and `ResetAt` zero.
* MADR amendment 13 decides the rows from the capture, with the owner's ruling ("proceed", quoted in the MADR's owner rulings): GQ2 is not observable (no stream exists at the pre-stream refusal; D1 stands, unobserved); GQ3's second case does not exist (xAI answers a spent subscription with 402, not 429; 429 stays retryable); GQ4's body field does not exist (xAI gives no reset time in any form; `ResetAt` stays zero). D8, the state table, OQ4, the owner-rulings table and the prose evidence list were updated to match.
* This is a guard, not a red-at-base row: v1.35.2 already classifies this reply as terminal quota (E38), so the test passes at the base. Its red is its plants, both caught (`tools/plant.py`, `tmp/plant-0100/spec.json`, exit 0):
  * the 402 row dropped (`status == http.StatusTeapot`): caught, `TestGrok_Quota402_0100` and `TestGrok_QuotaCapture_0100` both fail;
  * the flat string-`error` branch's message dropped: caught, the message assertion fails.

**Checks.** `go test ./llmprovider/providers/grok/ -run 'TestGrok_Quota' -count=1`: ok. `make pre-add-check FILES="llmprovider/providers/grok/quota_0100_test.go"`: 1 file clean (gofmt, golangci-lint, go vet, go test, govulncheck). `tools/claims.py` on this MADR: 50 of 50 pass. `tools/denyscan.py --changed`: 0 hits. `tools/recordlint.py --changed`: no rule rose. `make records-check`: 215 records, 0 problems. `make fixtures-check`: clean.

**Nothing committed.** The fixture, the test, the MADR amendment and this entry wait for the owner's commit word. The PLAN stays `in-progress`: the rows ship in the next patch under this record (D5), and that release is the owner's call, as v1.35.2 was. v1.35.2 stays as tagged; it shipped without these rows.

### 2026-12-27: step 5.4 shipped, the owner's gobble live check passed, PLAN complete

Step 5.4's rows (the Grok 402 capture fixture and `TestGrok_QuotaCapture_0100`, commits `1c08e3c` and `7ef5921`) shipped in `v1.36.0`; `git tag --contains 7ef5921` prints `v1.36.0`. That was the last open step, so nothing in this PLAN remains unbuilt. Passes of this entry: 1. A records-only edit; no code changed.

The owner's live check of 2026-12-27, run through gobble's `scripts/check_plan_session.py` (gobble-cli 0085-PLAN, Phase 3, steps 3.6 to 3.8) with a gobble binary built from `origin/main` at `e9777de`, which pins this module at `v1.35.2`, against the owner's ChatGPT plan with no API key set, exit 0:

| Check | Verdict | What it shows |
| :--- | :--- | :--- |
| Listing | `pass` | the plan session's own listing was live, with nine plan models and no failure record (this record's D2 to D4) |
| Quota | `pass` | a spent plan was a terminal quota: kind `quota`, limit `plan`, code `subscription_sharing_usage_limit_exceeded`, no retry (this record's D1) |
| Title | `not eligible` | the configured small model is not a plan model, so gobble's title path does not apply; not a fault of this module |

Together with the owner's own live checks LC1 and LC2 of 2026-12-04 (both `verdict pass`), both findings of issue #14 are confirmed against a real plan session. The Follow-ups below stay unbuilt and are not rows of this record. Status set to `complete` by `tools/records.py status`.

## Follow-ups

Not rows of this record; each waits for its own record or the owner:

* The backend limits read (`limits_reads.go`, 0089) decodes `context_window` strictly as an int and has no `max_context_window` fallback. One entry of another shape fails the whole read, and a max-only entry's limits window stays unknown while its facts state it.
* `chatgpt.PlanSlugs` (0043-MADR D5) reads neither `supported_in_api` nor `priority`, which plan entries carry.
* A session's facts now add facet words (vision, reasoning, context size) and display names to the search index of usable models, as other providers' facts do. No row states it.
