---
status: in-progress
date: 2026-12-29
associated-madr: "0107-MADR-injectable-kilo-verify-bound.md"
---

<!-- markdownlint-disable MD013 MD024 -->

# Implement the Injectable Kilo Verify Bound

Associated MADR: [0107-MADR-injectable-kilo-verify-bound.md](0107-MADR-injectable-kilo-verify-bound.md)

*(2026-12-29, first draft, records only. ~~Nothing runs until the MADR's open rows VB-Q1, VB-Q2 and VB-Q3 are ruled, the MADR is `accepted`, and the owner approves this PLAN.~~ The owner ruled all three and approved this PLAN on 2026-12-29 ("Execution record"); the MADR is `accepted`. This PLAN stays `proposed` until the build starts. The steps below are restated for the rulings: VB-Q1 "New auth seam" (`auth.WithRequestContext`), VB-Q2 "Ship inside 0102's v1.38.0", VB-Q3 "Convert it here".)*

## Goal

Add `signin.WithVerifyContext`, an experimental shared option whose function makes the context `signin.VerifyKilo`'s check runs under, with the 10 s default, its requests and its results unchanged; add `auth.WithRequestContext`, a v1 shared option whose function makes the context `auth.KiloProfile`'s request runs under in place of its 30 s bound, with that default unchanged; convert `TestVerifyKilo_Stall_0080` through them; land on `main` and ship in 0102's `v1.38.0`, with no release of its own; and hand the seam to gobble-cli, whose `0095-PLAN-wall-clock-free-tests.md` P7 bumps its pin to `v1.38.0`, passes both options and converts the stalled subtest of `TestSignInRunKiloKeyVerified`.

## Scope

### In scope

* `llmprovider/x/signin`: `WithVerifyContext`, its unexported value type, `VerifyKilo`'s read of it and its doc (MADR D1, D2), `verify_context_0107_test.go`, and `TestVerifyKilo_Stall_0080` in `verify_review_0080_test.go` (MADR VB-Q3, ruled).
* `llmprovider/auth` (MADR D1b, VB-Q1 ruled): `WithRequestContext`, its unexported value type, `KiloProfile`'s read of it, the variant of `doBounded` that takes the function, its doc, `request_context_0107_test.go` and `kilo_profile_bound_0107_test.go`. ~~`internal/kiloendpoint`'s marker and `internal/signinflow`'s helper~~: dropped by the ruling (MADR D2); neither package is edited.
* Docs in Phase 2: `CHANGELOG.md` (`[Unreleased]`, **Added**, two entries, ~~and nothing else~~ *(2026-12-29, pass 4)* and **Changed**, the behaviour changes a caller sees with neither option (VB41, VB43, VB44, VB46, *(pass 5)* VB47, *(2026-12-30, pass 6)* VB48), as Phase 2, step 1, lists them), `docs/guides/api-standards.md` (R17's list, two names, by a dated amendment), `docs/architecture.md` (`:155`, `:1552-1562`), `README.md` (`:534-548`), `docs/README.md` (this pair's rows and statuses).
* This pair: execution record, deviations, statuses.

### Out of scope

* Every file of 0102's scope (`internal/probebound`, `llmprovider/providers/chatcompat`, `wizard`) and of 0106's (`tools/`, `scripts/`, `Makefile`, `.gitattributes`, `.github/workflows/`) (MADR VB23).
* The wizard's Kilo check, `signin.Start`'s bounds and every other auth request's 30 s (MADR VB25, VB26).
* gobble-cli: its pin bump, its hook and its test are its own record's.
* The release, tag and push: 0102's, in its Phase 3 (MADR VB-Q2). This PLAN makes no version section, tag or `README.md` status-line change.

## Rules for every phase

* **Approval.** A phase starts only after the owner's word (`proceed`, `execute the plan` or `do phase N`), with the MADR `accepted`. A phase that finds a decided row wrong stops, records a dated deviation here and an amendment in the MADR, and waits for a ruling.
* **Red first, with plants.** Each new test is written before its code and seen to fail at the code that lacks it: `python3 -B tools/redgreen.py SPEC.json --expect fail` on a scratch clone, then `--expect pass` with the code. Each plant below runs with `python3 -B tools/plant.py SPEC.json` on a scratch clone, never in the tree, and its FAIL line is recorded in the execution record.
* **No wall clock decides a test (MADR VB21).** New tests wait on events only; no `time.After`, `time.Sleep`, `time.NewTimer` or bounded `select` decides one. A hang is reported by `go test -timeout`, which every command below passes explicitly. `synctest` holds only in-memory tests.
* **Hosts (the coordinator's ruling of 2026-12-20, "Full host runs before pushes", widened the same day).** A phase gates on one host. Light checks and single-package tests run on this macOS machine. Heavy runs go through `~/.agents/skills/available-dev-hosts/scripts/run-on-host`; the race repeats of the new tests run on the Linux machine with `run-on-host --host <the Linux machine> --race --with-git`, and on this macOS machine with `~/.agents/skills/available-dev-hosts/scripts/run-heavy`. Never WSL (`--no-wsl` wherever `--need` picks); one heavy run per host at a time. The three-host run happens once, in 0102's release run before its push, which covers this PLAN's tests (Phase 3).
* **Checks before staging,** each exit status captured before any filter: `make pre-add-check FILES="..."` for Go files; `python3 -B tools/gate.py` through `run-on-host --need any --no-wsl --with-git --`; `make records-check markdownlint links-check disclosure-check`; `python3 -B tools/recordlint.py --changed`; `python3 -B tools/denyscan.py --changed`; `python3 -B tools/apidiff.py v1.37.0` (VB20).
* **Stage, then the owner commits** with `git commit --no-edit`. No tag and no push without the owner's word in that turn.
* **Stop conditions.** A cited fact of the MADR no longer holds at `HEAD`; an existing test must change to pass (except `TestVerifyKilo_Stall_0080`, ruled by VB-Q3); `apidiff` differs from its Phase 0 baseline by anything but VB20's two lines; a new test passes before its code; a plant is not caught; a file of 0102's or 0106's scope, or of another stream's uncommitted set, is in the way (VB23); `internal/kiloendpoint` or `internal/signinflow` needs an edit (the ruling dropped the marker); `make contract-check` changes for a reason this PLAN does not name; a third build pass on one phase. On any, stop and record a dated deviation here.

## Ordering with 0102 and 0106

* **0102** (`in-progress`, Phases 1b, 2 and 3 pending, released as `v1.38.0`). 0107 ships in that release (MADR VB-Q2), so the two commit to `main` in either order. No Go file overlaps. The shared documents (`CHANGELOG.md`, `README.md`, `docs/architecture.md`, `docs/guides/api-standards.md`, `docs/README.md`) have one writer at a time: whichever stream's phase runs second re-reads them at `HEAD` first. 0102's PLAN carries a dated cross-reference note in its Phase 3 (written 2026-12-29): its `apidiff` list gains this PLAN's two lines, its `[Unreleased]` holds this PLAN's two **Added** entries and *(2026-12-29, pass 4)* its **Changed** entries for VB41, VB43, VB44, VB46, *(pass 5)* VB47 and *(2026-12-30, pass 6)* VB48 (Phase 2, step 1) when it writes the section, and its three-host run covers `-run '_0107$'`.
* **0106** (`accepted`, approved, building after `v1.37.0`; no release, its WT-Q3). It edits the tooling this PLAN's gates run. No file overlaps except `docs/README.md`'s rows. Its commits may land on `main` before or during this PLAN; they change no package. Which version of `tools/gate.py` a gate runs is whatever `HEAD` holds, recorded in the execution record.

## Implementation Steps

### Phase 0: re-ground (records only)

Exit criterion: no blocker; every cited line holds at `HEAD` or is restated by a dated amendment; the MADR `accepted` (done 2026-12-29, VB-Q1 to VB-Q3 ruled and recorded as decided rows) and this PLAN approved (done 2026-12-29); the `apidiff` baseline recorded.

1. `git status --porcelain` and `git log --oneline -5`: record `HEAD`; list every uncommitted file and the stream it belongs to (0106's records and, if it has started, its tooling); none may be in this PLAN's scope.
2. `git tag --sort=-v:refname --list 'v1.3*'` and `git ls-remote --tags origin 'v1.3*'`: the latest tag is `v1.37.0`, and `v1.38.0` does not exist locally or on the remote (0107 ships in it, VB-Q2). `git log --oneline v1.37.0..HEAD`: list each commit and its stream (records, 0106's tooling, or 0102's later phases); none touches this PLAN's files.
3. Re-read each file:line the MADR cites (C1 to C9, G1 to G6, D2, VB1 to VB27) at `HEAD`, and restate any that moved. gobble's lines are re-read at gobble's head of the day, on the branch that carries its P7.
4. `rg -n 'verifyLimit' llmprovider/x/signin`: the variable, one use in source (`verify.go:80`), and the test export. `rg -n 'authRequestTimeout' llmprovider/auth`: the variable, `doBounded`, and the tests that shorten it.
5. `python3 -B tools/apidiff.py v1.37.0` on `HEAD` before any code, saved as the **baseline** (VB20): it lists nothing if no 0102 Phase 1b to 3 commit is on `main`, and those commits' names if one is; Phase 1's end check is the difference from it.
6. Probe, on a scratch copy outside the tree: one `synctest.Test` running `signin.VerifyKilo` with an in-memory stalling transport given by `llmprovider.WithHTTPClient`, recording the profile request's deadline. It must equal the bubble's start plus exactly 10 s, and `VerifyKilo` must return nil when the bubble's clock reaches it (VB1's method). If the bubble cannot hold the check, stop: VB1's method is re-decided before any code.
7. Probe, on the same scratch copy: the same bubble with `verifyLimit` set to an hour through `SetVerifyLimit`; the request's deadline must be start plus exactly 30 s, which shows C4's bound beneath (VB1's `hour_default`). And the other half: a `KiloProfile` call given a hand-made shared option named `auth.WithRequestContext` changes nothing before the code exists (VB28's red state).
8. Read 0102's and 0106's PLAN statuses and record which shared document each pending phase edits (Ordering).
9. Record the pass here. A row found open or new at this step goes to the owner in one prompt, and this PLAN is amended with its outcome before Phase 1.
10. *(2026-12-29.)* `rg -n 'doBounded\(' llmprovider/auth` lists the nine call sites of MADR C10 and `rg -n 'ResolveOptions' llmprovider/auth` only `KiloProfile`'s; `authcontract/` and `scripts/check_contract.py` name neither `KiloProfile` nor `auth`'s options (a `make contract-check` run before any code is the baseline); gobble's `llm/provider` imports `auth` or can (the hand-off's premise). Any difference is a stop.

### Test helpers

* **`eventBound`**, copied from `0105-PLAN-injectable-model-listing-bound.md` ("Test helpers") into `verify_context_0107_test.go`: a context derived from `parent` that the test ends at an event, whose `Err` is then `context.DeadlineExceeded`; its `CancelFunc` closes a channel the test reads as "the check has ended". Its own test, `TestEventBound_0107`, as 0105's `TestEventBound_0105`. Plant PL-EB.
* **The held transport and the stalling transport**, as the MADR's state-table preamble defines them, in the same file. A marker recorder function, as 0105's, puts a marker value on each context `fn` makes, so a test reads which call's context each request carries.

### Phase 1: the two options and the check, red first, with plants (VB1 to VB21, VB28 to VB40, VB-Q1, VB-Q3)

Exit criterion: no blocker; every row of this phase tested; every plant caught; every existing test of `x/signin`, `internal/signinflow`, `internal/kiloendpoint` and `auth` green unchanged (except `TestVerifyKilo_Stall_0080`, converted); `apidiff` against `v1.37.0` differs from the Phase 0 baseline by VB20's two lines and nothing else; `make contract-check` exit 0.

1. Write `llmprovider/x/signin/verify_context_0107_test.go` (the map below) with the helpers, and `llmprovider/auth/request_context_0107_test.go` and `kilo_profile_bound_0107_test.go` (VB19's auth half, VB28 to VB33, VB36 to VB40); see each fail on a scratch clone at `HEAD` (`redgreen.py --expect fail`). The deadline tests (VB1, VB4, VB19, VB28, VB29, VB35, VB38) run in `synctest` bubbles.
2. `x/signin`: `WithVerifyContext` as `llmprovider.SharedOption("signin.WithVerifyContext", &verifyContext{fn})`; `VerifyKilo` resolves the options after `CheckKiloOptions` and takes the last value; the default function `context.WithTimeout(parent, verifyLimit)`; the nil-context check (an error matching `ErrInvalidRequest` naming `signin.WithVerifyContext`, after calling a returned `CancelFunc`) and the nil-cancel skip.
3. `llmprovider/auth`: `WithRequestContext` as `llmprovider.SharedOption("auth.WithRequestContext", &requestContext{fn})`; `KiloProfile` takes the last value among its resolved options; a variant of `doBounded` that takes the function (default `context.WithTimeout(parent, authRequestTimeout)`), with the already-ended check before sending, the nil-context error and nil-cancel skip, and the cancel on body close or send failure; `doBounded` and the eight other call sites unchanged. `x/signin` adds nothing for it: `VerifyKilo` passes its options through as today (MADR D2).
4. `TestVerifyKilo_Stall_0080` (VB-Q3, ruled): both options given; its first case ends an `eventBound` at the stalled request and asserts nil, one request and the `CancelFunc`; its second cancels the caller at the stalled request and asserts the caller's error, not nil. The two `took` assertions (`verify_review_0080_test.go:45-46`, `:59-60`) and the 3 s guards go; `-timeout` is the hang guard. Seen red on a scratch clone against a stub that never calls `fn`.
5. Doc comments: `WithVerifyContext` and `WithRequestContext` (every bullet of MADR D1 and D1b, R51's concurrency sentence, R52's error kinds), `VerifyKilo` where it states the 10 s (`verify.go:31-32`, `:54-55`, `:65-67`), and `KiloProfile`'s "A request is bound by 30 s." (`kilo_device.go:183`), which names the option and stays true without it (MADR VB22, VB40).
6. `redgreen.py --expect pass`; the plants below; the checks before staging; the gates below. Stage; the owner commits.

### Phase 2: docs and the changelog (VB22)

Exit criterion: `make docs-check links-check markdownlint changelog-check` exit 0; every place that states `VerifyKilo`'s 10 s names the option; no known doc gap unreported.

1. `CHANGELOG.md`, under `[Unreleased]`, **Added**, two entries: `signin.WithVerifyContext`, experimental like its package, whose function makes the context `signin.VerifyKilo`'s check runs under (without it the check is bounded at 10 s, as before); and `auth.WithRequestContext`, whose function makes the context `auth.KiloProfile`'s request runs under in place of its 30 s bound, with a link to this pair's MADR, relative to `CHANGELOG.md`. No existing exported name changes. ~~*(Added 2026-12-29, pass 3.)* The entry also says that `signin.VerifyKilo` refuses a key holding a control character (VB44).~~ *(2026-12-29, pass 4.)* The two **Added** entries are not the whole of it: under **Changed**, the section names every behaviour change a caller sees with neither option:
    * VB41: `signin.VerifyKilo` returns any error of the profile read that matches `llmprovider.ErrInvalidRequest` and is not an `*llmprovider.APIError`, one from a caller's own transport included, where it returned nil;
    * VB43: a base URL from which no profile URL can be built is such an error from `signin.VerifyKilo`, where it returned nil, and the error of v1 `auth.KiloProfile` for it now matches `llmprovider.ErrInvalidRequest`, a change of its class;
    * VB44: `signin.VerifyKilo` refuses a key holding a control character, with or without an organization;
    * VB46: a key that embeds its own URL from which no profile URL can be built is treated as VB43's base URL is, by `signin.VerifyKilo` and by `auth.KiloProfile`, whose error for it changes class the same way.
    * *(2026-12-29, pass 5.)* VB47, a security-relevant change: a Kilo key that begins as a URL (`{scheme}://`) and is not `{http or https URL}:{secret}` with a URL that can be read is now sent nowhere. Before, the whole key, its secret included, went to the configured or the default Kilo origin. `signin.VerifyKilo`, `auth.KiloProfile`, the Kilo provider's requests and `catalog`'s listing functions refuse it with `llmprovider.ErrInvalidRequest` (`catalog.List` in `Catalog.Err`), before any request.
    * *(2026-12-30, pass 6.)* VB48, security-relevant, in the same entry: such a key whose URL names a user, or that holds `@` after the first `:` following `://`, is refused too. Before, `https://user:password@host:secret` sent the whole key to the host `user`. Cost: a URL with a port and `@` in its path, and a secret holding `@`, are refused.

   0102's Phase 2 may have written the same section: re-read it at `HEAD` and add, never rewrite.
2. `docs/guides/api-standards.md`: R17's list of shared options gains `signin.WithVerifyContext` (marked experimental) and `auth.WithRequestContext`, by a dated amendment citing the MADR.
3. `docs/architecture.md` (`:155`, `:1552-1562`) and `README.md` (`:534-548`): where they state the 10 s, name the option.
4. The checks before staging (`tools/gate.py --markdown` if the phase holds only Markdown). Stage; the owner commits.

### Phase 3: gate and hand-off to 0102's release (MADR VB-Q2; no tag, no version section)

Exit criterion: Phases 1 and 2 committed on `main` by the owner; VB20's two lines confirmed; 0102's PLAN carries the cross-reference note; and, once 0102 tags `v1.38.0` and the proxy serves it, the MADR's Confirmation mapped to the runs. This PLAN becomes `complete` then, not before.

1. `make api-check` and `python3 -B tools/apidiff.py v1.37.0`, compared with the Phase 0 baseline: exactly VB20's two lines more, nothing else.
2. `CHANGELOG.md` keeps the two **Added** entries and *(2026-12-29, pass 4)* step 1's **Changed** entries under `[Unreleased]`; 0102's Phase 3, step 2, turns the section into `## [v1.38.0] - <date>` with its compare links and the `README.md` status line. This PLAN writes none of that. `v1.37.0`'s sentence about `v1.38.0` stays as is.
3. The three-host run, the disclosure guard, the push, CI, the tag and the proxy check are 0102's Phase 3 (steps 1 to 5), which carries the cross-reference note of 2026-12-29: its host run includes `env GOMAXPROCS=2 go test -race -count=50 -timeout 60m -run '_0107$' ./llmprovider/x/signin ./llmprovider/auth` on this macOS machine and the Linux machine (a lower count only if the Linux machine cannot finish inside its cap, recorded with the reason), and its Windows evidence is as that PLAN defines it. The coordinator is told when 0107's phases are committed, so the note's conditions are met before that run.
4. After `v1.38.0` is served by the proxy (`go list -m -json github.com/maccavelli/go-llmprovider-sdk@v1.38.0`, 0102's step 5): this PLAN `complete`, the MADR's Confirmation mapped to the runs above, staged; the owner commits.

### Phase 4: the gobble hand-off

Exit criterion: the coordinator holds the hand-off below.

* the release, `v1.38.0` (0102's), and the contract (MADR D1, D1b, D2); gobble's pin bump waits for it (MADR VB-Q2), from `v1.37.0` to `v1.38.0`, which also brings 0102's own changes;
* the pattern for the stalled subtest: both `signin.WithVerifyContext` and `auth.WithRequestContext` with `fn` returning `context.WithCancel(parent)`, so the caller's cancel at the held profile request is the only end of the check and the request carries no deadline (MADR G5, VB12); one option alone leaves the other bound (VB35);
* that `checkListing` passes only `o.sdkOptions()` to `VerifyKilo` (gobble `signinrun.go:264`), so gobble needs a test-only hook there, nil in production and set only through `export_test.go`, as `testListOptions` and `testSessionHook` are (MADR G2), carrying both options; which hook is gobble's amendment;
* the filename to cite for the seam in gobble's 0095, closing its P7 classification item;
* that `v1.38.0` brings gobble only what 0102 and 0107 add (VB20's two lines; 0106's tooling changes no package).

### Phase gates (Phase 1)

| Gate | Command | Where |
| :--- | :--- | :--- |
| pre-add | `make pre-add-check FILES="<the phase's Go files>"` | this macOS machine |
| package tests | `go test -count=1 -timeout 15m ./llmprovider/x/signin ./internal/signinflow ./internal/kiloendpoint ./llmprovider/auth` | this macOS machine (single packages) |
| contract | `make contract-check` | this macOS machine |
| race | `run-on-host --host <the Linux machine> --race --with-git -- go test -race -count=1 -timeout 30m <the phase's packages>` | the Linux machine |
| repeat-race | `run-heavy -- env GOMAXPROCS=2 go test -race -count=50 -timeout 60m -run '_0107$' ./llmprovider/x/signin ./llmprovider/auth`, and the same through `run-on-host --host <the Linux machine> --race --with-git` | this macOS machine, then the Linux machine |
| gate | `run-on-host --need any --no-wsl --with-git -- python3 -B tools/gate.py` | the host `pick-host` chooses |
| plants | `run-heavy -- python3 -B tools/plant.py <spec>`, with `-timeout 120s` for the plants that end in a hang | this macOS machine (scratch clone) |
| API | `python3 -B tools/apidiff.py v1.37.0` | this macOS machine |

## Verification

### Row-to-test map

| Row | Test | Package | Phase |
| :--- | :--- | :--- | :--- |
| VB0 | VB1 to VB40 | - | 1 to 3 |
| VB1 | `TestVerifyContext_DefaultIsTenSeconds_0107` (subtests `default`, `hour_default`); `TestVerifyLimitStartsAtTheDefault_0080` unchanged | x/signin | 1 |
| VB2 | `TestVerifyContext_NilIsTheDefault_0107` | x/signin | 1 |
| VB3 | `TestVerifyContext_AlreadyOver_0107` (subtests `zero`, `negative`) | x/signin | 1 |
| VB4 | `TestVerifyContext_LongBound_0107` (subtests `accepted`, `refused`, `verify_only`) | x/signin | 1 |
| VB5 | `TestVerifyContext_NoDeadline_0107` (both options) | x/signin | 1 |
| VB6, VB7 | `TestVerifyContext_EndsOnTheTestsEvent_0107` (subtests `deadline`, `canceled`) | x/signin | 1 |
| VB8 | `TestVerifyContext_CallerCancel_0107` (subtests `default_bound`, `no_deadline`) | x/signin | 1 |
| VB9, VB10 | `TestVerifyContext_CallerAfterBound_0107` (subtests `before_return`, `after_return`) | x/signin | 1 |
| VB11 | `TestVerifyContext_CallerDoneAtEntry_0107` | x/signin | 1 |
| VB12 | `TestVerifyContext_StalledProfileCancel_0107` | x/signin | 1 |
| VB13 | `TestVerifyContext_NilContext_0107` | x/signin | 1 |
| VB14 | `TestVerifyContext_NilCancel_0107` | x/signin | 1 |
| VB15 | `TestVerifyContext_LastWinsAndScoped_0107` | x/signin | 1 |
| VB16 | `TestVerifyContext_RefusedOptions_0107` | x/signin | 1 |
| VB17 | `TestVerifyContext_Organization_0107` | x/signin | 1 |
| VB18 | `TestVerifyContext_Concurrent_0107`, repeated `GOMAXPROCS=2 go test -race -count=50` | x/signin | 1, 3 |
| VB19 | `TestVerifyContext_IgnoredElsewhere_0107` (x/signin); `TestRequestContext_IgnoredElsewhere_0107` (auth) | x/signin; auth | 1 |
| VB20 | `make api-check`; `tools/apidiff.py v1.37.0` against the Phase 0 baseline (two lines) | - | 1 to 3 |
| VB21 | `rg -n 'time\.After\|time\.Sleep\|NewTimer' -g '*_0107_test.go'` finds nothing | - | 1 |
| VB22 | `TestVerifyContext_DocRule_0107`; `make docs-check links-check markdownlint changelog-check` | x/signin; - | 1, 2 |
| VB23 | Phase 0 steps 1, 2 and 8, and each phase's `git status` check | - | 0 to 3 |
| VB28 | `TestKiloProfile_RequestBoundKept_0107` (subtests `no_option`, `unrelated_option`) | auth | 1 |
| VB29 | `TestRequestContext_NilIsTheDefault_0107` | auth | 1 |
| VB30 | `TestRequestContext_AlreadyOver_0107` (subtests `zero`, `canceled`) | auth | 1 |
| VB31 | `TestRequestContext_NilContext_0107` | auth | 1 |
| VB32 | `TestRequestContext_NilCancel_0107` | auth | 1 |
| VB33 | `TestRequestContext_CancelOnce_0107` (subtests `ok`, `unauthorized`, `send_error`, `bad_body`) | auth | 1 |
| VB34 | `TestVerifyContext_BothOptions_0107` (subtests `verify_first`, `auth_first`, `verify_ends`, `auth_ends`) | x/signin | 1 |
| VB35 | `TestVerifyContext_OneOfTwo_0107` (subtests `auth_only`, `verify_only`) | x/signin | 1 |
| VB36 | `TestRequestContext_CallerCancel_0107` | auth | 1 |
| VB37 | `TestRequestContext_LastWinsAndScoped_0107` | auth | 1 |
| VB38 | `TestRequestBound_OtherCallersKept_0107`; the existing `authRequestTimeout` tests; `rg -n 'requestContext' llmprovider/auth` | auth | 1 |
| VB39 | `TestRequestContext_Concurrent_0107`, repeated `GOMAXPROCS=2 go test -race -count=50` | auth | 1, 3 |
| VB40 | `TestRequestContext_DocRule_0107` | auth | 1 |
| VB-Q1 | VB4, VB5, VB12, VB19, VB28 to VB40 | x/signin; auth | 1 |
| VB-Q2 | Phase 0 step 2; Phase 3 (hand-off) and 0102's release | - | 0, 3 |
| VB-Q3 | `TestVerifyKilo_Stall_0080`, converted | x/signin | 1 |
| VB41 | `TestVerifyContext_RequestNilContext_0107` *(pass 2)* | x/signin | 1 |
| VB42 | `TestVerifyContext_ServiceBadRequest_0107` *(pass 2)* | x/signin | 1 |
| VB43 | `TestVerifyContext_UnbuildableProfileURL_0107` *(pass 2)* | x/signin | 1 |
| VB44 | `TestVerifyContext_ControlCharKey_0107` *(pass 3)* | x/signin | 1 |
| VB45 | `TestVerifyContext_OtherScheme_0107` *(pass 3)* | x/signin | 1 |
| VB46 | `TestVerifyContext_EmbeddedProfileURL_0107` *(pass 4)* | x/signin | 1 |
| VB47 | `TestVerifyContext_UnreadableEmbeddedURL_0107`, `TestVerifyContext_PlainKeys_0107`, `TestKilo_UnreadableEmbeddedURL_0107`, `TestKiloListing_UnreadableEmbeddedURL_0107` *(pass 5)* | x/signin; providers/kilo; catalog | 1 |
| VB48 | `TestVerifyContext_UnreadableEmbeddedURL_0107`, `TestVerifyContext_AtBeforeAnyColon_0107`, `TestKilo_UnreadableEmbeddedURL_0107`, `TestKiloListing_UnreadableEmbeddedURL_0107` *(2026-12-30, pass 6)* | x/signin; providers/kilo; catalog | 1 |
| helper | `TestEventBound_0107` | x/signin | 1 |

### Plants

Each runs on a scratch clone through `tools/plant.py`; "hang" plants pass `-timeout 120s`, so `go test` names the hung test.

| Plant | Row | Breach planted | Caught by |
| :--- | :--- | :--- | :--- |
| PV1 | VB1 | the default 11 s | `DefaultIsTenSeconds`, the exact value |
| PV2 | VB2 | a nil `fn` refused with `ErrInvalidRequest` | `NilIsTheDefault` |
| PV3 | VB3 | the check before the read removed (`kilo.go:116-118`) | `AlreadyOver`: a request recorded |
| PV4 | VB4 | the site keeps `verifyLimit` when the option is given | `LongBound`: the deadline is 10 s |
| PV5 | VB5, VB12, VB-Q1 | `doBounded`'s 30 s applied beneath the auth option's context (its function ignored) | `NoDeadline`, `StalledProfileCancel`: the request has a deadline |
| PL-Q1b | VB1, VB35 | `VerifyKilo` adds an `auth.WithRequestContext` of its own (in place of the dropped marker) | `DefaultIsTenSeconds/hour_default`: the deadline is the hour, not 30 s; `OneOfTwo/verify_only` |
| PV6 | VB6 | the `CancelFunc` not called on return | `EndsOnTheTestsEvent/deadline`, its non-blocking check |
| PV7 | VB7 | the bound's `context.Canceled` returned as the error | `EndsOnTheTestsEvent/canceled` |
| PV8 | VB8 | the site passes `context.WithoutCancel(ctx)` to `fn` | `CallerCancel`: nil, ~~or a hang `-timeout` names~~ or a `synctest` deadlock *(pass 2)* |
| PV9 | VB9 | nil returned whenever the bound ended first | `CallerAfterBound/before_return` |
| PV11 | VB11 | `fn` skipped when `ctx` is done at entry | `CallerDoneAtEntry`: the call count |
| PV13 | VB13 | no nil-context check | `NilContext` panics and fails |
| PV14 | VB14 | the nil `CancelFunc` called | `NilCancel` panics and fails |
| PV15 | VB15 | the first option wins | `LastWinsAndScoped` |
| PV16 | VB16 | `fn` called before `CheckKiloOptions` | `RefusedOptions`: the count |
| PV17 | VB17 | the cancel not called on the organization path | `Organization` |
| PV18 | VB18 | an unsynchronised counter in the option's read | `Concurrent` under `-race` |
| PV19 | VB19 | `auth.KiloProfile` lifts its bound when it sees any shared option it does not know | `IgnoredElsewhere_0107`: the deadline is not 30 s |
| PV20 | VB20 | a further exported name | the VB20 check differs by one line more than two |
| PV21 | VB21 | a `time.After(2*time.Second)` in one new test | VB21's `rg` lists it |
| PV22 | VB22 | the option's sentence removed from `VerifyKilo`'s doc | `DocRule` (signin) |
| PA28 | VB28 | the bound lifted whenever the profile has any shared option | `RequestBoundKept/unrelated_option` |
| PA29 | VB29 | a nil `fn` lifts the bound | `RequestContext_NilIsTheDefault` |
| PA30 | VB30 | the already-ended check before sending removed | `AlreadyOver`: a request recorded |
| PA31 | VB31 | no nil-context check | `NilContext` panics and fails |
| PA32 | VB32 | the nil `CancelFunc` called | `NilCancel` panics and fails |
| PA33 | VB33 | the cancel called right after the send | `CancelOnce/ok`: the body read fails |
| PA34 | VB34 | the auth option applied to the caller's `ctx` in place of the request's parent | ~~`BothOptions/verify_ends` hangs; `-timeout` names it~~ *(pass 2)* `BothOptions/verify_first` and `auth_first`, the parent markers; `verify_ends`, a `synctest` deadlock |
| PA35 | VB35 | `VerifyKilo` adds the auth option itself whenever the verify option is given | `OneOfTwo/verify_only`: no deadline |
| PA36 | VB36 | `fn` given `context.WithoutCancel(parent)` | ~~`RequestContext_CallerCancel` hangs; `-timeout` names it~~ *(pass 2)* `RequestContext_CallerCancel`, a `synctest` deadlock |
| PA37 | VB37 | the first option wins | `LastWinsAndScoped` (auth) |
| PA38 | VB38 | `doBounded` itself lifts its bound for every caller | `OtherCallersKept` |
| PA39 | VB39 | an unsynchronised counter in the option's read | `RequestContext_Concurrent` under `-race` |
| PA40 | VB40 | the option's sentence removed from `KiloProfile`'s doc | `RequestContext_DocRule` |
| PV-Q3 | VB-Q3 | the converted stall test's first case given a stub that never calls `fn` | ~~`TestVerifyKilo_Stall_0080` hangs; `-timeout` names it~~ *(pass 2)* `TestVerifyKilo_Stall_0080`: "the option's function was never called" |
| PV31K | VB31, VB41 | the nil-context error also matching `context.Canceled` | `RequestNilContext`: the kind *(pass 2)* |
| PV41 | VB41 | the caller's-mistake check removed from `VerifyKilo` | `RequestNilContext/verify`, `/verify_with_both_options` *(pass 2)* |
| PV42 | VB42 | the `*APIError` condition dropped | `ServiceBadRequest` *(pass 2)* |
| PV43 | VB43 | the profile URL error left unclassed | `UnbuildableProfileURL` *(pass 2)* |
| PV44 | VB44 | the control character check removed | `ControlCharKey`: nil *(pass 3)* |
| PV45 | VB44 | `0x7f` not counted | `ControlCharKey/delete` *(pass 3)* |
| PV46 | VB44 | `0x7f` to `0x9f` counted | `ControlCharKey/allowed_next_line` *(pass 3)* |
| PV47 | VB44 | tab not counted | `ControlCharKey/tab` *(pass 3)* |
| PV48 | VB44 | the key checked only without an organization | `ControlCharKey`, `organization=org-1` *(pass 3)* |
| PV49 | VB45 | a scheme that is not HTTP refused | `OtherScheme` *(pass 3)* |
| PV50 | VB46 | the embedded URL's error left unclassed | `EmbeddedProfileURL`, the five refused subtests *(pass 4; retired in pass 5, its code gone)* |
| MUTv | VB13 | a nil verify context falls back to the parent | `NilContext`: nil and a request *(pass 4)* |
| MUTa | VB31, VB41 | a nil request context falls back to the parent | `RequestContext_NilContext`, `RequestNilContext`: nil and a request *(pass 4)* |
| PV51 to PV61 | VB47 | as "Phase 1, pass 5" lists them | the four VB47 tests *(pass 5)* |
| PV62 to PV64 | VB48 | as "Phase 1, pass 6" lists them | the VB48 refusal tests *(pass 6)* |
| PL-EB | helper | `eventBound.Err` returns `context.Canceled` after `end` | `TestEventBound_0107`; `EndsOnTheTestsEvent/deadline` |

### Acceptance

* Every row above tested, every plant caught, `apidiff` VB20's line, the three-host run of Phase 3 step 1 green as that step defines it, CI green on the commit and on the tag, the proxy serves the release.
* The MADR's Confirmation section mapped to the runs in the execution record.

## Rollout and Rollback

* **Rollout.** Additive: no caller changes until it passes an option. gobble adopts both after 0102's `v1.38.0` is served, in its own P7.
* **Before the push.** A phase found wrong after its commit is reverted by a new commit the owner makes; the agent names the commits and never runs a destructive command unasked.
* **After the push, before the tag.** A revert commit; 0102's release waits for it or goes without it, 0102's decision.
* **After the tag.** No tag is deleted or moved. A defect is fixed in a later patch release under an amendment here, or the section is marked `[YANKED]` through `scripts/check_changelog.py`'s `ACCEPTED`, with `gh release edit` an owner step (R53). gobble does not bump until the fixed version is served.

## Execution record

Started 2026-12-29 on the owner's word, quoted under "Owner approval (2026-12-29)": "Accept and approve, build now (Recommended)". This PLAN is `in-progress` from that word; Phases 0 and 1 were built in a scratch clone on branch `b0107` at `a7d6d25`.

### Phase 0, pass 1 (2026-12-29)

Records only, then probes on a scratch copy outside the tree. Result: no blocker, no open row.

1. **Step 1, the tree.** `HEAD` is `a7d6d25` (`docs(decisions): complete plan 0105 after v1.37.0 release`) on `main`. Uncommitted in the live tree: 0106's two records (untracked, another stream's, status `accepted` and `proposed`), this pair (untracked) and a dated note in 0102's PLAN (modified). No Go file, tool or workflow is uncommitted; none is in this PLAN's scope.
2. **Step 2, the tags.** `git tag --sort=-v:refname --list 'v1.3*'` gives `v1.37.0` first; `git ls-remote --tags origin 'v1.3*'` lists `v1.36.0` and `v1.37.0` and no `v1.38.0`. `git log --oneline v1.37.0..HEAD` is the one commit `a7d6d25`, records only.
3. **Step 3, the cited lines.** Every `file:line` of MADR C1 to C11 and D2 held at `a7d6d25`, among them `verify.go:12-15` and `:80` (the bound), `kilo.go:113-118` (the organization and ended-context checks), `kilo_device.go:183-202` (`KiloProfile`) and `request_bound.go:17-33`. Gobble's lines were re-read at `da02c70` on branch `p7`: `signinrun.go:262-267` (the `VerifyKilo` call with `o.sdkOptions()` only).
4. **Step 4.** `verifyLimit`: the variable, one use in source (`verify.go:80`), the test export. `authRequestTimeout`: the variable and `doBounded` only.
5. **Step 5, the baseline.** `python3 -B tools/apidiff.py v1.37.0` on `HEAD` before any code printed nothing (exit 0): no name of 0102's later phases is on `main`.
6. **Step 6, the 10 s probe** (scratch copy, `synctest`, in-memory stalling transport): the profile request's deadline was exactly the bubble's start plus 10 s, `VerifyKilo` returned nil after one request, the bubble's clock having reached it. VB1's method holds.
7. **Step 7, the 30 s probe** (same bubble): with `SetVerifyLimit(time.Hour)` and a hand-made shared option named `auth.WithRequestContext` (a value no reader knows), the request's deadline was exactly start plus 30 s: `doBounded`'s bound is beneath, and an unknown shared option changes nothing (VB28's red state).
8. **Step 8, the other streams.** 0102 is `in-progress` (Phases 1b to 3 pending; its Phase 3 edits `CHANGELOG.md`, `README.md`, `docs/architecture.md`, `docs/guides/api-standards.md` and `docs/README.md`, which this PLAN's Phase 2 also edits, one writer at a time); 0106's PLAN is `proposed`, its MADR `accepted`; it edits tooling and `docs/README.md` rows. The README rows of this pair were inserted after the 0105 PLAN row; the count line reads 223 (the two 0106 rows, if they land first, make it 225, which `scripts/check_records.py` checks).
9. **Step 9.** No row found open or new.
10. **Step 10, the `auth` surface.** `rg -n 'doBounded\(' llmprovider/auth` lists the nine call sites of C10 (`oauth_plan.go:363`, `oauth_revoke.go:79`, `kilo_device.go:141` and `:202`, `oauth_idtoken.go:216`, `oauth_loopback.go:435` and `:891`, `oauth_device.go:529` and `:549`); `rg -n 'ResolveOptions' llmprovider/auth` (source) lists `kilo_device.go:188` only. `make contract-check` before any code: exit 0, "authcontract, against authcontract/v0.1.0, 0 problem(s)"; `authcontract/` names neither `KiloProfile` nor `auth`'s options. Gobble's `llm/provider` (branch `p7`, `da02c70`) imports `llmprovider/auth` (`consent.go`, `list.go`, `login.go`) and `llmprovider/x/signin` (`list.go`), so the hand-off's premise holds: the test-only hook file can import `auth`.

### Phase 1, pass 1 (2026-12-29)

Resumed after a stop: the owner paused all work while this phase was being built, and a second agent finished it on the owner's "re-ground and resume", in the same scratch clone (`b0107` at `a7d6d25`). The first agent had written the code and the tests and had run some of the checks without recording them, so nothing below is taken from its runs except PV20's `apidiff` output; each other line is a run of this resume. Phase 0 was not repeated; its two `synctest` probes were run again and gave the same deadlines (10 s with `VerifyKilo` returning nil; 30 s with the limit lifted to an hour), and gobble's `llm/provider` (branch `p7`, `da02c70`) still imports `llmprovider/auth`, in `signinrun.go` and `export_test.go`.

**Built.** `signin.WithVerifyContext` (`x/signin/verify_context.go`, `verify.go`), `auth.WithRequestContext` (`auth/request_context.go`, `request_bound.go`, `kilo_device.go`), the doc comments of step 5, `TestVerifyKilo_Stall_0080` converted, and the tests in `verify_context_0107_test.go`, `request_context_0107_test.go`, `kilo_profile_bound_0107_test.go` and `request_context_ignored_0107_test.go` (VB19's auth half, an external test file of its own because `catalog` and the providers import `auth`; the step 1 list did not name it).

**Red.** On a clone at `a7d6d25` holding the new tests and, for each option, a stub that returns a shared option and never calls `fn`: `tools/redgreen.py --expect fail`, 25 of 25 fail (17 in `x/signin`, `TestVerifyKilo_Stall_0080` among them, and 8 in `auth`). The other ten pin what must not change and pass on that same clone (`--expect pass`, 10 of 10): `TestEventBound_0107`, `TestVerifyContext_DefaultIsTenSeconds_0107`, `NilIsTheDefault`, `RefusedOptions`, `IgnoredElsewhere`, `TestVerifyLimitStartsAtTheDefault_0080`, `TestKiloProfile_RequestBoundKept_0107`, `TestRequestContext_NilIsTheDefault_0107`, `TestRequestBound_OtherCallersKept_0107` and `TestRequestContext_IgnoredElsewhere_0107`; their plants are what show they can fail.

**Plants: 36 of 36 caught.** 29 by `tools/plant.py` on this macOS machine; PV8, PA34 and PA36, which end in a hang or a deadline, and the race plants PV18 and PA39 on the Linux machine; PV20 (a further exported name: `apidiff` gains a third line, `signin.ExtraName0107`); PV21 (a `time.After` added to a copy of a new test: VB21's `rg` lists it, and lists nothing without it). The specs were corrected before these runs, and the record of what was wrong is:

* PV4 and PV-Q3 had left a variable unused, so the build failed and no test ran; both now build, and fail `LongBound` and `TestVerifyKilo_Stall_0080`.
* PV16 had not planted its row's breach (`fn` called before `CheckKiloOptions`); it now does, and `RefusedOptions` fails on the call count.
* PV-Q3 is caught by a `t.Fatal` ("the option's function was never called"), not by the hang the table names: the helper `call0107` stops the test where no bound was made.
* PA34 as planted passes the caller's `ctx` to the read in place of the verify context; ~~`BothOptions/verify_ends` hangs and `-timeout` ends it, as the table says.~~ *(Corrected 2026-12-29, pass 2: the named catchers were `verify_first` and `auth_first`, on the auth function's parent markers; see below.)* An earlier form of PA34 was reported not caught in the first agent's log; its text was not kept.

**One fix in this resume.** `make pre-add-check` failed on `bodyclose` in `TestRequestBound_OtherCallersKept_0107`; the test now closes a reply body if one is returned. PA38 was run again after it and is caught.

**Gates.**

| Gate | Host | Result |
| :--- | :--- | :--- |
| `make pre-add-check` over the phase's ten Go files | this macOS machine | exit 0 |
| package tests (`x/signin`, `internal/signinflow`, `internal/kiloendpoint`, `auth`) | this macOS machine | exit 0 |
| the same under `-race` | the Linux machine | exit 0 |
| `-race -count=50`, `GOMAXPROCS=2`, `-run '_0107$\|TestVerifyKilo_Stall_0080'` | this macOS machine, the Linux machine | exit 0, exit 0 |
| `make contract-check` | this macOS machine | exit 0, 0 problems |
| `tools/gate.py` | this macOS machine | exit 0, 30 of 30 |
| `tools/apidiff.py v1.37.0` | this macOS machine | the two added names, `signin.WithVerifyContext` and `auth.WithRequestContext`, and nothing else (baseline: nothing) |

`tools/gate.py` ran on this macOS machine, not on a host chosen by `pick-host` as the gate table says, on the coordinator's brief.

### Phase 1, pass 2 (2026-12-29)

The code review's findings on `a96c2c2`, built red first. Owner's ruling (2026-12-29), quoted: "VerifyKilo returns the error (Recommended)".

**The ruling, and every other invalid-option path through `VerifyKilo`** (MADR VB41 to VB43). Options that `ResolveOptions` refuses were already returned (VB16), and so was a nil context from `signin.WithVerifyContext`'s function (VB13). Two paths swallowed a mistake and returned nil: a nil context from `auth.WithRequestContext`'s function (VB41), and a base URL that passes the options' check but gives no profile URL (VB43). `VerifyKilo` now returns a profile read's error that matches `ErrInvalidRequest` and is not an `*llmprovider.APIError`, so the service's 400 stays "cannot say" (VB42). `KiloProfile` now classes the unbuildable profile URL as `ErrInvalidRequest`. Phase 2's CHANGELOG entry names that additive change. *(Pass 4: Phase 2's step 1 did not name it until that pass; it now does, as a change of `KiloProfile`'s error class.)* No edit in `internal/kiloendpoint` or `internal/signinflow`. VB31's error kind is now asserted.

**Red.** Before the source change, `RequestNilContext/verify` and `/verify_with_both_options` and both `UnbuildableProfileURL` subtests failed (nil returned). `ServiceBadRequest` passed, as a pin; PV42 shows that it can fail.

**Hangs.** The `_0107` tests that wait on an event, and `TestVerifyKilo_Stall_0080`, now run in `synctest` bubbles.

**Plants.** 38 ran in one pass on this macOS machine (the 36 less PV20 and PV21, which are not test plants and whose code did not change, plus PV31K, PV41, PV42 and PV43). 37 were caught, by a named assertion, a panic, a race report or a `synctest` deadlock, and none by the package timeout. PV22 was **not** caught: the new error bullet names both options, which was all `DocRule` asked of `VerifyKilo`'s doc. `DocRule` now asks for the sentences, and PV22 is caught. A deadlock ends the test binary, so these were also run against their own catcher alone: PV8 (`CallerCancel`, `Stall_0080`, `StalledProfileCancel`: deadlock), PA34 (`BothOptions`), PA36 (`RequestContext_CallerCancel`: deadlock) and PV-Q3 (`Stall_0080`: "the option's function was never called").

**Corrections to pass 1.** PA34 was caught, by name, by `BothOptions/verify_first` and `auth_first` on the auth function's parent markers (`verify_context_0107_test.go:783` at `a96c2c2`: "parent markers []; want [v#1]"), with `verify_ends` hanging after them. The entry and the plant table named only the hang. The MADR's VB34 row described a different breach from the one planted; it is restated. The commit subject the hook wrote for `a96c2c2` names only the MADR and the PLAN, and understates it: that commit also holds the code and tests. No history is rewritten on this scratch branch; the landing re-commit carries its own message.

**Found, not decided, for the owner.** Both were probed on a scratch copy; `VerifyKilo` returns nil for each, as `v1.37.0`'s code path would. A base URL with a scheme the client cannot send (`ftp://`; a caller's own transport may accept other schemes). A `key` argument holding a control character (`KiloProfile` reports an invalid `Authorization` header); `WithAPIKey` with one is refused, but the argument is not an option.

**Gates.**

| Gate | Host | Result |
| :--- | :--- | :--- |
| `make pre-add-check` over the pass's Go files | this macOS machine | exit 0 |
| package tests (`x/signin`, `internal/signinflow`, `internal/kiloendpoint`, `auth`) | this macOS machine | exit 0 |
| `-race -count=50`, `GOMAXPROCS=2`, `-run '_0107$\|TestVerifyKilo_Stall_0080'` | the Linux machine | exit 0 |
| `make contract-check` | this macOS machine | exit 0, 0 problems |
| `tools/apidiff.py v1.37.0` | this macOS machine | the same two added names and nothing else |
| `tools/gate.py` | this macOS machine | exit 0, 30 of 30 |
| `make records-check markdownlint`, `tools/recordlint.py --changed` | this macOS machine | exit 0 |

### Phase 1, pass 3 (2026-12-29)

The owner's rulings on pass 2 (2026-12-29), quoted. On VB43: "Keep it (Recommended)". On the two inputs pass 2 found: "Refuse the bad key only (Recommended)".

**Rows.** VB43 is decided by the owner's word. VB44: `VerifyKilo` refuses a `key` holding an ASCII control character, below `0x20` or `0x7f`, the rule `llmprovider` applies to a static key; with or without an organization. VB45: a base URL with a scheme that is not HTTP is allowed and returns unverified, since a custom transport may accept other schemes. The doc of `VerifyKilo` states both. `auth.KiloProfile` is unchanged.

**Red.** Before the source change, the 12 refusing subtests of `ControlCharKey` failed (nil returned). Its three allowed subtests and both `OtherScheme` subtests passed, as pins; PV46 and PV49 show that they can fail.

**Plants: all caught, none by a timeout.** 44 in one run on this macOS machine (pass 2's 38, plus PV44 to PV49), by a named assertion, a panic, a race report or a `synctest` deadlock; PV20 (`apidiff` lists a third name, `signin.ExtraName0107`) and PV21 (VB21's `rg` lists the planted `time.After`, and nothing without it), run again.

**Gates.**

| Gate | Host | Result |
| :--- | :--- | :--- |
| `make pre-add-check` over the pass's two Go files | this macOS machine | exit 0 |
| package tests (`x/signin`, `internal/signinflow`, `internal/kiloendpoint`, `auth`) | this macOS machine | exit 0 |
| `-race -count=50`, `GOMAXPROCS=2`, `-run '_0107$\|TestVerifyKilo_Stall_0080'`, on the pass's final Go code | the Linux machine | exit 0 |
| `tools/apidiff.py v1.37.0` | this macOS machine | the same two added names and nothing else |
| `tools/gate.py` | the Linux machine | exit 0, 30 of 30 |
| `make records-check markdownlint`, `tools/recordlint.py --changed` | this macOS machine | exit 0 |

### Phase 1, pass 4 (2026-12-29)

The delta review's findings on `eb7f5ad`. Owner's rulings (2026-12-29), quoted. On the review: "Pass 4: fix both (Recommended)". On a key that embeds a URL with a bad path: "Treat it like VB43 (Recommended)".

**(a) Tests that expect no request.** Nine sites gave a stalling transport outside a `synctest` bubble, so a regression that sent a request waited on the real 10 s or 30 s bound. They now use the answering transport and fail on the request count: `AlreadyOver`, `CallerDoneAtEntry`, `NilContext`, `RefusedOptions`, `Organization` and `RequestNilContext` in `x/signin`, and both `AlreadyOver` subtests and `NilContext` in `auth`. The review's mutant (a nil context from the function falls back to the parent) was planted for each option (MUTv, MUTa): the affected tests fail on an assertion, the slowest package in 0.530 s. Two further plants make `RefusedOptions` and `Organization` see a request: both fail on the count, in under 0.6 s.

**(b) The changelog step.** Phase 2, step 1, now lists VB41, VB43, VB44 and VB46 under **Changed**; the two "two entries" sentences (Scope and Ordering), Phase 3's step 2 and the pass-2 entry's "additive change" are corrected with it, and the MADR's D3 says which rows except it.

**VB46.** Before the change, `VerifyKilo` returned nil for such a key and `KiloProfile` an unclassed "kilo: profile URL" error. The one production change classes that error `ErrInvalidRequest` (`kilo_device.go`), with the two doc comments. `VerifyKilo`'s doc also no longer says that a nil context from `signin.WithVerifyContext` is found only where the profile is read: it is found for a credential with an organization too.

**Red.** Before the source change, the five refused subtests of `EmbeddedProfileURL` failed; its five not-embedded subtests and the organization one passed, as pins.

**Found, not decided, for the owner.** A key whose embedded URL does not parse as written (`https://h/%zz:secret`, or a space in the host) is not read as embedded by `kiloendpoint.Resolve`: the whole key is sent as the bearer to the configured origin, or to the default one. Pre-existing; unchanged.

**Plants: 47 of 47 caught, none by a timeout,** in one run on this macOS machine (pass 3's 44 test plants, plus PV50, MUTv and MUTa), by a named assertion, a panic, a race report or a `synctest` deadlock; PV20 and PV21 run again. Every failing package took under 0.7 s: PV8 0.603 s, PA34 0.545 s, PA36 0.547 s, PV-Q3 0.184 s. The one package time over 1 s is PV18's `auth` package, which passes under `-race` (1.750 s); its failing package took 0.670 s.

**Gates.**

| Gate | Host | Result |
| :--- | :--- | :--- |
| `make pre-add-check` over the pass's four Go files | this macOS machine | exit 0 |
| package tests (`x/signin`, `internal/signinflow`, `internal/kiloendpoint`, `auth`, `wizard`) | this macOS machine | exit 0 |
| `-race -count=50`, `GOMAXPROCS=2`, `-run '_0107$\|TestVerifyKilo_Stall_0080'` | the Linux machine | exit 0 |
| `tools/apidiff.py v1.37.0` | this macOS machine | the same two added names and nothing else |
| `tools/gate.py` | this macOS machine | exit 0, 30 of 30 |
| `make records-check markdownlint`, `tools/recordlint.py --changed` | this macOS machine | exit 0 |

### Phase 1, pass 5 (2026-12-29)

The owner's ruling on the case pass 4 found (2026-12-29), quoted: "Refuse, never send (Recommended)". MADR row VB47 states the rule and the form.

**The change.** `kiloendpoint.Resolve`, which every path that sends a Kilo key goes through, now returns an error for a key in the form whose URL it cannot read, so each caller has to handle it: `auth.KiloProfile`, the listing (`fetchKiloCatalog`) and the provider's request (`wire.Call.Refusal`). `signinflow.VerifyKilo` checks first (`kiloendpoint.CheckToken`), so an organization does not pass such a key on to a listing. No exported name changes.

**The form, as chosen in this pass.** The ruling names the embedded-URL form and leaves its mark to the build. A key is in it when it begins with `{scheme}://` after any leading space, control character or byte-order mark. So four inputs that VB46 (pass 4) left going whole to the configured origin are now refused: an empty host, a scheme that is not HTTP, a scheme in capitals and no colon after the URL. `http` with a readable URL is unchanged. VB46's test lost those cases and its organization case now expects the refusal.

**The boundary, ruled.** The owner on the form as chosen above (2026-12-29): "Accept as defined (Recommended)".

**Follow-up (open, not decided here).** `catalog.List` and the Kilo provider's `ListModels` keep their degrade-to-static contract: no request, and the refusal only in `Catalog.Err` (`ListModels` returns the static list with a nil error). The wizard therefore warns, goes on with the built-in catalog and may still save such a key, which every later use then refuses.

**Red.** Before the source change, on this macOS machine: 18 of 18 refused subtests of `UnreadableEmbeddedURL` failed, 7 subtests of the provider test each counted 16 requests (its eighth case, the percent sign, already sent none), and 6 of 6 listing subtests failed.

**Plants.** PV51 to PV61 (the old fallback restored; leading space not trimmed; the form only `http` and `https`; the form not anchored; an empty host accepted; the joined URL not checked; `VerifyKilo`'s check removed; chat, listing and `KiloProfile` each ignoring the refusal; the error carrying the key): 11 of 11 caught by a named assertion, each failing package under 1 s. Pass 4's plants without PV50, whose code is gone: 46 of 46 caught, none by a timeout, and PV20 and PV21 again.

| Gate | Host | Result |
| :--- | :--- | :--- |
| `make pre-add-check` over the pass's Go files | this macOS machine | exit 0 |
| package tests (`kiloendpoint`, `signinflow`, `auth`, `x/signin`, `providers/kilo`, `catalog`, `wizard`) | this macOS machine | exit 0 |
| `-race -count=50`, `GOMAXPROCS=2`, `-run '_0107$\|TestVerifyKilo_Stall_0080'`, over `x/signin`, `auth`, `providers/kilo`, `catalog` and `internal/kiloendpoint` (the last has no matching test) | the Linux machine | exit 0 in 28 s, after 7,265 s queued; run on the source and test files as committed, before the record edits |
| `tools/apidiff.py v1.37.0` | this macOS machine | the same two added names and nothing else |
| `tools/gate.py` | this macOS machine | exit 0, 30 of 30 |
| `make records-check markdownlint`, `tools/recordlint.py --changed` | this macOS machine | exit 0 |

### Phase 2, pass 1 (2026-12-30)

In the same scratch clone on `b0107` at `ca634f1`. Docs and doc comments only; no behaviour, test, tag or release.

**Changed.** `CHANGELOG.md` (`[Unreleased]`: **Added**, the two options; **Changed**, VB47 first and marked security, then VB41, VB43, VB46 and VB44); `README.md` (the two options, the new refusals of `VerifyKilo`, and the refusal of a key that begins as an unreadable URL); `docs/architecture.md` (the `auth`, `x/signin` and `internal/kiloendpoint` rows, the auth requests' 30 s bound, and `VerifyKilo`'s paragraph); `docs/guides/api-standards.md` (R17, by a dated amendment). `AGENTS.md` and `docs/README.md` needed no change: this record adds no live variable, and the pair's rows and statuses stand.

**Doc comments made true.** `catalog.KiloModelCapabilities` did not name VB47's refusal; `signin.VerifyKilo` and `auth.KiloProfile` named only a base URL, not a key's embedded URL, as the source of an unbuildable profile URL (VB46).

**MADR.** VB46's plant cell cited the retired PV50; it now names PV56. Run again here on a scratch clone (the joined URL's check removed): `TestVerifyContext_EmbeddedProfileURL_0107/an_organization` and three subtests of `TestVerifyContext_UnreadableEmbeddedURL_0107` fail. VB46's pass-5 amendment said the error no longer carries the embedded URL: false for a doubly escaped path, probed on the same clone before the plant, and corrected in the row. VB47's row notes the boundary as ruled. No code changed for either.

| Command (this macOS machine) | Result |
| :--- | :--- |
| `make records-check docs-check parity-check tables-check changelog-check contract-check links-check disclosure-check markdownlint` | exit 0 |
| `run-heavy -- make pre-add-check` on the three Go files | exit 0 |
| `run-heavy -- python3 -B tools/gate.py` (before this entry was written) | exit 0, 30 of 30 |
| `tools/apidiff.py v1.37.0` | `signin.WithVerifyContext` and `auth.WithRequestContext` added, nothing else |

**Phase 3 (not started)** is the hand-off to `v1.38.0`.

### Phase 1, pass 6 (2026-12-30)

The owner's rulings (2026-12-30), quoted in order: "Refuse userinfo, 0107 pass 6 (Recommended)"; "Refuse any @ after the URL's colon (Recommended)"; and the final boundary, "@ after first colon past :// (Recommended)". MADR row VB48 states the cases, the cost and the correction about Kilo's token formats, and was written before the code.

**The change.** `kiloendpoint`'s reading of an embedded URL, which every path that sends a Kilo key goes through, now also refuses an `@` after the first `:` following `://`, and a URL that names a user. Same error, no exported name.

**Red.** Before the source change, on this macOS machine, 8 of the new cases failed in each of the three refusal tests (`x/signin`, `providers/kilo`, `catalog`); the two cases behind a space or byte-order mark passed already, as VB47 refuses them.

**Plants** (scratch clone): PV62 (the `@` check removed), PV63 (the user-name check removed) and PV64 (any `@` past `://` refused, caught by `TestVerifyContext_AtBeforeAnyColon_0107/an_at_in_the_path`): 3 of 3 caught by named assertions, each failing package under 1 s.

**Follow-up (open, not decided here).** A user name holding `/`, `?` or `#` with no colon before the `@` has the shape of `https://h/a@b:S` and is sent to the host before that character (VB48's note).

| Command (this macOS machine) | Result |
| :--- | :--- |
| package tests (`kiloendpoint`, `signinflow`, `auth`, `x/signin`, `providers/kilo`, `catalog`, `wizard`) | exit 0 |
| `make pre-add-check` on the six Go files | exit 0 |
| `tools/apidiff.py v1.37.0` | the two added names and nothing else |
| `run-heavy -- python3 -B tools/gate.py` (before this entry was written) | exit 0, 30 of 30 |
| `make records-check markdownlint`, `tools/recordlint.py --changed` | exit 0, run as the commit's condition |

### Phase 3, step 3: 0102's host run (2026-12-30, cross-reference only)

This entry changes no step, decision or status. Phase 3, step 3's host run
is recorded in
0102-PLAN-configurable-local-server-discovery.md, "Phase 3, step 1
(2026-12-30)", at `7fc3236`. That commit is 0103's Windows fixture fix,
which touches no file of this PLAN. The repeat-race run of this PLAN,
`env GOMAXPROCS=2 go test -race -count=50 -timeout 60m -run '_0107$'
./llmprovider/x/signin ./llmprovider/auth`, exited 0 on this macOS machine
(`run-heavy`) and on the Linux machine (`run-on-host --race --with-git`), at
the full count of 50. The full suites, `-race` on the Linux machine included,
passed on all three hosts. The Windows `tools/gate.py` leg did not run
(exit 2, a pre-existing tooling fault). It waits for the owner's ruling, as
that entry records. The tag, the proxy check and Phase 4 wait for 0102's
release.

### Owner approval (2026-12-29)

Records only; no source, test, tag or release; nothing staged. The owner ruled the three open rows and approved the PLAN, quoted:

* VB-Q1: "New auth seam" (a v1 option in `auth`, `auth.WithRequestContext`, read by `KiloProfile` only; MADR D1b).
* VB-Q2: "Ship inside 0102's v1.38.0" (no separate release; the gobble pin bump waits for `v1.38.0`).
* VB-Q3: "Convert it here (Recommended)".
* The PLAN: "Accept and approve, build now (Recommended)". The MADR is `accepted` (2026-12-29, decision-makers: the owner). A missing-case review of the new rows VB28 to VB40 found no open row. This PLAN stays `proposed` until Phase 0 starts, on the owner's word `proceed`, `execute the plan` or `do phase N`.

Restated by this pass: the scope (the marker dropped, the auth option added), Phase 0 steps 2, 5, 7 and 10, Phase 1's steps 1 and 3 to 5, Phase 2's CHANGELOG and R17 steps, Phase 3 (now a hand-off to 0102's release, no tag), Phase 4, the row-to-test map (VB1 to VB40) and the plants (36: the first draft's 23, with PV5, PL-Q1b, PV19 and PV20 restated, plus PA28 to PA40). 0102's PLAN received a dated cross-reference note in its Phase 3 (no step changed).
