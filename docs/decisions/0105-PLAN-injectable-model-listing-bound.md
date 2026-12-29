---
status: complete
date: 2026-12-28
associated-madr: "0105-MADR-injectable-model-listing-bound.md"
---

<!-- markdownlint-disable MD013 MD024 -->

# Implement the Injectable Model-Listing Bound

Associated MADR: [0105-MADR-injectable-model-listing-bound.md](0105-MADR-injectable-model-listing-bound.md)

*(2026-12-27, first draft, records only. Nothing runs until the MADR's open rows LB-Q1 and LB-Q2 are ruled, the MADR is `accepted`, and the owner approves this PLAN.)*

*(2026-12-27, record pass 2, records only: the owner ruled LB-Q1 ("Release 0105 first as v1.37.0 (Recommended)"), LB-Q2 ("Second seam in auth") and four review cases. This PLAN gains Phase 1a, the session seam (MADR D4, LB29 to LB40), and the rows LB26 to LB28; the ordering with 0102 is decided; the release is `v1.37.0`. The MADR stays `proposed` while LB-Q3 is open, and nothing runs until it is ruled, the MADR is `accepted` and the owner approves this PLAN.)*

*(2026-12-27, record pass 3, records only: the owner ruled LB-Q3, "v1.37.0 includes 0102 P1 (Recommended)". `v1.37.0` carries this PLAN's work and 0102's Phase 1 as committed (`7e60a67`). The MADR is `accepted` (2026-12-27, decision-maker: the owner) with no open row, and gains LB43. This PLAN stays `proposed`: nothing runs until the owner approves it and says `proceed`.)*

## Goal

Add `catalog.WithListingContext`, a shared option whose function makes the context every model listing bound runs under, at every place a listing applies the bound today, with the 10 s default unchanged; *(2026-12-27)* add `(*auth.OAuthSession).UseRefreshAttemptContext`, whose function makes the context of each OAuth refresh attempt, with the 15 s default unchanged; release ~~it~~ both as a minor version, ~~(`v1.38.0` under LB-Q1's recommended option)~~ `v1.37.0` (LB-Q1); and hand the release to gobble-cli, whose `0095-PLAN-wall-clock-free-tests.md` P7 step 3 bumps its pin and converts `TestStartSignInRenewalOutlivesTheListing`.

## Scope

### In scope

* `llmprovider/internal/transport`: the option's value type, the default function and the 10 s constant (MADR D2), and their tests.
* `llmprovider/catalog`: `WithListingContext`, `configFor`'s read, the six sites of MADR C2, `store.detached`, the doc of `List`, `ListRaw`, `LookupModel`, `LookupLimits` and `CachedModel` where they say "10 s" or "bounded as a listing is", and the new tests (`listing_context_0105_test.go`).
* `llmprovider/providers/openai`: `New` reads the value; `listChatGPT` and `listPlan` use it in place of `chatGPTListingTimeout` (MADR C3), and `listing_context_0105_test.go`.
* `llmprovider/providers`: `listing_context_0105_test.go`, the every-provider test (LB9).
* `llmprovider/providers/grok`: `listing_context_0105_test.go`, LB14's provider half.
* *(2026-12-27, LB-Q2's ruling.)* `llmprovider/auth`: `UseRefreshAttemptContext` and its doc, the unexported interface-typed field in `tokenstore.go`, `refreshState`, `loadRotated` (`:1193`), `refreshOAuthSessionOnce` (`:861`) and the default function (MADR D4), and `refresh_attempt_context_0105_test.go`.
* Docs in Phase 3: `CHANGELOG.md` (`[Unreleased]`, **Added**), `docs/architecture.md` (the listing bound, and the refresh attempt's bound), `docs/guides/api-standards.md` (R17's list of shared options, by an amendment citing the MADR), `README.md` where it states the listing bound, `docs/README.md` (this pair's rows and statuses).
* This pair: execution record, deviations, statuses.

### Out of scope

* Every Go file of 0102's scope: `internal/probebound`, `llmprovider/providers/chatcompat`, `wizard` (MADR LB21, LB22).
* ~~`llmprovider/auth`, unless LB-Q2 is ruled option 2; then a PLAN amendment adds its phase before any code.~~ *(2026-12-27: LB-Q2 was ruled option 2; `auth` is in scope, Phase 1a.)* `authcontract` and every other bound in `auth` (MADR LB41).
* ~~LB-Q3's work, whichever option is ruled, until it is ruled: a revert of `7e60a67` (option 2) or a release branch (option 3) is the owner's commit or branch, written into this PLAN by an amendment first.~~ *(2026-12-27, LB-Q3 ruled option 1.)* No revert and no release branch; 0102's Phase 1 is released as committed, and no Go file of it is edited here (LB21). 0102's own amendment and re-approval are 0102's.
* gobble-cli: its pin bump, its test and its R40 amendment are gobble's P7 step 3 and its own record.
* The tag and the push: the owner's, each in its turn (Phase 4).

## Rules for every phase

* **Approval.** A phase starts only after the owner's word (`proceed`, `execute the plan` or `do phase N`), with the MADR `accepted`. A phase that finds a decided row wrong stops, records a dated deviation here and an amendment in the MADR, and waits for a ruling.
* **Red first, with plants.** Each new test is written before its code and seen to fail at the code that lacks it: `python3 -B tools/redgreen.py SPEC.json --expect fail` on a scratch clone, then `--expect pass` with the code. Each plant below is run with `python3 -B tools/plant.py SPEC.json` on a scratch clone, never in the tree, and its FAIL line is recorded in the execution record.
* **No wall clock decides a test (MADR LB20).** New tests wait on events only; no `time.After`, `time.Sleep`, `time.NewTimer` or bounded `select` decides one. A hang is reported by `go test -timeout`, which every command below passes explicitly. `synctest` holds only in-memory tests.
* **Hosts (the coordinator's ruling of 2026-12-20, "Full host runs before pushes", widened the same day).** A phase gates on one host. Light checks run on this macOS machine. Heavy runs go to the host `pick-host` chooses: `~/.agents/skills/available-dev-hosts/scripts/run-on-host --need any --no-wsl -- <command>`, or `--need linux --no-wsl --race` for a `-race` run. The repeat-race run of the new concurrency tests (LB13, and LB36 from 2026-12-27) runs on this macOS machine through `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- <command>`. Never WSL; one heavy run per host at a time. The three-host run (this macOS machine, the Linux machine, the Windows laptop) happens once, in Phase 4 before the push.
* **Checks before staging,** each exit status captured before any filter: `make pre-add-check FILES="..."` for Go files; `python3 -B tools/gate.py` through `run-on-host --need any --no-wsl --with-git --`; `make records-check markdownlint links-check disclosure-check`; `python3 -B tools/recordlint.py --changed`; `python3 -B tools/denyscan.py --changed`; `python3 -B tools/claims.py` on this pair; `python3 -B tools/apidiff.py v1.36.0` (LB19; first written with `<base tag>`).
* **Stage, then the owner commits** with `git commit --no-edit`. A phase's commit follows its checks. No tag and no push without the owner's word in that turn.
* **Stop conditions.** A cited fact of the MADR no longer holds at `HEAD`; an existing test must change to pass (LB1, LB30); `apidiff` lists anything but ~~the one addition~~ LB19's lines (LB19); a new test passes before its code; a plant is not caught; a file of 0102's scope or of another live stream's uncommitted set is in the way (LB21); a third build pass on one phase. On any, stop and record a dated deviation here.

## Ordering with 0102

0102-PLAN-configurable-local-server-discovery.md is `in-progress`: Phases 0 and 1 are committed (`7e60a67`), Phases 1b, 2 and 3 are pending, and its stop condition fails any `apidiff` addition other than its six (MADR C8). The Go files do not overlap (LB21). The shared files are `CHANGELOG.md`, `README.md`, `docs/architecture.md`, `docs/guides/api-standards.md` and `docs/README.md`.

| LB-Q1 ruling | When this PLAN's Phase 1 starts | `apidiff` base | Release |
| :--- | :--- | :--- | :--- |
| ~~1, after `v1.37.0` (Recommended)~~ | ~~after 0102's Phase 3 has tagged `v1.37.0` and its PLAN is `complete`~~ | ~~`v1.37.0`~~ | ~~`v1.38.0`~~ |
| ~~2, in `v1.37.0`~~ | ~~after the owner accepts 0102's amendment allowing the seventh addition; this PLAN's Phases 1 to 3 commit before 0102's Phase 3~~ | ~~`v1.36.0`~~ | ~~`v1.37.0`, 0102's Phase 3~~ |
| 3, first, as `v1.37.0` (ruled 2026-12-27) | now, after 0102's re-target to `v1.38.0` is accepted (its DE54 reversed) | `v1.36.0` | `v1.37.0`, this PLAN's Phase 4 |

~~The release steps below are written for ruling 1; under 2 or 3, Phase 0 restates them with the ruled version before any code. Under every ruling, Phase 3's documents are edited only after the last 0102 phase that edits the same file is committed, and never while 0102's uncommitted files are in the tree.~~

**Decided ordering (2026-12-27, the owner's LB-Q1 ruling; MADR LB-Q1 and LB21).** The owner ruled "Release 0105 first as v1.37.0 (Recommended)". 0102's DE54 is amended the same day: its release is `v1.38.0`, the version only. Of the two ways to order the streams, this PLAN takes the first:

* **Chosen: 0102's Phases 1b, 2 and 3 do not run while this record's code is in the tree unreleased.** This PLAN runs Phases 0, 1a, 1, 2, 3 and 4 in order. 0102 resumes only once `v1.37.0` is tagged and served by the proxy (Phase 4, step 7), starting with its own re-ground against `v1.37.0`.
* Not chosen: building this record on a clean `main` between 0102's phases. Four reasons:
  * 0102's stop condition fails on any `apidiff` addition other than its own, so this record's names, committed but unreleased, would stop 0102's next phase. Lifting that condition is a scope change to 0102, which the ruling does not make.
  * A `v1.37.0` cut while 0102's Phase 1b is committed would publish Phase 1b ahead of 0102's release.
  * The shared documents (`CHANGELOG.md`'s `[Unreleased]`, `docs/architecture.md`, `docs/guides/api-standards.md`, `README.md`, `docs/README.md`) would have two writers at once.
  * No agent is building 0102 now, so the pause costs nothing today.
* The release steps below are written for `v1.37.0`, compared with `v1.36.0`. Phase 3's documents are edited while no 0102 file is uncommitted in the tree.
* **LB-Q3 (decided 2026-12-27, option 1).** `main` already holds 0102's Phase 1 (MADR C9). The owner ruled "v1.37.0 includes 0102 P1 (Recommended)": `v1.37.0` carries it as committed. Phase 3 adds the changelog entry (LB43) and LB19's list gains its three lines (five additions in all). ~~Options 2 and 3 would have added an owner step before Phase 1a.~~ Not chosen. 0102's single release splits: its Phase 1 in `v1.37.0`, its Phases 1b to 3 in `v1.38.0` with `apidiff` base `v1.37.0` (0102's second amendment of 2026-12-27; the owner re-approves 0102's PLAN before it resumes).

## Implementation Steps

### Phase 0: re-ground (records only)

Exit criterion: no blocker; every cited line holds at `HEAD` or is restated by a dated amendment; LB-Q1 and LB-Q2 ruled and recorded as decided rows (done 2026-12-27); LB-Q3 ruled and recorded (done 2026-12-27); the MADR `accepted` (done 2026-12-27); this PLAN approved.

1. `git status --porcelain` and `git log --oneline -5`: record `HEAD`; list every uncommitted file and the stream it belongs to; none may be in this PLAN's scope, and no 0102 file may be uncommitted (the decided ordering).
2. `git tag --sort=-v:refname --list 'v1.3*'` and `git ls-remote --tags origin 'v1.3*'`: the latest tag is `v1.36.0`, and ~~the release version of the LB-Q1 ruling does not exist~~ `v1.37.0` does not exist, locally or on the remote (LB-Q1).
3. Re-read each file:line the MADR cites (C1 to ~~C8~~ C10, G1 to G5, D4, LB22, LB25, LB26 to LB41) at `HEAD`, and restate any that moved. `git log --oneline v1.36.0..HEAD`: what `main` carries past `v1.36.0` is still C9's (`7e60a67` and the records), and LB-Q3's ruling still fits it: `python3 -B tools/apidiff.py v1.36.0` on `HEAD` before any code prints exactly the three 0102 lines and nothing else.
4. `rg -n 'modelListingTimeout|chatGPTListingTimeout' llmprovider`: the sites are exactly C2's six and C3's two, and no new one has appeared. `rg -n 'oauthRefreshAttemptTimeout' llmprovider/auth`: one use in source (`:861`) and the tests that shorten it.
5. Read each provider's `New` and confirm the caller's options reach its listing (C4: `grok.go:258`, `openai.go:330`, and the other nine), so LB9 holds by construction; a provider that drops them is a deviation.
6. Probe, on a scratch copy outside the tree: one `synctest.Test` running `catalog.List` with a `Cache` made inside the bubble and an in-memory transport, recording the request's deadline. It must equal the bubble's start plus 10 s exactly (LB1's method). If the bubble cannot hold `List`, stop: LB1's test method is re-decided before any code.
7. Read 0102's PLAN status and phases, and record which shared document each pending 0102 phase edits (Ordering with 0102). Confirm 0102's MADR and PLAN carry the DE54 amendment of 2026-12-27 (`v1.38.0`).
8. Record the pass here; ~~ask the owner to rule LB-Q1 and LB-Q2 in one prompt if they are still open~~ *(2026-12-27: LB-Q1, LB-Q2 and LB-Q3 are ruled and recorded; no row is open. A row found open or new at this step goes to the owner in one prompt, and this PLAN is amended with its outcome before Phase 1a.)*
9. *(Added 2026-12-27.)* Probe, on a scratch copy outside the tree: one `synctest.Test` running `OAuthSession.Token` on an expired session with an in-memory transport, recording the refresh request's deadline; it must equal the bubble's start plus 15 s exactly (LB30's method). If the bubble cannot hold the refresh goroutine, stop: LB30's method is re-decided before any code.

### Test helpers (added 2026-12-27)

* **The event-ended bound, `eventBound` (the cancel ruling, "Row + helper type (Recommended)"; MADR LB5, LB6, LB28, LB34).** A test-side type of about 20 lines: a context derived from `parent` that the test ends at an event, and whose `Err` is then `context.DeadlineExceeded`, as an expired bound's is. It is needed because `context.WithCancelCause(parent)` with cause `context.DeadlineExceeded` still reports `Err` `context.Canceled` (only `context.Cause` carries the reason), and the listing reads `Err` (`transientListingFailure`, `discovery.go:459-463`), so such a context would take LB28's path, not LB5's.
  * Shape: `type eventBound struct { context.Context; done chan struct{}; once sync.Once; mu sync.Mutex; err error; stop func() bool }`, with `newEventBound(parent) (*eventBound, func())` returning the bound and its `end`. The embedded `parent` supplies `Value` and `Deadline`.
  * `Done` returns `done`; `Err` returns `err` under `mu`; `finish(err)` sets `err` once and closes `done`.
  * `end` calls `finish(context.DeadlineExceeded)`. `context.AfterFunc(parent, …)` calls `finish(parent.Err())`, so the caller's cancellation still ends it (MADR LB11).
  * The `CancelFunc` the test's `fn` returns stops the `AfterFunc`, calls `finish(context.Canceled)` and closes a channel the test reads as LB5's "the listing has ended" signal.
  * A standard-library child of a non-standard parent propagates its end through a goroutine; that is still an event, not a clock.
  * It lives test-side: one copy in `llmprovider/catalog/listing_context_0105_test.go` and one in `llmprovider/auth/refresh_attempt_context_0105_test.go`, identical. An internal package would add a coverage floor and an R2 row, which MADR D2 avoids. gobble writes its own under its 0095 amendment.
  * Its own test, `TestEventBound_0105`, in each package: after `end`, `Done` is closed and `Err` is `context.DeadlineExceeded`; after the parent is cancelled first, `Err` is `context.Canceled`; `Value` passes through. Plant: `Err` returns `context.Canceled` after `end`. `TestEventBound_0105`, LB5's test and LB28's `deadline` subtest fail.
* **The held transport (MADR state-table preamble).** It reports each request on a channel and answers when the test releases it. When the request's context ends first, it returns `req.Context().Err()`, as a real transport does. `net/http` does not check an already-done context before a custom `RoundTripper` runs, so without this LB32's and LB3's attempts would not fail.

### Phase 1a: the session seam, red first, with plants (LB29 to LB40; added 2026-12-27, LB-Q2's ruling)

Exit criterion: no blocker; every row of this phase tested; every plant of this phase caught; every existing `auth` test green unchanged (LB30), `TestOAuthSession_RefreshAttemptBounded` among them; `make contract-check` exit 0.

It runs before Phase 1 because LB6's catalog test uses the session seam.

1. Write `llmprovider/auth/refresh_attempt_context_0105_test.go` (the map below), with the `eventBound` helper and its test; see each fail on a scratch clone at `HEAD` (`redgreen.py --expect fail`). The in-memory tests (LB30, LB32, LB37) run in `synctest` bubbles; LB40's file-store subtest uses `t.TempDir()` outside a bubble.
2. `auth`: the unexported interface type and field (`tokenstore.go`, beside `now` and `onJoin`), the field holding a pointer to an unexported struct that wraps `fn`, never a func-typed value (MADR D4, LB40; 2026-12-27); `UseRefreshAttemptContext` beside `UseStore`, under `s.mu`, last call wins, nil changes nothing; `refreshState` copies it; `loadRotated` copies it at `:1193`; `refreshOAuthSessionOnce` calls the state's function at `:861`, with LB38's nil-context check (not retried) and nil-cancel skip; the default function is `context.WithTimeout(parent, oauthRefreshAttemptTimeout)`, the variable kept.
3. The doc comment: every bullet of MADR D4's contract.
4. `redgreen.py --expect pass`; the plants PL30 to PL40, PL40b and PL-EB; the checks before staging; the gates below with `./llmprovider/auth` as the phase's package. Stage; the owner commits.

### Phase 1: the option, the default and the catalog sites, red first, with plants (LB1 to LB8, LB11 to LB18, LB20, LB27, LB28)

Exit criterion: no blocker; every row of this phase tested; every plant of this phase caught; `apidiff` against `v1.36.0` lists ~~the one addition~~ this phase's addition and Phase 1a's, plus C9's three 0102 lines (LB-Q3: they stay in `v1.37.0`), five in all, and nothing else.

1. Write the tests in `llmprovider/catalog/listing_context_0105_test.go` and `llmprovider/internal/transport/listing_context_0105_test.go` (the map below), with the `eventBound` helper and its test; see each fail on a scratch clone at `HEAD` (`redgreen.py --expect fail`).
2. `internal/transport`: the value type, `DefaultListingContext(parent)` as `context.WithTimeout(parent, 10*time.Second)`, the unexported 10 s constant, and a reader that returns the default for an absent or nil function.
3. `catalog`: `WithListingContext` as `llmprovider.SharedOption("catalog.WithListingContext", …)`; `configFor` reads it (the last wins; a scoped one through `ResolveOptions`); `config.listingContext(parent)` wraps the call with LB14's nil-context check and LB15's nil-cancel skip.
4. Replace the six sites of C2 with `cfg.listingContext`: `discovery.go:278`, `:421`, `listing_cache.go:264`, `raw.go:85`, `lookup.go:97`, `limits.go:181`; `store.detached` passes `context.WithoutCancel(ctx)` to it and keeps the `AfterFunc` on the store's life (LB17, LB27). Remove `modelListingTimeout`.
5. Doc comments: `WithListingContext` (MADR D1, every bullet, the corrected call count, the per-request sentence for the OpenAI session, the `WithCache` rule and the cancel sentence among them), and every exported function whose doc states the 10 s bound.
6. `redgreen.py --expect pass`; the plants PL1 to PL8 (PL8b included) and PL11 to PL17, PL19, PL27a, PL27b, PL28, PL28b and PL-EB; the checks before staging; the gates below. Stage; the owner commits.

### Phase 2: the providers, red first, with plants (LB1's openai half, LB9, LB10, LB14's provider half, LB26)

Exit criterion: as Phase 1.

1. Write `llmprovider/providers/listing_context_0105_test.go` (LB9, every id of C4), `llmprovider/providers/openai/listing_context_0105_test.go` (LB10; LB1's session half in a bubble, request deadlines only, as narrowed on 2026-12-27; LB26) and `llmprovider/providers/grok/listing_context_0105_test.go` (LB14's static fallback); see each fail first.
2. openai: `New` reads the value; `listChatGPT` and `listPlan` call it in place of `chatGPTListingTimeout`, which is removed, once per request inside `wire.Reauth`'s `send`, the token reads left outside (LB26).
3. `redgreen.py --expect pass`; PL9, PL10, PL14b and PL26; the checks before staging; the gates below. Stage; the owner commits.

### Phase 3: docs and the changelog (LB19's docs)

Exit criterion: `make docs-check links-check markdownlint` exit 0; every place that stated the listing bound names the option; no known doc gap unreported.

1. `CHANGELOG.md`, under `[Unreleased]`, **Added**: `catalog.WithListingContext`, the shared option whose function makes the context every model listing bound runs under; without it the bound is 10 s as before; *(2026-12-27)* `auth.(*OAuthSession).UseRefreshAttemptContext`, whose function makes the context of each refresh attempt; without it the attempt is bounded at 15 s as before; a link to this pair's MADR, written relative to `CHANGELOG.md` (`docs/decisions/0105-MADR-injectable-model-listing-bound.md`). No existing exported name changes. ~~Under LB-Q3's option 1, a further **Added** entry for 0102's Phase 1~~ *(2026-12-27, LB-Q3 and LB43)* A further **Added** entry for 0102's Phase 1: `chatcompat.DiscoveryEndpointsFromEnv`, `chatcompat.WithDiscoveryEndpoints`, `wizard.Options.LocalServerEndpoints` and the `LLMPROVIDER_DISCOVERY_ENDPOINTS` variable, as 0102's MADR describes them; a sentence that servers a consumer cannot run are not yet marked and that `v1.38.0` adds the marking and `wizard.Options.LocalServerProviders`; a link to 0102's MADR, relative to `CHANGELOG.md`. No "experimental" wording (LB43). `docs/architecture.md` and `docs/guides/api-standards.md` already carry the lines `7e60a67` brought; Phase 3 changes none of them for 0102.
2. `docs/guides/api-standards.md`: R17's list of shared options gains `catalog.WithListingContext`, by a dated amendment citing the MADR. The session method is not a shared option and is not listed there.
3. `docs/architecture.md` and `README.md`: where they state the 10 s listing bound, name the option; where `docs/architecture.md` describes the OAuth session's refresh, name the method.
4. The checks before staging (`tools/gate.py --markdown` if the phase holds only Markdown). Stage; the owner commits.

### Phase 4: release (the owner's tag, after macOS CI)

Exit criterion: the tag exists, CI and the release job ran green for it, the proxy serves it, and the coordinator has the hand-off for gobble.

1. **Before the push, once, on three hosts:** `go test -shuffle=on -timeout 60m ./...` and `go -C authcontract test -shuffle=on ./...` on this macOS machine (`run-heavy`), the Linux machine (`run-on-host --need linux --no-wsl`) and the Windows laptop (`run-on-host --need windows`); `go test -race -timeout 60m ./...` on the Linux machine (`--race`); `env GOMAXPROCS=2 go test -race -count=50 -timeout 60m -run '_0105$' ./llmprovider/auth ./llmprovider/catalog ./llmprovider/providers/openai` on the Linux machine (`auth` added 2026-12-27), a lower count only if it cannot finish inside its cap, recorded with the reason; `python3 -B tools/gate.py` on this macOS machine and on the Windows laptop. Every exit is recorded below.
2. `make api-check` and ~~`python3 -B tools/apidiff.py v1.37.0`: one addition, `catalog.WithListingContext`~~ *(2026-12-27, LB-Q1)* `python3 -B tools/apidiff.py v1.36.0`: MADR LB19's lines exactly, line for line: `catalog.WithListingContext` and `auth.(*OAuthSession).UseRefreshAttemptContext` added, plus 0102's `chatcompat.DiscoveryEndpointsFromEnv`, `chatcompat.WithDiscoveryEndpoints` and `wizard.Options.LocalServerEndpoints` (LB-Q3): five "added" lines, no incompatible change, nothing else.
3. `CHANGELOG.md`: `[Unreleased]` becomes ~~`## [v1.38.0] - <date>`, the compare links `v1.37.0...v1.38.0` and `v1.38.0...HEAD`; `README.md`'s status line reads `v1.38.0`~~ `## [v1.37.0] - <date>`, the compare links `v1.36.0...v1.37.0` and `v1.37.0...HEAD`; `README.md`'s status line reads `v1.37.0`. `<date>` is the committer date of the commit the tag will name, read after the commit with `git log -1 --format=%cs` and the section corrected before any tag if they differ (R53; 0102-MADR C52). `make changelog-check` exits 0. Stage; the owner commits.
4. The disclosure guard over the outgoing commits; the owner pushes `main` in the turn he says so.
5. CI on the pushed commit: every job green, the macOS jobs included. A macOS job with no runner is retried, never waved through; no tag is asked for until the macOS jobs have run and passed.
6. **The owner tags ~~`v1.38.0`~~ `v1.37.0`** on that commit and pushes the tag, in the same turn as the ask. CI runs in full on the tag; the `release` job makes the GitHub Release from the section.
7. `go list -m -json github.com/maccavelli/go-llmprovider-sdk@v1.37.0` (exit 0, the version and its time) through the proxy. From here 0102 may resume (the decided ordering), once its second amendment of 2026-12-27 is re-approved by the owner (0102's Phases 1b to 3 target `v1.38.0`, `apidiff` base `v1.37.0`); the coordinator is told.
8. This PLAN `complete`, the MADR's Confirmation mapped to the runs above; staged; the owner commits.
9. Hand-off to the coordinator, for gobble's `0095-PLAN-wall-clock-free-tests.md` P7 step 3:
   * the release, `v1.37.0`, and both contracts (MADR D1, D4);
   * the event pattern of LB5 and LB6, with MADR G5's note on gobble's R40 wording and this PLAN's `eventBound` shape, which gobble copies;
   * LB-Q2's ruling: the session seam, which gobble's test sets on `sess` before `checkListing`, returning `context.WithCancel(parent)` so the 15 s attempt bound cannot decide the test;
   * *(2026-12-27, the owner's "Amend 0095 now (Recommended)")* gobble's 0095 is being amended to add a test-only option hook in gobble's `listWith` (gobble `llm/provider/list.go:149`), through which the test passes `catalog.WithListingContext`, and the same hook, or one beside it, must reach the session before `checkListing` (gobble `signinrun.go:197-208`). This hand-off names that hook as the consumer of both seams;
   * the filename that replaces gobble's R40 placeholder;
   * that the bump also brings `v1.36.0` into gobble, and 0102's Phase 1 (LB-Q3: its three names and the `LLMPROVIDER_DISCOVERY_ENDPOINTS` variable).

### Phase gates (Phases 1a, 1 and 2)

| Gate | Command | Where |
| :--- | :--- | :--- |
| pre-add | `make pre-add-check FILES="<the phase's Go files>"` | this macOS machine |
| package tests | `go test -count=1 -timeout 15m ./llmprovider/internal/transport ./llmprovider/catalog` (Phase 1a: `./llmprovider/auth`; Phase 2: `./llmprovider/providers/...`) | this macOS machine (single packages) |
| contract (Phase 1a) | `make contract-check` | this macOS machine |
| race | `run-on-host --need linux --no-wsl --race -- go test -race -count=1 -timeout 30m <the phase's packages>` | the host `pick-host` chooses |
| repeat-race | `run-heavy -- env GOMAXPROCS=2 go test -race -count=50 -timeout 60m -run '_0105$' <the phase's packages>` | this macOS machine |
| gate | `run-on-host --need any --no-wsl --with-git -- python3 -B tools/gate.py` | the host `pick-host` chooses |
| plants | `run-heavy -- python3 -B tools/plant.py <spec>`, with `-timeout 120s` for the plants that end in a hang | this macOS machine (scratch clone) |
| API | `python3 -B tools/apidiff.py v1.36.0` (first written with `<base tag>`) | this macOS machine |

## Verification

### Row-to-test map

| Row | Test | Package | Phase |
| :--- | :--- | :--- | :--- |
| LB0 | LB1 to LB19 | - | 1 to 4 |
| LB1 | `TestListingContext_DefaultIsTenSeconds_0105`; `TestDefaultListingContext_0105` (the default function, in a bubble) | catalog; internal/transport | 1 |
| LB1 | `TestListingContext_DefaultIsTenSeconds_0105` (request deadlines only, narrowed 2026-12-27) | providers/openai | 2 |
| LB2 | `TestListingContext_NilIsTheDefault_0105` | catalog | 1 |
| LB3 | `TestListingContext_AlreadyOver_0105` | catalog | 1 |
| LB4, LB18 | `TestListingContext_LongBoundWaitsForTheEvent_0105` (subtests `hour`, `no_deadline`, and from 2026-12-27 `no_deadline_process_store`) | catalog | 1 |
| LB5 | `TestListingContext_EndsOnTheTestsEvent_0105` (with `eventBound`) | catalog | 1 |
| LB6 | `TestListingContext_RenewalOutlivesTheListing_0105` (subtests `rotated`, `refused`; with `eventBound` and the session seam, so after Phase 1a) | catalog | 1 |
| LB7 | `TestListingContext_UsedAtEverySite_0105` | catalog | 1 |
| LB8 | `TestListingContext_OwnBoundFirst_0105` (subtests `list`, and from 2026-12-27 `cached_model_chain`, `lookup_model_chain`, `lookup_limits_chain`) | catalog | 1 |
| LB9 | `TestListingContext_EveryProvider_0105` | providers | 2 |
| LB10 | `TestListingContext_SessionListings_0105` | providers/openai | 2 |
| LB11 | `TestListingContext_ParentCancelEnds_0105` | catalog | 1 |
| LB12 | `TestListingContext_JoinerBoundsOnlyItsWait_0105` | catalog | 1 |
| LB13 | `TestListingContext_ConcurrentCalls_0105` | catalog | 1 |
| LB14 | `TestListingContext_NilContext_0105`; *(2026-12-28)* the session half, `TestListingContext_SessionListings_0105` subtests `chatgpt/nil_context` and `plan/nil_context` | catalog (1); providers/grok (2); providers/openai (2) | 1, 2 |
| LB15 | `TestListingContext_NilCancel_0105`; *(2026-12-28)* the session half, `TestListingContext_SessionListings_0105` subtests `chatgpt/nil_cancel` and `plan/nil_cancel` | catalog (1); providers/openai (2) | 1, 2 |
| LB16 | `TestListingContext_LastWinsAndScoped_0105` | catalog | 1 |
| LB17 | `TestListingContext_CacheCloseEndsTheFetch_0105` | catalog | 1 |
| LB19 | `make api-check`; `tools/apidiff.py`; `make docs-check` | - | 1 to 4 |
| LB20 | `rg -n 'time\.After\|time\.Sleep\|NewTimer' -g '*_0105_test.go'` finds nothing | - | 1a, 1, 2 |
| LB21 | Phase 0 step 1 and each phase's `git status` check | - | 0 to 3 |
| LB26 | `TestListingContext_SessionPerRequest_0105` (subtests `chatgpt`, `plan`) | providers/openai | 2 |
| LB27 | `TestListingContext_DetachedFetchEnds_0105` (subtests `caller_cancel`, `joiner`, `fn_context_ends`, `cache_close`); `TestListingContext_DocRule_0105` | catalog | 1 |
| LB28 | `TestListingContext_CancelEndedBound_0105` (subtests ~~`canceled`~~ `own_bound_canceled`, `request_bound_canceled`, `deadline`; each cancels exactly one named call, never both; split by site 2026-12-27) | catalog | 1 |
| LB29 | LB30 to LB40 | auth | 1a |
| LB30 | `TestRefreshAttemptContext_DefaultIsFifteenSeconds_0105`; `TestOAuthSession_RefreshAttemptBounded` unchanged | auth | 1a |
| LB31 | `TestRefreshAttemptContext_NilChangesNothing_0105` | auth | 1a |
| LB32 | `TestRefreshAttemptContext_AlreadyDone_0105` (subtests `deadline`, `canceled`, `held_token`) | auth | 1a |
| LB33 | `TestRefreshAttemptContext_NoDeadline_0105` | auth | 1a |
| LB34 | `TestRefreshAttemptContext_EventEnded_0105` (subtests `deadline`, `canceled`) | auth | 1a |
| LB35 | `TestRefreshAttemptContext_WaitToken_0105` (subtests `caller_ends`, `attempt_ends`) | auth | 1a |
| LB36 | `TestRefreshAttemptContext_Concurrent_0105`, repeated `GOMAXPROCS=2 go test -race -count=50` | auth | 1a |
| LB37 | `TestRefreshAttemptContext_PerAttempt_0105` | auth | 1a |
| LB38 | `TestRefreshAttemptContext_NilContext_0105`; `TestRefreshAttemptContext_NilCancel_0105` | auth | 1a |
| LB39 | `TestRefreshAttemptContext_StoreReload_0105` (subtests `sibling_rotation`, `after_auth_failure`) | auth | 1a |
| LB40 | `TestRefreshAttemptContext_MemoryOnly_0105` (file-store subtest asserts no seam marker, not a deadline, 2026-12-27); `TestRefreshAttemptContext_Comparable_0105` (added 2026-12-27: `==` with the seam set on both sessions and on one, no panic) | auth | 1a |
| helper | `TestEventBound_0105` | catalog; auth | 1, 1a |
| LB-Q1 | Phase 0 steps 1, 2 and 7; Phase 4 steps 6 and 7 | - | 0, 4 |
| LB-Q3 | `python3 -B tools/apidiff.py v1.36.0` prints the five lines of LB19; the changelog section names 0102's Phase 1 | - | 1, 3, 4 |
| LB43 | `make changelog-check`; a review check of the `[v1.37.0]` section for the three names, the variable, `v1.38.0` and no "experimental" | - | 3, 4 |

### Plants

Each runs on a scratch clone through `tools/plant.py`; "hang" plants pass `-timeout 120s`, so `go test` names the hung test.

| Plant | Row | Breach planted | Caught by |
| :--- | :--- | :--- | :--- |
| PL1 | LB1 | the default 11 s | both `DefaultIsTenSeconds` tests, exact values |
| PL2 | LB2 | a nil function refused with `ErrInvalidRequest` | `NilIsTheDefault` |
| PL3 | LB3 | a site checks `parent.Err()` in place of the bound's | `AlreadyOver` |
| PL4 | LB4, LB18 | a site keeps the 10 s default when the option is given | `LongBoundWaitsForTheEvent`, the marker check |
| PL5 | LB5 | the `CancelFunc` not called on return | `EndsOnTheTestsEvent`, its non-blocking check |
| PL6 | LB6 | `renewRefused` waits under `parent` | `RenewalOutlivesTheListing` hangs; `-timeout` names it |
| PL7a to PL7f | LB7 | each of the six sites keeps `context.WithTimeout`, one plant per site | `UsedAtEverySite`, naming the entry point |
| PL8 | LB8 | the fetch's call made first | `OwnBoundFirst` |
| PL8b | LB8 | `fetchListingModel` given the caller's context in place of the detached one (added 2026-12-27) | `OwnBoundFirst/cached_model_chain` |
| PL9 | LB9 | one provider drops the caller's options from its listing | `EveryProvider`, naming the id |
| PL10 | LB10 | `listPlan` keeps `chatGPTListingTimeout` | `SessionListings`, plan subtest |
| PL11 | LB11 | the site passes `context.WithoutCancel(parent)` to the function | `ParentCancelEnds` hangs; `-timeout` names it |
| PL12 | LB12 | the fetch made from the joiner's function | `JoinerBoundsOnlyItsWait` |
| PL13 | LB13 | an unsynchronised counter in the wrapper | `ConcurrentCalls` under `-race` |
| PL14 | LB14 | no nil-context check | `NilContext` (catalog) panics and fails |
| PL14b | LB14 | grok's `ListModels` returns the listing's error in place of its static list | `NilContext` (grok) |
| PL14c | LB14 | the session listing has no nil-context check (added 2026-12-28) | `SessionListings/*/nil_context` |
| PL15 | LB15 | the nil `CancelFunc` called | `NilCancel` panics and fails |
| PL15b | LB15 | the session listing calls a nil `CancelFunc` (added 2026-12-28) | `SessionListings/*/nil_cancel` panics and fails |
| PL16 | LB16 | the first option wins | `LastWinsAndScoped` |
| PL17 | LB17 | `detached` drops the store-life `AfterFunc` under the option | `CacheCloseEndsTheFetch` hangs; `-timeout` names it |
| PL18 | LB19 | a ~~second~~ further exported name | `apidiff` lists ~~two additions~~ one line more than LB19's list; the check fails |
| PL18b | LB19, LB40 | the session's function in a func-typed field (added 2026-12-27) | `apidiff` reports an incompatible change; LB40's comparability check fails to build |
| PL19 | LB20 | a `time.After(2*time.Second)` in one new test | LB20's `rg` lists it |
| PL26 | LB26 | `ListModels` wraps the whole `wire.Reauth` in one bound | `SessionPerRequest`: one call, and the token reads carry the marker |
| PL26b | LB26 | PL26 on the plan session's branch (added 2026-12-28; PL26 is planted on the ChatGPT branch) | `SessionPerRequest/plan` |
| PL27a | LB27 | `detached` passes `parent` in place of `context.WithoutCancel(parent)` | `DetachedFetchEnds/caller_cancel`, its non-blocking check |
| PL27b | LB27 | the `WithCache` sentence removed from `WithListingContext`'s doc | `DocRule` |
| PL28 | LB28 | the site reports any end of the bound as `context.DeadlineExceeded` | `CancelEndedBound/canceled` serves the last good listing |
| PL28b | LB28 | the request-carried site (`discovery.go:421`) checks its bound with a bare `ctx.Err()` before the transport (added 2026-12-27) | `CancelEndedBound/request_bound_canceled` serves the static catalog |
| PL-EB | helper | `eventBound.Err` returns `context.Canceled` after `end` | `TestEventBound_0105`, `EndsOnTheTestsEvent`, `CancelEndedBound/deadline` |
| PL30 | LB30 | the session default 16 s | `DefaultIsFifteenSeconds`, exact values |
| PL31 | LB31 | nil restores the default | `NilChangesNothing`, the marker missing |
| PL32 | LB32 | the attempt checks `parent.Err()` in place of its own context's | `AlreadyDone`: the refresh succeeds |
| PL33 | LB33 | the 15 s default applied beneath `fn`'s context | `NoDeadline`: the request has a deadline |
| PL34 | LB34 | any end of the attempt's context reported as `context.DeadlineExceeded` | `EventEnded/canceled` |
| PL35 | LB35 | `complete` given the caller's context in place of `context.WithoutCancel` | `WaitToken/caller_ends` |
| PL36 | LB36 | `refreshState` does not copy the field; the attempt reads it without `s.mu` | ~~`Concurrent` under `-race`~~ `Concurrent`'s retried-attempt assertion (`third#1`, want `second#2`); corrected 2026-12-27 from the Phase 1a review, as MADR LB36 |
| PL37 | LB37 | one `fn` call wraps `reloadOrRefresh` | `PerAttempt`: one call; the lock's context carries the marker |
| PL38a | LB38 | no nil-context check | `NilContext` panics and fails |
| PL38b | LB38 | the nil `CancelFunc` called | `NilCancel` panics and fails |
| PL39 | LB39 | `loadRotated` does not copy the function | `StoreReload`, the marker missing |
| PL40 | LB40 | `adopt` clears the function | `MemoryOnly`: the second refresh lacks the marker |
| PL40b | LB40 | the field holds a named func type behind the interface, which compiles and panics at `==` (added 2026-12-27) | `Comparable`: the recovered panic fails the test |
| PL43 | LB-Q3, LB43 | the 0102 entry written with the word "experimental", or without the `v1.38.0` follow-up sentence; or the entry left out (added 2026-12-27) | the review check of the section lists the line, or `apidiff`'s three 0102 lines have no entry |

### Acceptance

* Every row above tested, every plant caught, `apidiff` ~~one addition~~ LB19's lines, ~~the three-host run green~~ *(2026-12-28, Phase 4 deviation, owner's "Ship now + Windows tooling record (Recommended)": the Linux and macOS runs green; on the Windows laptop `go test`, `authcontract` and `catalog -race -cover` green, `tools/gate.py` 23 of 30 with every failure a Windows-only tooling defect that also fails at `v1.36.0`)*, CI green on the commit and on the tag, the proxy serves the release.
* The MADR's Confirmation section mapped to the runs in the execution record.

## Rollout and Rollback

* **Rollout.** Additive: no caller changes until it passes the option. gobble adopts it in its own P7 step 3, after Phase 4's proxy check.
* **Before the push.** A phase found wrong after its commit is reverted by a new commit the owner makes; the agent names the commits and never runs a destructive command unasked.
* **After the push, before the tag.** A revert commit; the release waits.
* **After the tag.** No tag is deleted or moved. A defect is fixed in a patch release (~~`v1.38.1`~~ `v1.37.1`, 2026-12-27) under an amendment here, or the section is marked `[YANKED]` through `scripts/check_changelog.py`'s `ACCEPTED`, with `gh release edit` an owner step (R53). gobble does not bump until the fixed version is served; until then it keeps its pin and its test as they are.

## Execution record

~~Not started. Phase 0 runs after the owner's approval.~~ *(2026-12-27: approved; Phase 0, pass 1 is recorded at the end of this section. ~~Phases 1a to 4 are not started.~~ Phase 1a, pass 1 follows it; ~~Phases 1 to 4 are not started~~ Phase 1, pass 1 follows that (2026-12-27); ~~Phases 2 to 4 are not started~~ Phase 2, pass 1 follows that (2026-12-28); ~~Phases 3 and 4 are not started~~ Phase 3, pass 1 follows that (2026-12-28); Phase 4 is not started.)*

### Owner approval (2026-12-27)

The owner, verbatim: "Approve both, build 0105 (Recommended)". It approves this PLAN and re-approves 0102's PLAN for its Phases 1b to 3 after `v1.37.0` (0102's second amendment). The PLAN is `in-progress`. The approval is for Phase 0 now; each later phase starts on the coordinator's brief naming it.

### Record pass 2 (2026-12-27), records only

The owner's rulings of 2026-12-27, relayed by the coordinator, are recorded in the MADR ("The owner's rulings of 2026-12-27, quoted") and here:

* LB-Q1: the release is `v1.37.0`, and the ordering is decided ("Ordering with 0102").
* LB-Q2: Phase 1a and its plants.
* The OpenAI session: LB26, in Phase 2.
* The detached fetches: LB27, and LB8's and LB18's subtests.
* The cancel ruling: LB28 and the `eventBound` helper.
* gobble's amendment: Phase 4, step 9.

0102's MADR and PLAN carry the DE54 amendment of 2026-12-27 (`v1.38.0`, the version only).

Re-grounding LB-Q1 at `a38424c` found MADR C9: `main` holds 0102's Phase 1, pushed and unreleased. That is LB-Q3, `open`, so the MADR stays `proposed`. No source, test, tag or release was made, and nothing was staged.

### Record pass 3 (2026-12-27), records only

The owner ruled LB-Q3 on 2026-12-27: "v1.37.0 includes 0102 P1 (Recommended)". Recorded in the MADR as row LB-Q3 (decided) and the new row LB43 (the changelog wording: facts, no experimental label, a sentence that `v1.38.0` adds the marking). Changed here: the Scope's out-of-scope bullet, the ordering's LB-Q3 bullet, Phase 0's exit criterion and steps 3 and 8, Phase 1's exit criterion, Phase 3 step 1, Phase 4 steps 2, 7 and 9, the row-to-test map, and plant PL43. The release gains five `apidiff` lines against `v1.36.0` and a changelog entry for 0102's Phase 1.

The MADR is `accepted` (2026-12-27, decision-maker: the owner), with no open row. **This PLAN stays `proposed`: the owner approves it, and says `proceed` or `do phase N`, before any phase runs.** 0102's MADR and PLAN carry the matching second amendment (DE30 split at `v1.37.0`); **0102 needs the owner's re-approval** before its Phases 1b to 3 resume. No source, test, tag or release was made, and nothing was staged.

### Record pass 4 (2026-12-27), records only

The owner ruled the delta review's three cases on 2026-12-27:

* "Split the row by site (Recommended)": MADR LB28 splits (own bound gives the static catalog; a request-carried bound gives `ListStale`); D1's cancel sentence is corrected; subtests `own_bound_canceled`, `request_bound_canceled` and `deadline` each cancel one named call, never both; plant PL28b.
* "Pointer to wrapper struct (Recommended)": MADR D4 and LB40 require a pointer to an unexported wrapper struct, never a func-typed value behind the interface; new test `TestRefreshAttemptContext_Comparable_0105`; plant PL40b (Phase 1a step 2 updated).
* "Assert no marker (Recommended)": LB40's file-store subtest asserts no seam marker; the 15 s value stays in LB30's bubble test.

README rows unchanged (titles and statuses hold). The MADR stays `accepted`; this PLAN stays `proposed`. No source, test, tag or release was made, and nothing was staged.

### Phase 0, pass 1 (2026-12-27)

Records only; read-only checks, and probes on a scratch copy outside the tree. Go toolchain `go1.27.5`. Verdict: no blocker; every premise held; no citation moved.

1. **Tree.** `HEAD` is `84e07a6`; `git status --porcelain` was empty at the start (no uncommitted file, none of 0102's). This pass changes the two PLANs and `docs/README.md` only.
2. **Tags.** Latest is `v1.36.0`; `v1.37.0` does not exist locally (`git tag --list 'v1.3*'`) or on the remote (`git ls-remote --tags origin 'v1.3*'`).
3. **Citations re-read at `HEAD`; all hold, none moved.** `catalog/discovery.go`: `:117-119` (the constant), `:200-202` (the "10 s" doc), `:278`, `:286` and `:296` (`listOnce`), `:317` (token read), `:327-343` with `:338` (the renewal's `Token`), `:362-366`, `:421`, `:429-435` with `:434` (the bare `ctx.Err()`), `:459-463` (`transientListingFailure`), `:1288` (5 s). `listing_cache.go`: `:253`, `:264`, `:277`, `:286`, `:304`. `raw.go:85`, `lookup.go:97` (`:109`, `:147`, `:200`, `:212`), `limits.go:181` (`:240`), `cache.go:131-138` (`:132`, `:133`), `cache.go:214`. `providers/openai/chatgpt_listing.go:18`, `:29`, `:48`; `openai.go:678`, `:679`, `:688`, `:689`, `:693`, `:330`; `grok.go:258`. `internal/wire/reauth.go:29`, `:47`, `:52`. `auth/oauth_session.go:56`, `:229`, `:234-239`, `:304`, `:709` (`refreshState`), `:861`, `:1122`, `:1136`, `:1193`; `auth/tokenstore.go:101-107`. `wizard/configure.go:1185`, `:1188`, `:1194`. `internal/probebound/probebound.go:46`; `grok/listing_test.go:149`, `:166`; `auth/oauth_refresh_test.go:321-324`. `modelListingTimeout`, `chatGPTListingTimeout` and `oauthRefreshAttemptTimeout` have exactly the uses of C2, C3 and C6 (`rg -n` over `llmprovider`): six `modelListingTimeout` sites plus the constant, two `chatGPTListingTimeout` sites, one `oauthRefreshAttemptTimeout` use in source (`:861`), the rest tests that shorten it.
4. **Providers (C4).** Every provider's `catalog.List` call and the line where `New` keeps the caller's options (`p.listing = append(…opts…)`) are at C4's lines: gemini `:439`/`:217`, openai `:693`/`:330`, claude `:606`/`:309`, grok `:507`/`:258`, opencode `:1026`/`:363`, huggingface `:395`/`:208`, kilo `:522`/`:289`, together `:397`/`:206`, ollama `:400`/`:206`, chatcompat `:532`, `:572` with `listing` built at `:265`. LB9 holds by construction.
5. **API premises, probed** (scratch copy `scratch-p0`, files `probe_p0_test.go`, `probe2_p0_test.go`, outside the tree; output in the coordinator's scratchpad, `probe-p0.log`):
   * `context.WithCancelCause(parent)` cancelled with `context.DeadlineExceeded`: `Err` is `context canceled`, `Cause` is `context deadline exceeded`. This is why the `eventBound` helper is needed. Held.
   * A custom context whose `Err` returns `context.DeadlineExceeded` after its own `Done` closes: a `context.WithTimeout` or `context.WithCancel` child of it reports `Err` `context deadline exceeded` (the child mirrors the parent's `Err`), so a standard child of `eventBound` carries the expired-bound outcome. `context.AfterFunc` on it fires and reads the same `Err`. `context.WithoutCancel` of it has a nil `Done` and a nil `Err`. Held (the `eventBound` shape, LB11, LB27).
   * A custom `http.RoundTripper` behind `http.Client.Do` is called with an already-cancelled request context (calls 1, `err` nil, response returned). This is the premise for the held transport's own `req.Context().Err()` check. Held.
   * `synctest` (Phase 0 step 6): `catalog.List` for Together, with a `Cache` made inside the bubble, a static token and an in-memory transport, sent one request whose deadline was the bubble's start plus **exactly 10 s** (`deadlines=[10s]`). The bubble holds `List`, including its detached fetch goroutine. Held.
   * `synctest` (Phase 0 step 9): `OAuthSession.Token` on an expired session, an in-memory transport answering a refresh, returned the refreshed token with one request whose deadline was the bubble's start plus **exactly 15 s** (`deadlines=[15s]`). The bubble holds the refresh goroutine. Held.
   * apidiff's comparability rule (`apidiff` from the module cache, `-w` export data on a three-package scratch module): a struct that gains an unexported interface-typed field holding a pointer to an unexported wrapper struct compares as no change (empty output, exit 0); a struct that gains an unexported func-typed field prints `Incompatible changes: - S: old is comparable, new is not`. So PL18b's plant (a func-typed field) is caught by `apidiff`; PL40b's (a func-typed value behind the interface) is not visible to it and is caught only by `TestRefreshAttemptContext_Comparable_0105`, as the row says. Held. The tool is `tools/apidiff.py`'s wrapper, which pins its own version; the probe used the installed `apidiff` binary, not that pin, so the rule is shown for the installed version only.
6. **`apidiff` at `HEAD`.** `python3 -B tools/apidiff.py v1.36.0` exited 0 and printed exactly the three 0102 lines (`chatcompat.DiscoveryEndpointsFromEnv`, `chatcompat.WithDiscoveryEndpoints`, `wizard.Options.LocalServerEndpoints`, all "added") and nothing else; `git log --oneline v1.36.0..HEAD` is `7e60a67` and the records only.
7. **The tests of the row-to-test map do not exist.** `rg -l '_0105'` over the repository finds only the two 0105 records; `llmprovider/catalog` and `llmprovider/auth` hold no `*0105*` file; no `listing_context_0105_test.go` or `refresh_attempt_context_0105_test.go` exists in any package.
8. **0102.** Its PLAN is `in-progress` with Phases 0 and 1 committed; the "Re-target to v1.38.0" and "Second amendment: DE30 split at v1.37.0" entries are in its execution record. Its pending phases (1b, 2, 3) edit `CHANGELOG.md`, `README.md`, `docs/architecture.md`, `docs/guides/api-standards.md` and `docs/README.md`, the shared documents; none runs before `v1.37.0` is served (the decided ordering). The owner's approval above re-approves it; a dated note is in its PLAN.
9. **Rows.** No row is open (LB-Q1, LB-Q2, LB-Q3 decided); the MADR is `accepted`. This PLAN is `in-progress`; `docs/README.md`'s row for it is updated.

Checks: see the handoff of this pass; exit codes are recorded there. No source or test file of the tree was touched, nothing was staged, and no tag or release was made. Phase 1a is next, on the coordinator's brief.

### Phase 1a, pass 1 (2026-12-27)

The coordinator's brief named Phase 1a under the owner's approval above ("Approve both, build 0105 (Recommended)"). `HEAD` was `d07277b` and `git status --porcelain` was empty at the start. Go toolchain `go1.27.5`. Verdict: no blocker; every row of the phase (LB30 to LB40) tested; every plant caught; every existing `auth` test green unchanged, `TestOAuthSession_RefreshAttemptBounded` among them.

**What was built.**

* `llmprovider/auth/tokenstore.go`: the unexported field `refreshBound` on `OAuthSession`, of the unexported interface type `refreshAttemptBound`, beside `now` and `onJoin`. It holds a pointer to the unexported wrapper struct `refreshAttemptFunc`, made by `newRefreshAttemptBound`, never a func value (MADR D4, LB40).
* `llmprovider/auth/oauth_session.go`:
  * `UseRefreshAttemptContext` beside `UseStore`, with the doc comment carrying every bullet of MADR D4's contract. It stores the wrapper under `s.mu`; the last call wins and a nil `fn` changes nothing.
  * `oauthSessionState.refreshBound`, copied by `refreshState` under the session's lock, and by `loadRotated` onto a stored rotation beside `Store`, `HTTPClient` and the clock.
  * `refreshOAuthSessionOnce` takes its context from `oauthSessionState.attemptContext`. That method holds LB38's nil-context check (an `ErrInvalidRequest` naming `UseRefreshAttemptContext`, after a returned `CancelFunc` is called; the attempt is not retried) and the nil-cancel skip.
  * The default function, `defaultRefreshAttemptContext`, is `context.WithTimeout(ctx, oauthRefreshAttemptTimeout)`; the variable is kept. `rg -n 'context.WithTimeout\(ctx, oauthRefreshAttemptTimeout\)' llmprovider/auth` finds that function's line only (MADR Confirmation).
* `llmprovider/auth/refresh_attempt_context_0105_test.go`: the row-to-test map's ~~twelve~~ fourteen Phase 1a tests (thirteen row tests and `TestEventBound_0105`; corrected 2026-12-27 from the Phase 1a review: the file holds fourteen `Test…_0105` functions), with the `eventBound` helper of "Test helpers" and an in-memory held issuer (`issuer0105`), which returns `req.Context().Err()` for a request whose context has ended. No socket is opened. The in-memory tests run in `synctest` bubbles; LB40's `file_store` subtest uses `t.TempDir()` outside one and asserts no marker and no deadline value. `rg -n 'time\.After|time\.Sleep|NewTimer' -g '*_0105_test.go' .` finds nothing (LB20; exit 1, no match).

**Red first.** The stub tree was `HEAD` with the test file and `UseRefreshAttemptContext` as a stub that does nothing. `python3 -B tools/redgreen.py --root <stub tree> red.json --expect fail` exited 0, "11 of 11 fail as expected". Each failed on its assertion, for example: `requests = 1, first marked ""; want one, marked m#1` (LB31); `Token = "a-new-1", <nil>; want ErrProviderUnavailable and context deadline exceeded` (LB32); `the held refresh request has a deadline …; want none` (LB33); `first fn called 0 times for 16 callers, want 1` (LB36); `Token = <nil>; want ErrInvalidRequest naming UseRefreshAttemptContext` (LB38). `TestRefreshAttemptContext_Comparable_0105` also failed on the stub, `set_on_both: == reported two sessions with different functions equal`, so twelve were seen red. The two guards, `TestEventBound_0105` and `TestRefreshAttemptContext_DefaultIsFifteenSeconds_0105`, passed on the stub, as a test of a helper and of the unchanged default do; they are seen red by PL-EB and PL30.

**Green.** `python3 -B tools/redgreen.py green.json --expect pass` on the working tree exited 0, "15 of 15 pass as expected": the fourteen `_0105` names and `TestOAuthSession_RefreshAttemptBounded`. `go test -count=1 -timeout 15m ./llmprovider/auth` on this macOS machine exited 0.

**Plants.** `python3 -B tools/plant.py plants.json` on a scratch clone, with the command `go test -count=1 -timeout 120s -run '_0105$' ./llmprovider/auth/`, exited 0, "all 15 plant(s) caught":

| Plant | Caught by, as printed |
| :--- | :--- |
| PL30, the default 16 s | `DefaultIsFifteenSeconds`: `deadline = start + 16s (set true); want exactly 15s`; also `NilChangesNothing/never_given` |
| PL31, nil restores the default | `NilChangesNothing/kept`: `first marked ""; want one, marked m#1` |
| PL32, the attempt uses `parent` | `AlreadyDone/deadline` and `/canceled`: `Token = "a-new-1", <nil>` (the refresh succeeds) |
| PL33, the 15 s default beneath `fn` | `NoDeadline`: `the held refresh request has a deadline …; want none` |
| PL34, any end reported as `DeadlineExceeded` | `EventEnded/canceled` and `AlreadyDone/canceled`: `… context deadline exceeded; want … context canceled` |
| PL35, `complete` given the caller's context | `WaitToken/caller_ends`: `the attempt's context ended with the caller's` |
| PL36, no copy; the attempt reads the field unlocked | `Concurrent`: `the retried attempt is marked "third#1", want second#2` |
| PL37, one `fn` call wraps `reloadOrRefresh` | `PerAttempt`, run alone: `fn called 1 times, want 3`; `LockRefresh ran under attempt "attempt#1"` |
| PL38a, no nil-context check | `NilContext`: `Token = oauth: create refresh request: net/http: nil Context; want ErrInvalidRequest …` |
| PL38b, the nil `CancelFunc` called | `NilCancel`, run alone: exit 1 with no FAIL line (the nil call panics in the refresh goroutine) |
| PL39, `loadRotated` does not copy | `StoreReload/sibling_rotation` and `/after_auth_failure`: `the rebuilt refresh is marked ""` |
| PL40, `adopt` clears the function | `MemoryOnly/adopt_keeps_it`: `refresh 2 is marked "", want "m#2"`; also `Concurrent` |
| PL40b, a named func type behind the interface | `Comparable`: `set_on_both: == panicked: runtime error: comparing uncomparable type auth.refreshAttemptFunc` |
| PL18b, a func-typed field (test build) | build failed: `invalid operation: *a == *b (struct containing func(…) cannot be compared)`, at the compile-time check and in `Comparable` |
| PL-EB, `eventBound.Err` is `Canceled` after `end` | `TestEventBound_0105/end`: `Err after end = context canceled`; `EventEnded/deadline` |

PL37 and PL38b were re-run alone (`-run 'PerAttempt_0105$'`, `-run 'NilCancel_0105$'`), each caught, because the full run's first twelve failure lines named other tests. PL18b's `apidiff` half, the same breach with the command `python3 -B tools/apidiff.py v1.36.0` in the clone, exited 1, an incompatible change (LB19's plant).

**Gates.**

* `apidiff`: `python3 -B tools/apidiff.py v1.36.0` exited 0 and printed four "added" lines and nothing else: `auth.(*OAuthSession).UseRefreshAttemptContext` and C9's three 0102 lines. `catalog.WithListingContext` comes with Phase 1, for LB19's five.
* pre-add: `scripts/go-precheck.sh` over the three Go files exited 0 on the Linux machine (`run-on-host --need linux --no-wsl --race -- bash scripts/go-precheck.sh …`): gofmt, golangci-lint for the host and for Windows, `go vet`, `go test -race` on `./llmprovider/auth`, govulncheck. The first try, `run-on-host --need any --no-wsl --race`, was placed on the Windows laptop, which cannot start a `.sh` file directly (exit 127, `WinError 193`). Nothing ran there, and the check was then run once on the Linux machine.
* `make contract-check` on this macOS machine: exit 0, `authcontract, against authcontract/v0.1.0, 0 problem(s)`.
* The phase's heavy runs, all on the Linux machine (`run-on-host --host <the Linux machine> --no-wsl --race`), one host for the pass:
  * race: `go test -race -count=1 -timeout 30m ./llmprovider/auth`, exit 0 (`ok … 15.174s`);
  * repeat-race: `env GOMAXPROCS=2 go test -race -count=50 -timeout 60m -run '_0105$' ./llmprovider/auth`, exit 0 (`ok … 2.842s`). The PLAN's table puts this run on this macOS machine; the brief sent the pass's heavy runs to one picked host, because other streams held this machine;
  * `python3 -B tools/gate.py` (`--with-git`), exit 0, "30 of 30 passed".
* Records and docs, on this macOS machine: `make records-check` exit 0 ("221 records, 0 problem(s)"); `make markdownlint` exit 0 ("0 issues"); `make links-check` exit 0; `make disclosure-check` exit 0; `python3 -B tools/recordlint.py --changed` exit 0 ("no rule rose"); `python3 -B tools/denyscan.py --changed` exit 0 ("0 hit(s) in 4 file(s)"). `python3 -B tools/claims.py` on this PLAN exits 1, "0 of 0 pass (no evidence rows)": the pair has no evidence index, so the tool has nothing to check.

**Notes for the record.**

* LB36's test does more than the row lists. Besides the 16 joiners and the function set while the attempt is held, it answers the next refresh's held attempt with 503. It then requires the retried attempt to carry that refresh's own function, `second#2`, though a third was set meanwhile. This pins D4's "the function a refresh starts with serves every attempt of that refresh". It is what catches PL36. The plant table names `-race` as PL36's catcher; this pass ran PL36 without `-race`, and the catch recorded is that assertion. Whether `-race` alone would report the plant was not tried.
* PL18b is planted as one added func-typed field on `OAuthSession`, the single replacement `tools/plant.py` makes; the probe of Phase 0 used the same shape.

Not done in this pass, by the PLAN's order: Phases 1 to 4. Nothing was staged or committed; no tag or release was made.

*(2026-12-27, recorded in Phase 1, pass 1, from the Phase 1a code review, which approved `eec88a4`.)* Three corrections to this pass's record and its rows:

* The test count above read "twelve"; the file holds fourteen `Test…_0105` functions, the map's count for Phase 1a (thirteen row tests and `TestEventBound_0105`). Corrected in place.
* MADR LB36's plant cell, and PL36's row in the plant table, named `-race` as the catcher. The catch recorded here is the retried-attempt assertion. Both are corrected, dated.
* **Deviation (2026-12-27): the repeat-race ran on the Linux machine only.** The PLAN's table puts the repeat-race of the new concurrency tests on this macOS machine, and the global rule asks for `-race -count=50` with `GOMAXPROCS=2` on this macOS machine before a commit. This pass ran it on the Linux machine alone (see "Gates" above). Closed by Phase 1, pass 1, which ran `env GOMAXPROCS=2 go test -race -count=50 -timeout 60m -run '_0105$'` over `./llmprovider/auth` on this macOS machine through `run-heavy`: exit 0.

### Phase 1, pass 1 (2026-12-27)

The coordinator's brief named Phase 1, pass 1, under the owner's approval above ("Approve both, build 0105 (Recommended)"), fast-tracked. `HEAD` was `eec88a4` (Phase 1a, committed; its code review approved it). `git status --porcelain` was empty at the start. Go toolchain `go1.27.5`. Verdict: no blocker in this phase's code; every row of the phase (LB1 to LB8, LB11 to LB18, LB20, LB27, LB28) tested; every plant caught; every existing `catalog` and `internal/transport` test green unchanged. One record defect found and left open for a ruling (Deviation 1 below). One gate failure outside this phase's scope is recorded under "Gates".

**What was built.**

* `llmprovider/internal/transport/listing.go` (new): `ListingContextFunc`; `ListingContext`, the option's value, held by pointer so an option value compares by address; `DefaultListingContext`, `context.WithTimeout(parent, 10*time.Second)`; the unexported `listingTimeout`; and `ListingContextOf`, the reader. The reader returns the default for no value or a nil function, and the last value given wins.
* `llmprovider/catalog/config.go`: `WithListingContext` as `llmprovider.SharedOption("catalog.WithListingContext", &transport.ListingContext{Fn: fn})`. Its doc comment carries every bullet of MADR D1: the default, derivation and the `CancelFunc`, the nil-context error, the corrected call counts, the joiner, the per-request OpenAI sentence, the detached fetches with the `WithCache` rule, the split cancel sentence, concurrency, last wins and `For`. `configFor` reads the function into `config.listingBound`. `config.listingContext(parent)` holds LB14's nil-context check (an error matching `ErrInvalidRequest` naming `catalog.WithListingContext`, after a returned `CancelFunc` is called) and LB15's nil-cancel skip.
* The six sites of C2 call `cfg.listingContext`:
  * `discovery.go` `listAndRecord`: the own bound, named `bound`, which the token read, both `listOnce` calls and `renewRefused` use.
  * `discovery.go` `cachedOrFetched`: the shared fetch, through `store.detached`.
  * `listing_cache.go` `startListingFetch`.
  * `raw.go`, `lookup.go`, `limits.go`.
* `store.detached` (`cache.go`) gives the function `context.WithoutCancel(ctx)`. It runs the work under a `context.WithCancel` child of the function's context, which the store's life ends through the `AfterFunc` as before. It calls the function's `CancelFunc` once, when the work returns. `modelListingTimeout` is removed. `rg -n 'modelListingTimeout' llmprovider` finds nothing; `chatGPTListingTimeout` stays for Phase 2.
* An implementation choice the PLAN does not state: `startListingFetch` now makes its detached bound inside the goroutine it starts, not under `listingMu`, so a caller's function never runs under the store's lock. The fetch is still counted under the lock before it starts, as 0071-MADR D1 requires. A `Close` that comes first ends the bound at once, because an `AfterFunc` on an ended life runs at once. The existing `close_0071` tests pass unchanged.
* Doc comments that stated the bound: `List` ("bounded at 10 s, or by WithListingContext's function", and the option in its list), `ListRaw`, `LookupModel`, `cachedOrFetched` and `startListingFetch`. `LookupLimits` says "bounded as LookupModel is" and is unchanged.
* `llmprovider/catalog/listing_context_0105_test.go` (new). It holds the row-to-test map's eighteen catalog tests and `TestEventBound_0105`, with `eventBound` copied identically from the `auth` test file. The other helpers are a marking recorder function, an in-memory held transport (`transport0105`, which returns `req.Context().Err()` for an ended request and opens no socket) and a recording key source. `llmprovider/internal/transport/listing_context_0105_test.go` (new) holds `TestDefaultListingContext_0105`. The deadline tests and the "has not returned" checks run in `synctest` bubbles. The two hour-long-bound tests (LB4 `hour`, LB17) and the process-store subtest run outside one. LB20's check finds nothing: `rg -n 'time\.After|time\.Sleep|NewTimer' -g '*_0105_test.go' .` exits 1, no match.

Per entry point, the calls and the bounds each request and listing token read carry are pinned exactly (LB7, LB8), for example LookupModel's `["u#1" "u#1 u#2"]` reads and `["u#1 u#2 u#3"]` request. CachedModel's own token read, under the caller's context before it starts its refresh (`lookup.go`), is outside every bound and is not asserted.

**Red first.** The stub tree was `HEAD` with the two test files, a `catalog` stub of `WithListingContext` that returns an option nothing reads, and a `transport` stub whose reader always returns HEAD's 10 s default. `python3 -B tools/redgreen.py --root <stub tree> red.json --expect fail` exited 0, "14 of 14 fail as expected". Each failed on its assertion, for example:

* LB3: `List = live true, source "live", Err <nil>; want the static catalog, Err matching context.DeadlineExceeded`.
* LB7: `lookup_model: token reads carry ["" ""] and requests [""]; want ["u#1" "u#1 u#2"] and ["u#1 u#2 u#3"]`.
* LB8: `list/renewed: the calls, in order, are []; want ["o#1<>" "o#2<o#1>" "o#3<o#1>"]`.
* LB14: `List = <nil>, 1 requests, cancel called 0 times; want ErrInvalidRequest naming catalog.WithListingContext, none, once`.
* LB27's doc rule: `WithListingContext's doc lacks the rule …`.
* LB28: `lookup_model error = … context deadline exceeded; want one matching context.Canceled`.

The first red run had two tests that panicked and hid the rest. A guard in the tests had dereferenced the bound of a function the stub never called, and a `synctest` bubble had ended with a held request. Both tests were made to release the held request and fail with a message (`mustEnd0105`, `cancelCall`), and the run was repeated. Six tests passed on the stub, as guards of unchanged behaviour do: `TestEventBound_0105`, `DefaultIsTenSeconds`, `NilIsTheDefault`, `ParentCancelEnds`, `NilCancel` and `CacheCloseEndsTheFetch`. They are seen red by PL-EB, PL1, PL2, PL11, PL15 and PL17.

**Green.** `python3 -B tools/redgreen.py green.json --expect pass` on the working tree exited 0, "20 of 20 pass as expected", before and again after the lint fix below. `go test -count=1 -timeout 15m ./llmprovider/internal/transport ./llmprovider/catalog` on this macOS machine exited 0, before and after it.

**Plants.** `python3 -B tools/plant.py plants-p1.json` ran on a scratch clone through `run-heavy` on this macOS machine, with `go test -count=1 -timeout 120s -run '_0105$' ./llmprovider/catalog/ ./llmprovider/internal/transport/`. It exited 0, "all 25 plant(s) caught". Five were re-run alone, each restricted to the test that must catch it, because the full run's first twelve lines named other tests or showed only a panic. PL13 ran under `-race`; PL19 under LB20's check; PL18 under LB19's check, a scratch script that compares `tools/apidiff.py v1.36.0` with LB19's five lines.

| Plant | Caught by, as printed |
| :--- | :--- |
| PL1, the default 11 s | `DefaultIsTenSeconds`: `list: request 1 deadline = start + 11s (set true); want exactly 10s`; `TestDefaultListingContext_0105` |
| PL2, a nil function refused | `NilIsTheDefault`: `List = live false, llmprovider: invalid request: catalog.WithListingContext: the function returned a nil context` |
| PL3, `listOnce` given the caller's context, not the bound | `AlreadyOver/zero/ollama`: `Ollama List error = <nil>; want one matching context.DeadlineExceeded` |
| PL4, the detached site keeps the 10 s default under the option | `LongBoundWaitsForTheEvent/hour`: `the held request carries the bounds "h#1"; want … h#1 h#2`; `/no_deadline`: `the held request has a deadline …` |
| PL5, the own bound's `CancelFunc` not called | `EndsOnTheTestsEvent`: `the own bound's CancelFunc was not called when List returned` |
| PL6, `renewRefused` under the caller's context | `RenewalOutlivesTheListing` hangs at its `<-done`; `-timeout 120s` names it (stack at the test's lines) |
| PL7a to PL7f, each site keeps `context.WithTimeout` | `UsedAtEverySite`, naming the entry point: `list` (7a, 7b: `requests ["u#1"]; want ["u#1 u#2"]`), `cached_model` (7c), `list_raw` (7d), `lookup_model` (7e), `lookup_limits` (7f) |
| PL8, the fetch's call made first | `OwnBoundFirst/list/fresh`: `the calls, in order, are ["o#1<>" "o#2<>"]; want ["o#1<>" "o#2<o#1>"]` (run alone) |
| PL8b, `fetchListingModel` given the caller's context | `OwnBoundFirst/cached_model_chain/fresh`: `["o#1<>" "o#2<>" "o#3<o#2>"]; want ["o#1<>" "o#2<o#1>" "o#3<o#1 o#2>"]` |
| PL11, the own bound given `WithoutCancel` of the caller's | `ParentCancelEnds/list_option`: the bubble deadlocks with `List` blocked (run alone); in the full run, the process-store subtest hangs and `-timeout` names it |
| PL12, a joiner starts its own fetch | `JoinerBoundsOnlyItsWait`: `the second caller's function was called [b#1<> b#2<b#1>]; want once`, `2 requests`; `DetachedFetchEnds/joiner` |
| PL13, an unsynchronised counter in the wrapper | `ConcurrentCalls` under `-race`: `--- FAIL: TestListingContext_ConcurrentCalls_0105`, data-race stacks at the test's `List` call |
| PL14, no nil-context check | `NilContext`, run alone: exit 1 with no FAIL line (the nil context panics) |
| PL15, the nil `CancelFunc` called | `NilCancel`, run alone: exit 1 with no FAIL line (the nil call panics) |
| PL16, the first option wins | `LastWinsAndScoped/last_wins`: `first called [first#1<> first#2<first#1>]`; `TestDefaultListingContext_0105`: `nil_last: the context carries first` |
| PL17, `detached` drops the store-life `AfterFunc` | `CacheCloseEndsTheFetch` hangs in `Close`; `-timeout 120s` names it |
| PL18, a further exported name | the LB19 check: `FAIL: unexpected line: - ./llmprovider/catalog.WithListingPlant0105: added` |
| PL19, a `time.After` in a new test | LB20's check: `FAIL: llmprovider/catalog/listing_context_0105_test.go:560: <-time.After(2 * time.Second)` |
| PL27a, `detached` passes `parent` | `DetachedFetchEnds/caller_cancel`: `the held fetch's request ended with its caller: context canceled; want it detached` |
| PL27b, the `WithCache` sentence removed | `DocRule`: `WithListingContext's doc lacks the rule …` |
| PL28, any end of the own bound reported as `DeadlineExceeded` | `CancelEndedBound/own_bound_canceled`: `source "stale", live true, Err context deadline exceeded, usable [seed/kept-a seed/kept-b]; want the static catalog …` (run alone) |
| PL28b, the shared fetch checks its bound bare before the transport | `CancelEndedBound/request_bound_canceled/list`: `source "static", Err context canceled …; want the last good listing, stale` |
| PL-EB, `eventBound.Err` is `Canceled` after `end` | `TestEventBound_0105/end`; `EndsOnTheTestsEvent`; `RenewalOutlivesTheListing`; `JoinerBoundsOnlyItsWait` |

How some plants are planted, where the row's words leave the shape open:

* PL3 makes `listAndRecord` pass the caller's context, not its bound, to `listOnce`: the site that reads the bound.
* PL4 builds the detached bound from a zero `config`, so the default applies.
* PL8 moves the own bound's call after the first `listOnce`.
* PL12 disables `claimListing`'s join, so the joiner's own function makes a second fetch.

**Gates.**

* `apidiff`: `python3 -B tools/apidiff.py v1.36.0` exited 0 and printed exactly LB19's five "added" lines and nothing else: `auth.(*OAuthSession).UseRefreshAttemptContext`, `catalog.WithListingContext`, and C9's three 0102 lines.
* pre-add: `make pre-add-check FILES="<the ten Go files>"` on this macOS machine through `run-heavy`.
  * The first run exited 2: golangci-lint's `bodyclose` flagged a test helper call, `refusing0105(value)`, a function returning a reply function, on GOOS darwin and windows.
  * The helper became a string type with a `reply` method, and nothing was suppressed. The rerun exited 0: `go-precheck: 10 file(s) clean (gofmt, golangci-lint, go vet, go test, govulncheck)`.
* race, one picked host:
  * The first try, `run-on-host --need any --no-wsl --race`, was placed on the Windows laptop. There `go test` could not build the catalog test binary (`open …\catalog.test.exe: Access is denied`): no test ran, and `internal/transport` passed.
  * It was run once more, with `--need linux --no-wsl --race`, on the Linux machine: `go test -race -count=1 -timeout 30m ./llmprovider/internal/transport ./llmprovider/catalog`, exit 0 (`ok … catalog 51.919s`).
* repeat-race, on this macOS machine through `run-heavy`, as the brief and the PLAN's table require: `env GOMAXPROCS=2 go test -race -count=50 -timeout 60m -run '_0105$' ./llmprovider/catalog ./llmprovider/internal/transport ./llmprovider/auth`, exit 0. Phase 1a's `auth` tests are included, which closes that pass's deviation above. It ran before the `bodyclose` fix. That fix renames one helper and changes no test's behaviour; the pre-add's `go test -race` reran the package after it.
* `python3 -B tools/gate.py` (`--with-git`), on the Linux machine (`run-on-host --host <the Linux machine> --no-wsl --race`):
  * The first run, on the tree before the `bodyclose` fix, passed 27 of 30. `pre-add-check` and `lint` failed on that `bodyclose` finding.
  * Its third failure, `test-race-cover`, is `TestDiscoverEndpoints_AllAtOnce_0102` in `llmprovider/providers/chatcompat`: `discover_endpoints_0102_test.go:561: Discover returned before the barrier: 1 of 1`. That test and its package are 0102's (LB21: not edited here), and `Discover` does not call the catalog. The same run's `test-shuffle` and `test-repeat` passed.
  * The rerun, on the tree with the `bodyclose` fix, on the same Linux machine, exited 0: "30 of 30 passed", `test-race-cover` among them. The 0102 test's failure did not recur; it is a follow-up for 0102's stream, not this phase's.
* `make contract-check` is Phase 1a's gate; `authcontract` is unchanged here.
* Records and docs, on this macOS machine: `make records-check` exit 0 ("221 records, 0 problem(s)"); `make markdownlint` exit 0 ("0 issues"); `make links-check` exit 0; `make disclosure-check` exit 0; `python3 -B tools/recordlint.py --changed` exit 0 ("no rule rose"); `python3 -B tools/denyscan.py --changed` exit 0 ("0 hit(s) in 12 file(s)").

**Deviations and findings.**

1. **Deviation 1 (2026-12-27), ~~open for a ruling~~ closed 2026-12-28: MADR LB28's outcome asserts a fact the code contradicts.** LB28's request-carried outcome reads "(`Source` `ListStale`, `Live` false)". The code serves a stale listing as live:
   * `List`'s doc says "Catalog.Source is ListStale, Live true", and `Catalog.Live`'s says "A stale listing is live".
   * The existing `TestList_StaleOn503_0041` (`steady_0041_test.go:207`) asserts `stale.Live`.
   * PL28's output above prints `source "stale", live true`.

   LB28's Test column does not assert `Live`, and the test follows the Test column, so no test or code depends on the words. The correction is to the record only: "`Live` true", as every stale listing is. The MADR row is not edited until the owner rules (this PLAN's rule for a decided row found wrong).

   *Closed 2026-12-28.* The coordinator applied the correction as a factual correction of the record to the existing contract (`List`'s doc, `discovery.go:138-140`, `:211`; `TestList_StaleOn503_0041`, `steady_0041_test.go:207`), which the Phase 1 code review confirmed. MADR LB28 now reads "`Live` true", the old words struck through, with a dated note under the MADR's title. No code or test changes.
2. **Scope note.** The brief listed `providers/openai/chatgpt_listing.go` (`:29`, `:48`) among this pass's sites. This PLAN puts the openai provider in Phase 2, with its tests LB1's openai half, LB10 and LB26, and the MADR's Confirmation removes `chatGPTListingTimeout` "after Phase 2". This pass followed the PLAN. `chatGPTListingTimeout` stays, and the openai sites are Phase 2's.
3. **Follow-up (pre-existing, outside this record's cases).** `loadRotated` (`auth/oauth_session.go:1273`) copies `Store`, `HTTPClient`, the clock and, since Phase 1a, the refresh bound onto a stored rotation, but no identity. So a refresh rebuilt from the store (`:1122`, `:1136` as cited) appears to send this module's User-Agent rather than the application's, against 0079-MADR D3. The MADR's "More Information" records it as unverified; for the coordinator's follow-ups.

Not done in this pass, by the PLAN's order: Phases 2 to 4. Nothing was staged or committed; no tag or release was made.

### Phase 2, pass 1 (2026-12-28)

The coordinator's brief named Phase 2, pass 1, under the owner's approval above ("Approve both, build 0105 (Recommended)"). `HEAD` was `e5dc969` (Phase 1, committed; its code review approved it). `git status --porcelain` was empty at the start. Go toolchain `go1.27.5`. Verdict: no blocker; every row of the phase (LB1's openai half, LB9, LB10, LB14's provider half, LB26) tested; every plant caught; every existing test of the changed packages green unchanged, `TestListModels_ChatGPTListingBounded`, `TestListModels_ListingBounded` (grok) and `TestListModels_ChatGPT401RefreshesOnce` among them.

**Record correction first.** Phase 1's Deviation 1 is closed: MADR LB28 reads "`Live` true", with a dated note under the MADR's title (see Deviation 1 above). No code or test changed for it.

**Re-ground.** The cited lines hold at `e5dc969`: `providers/openai/chatgpt_listing.go:18` (the constant), `:29`, `:48`; `openai.go:330`, `:678`, `:679`, `:688`, `:689`, `:693`; `internal/wire/reauth.go:29`, `:47`, `:52`; `grok.go:258`, `:507`.

**What was built.**

* `llmprovider/providers/openai/openai.go`: the provider's unexported field `listingBound`, read in `New` with `transport.ListingContextOf(st.Values())`, so a scoped `llmprovider.For(id, …)` reaches it as every option does.
* `llmprovider/providers/openai/chatgpt_listing.go`: `chatGPTListingTimeout` is removed. `listChatGPT` and `listPlan` take their bound from the provider's `listingContext(parent)`, inside `wire.Reauth`'s `send`, so the bound is per request and the token reads stay under the caller's context (LB26). `listingContext` applies the function, else `transport.DefaultListingContext`; skips a nil `CancelFunc`; and refuses a nil context with an error matching `ErrInvalidRequest` naming `catalog.WithListingContext`, after calling a `CancelFunc` returned with it.
* `rg -n 'modelListingTimeout|chatGPTListingTimeout' llmprovider` finds nothing (MADR Confirmation; exit 1, no match).
* Tests (new): `llmprovider/providers/openai/listing_context_0105_test.go` (LB1's openai half in a `synctest` bubble, request deadlines only; LB10; LB26; the session halves of LB14 and LB15), `llmprovider/providers/listing_context_0105_test.go` (LB9: the ten built-in providers and chatcompat), `llmprovider/providers/grok/listing_context_0105_test.go` (LB14's static fallback). Every transport is in memory and answers at once; no socket is opened. LB20's check over every `*_0105_test.go` file found nothing: "lb20: 6 file(s), 0 hit(s)", exit 0.

**How LB26's "no deadline from the listing" is observed.** The session is expired at the start, so each token read refreshes, and the refresh request keeps the token read's context values (`context.WithoutCancel`, `oauth_session.go:229`) but not its deadline. The test therefore checks, at each refresh request, that it carries no listing mark and that every bound `fn` has made has already had its `CancelFunc` called. No listing bound is live while a token is read, so no listing deadline can apply to it. Under PL26 both refreshes print `mark "s#1", 1 live bound(s)`.

**An implementation note the PLAN does not state.** D1's contract for a nil context and a nil `CancelFunc` covers every listing, the OpenAI session listing included. The openai provider therefore holds its own copy of the catalog's nil checks. The tests are subtests of `TestListingContext_SessionListings_0105` (`nil_context`, `nil_cancel`), added to the row-to-test map's LB14 and LB15 rows with plants PL14c and PL15b, dated 2026-12-28. Without the checks, a nil `CancelFunc` would panic at the listing's `defer`, and a nil context would fail with `net/http: nil Context`, an error of no kind.

**Red first.** The stub tree was `HEAD` with the three test files, and `transport.ListingContextOf` made to always return `DefaultListingContext` (the option never read). On that tree the openai provider is as at `HEAD`. `python3 -B tools/redgreen.py --root <stub tree> red-p2.json --expect fail` exited 0, "4 of 4 fail as expected". Each failed on its assertion, for example:

* LB10: `the listing requests carry [""]; want ["s#1"]`; `fn called 0 times, 0 bound(s) not ended; want once, ended`.
* LB14, session half: `ListModels = <nil>, 1 listing request(s), cancel called 0 times; want ErrInvalidRequest naming catalog.WithListingContext, none, once`.
* LB26: `fn called 0 times …; want exactly twice, both ended`; `the listing requests carry ["" ""]; want ["s#1" "s#2"]`.
* LB9: eleven subtests, each `the listing request "…" carries no mark from WithListingContext's function`.
* LB14, grok: `ListModels = [grok-served-only-0105], <nil>; want the static list …`; `1 request(s) sent, cancel called 0 times; want none, once`.

Three parts passed on the stub, as guards of unchanged behaviour do: `TestListingContext_DefaultIsTenSeconds_0105` (openai), the `nil_cancel` subtests, and LB26's refresh assertion (at `HEAD` the token reads are already outside the bound). They are seen red by PL1, PL15b, and PL26 and PL26b. LB9's and LB14's grok code is Phase 1's, already committed: Phase 0 step 5 found LB9 holds by construction. So they are red on the stub of Phase 1's reader, not on `HEAD`.

**Green.** `python3 -B tools/redgreen.py green-p2.json --expect pass` on the working tree exited 0, "8 of 8 pass as expected": the five new tests and `TestListModels_ChatGPTListingBounded`, `TestListModels_ChatGPT401RefreshesOnce` (openai) and `TestListModels_ListingBounded` (grok). On this macOS machine, single packages: `go test -count=1 -timeout 15m ./llmprovider/providers/openai`, `./llmprovider/providers/grok` and `./llmprovider/providers`, each exit 0.

**Plants.** `python3 -B tools/plant.py plants-p2.json` on a scratch clone through `run-heavy` on this macOS machine, with `go test -count=1 -timeout 120s -run '_0105$' ./llmprovider/providers/ ./llmprovider/providers/openai/ ./llmprovider/providers/grok/`. It exited 0, "all 8 plant(s) caught":

| Plant | Caught by, as printed |
| :--- | :--- |
| PL1, the default 11 s (the openai half) | `DefaultIsTenSeconds/chatgpt` and `/plan`: `listing request deadlines = ["start + 11s (set true)"]; want exactly ["start + 10s (set true)"]` |
| PL9, grok drops the caller's options from its listing | `EveryProvider/grok`: `the listing request "GET /v1/models " carries no mark …`; also grok's `NilContext` |
| PL10, `listPlan` keeps the 10 s bound | `SessionListings/plan/marker`: `carry [""]; want ["s#1"]`; `/plan/nil_context`; `SessionPerRequest/plan` |
| PL14b, grok returns the listing's error in place of its static list | grok's `NilContext`: `ListModels = [], llmprovider: invalid request: catalog.WithListingContext: …; want the static list …` |
| PL14c, the session listing has no nil-context check | `SessionListings/*/nil_context`: `ListModels = model listing: create chatgpt models request: net/http: nil Context …; want ErrInvalidRequest …` |
| PL15b, the session listing calls a nil `CancelFunc` | `SessionListings/chatgpt/nil_cancel`: the test binary panics; the stack names the test's lines |
| PL26, the ChatGPT `ListModels` wraps the whole `wire.Reauth` in one bound | `SessionPerRequest/chatgpt`: `fn called 1 times`; `carry ["s#1" "s#1"]`; `the token reads' refreshes saw ["mark \"s#1\", 1 live bound(s)" …]` |
| PL26b, the same on the plan branch | `SessionPerRequest/plan`, the same three lines |

PL19 for this phase's files: `python3 -B tools/plant.py plants-lb20-p2.json`, with LB20's check as the command, exited 0, "all 1 plant(s) caught": `FAIL: llmprovider/providers/openai/listing_context_0105_test.go:272: <-time.After(2 * time.Second)`.

**Gates.**

* `apidiff`: `python3 -B tools/apidiff.py v1.36.0` exited 0 and printed exactly LB19's five "added" lines and nothing else: `auth.(*OAuthSession).UseRefreshAttemptContext`, `catalog.WithListingContext`, and C9's three 0102 lines. The LB19 check script printed "exactly LB19's lines", exit 0.
* race, one picked host (the Linux machine, `run-on-host --need linux --no-wsl --race`): `go test -race -count=1 -timeout 30m ./llmprovider/providers/...`, exit 0, every package `ok` (`providers` 15.991s, `openai` 2.720s, `grok` 1.840s, `chatcompat` 2.272s).
* `python3 -B tools/gate.py` (`--with-git`), on the Linux machine: "29 of 30 passed". The one failure, `deny-scan`, was one line of this PLAN, `0105-PLAN-…:409: the local account name`. That line is text committed in Phase 1 (`e5dc969`), the Phase 1a deviation entry, which named this macOS machine by a short word for it. The Linux machine's account name matches that word, and this pass changed the file, so the scan read it there. On this macOS machine, `python3 -B tools/denyscan.py --changed` exited 0, "0 hit(s) in 7 file(s)". The words now read "on this macOS machine", as the program's rule for machine names asks. The meaning is unchanged. Every other check passed, `pre-add-check`, `lint`, `test-race-cover`, `test-shuffle`, `test-repeat`, `api-check` and `contract-check` among them. A rerun of `python3 -B tools/denyscan.py --changed` alone on the Linux machine then hit this entry's own first wording, which quoted that word (`:564`); the quote is gone. By the stop rule (the same check failed twice), the scan was not run a third time on the Linux machine: a whole-word, case-blind search of both records for that word now finds nothing, and the Linux rerun is left to the coordinator.
* pre-add: the first try, `bash scripts/go-precheck.sh <the five Go files>` through `run-on-host --need linux --no-wsl --race`, ended with exit 255 once the command had started on the Linux machine ("ssh exited 255 after the command started: the connection dropped, or the command itself exited 255"); no result was read from it. It was run once more on this macOS machine through `run-heavy`: `make pre-add-check FILES="<the five Go files>"`, exit 0, `go-precheck: 5 file(s) clean (gofmt, golangci-lint, go vet, go test, govulncheck)`. The gate's own `pre-add-check` on the Linux machine also passed.
* repeat-race, on this macOS machine through `run-heavy`: `env GOMAXPROCS=2 go test -race -count=50 -timeout 60m -run '_0105$' ./llmprovider/providers ./llmprovider/providers/openai ./llmprovider/providers/grok`, exit 0.

**Follow-ups (from the Phase 1 code review, outside this phase's rows).**

1. No test pins that a caller's `fn` never runs under the store's lock. Phase 1 moved `startListingFetch`'s bound into the goroutine it starts (`listing_cache.go:274-276`) for that reason, but no test fails if it moves back under `listingMu`. For the coordinator's follow-ups; a row here only if the owner pulls it in.
2. 0102's `TestDiscoverEndpoints_AllAtOnce_0102` has a `select` coin flip (`discover_endpoints_0102_test.go:503-530`), the likely cause of the one-off `Discover returned before the barrier: 1 of 1` recorded in Phase 1's gate. That test is 0102's stream (LB21: not edited here). It did not recur in this pass: the race run and the gate's `test-race-cover` passed.

Not done in this pass, by the PLAN's order: Phases 3 and 4. Nothing was staged or committed; no tag or release was made.

### Phase 3, pass 1 (2026-12-28)

The coordinator's brief named Phase 3, pass 1, under the owner's approval above. `HEAD` was `358c85f` (Phase 2, committed); `git status --porcelain` was empty at the start. Verdict: no blocker; Markdown only.

**What changed.**

* `CHANGELOG.md`, `[Unreleased]`, **Added**: two entries. The first names `catalog.WithListingContext` and `auth.(*OAuthSession).UseRefreshAttemptContext` with their defaults (10 s and 15 s, unchanged) and links 0105's MADR. The second names 0102's Phase 1: `chatcompat.DiscoveryEndpointsFromEnv`, `chatcompat.WithDiscoveryEndpoints`, `wizard.Options.LocalServerEndpoints` and `LLMPROVIDER_DISCOVERY_ENDPOINTS`, links 0102's MADR, and says servers a consumer cannot run are not yet marked and that `v1.38.0` adds the marking and `wizard.Options.LocalServerProviders`. It carries no "experimental" wording (LB43, PL43). The `[v1.37.0]` heading and compare links are Phase 4 step 3's.
* `docs/architecture.md`: the refresh bullet (formerly "each attempt is bounded at 15 s", line 1011) names `UseRefreshAttemptContext`; the Discovery section's "10 s bound" names `catalog.WithListingContext`.
* `README.md`: the Listing bullet names the option.
* `docs/guides/api-standards.md`: R17's list of shared options gains `catalog.WithListingContext`, with a dated amendment citing the MADR. The session method is not listed there.
* README bullets on Kilo's profile check and the wizard's probe state other bounds (`auth.KiloProfile`, `Options.DiscoverLimit`), not the listing bound, and are unchanged.
* No release-notes report exists in this repository's pattern: a release's notes are its `CHANGELOG.md` section, which the `release` job publishes. None was written.

**Gates, on this macOS machine:** `make markdownlint links-check changelog-check docs-check` exit 0 ("0 issues", "0 problem(s), 1680 relative link(s)", "0 problem(s)", "0 violation(s)"). The records and scan gates ran before the commit; their exits are in the handoff.

Not done in this pass, by the PLAN's order: Phase 4 (the three-host run, the push, the tag, which are the owner's). No push, tag or release was made.

### Phase 4, pass 1 (2026-12-28), the pre-push runs

The coordinator's brief named Phase 4 under the owner's approval above. `HEAD` was `274097f`. Go toolchain `go1.27.5`. Step 1 of the phase ran on the three hosts.

* **Linux machine:** the gate exited 0; `go test -race` exited 0; `env GOMAXPROCS=2 go test -race -count=50 -timeout 60m -run '_0105$' ./llmprovider/auth ./llmprovider/catalog ./llmprovider/providers/openai` exited 0 at the full count of 50; `python3 -B tools/denyscan.py` found nothing.
* **This macOS machine:** `python3 -B tools/gate.py` exited 0, "30 of 30 passed".
* **Windows laptop, first run:** `catalog.test.exe` was refused with "Access is denied" right after it was linked under `-race -cover`. `internal/transport` passed. `tools/gate.py` could not make its scratch clone (exit 2).
* **API:** `python3 -B tools/apidiff.py v1.36.0` exited 0 and printed exactly five "added" lines (LB19's), nothing else; `make api-check` exited 0; `make changelog-check` exited 0.

### Phase 4, pass 2 (2026-12-28), the Windows diagnosis

A read-only diagnosis compared `v1.36.0` with `274097f` on the Windows laptop. No file under `scripts/` changed since `v1.36.0`. Findings, each Windows-only:

1. `pre-add-check`: `scripts/go-precheck.sh` passes every tracked `.go` file to one `gofmt -l` call, about 52,000 path characters against the 32,767-character command-line limit ("Argument list too long"; the base list is also over the limit); and the catalog build failure of item 2.
2. `test-race-cover`: the antivirus refuses the freshly linked `catalog.test.exe` ("Access is denied"); intermittent, no code cause.
3. `parity-check`: `scripts/check_parity_map.py` runs `go doc -all` with no encoding, so Windows decodes its UTF-8 output as cp1252, the reader thread dies and `doc.splitlines()` fails on `None`.
4. `tables-check`: `scripts/check_tables.py` lists imports for the host's GOOS and for windows only, so a unix-tagged package (`wizard/settle_unix.go`) is in neither list on a Windows host.
5. `gate-selftest`: 15 failures and 1 error at head, a subset of the base's 27 and 1 (the base's extra changelog cases come from checking out the tag itself); causes are items 3 and 4 plus an unreadable-file `chmod` that does nothing on Windows, three `go-precheck` tests, and cp1252 and path-separator defects in the changelog tests.
6. `markdownlint`: `tools/gate.py` sets `MARKDOWNLINT=markdownlint-cli2`, a locally installed binary the laptop lacks (exit 127); the Makefile's own default is `npx`.
7. `tools-test`: 8 failures at both versions (temp-folder cleanup of read-only or open files, CRLF output, cp1252-decoded records, clone removal); head has two fewer errors than base (0104 repaired them).
8. The gate-copy cleanup: `tools/_common.py` calls `shutil.rmtree` with no error handler, which fails on read-only git object files. Unchanged since `v1.36.0`.

None is new at head, and none comes from 0105 or 0102. The only head-versus-base differences are improvements. The Windows gate does not pass at `v1.36.0` either, so the PLAN's "gate.py green on the Windows laptop" was never met by an earlier release.

### Phase 4, pass 3 (2026-12-28), the antivirus exclusion and the Windows evidence

The owner added an antivirus exclusion for the Go build temp folder on 2026-12-28. On the Windows laptop, then:

* `go test ./...` exited 0 (every package `ok`, the wizard's included); `go -C authcontract test ./...` exited 0;
* `go test -race -cover -count=1 ./llmprovider/catalog` printed `ok`, coverage 96.2%, exit 0. One run: the refusal is intermittent, so this does not prove it fixed;
* `python3 -B tools/gate.py`: "23 of 30 passed". The seven failures are items 1 to 7 above, and the gate-copy cleanup (item 8) also fails.

**Deviation (2026-12-28): the Windows gate is not green.**

* **Required:** Phase 4 step 1 and the Acceptance bullet: `python3 -B tools/gate.py` on the Windows laptop, "the three-host run green".
* **Found:** the evidence above; every failure is a Windows-only tooling defect that fails the same way at `v1.36.0`.
* **Ruling (owner, 2026-12-28), verbatim:** "Ship now + Windows tooling record (Recommended)". The Windows evidence for this release is `go test`, `authcontract` and `catalog -race -cover` green. The release prep is committed; the coordinator then pushes, waits for macOS CI and tags.
* **Follow-up, outside this record:** a new record, "Windows tooling parity for the repository's gate and scripts", opened by the coordinator, covers items 1 to 8.

The Acceptance bullet is annotated in place. Steps 2 and 3 are done: `CHANGELOG.md` holds `## [v1.37.0] - 2026-12-28` with the compare links `v1.36.0...v1.37.0` and `v1.37.0...HEAD`, and `README.md`'s status line reads `v1.37.0`. Steps 4 to 9 (the push, CI, the tag, the proxy check, closing this PLAN, the hand-off) are not done here. No push, tag or release was made.

### Phase 4, release (2026-12-28)

Steps 4 to 8 ran after the pass 3 deviation above. Push history on `main`:

* `37cb112` `chore(release): prepare v1.37.0`: the CHANGELOG section and the README status line (Phase 4 steps 2 and 3).
* The first CI run on `37cb112` failed in a 0102 test: a coin-flip `select` in the discover-endpoints test. It was fixed in `cfd563c` (`fix(chatcompat): stop flaky barrier check in discover endpoints test`) under record 0102, not under this record.
* macOS runner unavailability: a macOS CI job got no GitHub runner. It was retried on the owner's rule (no tag without a macOS run that passed; retries staggered, not waved through).

The pushed head is `cfd563c`, which is the `v1.37.0` tag. Evidence:

* CI run 52428047262 on `cfd563c`: the `validate` job succeeded on `macos-15`, `windows-2025` and `ubuntu-24.04`; the `release` job succeeded.
* GitHub release `v1.37.0`: not a draft, not a prerelease, published 2026-12-29T02:01:46Z.
* `go list -m -json github.com/maccavelli/go-llmprovider-sdk@v1.37.0`: `Version` `v1.37.0`, `Time` 2026-12-28T21:35:06Z, `Origin.Hash` `cfd563c7dfc72fa13d04c9443b1bc368a45461b3`, `Ref` `refs/tags/v1.37.0`.
* Release logs are kept outside the repository (not committed).

Owner authorization for the tag, quoted from the coordinator session in that turn: "Tag and push v1.37.0 (Recommended)". The tag push triggered the release job; no session grant covered it.

Completion criteria, checked against this record:

* Step 1 (three hosts, before the push): met as annotated in the Acceptance bullet by the pass 3 deviation (owner ruling 2026-12-28, "Ship now + Windows tooling record (Recommended)"). Linux and macOS runs green; the Windows gate is 23 of 30, its failures tracked in the new record 0106 (`0106-PLAN-windows-tooling-parity-for-the-gate-and-scripts.md`, opened by the coordinator).
* Step 2 (`apidiff` against `v1.36.0`, five added lines): met in pass 1.
* Step 3 (CHANGELOG and README): met, `## [v1.37.0] - 2026-12-28` committed in `37cb112`.
* Step 4 (disclosure guard) and step 5 (CI on the pushed commit, macOS jobs included): met, run 52428047262 above.
* Step 6 (owner tags `v1.37.0`): met, owner ruling quoted above.
* Step 7 (proxy serves `v1.37.0`): met, `go list -m -json` above.
* Acceptance: CI green on the commit and on the tag, and the proxy serves the release: met. "The three-host run green" is met by the annotated deviation.
* Step 8 (this PLAN `complete`): met by this entry. The MADR's Confirmation section is mapped to the runs in passes 1 to 3 and the CI and proxy evidence above.

Step 9, hand-off to the coordinator: the release, `v1.37.0`, and both contracts (MADR D1, D4); the event pattern of LB5 and LB6; LB-Q2's session seam; the test-only option hook that gobble's 0095 amendment adds and that carries `catalog.WithListingContext` and the session seam; the filename that replaces gobble's R40 placeholder; and the bump that also brings `v1.36.0` and 0102's Phase 1 (LB-Q3). The coordinator reports that gobble 0095 P7 has started (step 9 is the gobble hand-off, and gobble's P7 is in progress as of this entry).

Status: `complete` (2026-12-28). This entry makes no push or tag. The commit of this PLAN and `docs/README.md` is local to `main`.
