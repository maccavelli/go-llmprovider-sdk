---
status: accepted
date: 2026-12-29
decision-makers: the owner
consulted: "this repository at a7d6d25 (main; v1.37.0 is cfd563c), read only: llmprovider/x/signin (verify.go, verify_export_0080_test.go, verify_review_0080_test.go, verify_0080_test.go, signin.go), internal/signinflow (kilo.go, errorkind.go), internal/kiloendpoint, llmprovider/auth (kilo_device.go, request_bound.go, request_bound_test.go), llmprovider/settings.go, llmprovider/internal/transport/listing.go, scripts/check_api.py, tools/apidiff.py, docs/guides/api-standards.md (R2, R4, R17, R18, R48), docs/architecture.md, README.md, CHANGELOG.md, 0080-MADR, 0105-MADR and 0105-PLAN in full, 0106-MADR (untracked, another stream's); gobble-cli at da02c70 (branch p7), read only: llm/provider/signinrun.go, list.go, provider.go, export_test.go, login_test.go, signinrun_test.go, go.mod, docs/decisions/0095-MADR-wall-clock-free-tests.md (R7) and 0095-PLAN-wall-clock-free-tests.md (P7 pass 2, item 3)"
informed: "gobble-cli (its 0095-PLAN P7, whose stalled Kilo subtest waits for this record's release and a pin bump); every caller of signin.VerifyKilo and auth.KiloProfile; the 0102 stream (its v1.38.0); the 0106 stream (the Windows gate); the coordinator"
---

<!-- markdownlint-disable MD013 MD024 -->

# Make VerifyKilo's Bound Injectable: One Experimental Option That Supplies the Profile Check's Context, One v1 Option That Supplies the Profile Request's, With the 10 s and 30 s Defaults Unchanged

Associated PLAN: [0107-PLAN-injectable-kilo-verify-bound.md](0107-PLAN-injectable-kilo-verify-bound.md)

*(2026-12-29, first draft, records only. `python3 -B scripts/check_records.py --next` printed `0107`; `0106` is another stream's pair, untracked in the tree. ~~Three rows are open, VB-Q1, VB-Q2 and VB-Q3, so this record is `proposed`.~~)* *(2026-12-29, accepted: the owner ruled VB-Q1, VB-Q2 and VB-Q3 and approved the PLAN, quoted in "The owner's rulings of 2026-12-29". The rulings add one v1 name, `auth.WithRequestContext` (D1b, rows VB28 to VB40), drop the first draft's module-internal marker (D2), and ship inside 0102's `v1.38.0`. Rows are restated in place; text the rulings supersede is struck through or marked. No row is open.)*

## Context and Problem Statement

`signin.VerifyKilo` checks a Kilo key against Kilo's profile under a fixed 10 s bound that no caller outside this module can change. gobble-cli's record `0095-MADR-wall-clock-free-tests.md` removes every wall-clock decider from gobble's tests. Its `TestSignInRunKiloKeyVerified` "stalled" subtest races gobble's cancel against that real 10 s bound, so its outcome depends on time. The owner ruled that the bound becomes a seam here.

### The owner's ruling (gobble-cli 0095 P7, 2026-12-29), quoted

Relayed by the coordinator, answering gobble's P7 classification question (gobble `0095-PLAN-wall-clock-free-tests.md`, P7 pass 2, item 3):

> "SDK seam to inject the timer"

The ruling chose the seam over recording the subtest as an exception to gobble's class C (its R7: "a hang guard, a poll interval, or a fixed-outcome deadline ... the outcome does not depend on time"). This record is that seam, handled as `0105-MADR-injectable-model-listing-bound.md` handled gobble's listing bound: its own MADR and PLAN, a release, then a gobble pin bump. The ruling is row VB0.

### What the code does at `a7d6d25`

* **C1. The bound.** `var verifyLimit = signinflow.DefaultCheckLimit` (`llmprovider/x/signin/verify.go:12-15`), "a variable only so that a test can shorten it". `DefaultCheckLimit = 10 * time.Second` (`internal/signinflow/kilo.go:13-18`) is also the wizard's default discovery limit. `VerifyKilo` applies it as `context.WithTimeout(ctx, verifyLimit)` (`verify.go:80`), the only line that reads it.
* **C2. The path.** `VerifyKilo` (`verify.go:74-92`) refuses a mistaken option set first (`signinflow.CheckKiloOptions`, `:75-77`, which sends nothing), makes the bound (`:80`), and calls `signinflow.VerifyKilo(bounded, auth.KiloProfile, key, organization, opts...)` (`:82`). That function returns no request for a credential with an organization (`kilo.go:113-115`), checks the bounded context before the request (`:116-118`), reads the profile once (`:119`) and sorts the outcome into refused or unverified (`KiloVerdict`, `:36-44`).
* **C3. What the bound's end means.** An unverified outcome returns nil ("the profile could not say") unless the **caller's** context has ended, in which case it returns that context's error, wrapped (`verify.go:86-90`). So the bound's end, whatever its `Err`, is "cannot say", and the caller's end, whenever it happened before that check, is the caller's error. The doc says so (`verify.go:31-32`, `:54-55`, `:65-67`: "the 10 seconds above do not end ctx and never give this error").
* **C4. A second real bound beneath.** `auth.KiloProfile` (`llmprovider/auth/kilo_device.go:187`; its doc: "A request is bound by 30 s.", `:183`) sends its request through `doBounded` (`:202`), which wraps it in `context.WithTimeout(req.Context(), authRequestTimeout)` (`request_bound.go:22-33`), `authRequestTimeout = 30 * time.Second` (`:17`), "a variable so that tests can shorten it". Under `VerifyKilo` today the 30 s never decides: it is a child of the 10 s bound, so the request's deadline is the 10 s one. Once a caller lifts or lengthens the 10 s, the 30 s becomes the request's real-clock bound, and its end is also "cannot say" (C3). That is row VB-Q1.
* **C5. The existing test seam.** `SetVerifyLimit(d) (restore func())` (`verify_export_0080_test.go:10-17`) shortens `verifyLimit`. It is in a `_test.go` file of package `signin`, so it is compiled only into that package's own test binary (0080-MADR D10: "the package exports nothing for it"). A test in another module links the package's non-test build, where the name does not exist. It cannot serve gobble.
* **C6. The SDK's own stall test uses the wall clock.** `TestVerifyKilo_Stall_0080` (`verify_review_0080_test.go:34-62`) shortens the bound to 150 ms and asserts `took < 100*time.Millisecond || took > 2*time.Second` (`:45-46`), and in its second case `took > 2*time.Second` (`:59-60`). A real clock decides both. That is row VB-Q3.
* **C7. Options.** `VerifyKilo`'s `opts` are Kilo's, resolved by `llmprovider.ResolveOptions(ProviderKilo, opts)` (`kilo.go:75-78`; `kilo_device.go:188`). `llmprovider.SharedOption(name, value)` (`llmprovider/settings.go:166`) makes an option every resolution accepts and that a reader which does not know its value ignores (R18, `docs/guides/api-standards.md:238-242`); R17 lists the shared options (`:224-237`). 0105 put `catalog.WithListingContext`'s value in `llmprovider/internal/transport` (`listing.go`), held by pointer.
* **C8. The package's promise.** `llmprovider/x/signin` is experimental (R4, `api-standards.md:87-88`; its row in R2's table, `:72`): outside R48's compatibility promise (`:379-384`). `scripts/check_api.py` reports a change under `llmprovider/x/` without failing (`:9`), and `tools/apidiff.py` prints it. R2's table lists `auth`'s imports with `internal/transport` and `internal/kiloendpoint` (`:47`) and `internal/signinflow`'s with `internal/kiloendpoint` (`:73`); `internal/kiloendpoint` imports only the standard library (`:49`).
* **C9. Versions.** `v1.37.0` (`cfd563c`) is the latest tag, carrying 0105 and 0102's Phase 1. Its released section says "`v1.38.0` adds the marking and `wizard.Options.LocalServerProviders`" (`CHANGELOG.md:41-42`), which is 0102's Phases 1b to 3, not started (`0102-PLAN-configurable-local-server-discovery.md`, `in-progress`). `0106-MADR-windows-tooling-parity-for-the-gate-and-scripts.md` is accepted and approved, edits tooling only, and makes no release (its WT-Q3). Every patch section of `CHANGELOG.md` so far holds **Changed** or **Fixed** only; the file's preamble says a release that is not major only adds to the exported API (`:5-7`), and `scripts/check_changelog.py` has no rule on which sections a patch holds.
* **C10. Who reads options in `auth` (2026-12-29 re-ground).** Of the nine `doBounded` call sites (`kilo_device.go:141` and `:202`; `oauth_device.go:529` and `:549`; `oauth_idtoken.go:216`; `oauth_loopback.go:435` and `:891`; `oauth_plan.go:363`; `oauth_revoke.go:79`), only `KiloProfile` resolves `llmprovider` options (`kilo_device.go:188`); the other eight take a config struct or a client. `auth` has no option constructor of its own today; the shared-option shape (C7) is that of `catalog.WithListingContext` and `signin`'s.
* **C11. How an ended request context is reported.** `transport.WrapOffline` returns the error unchanged when the request's context has ended (`internal/transport/offline.go:54-56`), so a bound's end reaches `KiloProfile`'s caller as the context's error wrapped by "kilo: profile: …", never as `ErrOffline`.

### The gobble site, at `da02c70` (branch `p7`)

* **G1. The call.** `checkListing` calls `signin.VerifyKilo(ctx, key, "", o.sdkOptions()...)` for a Kilo key (`llm/provider/signinrun.go:262-267`). `ctx` is the one `SignInRun.Wait` is given (`:185-186`, `:218`). `o.sdkOptions()` is the HTTP client, the base URL and the cache (`provider.go:164-180`); no test hook reaches it.
* **G2. The hooks gobble has.** `testListOptions` is appended to `listWith`'s options only (`list.go:134-155`), and `testSessionHook` gets the session before `checkListing` (`signinrun.go:190-217`); both are nil in production and set only through `export_test.go` (`:31-45`). Neither reaches `VerifyKilo`'s options.
* **G3. The test.** `TestSignInRunKiloKeyVerified`'s "stalled" subtest (`signinrun_test.go:1251-1323`) makes Kilo's profile answer nothing until the request ends (`login_test.go:193-205`, `<-r.Context().Done()`), waits on a hang guard (`testwait.Context`, `:1294`), and cancels once the stalled request has arrived (`cancelOnceHeld`, `:1229-1243`, `:1297`). It wants the kind `canceled` (`:1309-1312`).
* **G4. Why time decides it.** If the 10 s bound ends before the cancel runs, the profile read ends, `VerifyKilo` returns nil (C3), and the sign-in goes on to the listing; the outcome then depends on whether the cancel lands before `finish`'s `ctx.Err()` check (`signinrun.go:229`). gobble's P7 pass 2 records it: "The cancel wins unless a goroutine stalls over 10 s ... the outcome does depend on time."
* **G5. What the test needs.** Not an event-ended bound (0105's G5): the stalled subtest's claim is that the caller's cancel ends the wait. It needs every bound beneath that cancel gone or controlled, so that only the cancel can end the read. A deadline-free bound (`context.WithCancel(parent)`) expresses it; an hour-long duration still leaves a real-clock deadline that would change the outcome if it fired. And once the 10 s is gone, the 30 s of C4 is the next such bound (VB-Q1).
* **G6. The pin.** gobble's `go.mod:16` on `p7` pins `go-llmprovider-sdk v1.37.0`.

The problem: how a caller, a test in another module above all, supplies the context `VerifyKilo`'s check runs under, so that no real clock decides that test, while a caller that supplies nothing gets today's 10 s, today's results and today's requests.

### The owner's rulings of 2026-12-29, quoted

Relayed by the coordinator, answering the first draft's three open questions and the approval prompt:

* **VB-Q1:** "New auth seam". A v1 option in `auth` that lets the caller own the profile request's bound, replacing the real 30 s bound (`request_bound.go:17`) for that call. The name that fits the package's option style is `auth.WithRequestContext` (C10: `auth` has no constructor of its own; `catalog.WithListingContext` and `signin.WithVerifyContext` are the shape), with the same function type as `signin.WithVerifyContext`. gobble passes both options through its test-only hook. This is the first draft's option 2, narrowed to the one request the ruling names (VB26).
* **VB-Q2:** "Ship inside 0102's v1.38.0". No separate release: 0107 lands on `main` and ships in 0102's `v1.38.0`; gobble's pin bump waits for `v1.38.0`. `v1.37.0`'s changelog sentence about `v1.38.0` stays as is.
* **VB-Q3:** "Convert it here (Recommended)". `TestVerifyKilo_Stall_0080` is converted through the new seam, with events in place of the elapsed-time checks.
* **The PLAN:** "Accept and approve, build now (Recommended)": accept this MADR and approve the PLAN, after a short missing-case review. The review, run on 2026-12-29 over the rows VB28 to VB40, found every case decidable from the record: no row is open. The PLAN stays `proposed` until its build starts.

## Decision Drivers

* **No wall clock decides a test** (the coordinator's fleet rulings; gobble 0095): the seam must let a test remove every real-clock bound from the check's path, or end it at an event, with no duration in the test's decision.
* **No production behaviour change:** with no option, `VerifyKilo` makes exactly `context.WithTimeout(ctx, verifyLimit)`, sends the same request under the same deadline, and returns the same results; the existing tests pass unchanged except where VB-Q3 rules otherwise. gobble's production path is unchanged: it reaches the seam only through a test-only hook that is nil in production.
* **The smallest exported surface:** ~~one name~~ two additive names *(2026-12-29, VB-Q1)*: `signin.WithVerifyContext`, in the experimental package that already holds `VerifyKilo` (C8), and one v1 option, `auth.WithRequestContext`, read only by `KiloProfile` (C10); no clock abstraction, nothing on the wire changes.
* **The precedent's shape:** 0105's function returning a context and its `CancelFunc` (its D1), carried by a shared option, with the same contract words, test style, plants and release steps.
* **Usable across modules:** gobble's test reaches it through gobble's own test-only hook (G2's pattern); nothing a `_test.go` file exports qualifies (C5).

## Considered Options

* **A. An exported function option on the verify call:** `signin.WithVerifyContext(fn func(parent context.Context) (context.Context, context.CancelFunc)) llmprovider.Option`, a shared option. `VerifyKilo` calls `fn` where it calls `context.WithTimeout` today; the default `fn` is that call.
* **B. A duration option:** `signin.WithVerifyLimit(d time.Duration) llmprovider.Option`.
* **C. A context-carried function:** `signin.ContextWithVerifyBound(ctx, fn) context.Context`, which `VerifyKilo` reads from its `ctx`.
* **D. An unexported test hook reachable only through a `_test` export:** today's `SetVerifyLimit` (C5), or one like it taking a function.
* **E. A clock injection:** `signin.WithClock(c)`, with timers the test advances. *(The brief named this "a `Clock` injection like 0105's". 0105 did not adopt one: it weighed a clock option as its option C and rejected it, and the module has no `Clock` type. It is weighed here on its own terms.)*
* **F. Reuse `catalog.WithListingContext`** for the verify bound: no new name.
* **G. No SDK change:** gobble records the subtest as an exception to its class C.

## Decision Outcome

Chosen option: **"A"**, because it is the only one that lets gobble's test remove the bound entirely (G5: `fn` returns `context.WithCancel(parent)`) or end it at an event, with one additive name in the experimental package that already holds `VerifyKilo`, carried by the option list gobble already passes (G1), with the default reproduced exactly by a default function, and in 0105's shape, so one contract is learnt once. B cannot express "no deadline" without a sentinel (zero and negative would have to mean something other than what `context.WithTimeout` makes of them), and an hour is still a clock (G5). C carries configuration through a context value, which the `context` package's own doc reserves for request-scoped data, and which every call under that context would carry. D is not reachable from another module (C5). E needs a clock abstraction `context.WithTimeout` does not take, so it would reimplement deadlines, as 0105 found. F changes what a released v1 name means: `catalog.WithListingContext`'s doc says it bounds model listings, and a caller who passes one option set to both would couple two bounds without asking. G is ruled out by the owner's ruling. Each is weighed in "Pros and Cons of the Options".

*(Amended 2026-12-29, the owner's rulings.) Option A stands for the verify bound. The first draft's recommended marker for the 30 s beneath it is replaced by a second option of the same shape, `auth.WithRequestContext` (D1b), which gobble passes next to `signin.WithVerifyContext`; `VerifyKilo` adds none itself (VB35). The release is 0102's `v1.38.0` (VB-Q2).*

### D1. The name and its contract (R55)

| Name | Package | Call site that needs it |
| :--- | :--- | :--- |
| `WithVerifyContext(fn func(parent context.Context) (context.Context, context.CancelFunc)) llmprovider.Option` | `llmprovider/x/signin` (experimental, R4) | gobble-cli's `TestSignInRunKiloKeyVerified` "stalled" subtest (gobble 0095 P7), through a test-only hook gobble adds to `checkListing`'s `VerifyKilo` options (G2's pattern); this module's own tests of the bound (VB1 to VB19, VB34 to VB36 and VB-Q3's conversion) |

It is a shared option (`llmprovider.SharedOption("signin.WithVerifyContext", …)`), as `catalog.WithListingContext` is, so it passes `CheckKiloOptions` and `auth.KiloProfile`'s resolution, inside or outside `For(llmprovider.ProviderKilo, …)`, and a provider's `New`, a catalog function or `auth.KiloProfile` called directly ignores it (R18; VB19). Its value is an unexported type in `x/signin`, held by pointer, as 0105's `ListingContext` is (C7). Its doc says:

* `fn` makes the context `VerifyKilo`'s check runs under, from `parent`, which is the caller's `ctx`. Without the option, or with a nil `fn`, the bound is `context.WithTimeout(parent, 10*time.Second)`, as before.
* The returned context must derive from `parent`, so that the caller's cancellation still ends the check. `VerifyKilo` calls the returned `CancelFunc` before it returns; a nil `CancelFunc` is skipped. A nil context fails the check with an error matching `llmprovider.ErrInvalidRequest` that names `signin.WithVerifyContext`, before any request; a non-nil `CancelFunc` returned with it is called.
* `fn` is called once per `VerifyKilo` call whose options pass the check of C2, whether or not a request follows (a credential with an organization sends none). It is not called when the options are refused.
* The end of `fn`'s context, whatever its `Err`, is "the profile could not say": `VerifyKilo` returns nil, unless the caller's `ctx` has ended by the time the read returns, in which case it returns that error, wrapped (C3, unchanged).
* ~~With the option given, `fn`'s context is the profile request's only bound: the 30 s each auth request carries (C4) is not applied to that request.~~ *(2026-12-29, VB-Q1 ruled otherwise.)* `WithVerifyContext` does not lift the 30 s each auth request carries (C4): that is `auth.WithRequestContext`'s (D1b). The doc says a caller who wants no real-clock bound in the check passes both, and that one alone leaves the other bound (VB35).
* `fn` may be called concurrently, from concurrent `VerifyKilo` calls: it must be safe for concurrent use and return promptly (R51).
* The last `WithVerifyContext` given wins; `llmprovider.For(llmprovider.ProviderKilo, …)` scopes one to Kilo, and one scoped to another provider is skipped, as every option is (C7).
* Only `VerifyKilo` reads it. Like the package, it is experimental: outside the v1 promise.

### D1b. `auth.WithRequestContext`: the profile request's bound (R55; added 2026-12-29, VB-Q1)

| Name | Package | Call site that needs it |
| :--- | :--- | :--- |
| `WithRequestContext(fn func(parent context.Context) (context.Context, context.CancelFunc)) llmprovider.Option` | `llmprovider/auth` (v1, R48) | gobble-cli's stalled subtest, through the same test-only hook that passes `signin.WithVerifyContext`; this module's tests of VB28 to VB39 |

It is a shared option (`llmprovider.SharedOption("auth.WithRequestContext", …)`), its value an unexported type held by pointer. Its doc says:

* `fn` makes the context the profile request runs under, from `parent`, the request's own context: the caller's `ctx` for a direct `KiloProfile` call, the verify context under `VerifyKilo`. It replaces `context.WithTimeout(parent, 30 s)` (C4, `doBounded`) for that call. Without the option, or with a nil `fn`, the request is bound by 30 s, as before (VB28, VB29).
* The returned context must derive from `parent`, so that the caller's cancellation, and under `VerifyKilo` the verify bound, still end the request. A deadline-free `fn` (`context.WithCancel(parent)`) holds the request until the profile answers, `fn`'s context ends or the caller cancels.
* Only `KiloProfile` reads it. Every other reader ignores it (R18), including each of the other eight `doBounded` call sites (C10, VB38); a provider's `New` and a catalog function ignore it (VB19).
* `fn` is called once per `KiloProfile` call whose options resolve, before the request is made. A nil context fails the call with an error matching `llmprovider.ErrInvalidRequest` that names `auth.WithRequestContext`, before any request; a non-nil `CancelFunc` returned with it is called (VB31). A context that has already ended fails the call with its error, wrapped, and no request is sent (VB30).
* The `CancelFunc` is called once, as `doBounded`'s is: when the reply's body is closed, or when the send fails; a nil one is skipped (VB32, VB33).
* The end of `fn`'s context reaches the caller as that context's error, wrapped by "kilo: profile: …" (C11); under `VerifyKilo` it is "the profile could not say" (C3). The caller's cancel is the caller's error (VB36).
* `fn` may be called concurrently and must be safe for concurrent use and return promptly (R51). The last `WithRequestContext` given wins; `For(ProviderKilo, …)` scopes one to Kilo, one scoped to another provider is skipped (VB37).
* It is a v1 name: its contract is under R48's promise. `docs/guides/api-standards.md` R17 lists it (VB40).

### D2. Where it is read

* `VerifyKilo` resolves its options once more after `CheckKiloOptions` and takes the last value; `verify.go:80` becomes a call of `fn`, wrapped with D1's nil-context check and nil-cancel skip. The default function is `context.WithTimeout(parent, verifyLimit)`, reading the variable at call time, so `SetVerifyLimit` still governs the default and its tests are unchanged (VB1).
* ~~When the caller gave the option, `VerifyKilo` adds to the options of its profile read a module-internal marker ... `auth.KiloProfile` reads the marker and sends that one request without `doBounded`'s 30 s.~~ *(2026-12-29: ruled out by VB-Q1; no marker, and no change in `internal/kiloendpoint` or `internal/signinflow`.)* `VerifyKilo` passes its caller's options to the profile read as today (`signinflow.VerifyKilo(bounded, auth.KiloProfile, key, organization, opts...)`), so an `auth.WithRequestContext` the caller gave reaches `KiloProfile` in the same list. `VerifyKilo` adds none itself (VB35). In `auth`, `KiloProfile` resolves it with its other options (`kilo_device.go:188`) and sends the request through `doBounded`'s variant that takes the function (D1b); `doBounded` itself, and the eight other call sites, are unchanged (VB38).
* No new package, no new coverage floor, no new row in R2's table, and no new import for `x/signin`.

### D3. What does not change

* With no option, every request, deadline and result of `VerifyKilo` is as today, and the existing tests pass unchanged, `TestVerifyLimitStartsAtTheDefault_0080` and `TestVerifyKilo_Stall_0080` among them (the latter subject to VB-Q3).
* The wizard's Kilo check runs `signinflow.VerifyKilo` under its own `Options.DiscoverLimit` (C1) and does not read the option (VB25).
* `signin.Start` and every other auth request keep their bounds (VB26).
* No request on the wire changes (R45); no environment variable is read (R30).
* No file of 0102's or 0106's scope changes (VB23).

### State table

Status: `decided` (outcome, test, plant), `out of scope` (reason), `open` (options, recommended first, costed). Tests carry the suffix `_0107` and live in the package named. Every new test waits on events only: it blocks on a channel the code under test closes, never on a fixed duration, and a hang is reported by `go test -timeout`, which every gate passes explicitly (VB21). "Held transport" is an in-memory `http.RoundTripper` that reports each request on a channel and answers only when the test releases it, returning `req.Context().Err()` once the request's context has ended and the test has released it. "Stalling transport" reports each request and returns `req.Context().Err()` when the request's context ends, never before, as a profile that does not answer does (`stall0080`'s shape, `verify_review_0080_test.go:16-24`). No socket is opened. Rows once marked *(VB-Q1)* were restated on 2026-12-29 under the owner's ruling and are no longer marked. Where a row says "both options", the test passes `signin.WithVerifyContext` and `auth.WithRequestContext` together, as gobble does.

| Row | Case | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| VB0 | The owner's ruling (gobble 0095 P7, 2026-12-29), "SDK seam to inject the timer", and the three rulings of 2026-12-29 under it (VB-Q1 to VB-Q3) | decided | `VerifyKilo`'s bound becomes a seam here, under this record, with the profile request's 30 s a second seam; both change nothing by default; they ship in 0102's `v1.38.0`, then gobble's pin bump | VB1 to VB40 | as each row |
| VB1 | Absent: neither option; the bounds reached on their own | decided | the check runs under `context.WithTimeout(ctx, verifyLimit)`, 10 s; a profile that never answers ends at the bound, and `VerifyKilo` returns nil, the request's context ended; `SetVerifyLimit` still sets the default; with that limit lifted to an hour and no option, `doBounded`'s 30 s is the request's bound | `TestVerifyContext_DefaultIsTenSeconds_0107` (signin, in a `synctest` bubble, a stalling transport): the profile request's deadline equals the bubble's start plus exactly 10 s; the bubble's clock reaches it and `VerifyKilo` returns nil after one request; subtest `hour_default`: with `SetVerifyLimit(time.Hour)` and no option, the request's deadline is start plus exactly 30 s; `TestVerifyLimitStartsAtTheDefault_0080` and every other existing `signin` test unchanged | plant: the default 11 s; the test fails with the exact value. Plant: `VerifyKilo` adds an `auth.WithRequestContext` of its own whenever `WithVerifyContext` is absent too; `hour_default` sees the hour and fails |
| VB2 | Nil: `WithVerifyContext(nil)` | decided | the same as absent, VB1 | `TestVerifyContext_NilIsTheDefault_0107` (signin, bubble): the 10 s deadline | plant: a nil `fn` refused with `ErrInvalidRequest`; the test fails |
| VB3 | Zero and negative: `fn` returns `context.WithTimeout(parent, 0)` or `-time.Second` | decided | the bound is over before the read: no request is sent (`kilo.go:116-118`), `VerifyKilo` returns nil ("cannot say"), and the `CancelFunc` is called | `TestVerifyContext_AlreadyOver_0107` (signin; subtests `zero`, `negative`): nil, zero requests recorded, cancel called once | plant: the check before the read removed (`kilo.go:116-118`); `net/http` still calls a custom transport with an ended context (0105-PLAN, Phase 0 pass 1, item 5), so a request is recorded and the test fails |
| VB4 | Huge: `fn` returns `context.WithTimeout(parent, time.Hour)` | decided | with `auth.WithRequestContext` also given (returning `context.WithCancel(parent)`), the request's deadline is the hour, not 10 s or 30 s; held, it has not returned; released with 200, `VerifyKilo` returns nil; with 401, an error matching `ErrAuthFailure`. With the verify option alone, the request's nearer bound, `doBounded`'s 30 s, is its deadline | `TestVerifyContext_LongBound_0107` (signin, bubble; subtests `accepted`, `refused`, `verify_only`): the held request's deadline equals start plus exactly one hour (`verify_only`: exactly 30 s); a non-blocking check that `VerifyKilo` has not returned; release; the result | plant: the site keeps `verifyLimit` when the option is given; the deadline is 10 s and the test fails |
| VB5 | No deadline: both options, each returning `context.WithCancel(parent)` | decided | the request carries no deadline (`Deadline` reports false); it ends only at the profile's answer, the end of either context or the caller's cancel | `TestVerifyContext_NoDeadline_0107` (signin): the held request's `Deadline` reports false; released, the profile's answer decides | plant: `doBounded`'s 30 s applied beneath the auth option's context (its function ignored); the request has a deadline and the test fails |
| VB6 | The bound ended at the test's event, `Err` `context.DeadlineExceeded` (the PLAN's `eventBound`) | decided | the read ends; `VerifyKilo` returns nil, "cannot say"; the returned `CancelFunc` has been called by the time it returns, which is the test's signal that the check has ended | `TestVerifyContext_EndsOnTheTestsEvent_0107` (signin): held request, the test ends the bound, releases; nil; the cancel called | plant: the `CancelFunc` not called on return; the test's non-blocking check fails |
| VB7 | The bound ended by cancel: `fn` returns `context.WithCancel(parent)` and the test cancels it | decided | as VB6: nil. `VerifyKilo` tells only the caller's end from any other (C3); there is no site split like 0105's LB28 | `TestVerifyContext_EndsOnTheTestsEvent_0107`, subtest `canceled`: nil, and not an error matching `context.Canceled` | plant: `VerifyKilo` returns the bound's error when it is `context.Canceled`; the subtest fails |
| VB8 | The caller cancels while the read is held, the bound live | decided | an error matching `context.Canceled`, wrapped ("signin: verify the Kilo key: …"), not `ErrAuthFailure`; `ErrorKindOf` gives `canceled`; the cancel called | `TestVerifyContext_CallerCancel_0107` (signin; subtests `default_bound`, `no_deadline` with both options): the transport reports the request, the test cancels the caller's context, releases; the error and the kind | plant: the site passes `context.WithoutCancel(ctx)` to `fn`; the caller's cancel no longer ends the read, so the released request answers and `VerifyKilo` returns nil, or, under the stalling transport, the test hangs and `-timeout` names it; either way the test fails |
| VB9 | Both ended before `VerifyKilo` returns, the bound first, then the caller | decided | the caller's error wins (C3: the check reads the caller's context after the read returns) | `TestVerifyContext_CallerAfterBound_0107` (signin): held request; the test ends the bound, then cancels the caller, then releases; an error matching `context.Canceled` | plant: `VerifyKilo` returns nil whenever the bound ended first (it checks the bound's end before the caller's); the test fails |
| VB10 | The caller cancels after `VerifyKilo` returned | decided | nothing changes: the nil it returned stands, and its `CancelFunc` was called before the caller's cancel | `TestVerifyContext_CallerAfterBound_0107`, subtest `after_return`: the bound ended, released, nil returned, the cancel already called; then the caller cancels; no further request | none: an ordering the code cannot reach; the test pins it |
| VB11 | The caller's context already done at entry | decided | `fn` is called once with that context as `parent`; no request; an error matching the caller's error; the cancel called (as today: `kilo.go:116-118`, `verify.go:86-90`) | `TestVerifyContext_CallerDoneAtEntry_0107` (signin) | plant: `fn` skipped when `ctx` is done, and the error returned before it; the "called once" assertion fails |
| VB12 | gobble's case itself: the profile stalls, the test cancels at the held request, both options returning `context.WithCancel(parent)` | decided | the only end of the read is the caller's cancel; `VerifyKilo` returns an error matching `context.Canceled`; no real clock is in the path (the request carries no deadline) | `TestVerifyContext_StalledProfileCancel_0107` (signin): the SDK half of gobble's subtest, in memory, asserting the request's `Deadline` reports false at the moment the cancel is sent | plant: `doBounded`'s 30 s kept beneath the auth option's context; the deadline assertion fails |
| VB13 | Malformed: `fn` returns a nil context | decided | an error matching `llmprovider.ErrInvalidRequest` naming `signin.WithVerifyContext`, before any request; a non-nil `CancelFunc` returned with it is called; `ErrorKindOf` gives `invalid_request` | `TestVerifyContext_NilContext_0107` (signin): the error, the kind, no request, the cancel called once | plant: no nil check; the test panics and fails |
| VB14 | Malformed: `fn` returns a nil `CancelFunc` | decided | skipped; the check completes | `TestVerifyContext_NilCancel_0107` (signin) | plant: the nil called; the test panics and fails |
| VB15 | The option given twice; scoped with `For` | decided | the last one wins; inside `For(ProviderKilo, …)` it applies; inside `For` of another provider it is skipped and the default applies | `TestVerifyContext_LastWinsAndScoped_0107` (signin): markers from each `fn` on the request's context | plant: the first wins; the test fails |
| VB16 | The options refused by `CheckKiloOptions` (C2) | decided | unchanged: an error matching `ErrInvalidRequest`, no request, and `fn` is not called | `TestVerifyContext_RefusedOptions_0107` (signin): an option scoped to another provider, with `WithVerifyContext`; `fn` called zero times | plant: `fn` called before `CheckKiloOptions`; the count fails |
| VB17 | A credential with an organization (`kilo.go:113-115`) | decided | no request, nil, as today; `fn` is called once and its `CancelFunc` called (D1) | `TestVerifyContext_Organization_0107` (signin) | plant: the cancel not called on that path; the test fails |
| VB18 | Concurrent: one `fn` shared by 16 `VerifyKilo` calls at once | decided | no data race; each call's context is its own; each request carries its own call's marker | `TestVerifyContext_Concurrent_0107` (signin) under `-race`; repeated `GOMAXPROCS=2 go test -race -count=50` | plant: an unsynchronised counter in the option's read; `-race` reports it |
| VB19 | The options where their reader is not the reader: a provider's `New`, `catalog.List`, and `auth.KiloProfile` given `signin.WithVerifyContext` only | decided | ignored (R18): no error; `auth.KiloProfile` called directly with `signin.WithVerifyContext` alone still applies its 30 s | `TestVerifyContext_IgnoredElsewhere_0107` (signin: Kilo's `New` and `catalog.List` accept both options; `auth.KiloProfile` direct, in a bubble, with `signin.WithVerifyContext` alone: deadline start plus exactly 30 s); `auth.WithRequestContext` given to `New` and `catalog.List`: `TestRequestContext_IgnoredElsewhere_0107` (auth) | plant: `auth.KiloProfile` lifts its bound when it sees any shared option it does not know; the signin test fails |
| VB20 | The exported API | decided | `python3 -B tools/apidiff.py v1.37.0` run at the start of Phase 1 (the baseline, which may already list names of 0102's later phases) and at its end differ by exactly two lines, `./llmprovider/x/signin.WithVerifyContext: added` and `./llmprovider/auth.WithRequestContext: added`; `make api-check` exits 0 (`x/` is reported, never failed, C8; the v1 name is additive) | `make api-check`; `python3 -B tools/apidiff.py v1.37.0` before and after; `make docs-check` | plant: a further exported name on a scratch clone; the PLAN's check lists one line more and fails |
| VB21 | How the new tests wait | decided | on events only: no `time.After`, `time.Sleep`, `time.NewTimer` or bounded `select` decides a new test; `synctest` holds only in-memory tests | a review check: `rg -n 'time\.After\|time\.Sleep\|NewTimer' -g '*_0107_test.go'` finds nothing | plant: a `time.After(2*time.Second)` in one new test; the check lists it |
| VB22 | Docs | decided | `VerifyKilo`'s doc (`verify.go:31-32`, `:54-55`, `:65-67`) names `WithVerifyContext` where it states the 10 s, and `auth.WithRequestContext` where it says the request carries its own bound; `KiloProfile`'s doc ("A request is bound by 30 s.", `kilo_device.go:183`) names the option; R17's list of shared options gains both names, the first marked experimental, by a dated amendment citing this record; `docs/architecture.md` (`:155`, `:1552-1562`) and `README.md` (`:534-548`) name them where they state the 10 s; `CHANGELOG.md` **Added**, two entries | `make docs-check links-check markdownlint changelog-check`; a review check that each place stating the 10 s or the 30 s names the options | plant: the option's sentence removed from `VerifyKilo`'s doc; `TestVerifyContext_DocRule_0107` (signin, through `go/doc`) fails; the same for `KiloProfile` and `TestRequestContext_DocRule_0107` (VB40) |
| VB23 | Overlap with 0102 and 0106 | decided | no file of 0102's scope (`internal/probebound`, `providers/chatcompat`, `wizard`) or 0106's (`tools/`, `scripts/`, `Makefile`, `.gitattributes`, the workflow) is edited; `docs/README.md`, `CHANGELOG.md` and the guides have one writer at a time; 0107 and 0102 may commit to `main` in either order (VB-Q2); the PLAN's Phase 0 lists every uncommitted file and its stream and stops if one is in this record's scope | the PLAN's Phase 0 and each phase's `git status` check | none: a check of the tree |
| VB24 | `fn` returns a context not derived from `parent`, blocks or panics | out of scope | the SDK cannot tell how a context was made, and `fn` is the caller's code; the doc states the contract (D1), and VB8 pins the conforming case (as 0105's LB23, LB24) | - | - |
| VB25 | The wizard's Kilo check | out of scope | it runs under its own `Options.DiscoverLimit`, already a caller's setting (C1), and does not read `signin.WithVerifyContext`; its `Options.Discover` reaches `auth.KiloProfile` without `auth.WithRequestContext`, so its request keeps 30 s; no consumer asks for more | - | - |
| VB26 | Widening `auth.WithRequestContext` to other requests: `signin.Start`'s device authorisation and the OAuth requests, the other eight `doBounded` call sites (C10) | out of scope | none is in gobble's stalled path, none resolves options, and the ruling names the profile request; VB38 pins that they keep 30 s | - | - |
| VB27 | Promoting `x/signin` out of `x/` | out of scope | R4: a promotion is its own record; this record adds one experimental name and changes no promise | - | - |
| VB28 | `auth.WithRequestContext` absent | decided | `KiloProfile` sends its request under `doBounded`'s 30 s, as today; an unrelated shared option changes nothing | `TestKiloProfile_RequestBoundKept_0107` (auth, bubble; subtests `no_option`, `unrelated_option`): the request's deadline is start plus exactly 30 s | plant: the bound lifted whenever the profile has any shared option (PA28); the subtest fails |
| VB29 | Nil: `WithRequestContext(nil)` | decided | the same as absent, VB28 | `TestRequestContext_NilIsTheDefault_0107` (auth, bubble): the 30 s deadline | plant: a nil `fn` lifts the bound (PA29); the test fails |
| VB30 | `fn` returns a context that has already ended (`WithTimeout(parent, 0)`, a cancelled `WithCancel`) | decided | `KiloProfile` checks the returned context before sending: no request, an error matching that context's error, wrapped ("kilo: profile: …"), the `CancelFunc` called once | `TestRequestContext_AlreadyOver_0107` (auth; subtests `zero`, `canceled`): zero requests recorded, the error, the cancel count | plant: the check removed (PA30); `net/http` still calls a custom transport with an ended context (0105-PLAN, Phase 0 pass 1, item 5), so a request is recorded and the test fails |
| VB31 | `fn` returns a nil context | decided | an error matching `llmprovider.ErrInvalidRequest` naming `auth.WithRequestContext`, before any request; a non-nil `CancelFunc` returned with it is called; `ErrorKindOf` gives `invalid_request` | `TestRequestContext_NilContext_0107` (auth): the error, the kind, no request, the cancel called once | plant: no nil check (PA31); the test panics and fails |
| VB32 | `fn` returns a nil `CancelFunc` | decided | skipped; the call completes | `TestRequestContext_NilCancel_0107` (auth) | plant: the nil called (PA32); the test panics and fails |
| VB33 | When the `CancelFunc` is called | decided | once, when the reply's body is closed, or when the send fails: for a 200, a 401, a transport error and an undecodable body; never before the body is read | `TestRequestContext_CancelOnce_0107` (auth; subtests `ok`, `unauthorized`, `send_error`, `bad_body`): the call count is 1, and the context is still live while the body is read | plant: the cancel called right after the send (PA33); the body read fails and `ok` fails |
| VB34 | Ordering with `signin.WithVerifyContext`: both options, in either order | decided | the same outcome whichever is first: the auth `fn`'s `parent` is the verify context (a marker from the verify `fn` is visible to it); ending the verify context ends the request, ending the auth context ends the read, each leaves `VerifyKilo` nil ("cannot say") with both cancels called; the caller's cancel is the caller's error | `TestVerifyContext_BothOptions_0107` (signin; subtests `verify_first`, `auth_first`, `verify_ends`, `auth_ends`) | plant: the auth option applied to the caller's `ctx` in place of the request's parent (PA34); `verify_ends` hangs and `-timeout` names it |
| VB35 | Only one of the two options | decided | the auth option alone: the 10 s default bound still ends the request (deadline start plus exactly 10 s); the verify option alone with a deadline-free `fn`: `doBounded`'s 30 s is the deadline, documented; `VerifyKilo` never adds the auth option itself | `TestVerifyContext_OneOfTwo_0107` (signin, bubble; subtests `auth_only`, `verify_only`) | plant: `VerifyKilo` adds `auth.WithRequestContext(WithCancel)` whenever the verify option is given (PA35); `verify_only` sees no deadline and fails |
| VB36 | The caller cancels while the profile request is held, under a deadline-free `fn`, `KiloProfile` called directly | decided | an error matching `context.Canceled`, wrapped ("kilo: profile: …"), not `ErrOffline`; the cancel called | `TestRequestContext_CallerCancel_0107` (auth) | plant: `fn` given `context.WithoutCancel(parent)` (PA36); the test hangs and `-timeout` names it |
| VB37 | The option given twice; scoped with `For` | decided | the last one wins; inside `For(ProviderKilo, …)` it applies; inside `For` of another provider it is skipped and the 30 s applies | `TestRequestContext_LastWinsAndScoped_0107` (auth) | plant: the first wins (PA37); the test fails |
| VB38 | Other auth callers unaffected | decided | the other eight `doBounded` call sites (C10) keep 30 s whatever options the caller holds; no other function reads the option; `doBounded`'s signature and behaviour for them are unchanged | `TestRequestBound_OtherCallersKept_0107` (auth, bubble): the device authorisation request's deadline is start plus exactly 30 s with the option present in the same option list; the existing `authRequestTimeout` tests unchanged; a review check, `rg -n 'requestContext' llmprovider/auth`, shows only `KiloProfile` and the option's file | plant: `doBounded` itself lifts its bound for every caller (PA38); the test fails |
| VB39 | Concurrent: one `fn` shared by 16 `KiloProfile` calls at once | decided | no data race; each call's context is its own | `TestRequestContext_Concurrent_0107` (auth) under `-race`; repeated `GOMAXPROCS=2 go test -race -count=50` | plant: an unsynchronised counter in the option's read (PA39); `-race` reports it |
| VB40 | Docs of the auth option | decided | `WithRequestContext`'s doc states every bullet of D1b, R51's concurrency sentence and R52's error kinds; `KiloProfile`'s "A request is bound by 30 s." names the option | `TestRequestContext_DocRule_0107` (auth, through `go/doc`); VB22's doc checks | plant: the option's sentence removed from `KiloProfile`'s doc (PA40); `DocRule` fails |
| VB-Q1 | The 30 s each auth request carries (C4) beneath `VerifyKilo`'s bound | decided (owner, 2026-12-29: "New auth seam") | a v1 option, `auth.WithRequestContext` (D1b), read by `KiloProfile` only, replaces the 30 s for that request; gobble passes it with the verify option; `VerifyKilo` adds none itself | VB4, VB5, VB12, VB19 and VB28 to VB40 | as those rows |
| VB-Q2 | The release version, and its ordering with 0102 and 0106 | decided (owner, 2026-12-29: "Ship inside 0102's v1.38.0") | no separate release or tag from this record; it lands on `main` and ships in 0102's `v1.38.0`; the gobble pin bump waits for `v1.38.0`; `v1.37.0`'s changelog promise stays as is; 0102's PLAN carries a dated cross-reference note in its release phase (written 2026-12-29) | the PLAN's Phase 3 (hand-off) and Phase 4; 0102's release | none: a version and an ordering |
| VB-Q3 | The SDK's own wall-clock stall test, `TestVerifyKilo_Stall_0080` (C6) | decided (owner, 2026-12-29: "Convert it here (Recommended)") | converted through the seam, both options given: the first case ends an `eventBound` at the held request and asserts nil, one request and the `CancelFunc`; the second cancels the caller at the held request and asserts the caller's error; the `took` assertions (`verify_review_0080_test.go:45-46`, `:59-60`) go, replaced by those events, no claim weakened | `TestVerifyKilo_Stall_0080`, converted | plant PV-Q3: a stub that never calls `fn`; the test hangs and `-timeout` names it |

### Questions ruled by the owner (2026-12-29)

The text of each question is as drafted; the ruling is the line under each heading. No row is open.

#### VB-Q1. The 30 s request bound beneath `VerifyKilo`'s bound

**Ruled 2026-12-29: option 2, "New auth seam"**, read as `auth.WithRequestContext`, narrowed to `KiloProfile`'s request (D1b, VB26). Options 1 and 3 are not taken; option 1's marker is dropped (D2). The cost line of option 2 below named a wider scope and a minor release; the scope is narrowed, and the release is 0102's minor `v1.38.0` (VB-Q2).

`doBounded` (C4) bounds the profile request at 30 s under every caller. Under today's 10 s it never decides. Under a deadline-free or hour-long `fn`, it does: a stall of 30 s ends the read, `VerifyKilo` returns nil, and gobble's stalled subtest takes the same path G4 describes, after 30 s in place of 10 s. The owner's ruling rejected that dependence for the 10 s.

1. **With the option given, `fn`'s context is the request's only bound (Recommended).** `VerifyKilo` adds a module-internal marker to the options of its profile read (D2), and `auth.KiloProfile` then sends that request without `doBounded`'s 30 s. Without the option, nothing changes. Cost: about ten lines in `auth` and `internal/kiloendpoint` and one in `internal/signinflow`; rows VB4, VB5, VB12 and VB19 with their plants, including an `auth` test; no exported name, no change to R2's table; `auth.KiloProfile`'s contract for its own callers unchanged. The caller who passes a deadline-free `fn` against a profile that never answers holds the check until it cancels, which D1's doc says.
2. **A second, v1 seam in `auth`:** `auth.WithRequestContext(fn) llmprovider.Option`, shared, read by `doBounded` for `KiloProfile` (and, in fairness, every auth request that takes options). Cost: a v1 name under R48's promise, a wider scope (every `doBounded` caller that resolves options), more rows and a longer review, and a minor release: `v1.37.1` is then not open (VB-Q2's option 1 falls away).
3. **Leave the 30 s; gobble records it as the one residual real-clock bound.** Cost: nothing here. gobble's stalled subtest would still change its outcome if a goroutine stalled for 30 s, the same dependence the owner declined for 10 s; gobble's 0095 would need its R7 amended or an exception recorded, the outcome the ruling chose the seam over.

#### VB-Q2. The release version, and its ordering with 0102 and 0106

**Ruled 2026-12-29: option 3, "Ship inside 0102's v1.38.0"**, with the cost lines below accepted: gobble's P7 waits for 0102's release, and 0102's `apidiff` list and stop condition gain this record's two lines (a dated note in 0102's PLAN, not an amendment of its decisions). No `v1.37.1`.

The change adds one name under `llmprovider/x/` and no v1 name (under VB-Q1's options 1 and 3). 0102's Phases 1b to 3 are promised as `v1.38.0` in `v1.37.0`'s released section (C9). 0106 releases nothing.

1. **`v1.37.1`, tagged on `main` before any 0102 Phase 1b to 3 commit lands there (Recommended).** Cost: the first patch section of this changelog with an **Added** entry, defensible because `x/` is outside the promise (R4, R48) and no v1 name changes; 0102's Phases 1b to 3 wait to commit until `v1.37.1` is served by the proxy (one build phase and a release; no 0102 phase has started since `v1.37.0`); 0106's tooling commits may ride in the tag, as they change no package. `v1.37.0`'s sentence about `v1.38.0` stays true. gobble bumps from `v1.37.0` to `v1.37.1` only. Not available under VB-Q1's option 2.
2. **`v1.38.0`, with 0102 re-targeted to `v1.39.0`.** Cost: `v1.37.0`'s released section (`CHANGELOG.md:41-42`) then names the wrong version for 0102's marking and cannot be edited (`make changelog-check` keeps released sections as released), so `v1.38.0`'s section carries a correction; 0102's DE54 is amended a third time and re-approved.
3. **Ride in 0102's `v1.38.0`.** Cost: gobble's P7 waits for 0102's Phases 1b, 2 and 3 and their release; 0102's `apidiff` list and its stop condition gain this record's line (an amendment of 0102, re-approved); the two streams share one release gate, so a defect in either holds both.

#### VB-Q3. The SDK's own wall-clock stall test

**Ruled 2026-12-29: option 1, "Convert it here (Recommended)"**, recorded before the edit, as the PLAN's stop condition requires.

`TestVerifyKilo_Stall_0080` (C6) asserts elapsed real time in both cases, the same class of decider this record removes from gobble's test. It is outside the ruling's words, and found while drafting this record.

1. **Convert it here, through the seam (Recommended).** Its first case ends an `eventBound` at the held request and asserts nil, one request and the `CancelFunc`; its second cancels the caller at the held request and asserts the caller's error; the `took` assertions go, replaced by those events, with no assertion weakened (each claim is still asserted, by an event in place of a duration). `SetVerifyLimit` stays for VB1's plant and `TestVerifyLimitStartsAtTheDefault_0080`. Cost: one existing test rewritten, which the PLAN's stop condition otherwise forbids, so this ruling must be recorded first; one row; about 40 lines.
2. **A follow-up for the coordinator's list, outside this record.** Cost: nothing here; the SDK keeps a test of this very function that a loaded machine can fail.
3. **A later sweep of the SDK's wall-clock tests in a record of its own, as gobble's 0095 did.** Cost: a survey of every test file, a new pair and its review; this test waits for it.

### Consequences

* Good, because gobble's stalled subtest can make the caller's cancel the only end of the check (G5), so no clock decides it: passing both options, none at all in the SDK's part of the path.
* Good, because with no option nothing changes: the same bound, the same request, the same results, the same existing tests.
* Good, because the name is in the experimental package that already holds `VerifyKilo`, so no v1 promise grows (C8), and its shape is 0105's.
* Neutral, because gobble then bumps its pin, from `v1.37.0` (G6) to `v1.38.0`, with `go mod tidy` changing only the pin lines, and adds a test-only hook that reaches `checkListing`'s `VerifyKilo` options (G2's pattern: nil in production, set only through `export_test.go`) and passes both options through it; the second option's package, `auth`, must be importable from that file. Which hook, a new one or `testListOptions` passed there too, is gobble's amendment; the coordinator relays it.
* Neutral, because it ships in 0102's `v1.38.0` (VB-Q2), a minor release: the changelog's **Added** section carries two entries, and the pin bump waits for that tag. ~~A patch section with one **Added** entry.~~
* Bad, because a function option is easier to misuse than a number: a context that ignores its parent (VB24), or a deadline-free one against a profile that never answers, which holds the check until the caller cancels. The doc states both.
* ~~Bad, because, under VB-Q2's option 1, 0102's Phases 1b to 3 wait for this release.~~ *(Not taken, 2026-12-29.)* Bad, because gobble's P7 waits for 0102's release (VB-Q2).
* Bad, because a second name joins R48's v1 promise, and its contract with it; and a caller who passes only one of the two options still has the other bound (VB35), which both docs state.

### Confirmation

* Every decided row's test passes on this macOS machine in the PLAN's phase gate, and on the three hosts in 0102's release run, which covers these tests (VB-Q2); VB18's and VB39's tests pass `GOMAXPROCS=2 go test -race -count=50` on this macOS machine and on the Linux machine.
* Every plant named in the table is caught on a scratch clone (`python3 -B tools/plant.py`), and every new test is seen red before its code (`python3 -B tools/redgreen.py --expect fail`).
* `python3 -B tools/apidiff.py v1.37.0` differs from its Phase 0 baseline by exactly VB20's two lines.
* `rg -n 'context.WithTimeout\(ctx, verifyLimit\)' llmprovider/x/signin` finds only the default function after Phase 1.
* gobble's converted stalled subtest passes against `v1.38.0`, passing both options, with the only end of the check its cancel (gobble's own gate, after the bump).

## Pros and Cons of the Options

### A. An exported function option on the verify call

* Good, because a test removes the bound (`context.WithCancel(parent)`) or ends it at an event and sees the end through the `CancelFunc` (G5, VB6, VB12).
* Good, because the default function is today's call, so the default is unchanged by construction (VB1).
* Good, because it rides the option list gobble already passes to `VerifyKilo` (G1), and every other reader ignores it (R18, VB19).
* Good, because it is 0105's shape: one contract for every injectable bound in the module.
* Neutral, because gobble needs a test-only hook to reach `checkListing`'s options (G2), and a second option, `auth.WithRequestContext`, to remove the 30 s beneath (VB-Q1).
* Bad, because the contract (derive from `parent`, return promptly) is documented, not enforced (VB24).

### B. A duration option

* Good, because it is the simplest to state.
* Bad, because "no deadline" needs a sentinel, and zero and negative then mean something other than `context.WithTimeout` makes of them (VB3).
* Bad, because the test's usable values (an hour) still leave a real-clock deadline that changes the outcome if it fires (G5).

### C. A context-carried function

* Good, because gobble's test could set it on the context it gives `Wait`, with no gobble hook at all.
* Bad, because the `context` package's doc reserves values for request-scoped data, not optional parameters, and every call under that context, listings and refreshes included, would carry it.
* Bad, because it breaks the module's options convention (R17) and 0105's precedent, and a caller reading `VerifyKilo`'s signature cannot see it.

### D. An unexported test hook reachable only through a `_test` export

* Good, because it adds nothing to the built package (0080-MADR D10's reason for `SetVerifyLimit`).
* Bad, because a `_test.go` file compiles only into its own package's test binary: gobble's test, in another module, links the non-test build, where the name does not exist (C5). It cannot serve the ruling.
* Bad, because it is process-wide, as 0105's option D was.

### E. A clock injection

* Good, because one clock could drive every timer in the package.
* Bad, because `context.WithTimeout` takes no clock: the SDK would reimplement deadlines for one bound, as 0105 found for its option C.
* Bad, because the 30 s beneath (C4) is in `auth`, so the clock would have to reach `auth` as well.

### F. Reuse `catalog.WithListingContext`

* Good, because it adds no name.
* Bad, because it changes what a released v1 name means: its doc bounds model listings (0105 D1), and a caller who gives one option set to listings and to `VerifyKilo` would couple two bounds unasked.
* Bad, because `x/signin` would read a `catalog` option's value from `internal/transport`, an import R2's table does not list for it.

### G. No SDK change

* Good, because nothing is released.
* Bad, because the owner ruled the seam into this module (VB0), and gobble's subtest's outcome would keep depending on time (G4).

## More Information

* gobble-cli `0095-MADR-wall-clock-free-tests.md` R7 and `0095-PLAN-wall-clock-free-tests.md` P7 pass 2, item 3: the consumer, its classification question and its pin bump.
* `0105-MADR-injectable-model-listing-bound.md` and `0105-PLAN-injectable-model-listing-bound.md`: the precedent, whose shape, contract words, test helpers (`eventBound`, the held transport), plants and release steps this record follows.
* `0080-MADR` D10 and Q5: `VerifyKilo`, its 10 s bound and `SetVerifyLimit`.
* `0102-MADR-configurable-local-server-discovery.md` and `0102-PLAN-configurable-local-server-discovery.md`: the `v1.38.0` stream this record ships with (VB-Q2); its PLAN's release phase carries a dated cross-reference note (2026-12-29). `0106-MADR-windows-tooling-parity-for-the-gate-and-scripts.md`: the Windows gate, which may or may not have landed when this record's PLAN runs (the PLAN's gates say what each case runs).
