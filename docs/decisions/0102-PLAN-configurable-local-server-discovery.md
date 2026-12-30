---
status: in-progress
date: 2026-12-30
associated-madr: "0102-MADR-configurable-local-server-discovery.md"
decision-makers: repository owner
---

<!-- markdownlint-disable MD013 MD024 -->

# Implement Configurable Local-Server Discovery and the Marking of Servers a Consumer Cannot Run

Associated MADR: [0102-MADR-configurable-local-server-discovery.md](0102-MADR-configurable-local-server-discovery.md)

## Goal

The MADR's decided rows DE1 to DE30 and DE33 to DE53, once the owner has set
the MADR `accepted`. The owner ruled its two first questions on 2026-12-13:
DE31 (discovery only; the magictools record handles the pre-fill of the
Registry's rows) and DE32 (`v1.36.0` carries both and closes 0101); and three
more in record pass 2: DE18 (R1, `New` refuses the option by type, any id),
DE33 (R2, `authcontract/v0.1.1` is tagged too) and DE39 (the SDK wizard marks
a found server the consumer cannot run).

* `chatcompat.WithDiscoveryEndpoints`, `chatcompat.DiscoveryEndpointsFromEnv`
  and `wizard.Options.LocalServerEndpoints` exist, with the validation,
  precedence and limits of the rows.
* `wizard.Options.LocalServerProviders`, `chatcompat.Family` and
  `wizard.Choice.Unavailable` exist; with a declaration the wizard identifies
  an Ollama by `GET /api/version`, offers it as `ollama`, and lists every found
  server it cannot run as unavailable, with a reason, which no Prompter can
  turn into a Result.
* With nothing set, `Discover` and the wizard ask the same seven ports in the
  same order as at `2f6982c`, and a run with no declaration sends no probe and
  shows today's rows.
* Docs, `CHANGELOG.md` and `authcontract/CHANGELOG.md` say so, and the owner
  tags ~~`v1.36.0`~~ ~~`v1.37.0`~~ (DE54, 2026-12-26) `v1.38.0` (DE54's
  amendment, 2026-12-27) and `authcontract/v0.1.1` (DE55: in the same release
  step) after CI is green.

This PLAN is `proposed`. It is not approved. The MADR is `accepted` again
(2026-12-26: DE55 to DE60 are ruled, no row is open): no phase starts until the
owner approves this PLAN and says `proceed` or `do phase N`.

*(2026-12-26, re-ground: the MADR was `accepted` on 2026-12-13, went
`proposed` with DE55 to DE60 `open` from the re-ground's missing-case review,
and is `accepted` again once the owner ruled the six the same day. The owner's
re-target, DE54, moves the release to `v1.37.0` and every `apidiff` comparison
to `v1.36.0`. The steps below that the six rows touch name their ruled
outcome and test. The re-ground's results and the rulings are the first two
entries of the execution record.)*

*(2026-12-27, DE54's amendment, the version only: the owner ruled on
0105-MADR-injectable-model-listing-bound.md's LB-Q1, "Release 0105 first as
v1.37.0 (Recommended)". 0105 releases first as `v1.37.0`, and this PLAN's
release is `v1.38.0`. Every `apidiff` comparison of Phases 1b, 2 and 3 is
against `v1.37.0`. **Ordering:** Phases 1b, 2 and 3 do not run while 0105's
code is in the tree unreleased; this PLAN resumes, with a Phase 0 re-ground
at that `HEAD`, once `v1.37.0` is served by the proxy. Whether `v1.37.0`
carries Phase 1's three names, already on `main`, is 0105's LB-Q3, open; DE30's
list against `v1.37.0` is restated when it is ruled. Below, each forward-looking
`v1.37.0` is struck and re-targeted; the execution record is history and is not
edited.)*

*(2026-12-27, second amendment, the owner's ruling on 0105's LB-Q3, "v1.37.0
includes 0102 P1 (Recommended)": this PLAN's Phase 1, already on `main`
(`7e60a67`), ships in 0105's `v1.37.0`, so DE30's single release splits.
**Phases 1b to 3 target `v1.38.0`, with `apidiff` base `v1.37.0`, and the list
they check is three lines, not six:** `chatcompat.Family`,
`wizard.Choice.Unavailable`, `wizard.Options.LocalServerProviders`, each
added, and no incompatible change. Wherever Phases 1b to 3, the Verification
and the test map say "DE30's six additions" for the `apidiff` check, it reads
these three; the six are kept as history. Phase 2's `CHANGELOG.md` entry (DE30)
covers what `v1.37.0`'s entry (written by 0105's Phase 3, with its LB43
wording) does not: the Ollama identification, the marking and
`LocalServerProviders`. The endpoint options ship one release before the
marking; 0105's LB43 rules that `v1.37.0`'s entry carries the facts and no
"experimental" label. Phase 0's re-ground on resuming also checks that
`v1.37.0`'s changelog section names Phase 1's three names and the variable.
**This PLAN needs the owner's re-approval before Phases 1b to 3 resume**: the
split changes its release steps and its `apidiff` lists. The execution
record is history and is not edited; its new entry is the last one.)*

### Exported names (R55)

Each with the call site that needs it; the MADR's API table is the source.

| Name | Call site |
| :--- | :--- |
| `chatcompat.WithDiscoveryEndpoints` | `wizard`'s `withLocalServers`; gobble-cli's configure step |
| `chatcompat.DiscoveryEndpointsFromEnv` | `wizard`'s `withLocalServers`, with `Options.LookupEnv` |
| `wizard.Options.LocalServerEndpoints` | mcp-server-magictools' `configureTier` |
| `wizard.Options.LocalServerProviders` | mcp-server-magictools' `configureTier` (its 0045-MADR L20a (3), L20k) |
| `chatcompat.Family` | a consumer's `LocalServerProviders`; `wizard`'s `withLocalServers` |
| `wizard.Choice.Unavailable` | `wizard`'s `chooseProvider`; `TextPrompter`; a consumer's Prompter |

## Scope

### In scope

* `internal/probebound/` (DE56: the module-internal hook package holding the
  production 300 ms bounds, read by `chatcompat` and `wizard`, with the test
  helper that lengthens them to 30 s for one test) and its test.
* `llmprovider/providers/chatcompat/` (the option, the helper, the constant,
  `Discover`'s resolution of its list, `New`'s type check) and its tests:
  `discover_endpoints_0102_test.go`, `discover_endpoints_0102_windows_test.go`
  (DE58: `//go:build windows`), and the live test
  `live_discover_endpoints_0102_test.go` (DE28; the path
  `scripts/check_tables.py` reads).
* `wizard/` (`Options.LocalServerEndpoints`, `Options.LocalServerProviders`,
  `Choice.Unavailable`, `withLocalServers`, the probe, the provider menu,
  `choose`, `TextPrompter`'s `renderChoices`, `Select` and `MultiSelect`) and
  its tests: `local_server_endpoints_0102_test.go`,
  `local_server_providers_0102_test.go`, `text_prompter_unavailable_0102_test.go`.
* `README.md`, `docs/architecture.md`, `docs/guides/api-standards.md` (R17, R30
  lists, by an amendment citing the MADR), `AGENTS.md` (the two live variables),
  `CHANGELOG.md`, `authcontract/CHANGELOG.md` (DE33), `docs/README.md`, this
  pair, and 0101's PLAN status in Phase 3.
* `scripts/coverage-floors.txt` only if a floor must change, by this record.
* `.golangci.yml`: one exclusion rule, `gosec` `G704` in
  `llmprovider/providers/chatcompat/discover.go` only (MADR DE63; added
  2026-12-26 by deviation D2's ruling, Phase 1).

### Out of scope

* The magictools record and harness, its `go.mod` bump, and its Prompter over
  pterm (MADR C14, DE27, DE47).
* Discovery of a server on another host (MADR option D, refused).
* A provider's default-endpoint override and the Ollama pre-fill of the
  Registry's own row (MADR DE31: the owner ruled them magictools' concern).
* A change to the `Prompter` interface, or an interactive Prompter in the SDK
  (MADR DE47).
* The root module's requirement of `authcontract`, which stays v0.1.0 (DE33).
* The tags: they are the owner's, in Phase 3.

## Rules for every phase

* **Approval.** The owner approves this PLAN, whole or by phase, after the MADR
  is `accepted`. A phase that finds a decided row wrong stops and records a
  dated deviation here and an amendment in the MADR before going on.
* **Red first, with plants.** A test is written before its code and seen to
  fail at the code that lacks it: `python3 -B tools/redgreen.py SPEC.json
  --expect fail` on a scratch clone, then `--expect pass` with the code. Each
  plant the MADR's rows name is run with `python3 -B tools/plant.py SPEC.json`
  on a scratch clone, never in the tree, and its FAIL line is recorded.
* **Tests do not depend on the host (DE26).** No new test opens or dials a
  default port. A listener uses `internal/nettest.Port(t)`; a port that need
  not be real uses a recording transport. A guard fails a test, naming the
  port, on any request to a port it did not name.
* **Hosts.** Local checks run on this Mac. A heavy run, `python3 -B
  tools/gate.py` or any `-race` or `-count` run, goes through
  `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- <command>` on this
  Mac, or `~/.agents/skills/available-dev-hosts/scripts/run-on-host --race --
  <command>` on the host `pick-host` prints, which keeps the run off WSL. Never
  WSL, never a bare `run-on-host`, one heavy run per host at a time. The
  repeat-race run for the concurrency tests (DE19, DE24, DE53) is `GOMAXPROCS=2 go
  test -race -count=50 -run '_0102$' ./wizard ./llmprovider/providers/chatcompat`,
  through `run-heavy` here and through `run-on-host --race` on a Linux host
  when `pick-host` offers one. The pass of a barrier test is an event (all
  requests arrived); its bounded wait only ends a broken run (MADR DE19), so no
  wall-clock deadline decides a pass. `make lint` and `make vuln` are light and
  may run here.
* **Host gates (added 2026-12-26; they replace "when `pick-host` offers one"
  above).** Every build phase that adds Go (1 and 1b) passes three hosts, one
  heavy run per host at a time, never WSL:
  * **darwin, this Mac (commit gate):** `go test ./wizard
    ./llmprovider/providers/chatcompat` here; `run-heavy -- env GOMAXPROCS=2 go
    test -race -count=50 -run '_0102$' ./wizard
    ./llmprovider/providers/chatcompat`; `run-heavy -- python3 -B tools/gate.py`.
  * **Linux, bare metal:** `run-on-host --need linux --no-wsl --race -- env
    GOMAXPROCS=2 go test -race -count=50 -run '_0102$' ./wizard
    ./llmprovider/providers/chatcompat`, before the phase's commit, for every
    new goroutine or timer test (DE17, DE19, DE24, DE53, DE56, DE58's
    fake-dialer test and DE59); a lower count only if the host cannot finish
    50 inside its cap,
    recorded with the reason.
  * **Native Windows, the Windows laptop:** `run-on-host --need windows -- go
    test -count=1 -run '_0102$|_0066$|_0061$' ./wizard
    ./llmprovider/providers/chatcompat` before the phase's commit (DE58's
    Windows-only socket test runs here, and only here); `python3 -B tools/gate.py` there before the push, which runs on
    Windows since 0104-MADR-gate-windows-load-and-denyscan-placeholder.md.
  * **Before the push (Phase 3, step 1):** the full suite once on each of the
    three hosts: `go test -shuffle=on ./...` and `go -C authcontract test
    -shuffle=on ./...` on each; `-race` on Linux; `tools/gate.py` on this Mac
    and on the Windows laptop. Each exit is recorded in the execution record.
* **Checks before staging**, each exit status captured before any filter:
  `make pre-add-check FILES="..."` for Go files; `python3 -B tools/gate.py`
  (the change holds Go, so `--markdown` refuses it); `python3 -B tools/claims.py`
  on this pair; `make records-check`; `python3 -B tools/recordlint.py
  --changed`; `python3 -B tools/denyscan.py --changed`; `python3 -B
  tools/linkcheck.py`.
* **Stage, then the owner commits** with `git commit --no-edit`. A phase's
  commit follows its checks. The disclosure guard runs over the outgoing
  commits before the owner pushes. No tag and no push without the owner's word
  in the same turn.
* **Stop conditions.** A fact of the MADR no longer holds at `HEAD`; an
  existing test of `discover_0061_test.go`, `control_0066_test.go`,
  `localservers_0066_test.go` or `text_prompter_test.go` must change to pass
  (DE2, DE41); `make api-check` or `tools/apidiff.py v1.36.0` (DE54; `v1.35.2`
  before 2026-12-26; `v1.37.0` from 2026-12-27, DE54's amendment) lists a removal
  or an incompatible change, or any addition other than DE30's six (as
  restated after 0105's LB-Q3); a new test
  is seen to pass before its code; a plant is not caught; a third build pass on
  one phase. On any, stop and record a dated deviation here, with an MADR
  amendment where a decision or fact changes.

## Implementation Steps

### Phase 0: re-ground

Exit criterion: no blocker; every cited line holds at `HEAD`; DE55 to DE60
are ruled and recorded in their rows (done 2026-12-26); the MADR is
`accepted`; this PLAN is approved.

A records-only re-ground ran on 2026-12-26 (the execution record's first
entry). These steps run again at the build's `HEAD`, since code may land
between that pass and the build.

1. `git status --short` is clean but for this pair; `git log --oneline -3`;
   ~~`git tag --sort=-v:refname | head -3` shows `v1.35.2` newest and no
   `v1.36.0`~~ (2026-12-26: `v1.36.0` exists, 0103's) `git tag --list 'v1.3[6-9]*'`
   shows `v1.36.0` and no `v1.37.0`, and `git ls-remote --tags origin
   'v1.37*' 'authcontract/*'` shows neither `v1.37.0` nor
   `authcontract/v0.1.1`; `git tag --list 'authcontract/*'` shows
   `authcontract/v0.1.0` alone. *(2026-12-27, DE54's amendment: at the
   resumed re-ground, the tags show `v1.37.0` (0105's), served by the proxy,
   and no `v1.38.0`, locally or on the remote; `authcontract/v0.1.1` is still
   absent.)*
2. `python3 -B tools/claims.py docs/decisions/0102-MADR-configurable-local-server-discovery.md`
   exits 0 at its pins (58 rows from the re-ground of 2026-12-26; 47 at record
   pass 2), then with `--rev self=HEAD --rev mcp-server-magictools=HEAD`. A
   row that moved is corrected in the MADR's index by an amendment.
   * `git diff --stat 2f6982c HEAD -- wizard llmprovider/providers/chatcompat
     llmprovider/providers/ollama llmprovider/catalog
     llmprovider/internal/compatdialect llmprovider/settings.go
     llmprovider/options.go internal/nettest` prints nothing, or each changed
     file is read against the rows that cite it before Phase 1 starts.
   * The six names and `identifyBound` are still absent from every `.go` file.
3. Confirm DE18's premise at `HEAD` (record pass 2 read it, C19 to C22): the
   two resolutions of `chatcompat.New`, and that `For("chatcompat", …)` reaches
   the first. Record it in the execution record.
4. Read `internal/ambientcheck` and `scripts/check_tables.py` for the rules the
   new names and the two live variables meet (R30; AGENTS.md's live list).
5. `python3 -B tools/records.py open` shows this pair and 0100's and 0101's
   plans open, and nothing else new.
6. Confirm DE32 and DE33: the owner's rulings are in the MADR, and 0101's MADR
   and PLAN carry their dated pointers to both (the amendments of 2026-12-13,
   "the next release is 0102's `v1.36.0`" and "the nested module's tag").
   *(2026-12-26: those pointers name `v1.36.0`, which shipped 0101's floor
   without 0102; DE55's ruling is that `authcontract/v0.1.1` is tagged with
   ~~`v1.37.0`~~ `v1.38.0` (2026-12-27) and 0101 closes when 0102 ships, so 0101's MADR and PLAN get a
   dated pointer correcting "v1.36.0 carries both", in a 0101 pass or in
   Phase 3 before 0101's status changes.)*
7. DE55 to DE60 are ruled (2026-12-26): each row holds the owner's words and
   its outcome, the test map below names each ruled row's test, and the MADR's
   status is `accepted`. Re-read the MADR's status and rows at the build's
   `HEAD`.

### Phase 1: discovery endpoints, red first, with plants (DE1 to DE26, DE28, DE34 to DE38)

Exit criterion: no blocker; every decided row of this phase has its test, seen
red at the code that lacks it and green with it; every plant named in the
rows is caught (its FAIL line recorded); every pre-existing test of the two
packages is green unchanged; DE56, DE58 and DE59 have their tests as ruled
(the hook, the fake-dialer and Windows socket tests, both error kinds); the
host gates are green.

1. **Tests first.** Write each test the MADR names for these rows,
   `Test<Subject>_<Case>_0102`, in
   `llmprovider/providers/chatcompat/discover_endpoints_0102_test.go` and
   `wizard/local_server_endpoints_0102_test.go`: DE2's two default tests first
   (they must be green before any code, since they pin today's behaviour; they
   are the tests not seen red at the old code, and instead seen red by their
   plants), then DE1, DE3 to DE26, DE34 to DE38. Hosts are free ports or
   recording transports, behind the guard (DE26). Run them against the
   unchanged code: the `redgreen.py --expect fail` spec lists each, and the
   tests that name a missing symbol fail to build, which is a red the record
   counts only for the build error's own reason; the default's tests alone are
   `--expect pass`.
2. **Code.** In `chatcompat`: `WithDiscoveryEndpoints` as a scoped option of
   the scope `chatcompat`; `DiscoveryEndpointsFromEnv(lookup)` reading
   `LLMPROVIDER_DISCOVERY_ENDPOINTS`, a nil reader reading nothing (DE37); one
   function that parses and validates a list (DE3, DE6 to DE12, DE25, DE36),
   copies it (DE17) and holds it in the call's resolved settings, never in a
   package variable (DE24), the last value deciding (DE34); `Discover` asks
   `net.JoinHostPort(host, port)` for each, in the canonical spelling (DE20,
   DE36), all at once under the same bound, `discoverBound` made an unexported
   variable (DE19); with no list set it asks the seven defaults in their order
   (DE2). `chatcompat.New` refuses the option's value type among the values of
   both its resolutions (DE18). In `wizard`: the field `LocalServerEndpoints`;
   `withLocalServers` resolves DE13 and passes one option, reading nothing when
   `LocalServers` is off (DE15) or `ResolveCredential`'s id is the Registry's
   (DE35), and returns the error wrapped, naming the field when it was the
   source, before any question (DE16, DE25). The `localPort` rule and the id
   scheme are not changed (DE21, DE22). Every doc comment names the kinds
   returned (R52) and the concurrency (R51); `LocalServerEndpoints`' doc carries
   DE38's line.
3. **Green.** `redgreen.py --expect pass` on the same spec; `go test
   ./llmprovider/providers/chatcompat ./wizard` and `go vet ./...` here.
4. **Plants**, one spec each, on a scratch clone: DE1 (`WithDiscoveryEndpoints`
   unexported: the test does not build), DE2 (list reordered; 1234 dropped),
   DE3, DE6, DE7, DE9, DE10, DE11, DE12, DE13, DE14, DE15, DE17, DE18 (the type
   check removed), DE19 (sequential asks; the `ctx.Err()` check removed), DE20
   (a joined host without brackets), DE23, DE24 (a package variable), DE25,
   DE26 (an omitted override, caught by the guard), DE34 (two plants), DE35,
   DE36 (two plants), DE37. Each must FAIL, naming its test.
5. **Live test (DE28).** `TestLive_DiscoverEndpoints_0102` in
   `llmprovider/providers/chatcompat/live_discover_endpoints_0102_test.go`,
   tagged `live_gateways`, switched on by `LLMPROVIDER_LIVE_0102`, endpoint by
   `LLMPROVIDER_LIVE_0102_ENDPOINT`; it checks the listing and `/api/version`'s
   shape (DE42's rule); `go vet -tags live_gateways ./...` exits 0. On this Mac,
   where an Ollama answers, run it once by hand with the switch on and record
   its result line; with the switch off it skips with a reason. Its two plants
   (a stub with no Ollama marks; a stub whose `/api/version` is
   `{"version":1}`) run against a fake on a scratch clone.
6. **Repeat-race** for DE19 and DE24 as the rules say; record the counts.
   * *(Added 2026-12-26.)* **The re-ground's rows, as ruled:** DE56
     (`internal/probebound` first, before any wizard test that expects a
     server found; `chatcompat` reads `discoverBound` from it;
     `TestLocalServerEndpoints_BoundHook_0102`), DE58
     (`TestDiscoverEndpoints_SilentIsNoServer_0102` through a fake dialer on
     every OS, and `TestDiscoverEndpoints_ClosedPortWindows_0102` behind
     `//go:build windows`, which lengthens the bound with the hook and passes
     on the refusal event, never a deadline; it is written here, seen red and
     its plant caught on the Windows laptop) and DE59
     (`TestDiscoverEndpoints_EndedContext_0102/deadline_passed`, beside the
     cancel case, asserting `context.DeadlineExceeded` and not
     `context.Canceled`), each red first and its plant caught.
   * *(Added 2026-12-26, pass 2.)* **The Phase 1 code review's rows, as
     ruled:** DE58's Debug-line sub-case
     (`TestDiscoverEndpoints_NoServerLogged_0102`), DE61
     (`TestDiscoverEndpoints_RedirectNotFollowed_0102`; `Discover` asks
     through a copy of the client that follows no redirect) and DE62
     (`TestDiscoverEndpoints_BracketedIPv4Refused_0102`), and the fixes inside
     DE11 (the order case), DE12 (the cap checked as the list grows) and DE28
     (the URL from `BaseURL`, the hook), each red first and its plant caught.
   * *(Added 2026-12-26, pass 3.)* **Deviation D2's ruling, DE63 (a config
     change):** one rule in `.golangci.yml`'s `linters.exclusions.rules`
     (linter `gosec`, path `llmprovider/providers/chatcompat/discover\.go$`,
     text `G704`, its comment citing DE7 and DE61), and the two
     `//nolint:gosec // G704` directives removed from `discover.go`;
     nolintlint's settings (0021-MADR Z5) unchanged. Its check: `make lint`
     five times on this Mac and five on the Windows laptop, each with a fresh
     `GOLANGCI_LINT_CACHE`, every run exit 0; its two plants (the rule
     removed; a second gosec finding in the file still reported).
7. **Checks** of "Rules for every phase": `make pre-add-check`, `make lint`,
   `make api-check`, `make coverage-check` (R47: no floor falls), then
   `run-heavy -- python3 -B tools/gate.py`, exits recorded; then the host gates
   of "Rules for every phase" (Linux repeat-race, native Windows), exits
   recorded.
8. Stage the Go files, `git status --porcelain` shown; the owner commits.

### Phase 1b: the servers a consumer cannot run, red first, with plants (DE39 to DE53)

Exit criterion: no blocker; every decided row DE40 to DE53 has its test, seen
red at the code that lacks it and green with it; every plant named in the rows
is caught; every pre-existing test of `wizard` and `chatcompat`, the 0066 tests
and `text_prompter_test.go` among them, is green unchanged; `python3 -B
tools/apidiff.py v1.36.0` (DE54; `v1.37.0` from 2026-12-27) prints DE30's six
lines (as restated after 0105's LB-Q3) and nothing else;
DE57, DE59 and DE60 have their tests as ruled (the Registry's port probed,
the deadline case, the warning on a saved unavailable server).

1. **Tests first**, in `wizard/local_server_providers_0102_test.go` and
   `wizard/text_prompter_unavailable_0102_test.go`: DE41's test first (green
   before any code, since it pins today's behaviour, and seen red by its
   plant), then DE40, DE42 to DE53, behind DE26's guard, with a transport that
   answers `/v1/models` and `/api/version` by port. `redgreen.py --expect fail`
   as in Phase 1.
2. **Code.** `Choice.Unavailable` and its doc (DE45, DE47);
   `Options.LocalServerProviders` and its doc (DE40, DE41), copied (DE17),
   checked for a blank entry under `LocalServers` only (DE15, DE35, DE40);
   `chatcompat.Family`; in `withLocalServers`, with a declaration only, after
   DE21's and DE22's skips, one probe per found server, all at once, bounded by
   `identifyBound`, an unexported variable (DE42, DE48, DE51, DE53); the
   candidates and the reason (DE43, DE44); the provider menu's rows, default
   and pre-fill for an identified Ollama (DE43), and the `Detail` with the
   reason (DE44); `choose`'s enforcement and the no-available-row error (DE45,
   DE50); `ResolveCredential` by id (DE52); `TextPrompter`'s marker, refusal
   and default (DE46).
3. **Green.** `redgreen.py --expect pass`; `go test ./wizard
   ./llmprovider/providers/chatcompat` and `go vet ./...` here.
4. **Plants**, one spec each, on a scratch clone: DE1 (`Choice.Unavailable`
   renamed; *2026-12-29:* renamed to `Disabled` in every production file, caught by
   `go vet ./wizard` and by `apidiff`, as the MADR's row says), DE40, DE41 (the probe sent with no declaration), DE42 (two), DE43
   (two), DE44, DE45, DE46 (two), DE47, DE48, DE50, DE51, DE52, DE53. Each must
   FAIL, naming its test.
5. **Repeat-race** for DE53 as the rules say; record the counts.
   * *(Added 2026-12-26.)* **The re-ground's rows, as ruled:** DE57 (the
     Registry's port under a declaration), DE59 (the probes' passed-deadline
     case) and DE60 (a saved, now unavailable server answered by default),
     each red first and its plant caught; DE56's hook, read by the wizard for
     `identifyBound`, lengthens it in every test of this phase that expects an
     identification. DE57 restates DE22 and DE51 for declared runs only: the
     port-11434 server is probed, an Ollama there skipped, a non-Ollama listed
     as `local-11434`; the undeclared run still sends no probe (DE41).
     DE60's warning is notified before the menu, at `LevelWarn`, and DE45's
     default rule stands.
   * *(Added 2026-12-26, deviation D2's rulings.)* **DE64:** the
     identification probe asks through a copy of the client that follows no
     redirect, as `Discover` does (DE61);
     `TestLocalServerProviders_IdentifyRedirectNotFollowed_0102`, red first,
     and its two plants (the copy not used; the caller's client changed in
     place) caught. DE63's exclusion does not cover the probe's file: a
     `G704` there is a new case for the MADR's table, not a widening of the
     rule.
6. **Checks** as in Phase 1, step 7, host gates included, and `python3 -B
   tools/apidiff.py v1.36.0` (DE54; `v1.37.0` from 2026-12-27), its output
   compared line for line with DE30's six (as restated after 0105's LB-Q3).
7. Stage the Go files; the owner commits.

### Phase 2: docs and the changelogs (DE29, DE30, DE33)

Exit criterion: no blocker; every doc statement of discovery and of the
unsupported marking is true at the built code; `make docs-check parity-check
tables-check changelog-check contract-check links-check disclosure-check
markdownlint records-check` exit 0; `python3 -B tools/apidiff.py v1.36.0`
(DE54; `v1.37.0` from 2026-12-27) prints exactly DE30's six additions (as
restated after 0105's LB-Q3).

1. `CHANGELOG.md`, `[Unreleased]`: a `### Added` entry with the six names,
   the variable, the grammar, the precedence, the probe and the marking, and
   the statement that with nothing set the seven ports are asked as before and
   a run with no declaration is unchanged; it cites the MADR. The existing
   `### Security` entry stays. No released section is touched.
2. `authcontract/CHANGELOG.md`, `[Unreleased]`: a `### Security` line, the `go`
   directive 1.27.5 for 0101-MADR's advisories, citing 0101-MADR and this
   record's DE33. No released section is touched. *(2026-12-26: DE55 is ruled,
   the nested tag rides ~~`v1.37.0`~~ `v1.38.0` (2026-12-27), so this step is this PLAN's.)*
   *(2026-12-27: `CHANGELOG.md`'s `[Unreleased]` is written after
   `v1.37.0`'s section, which 0105 adds; if 0105's LB-Q3 puts Phase 1's names
   in `v1.37.0`, step 1's entry covers the rest, as DE30's restated list says.)* *(2026-12-27, LB-Q3 ruled: it does put them there; step 1's entry covers only
   Phases 1b's names and the marking, three `apidiff` lines.)*
3. `README.md`'s wizard section: the two fields, the variable, the default's
   statement, the marking. `docs/architecture.md`: the `chatcompat` row (the
   option, the helper and the constant) and the `wizard` row (R43).
   `docs/guides/api-standards.md`: R17's list of options and R30's list of
   `FromEnv` helpers, by an amendment citing the MADR that says the helper is
   the first to take its reader as a parameter, and the guide's header list of
   the records it cites.
4. `AGENTS.md`: `LLMPROVIDER_LIVE_0102` and `LLMPROVIDER_LIVE_0102_ENDPOINT` in
   the live-tests section, as `scripts/check_tables.py` requires.
5. `docs/README.md`: the pair's rows and the record count, by `tools/records.py`.
6. The checks of "Rules for every phase"; `python3 -B tools/gate.py` through
   `run-heavy`; stage; the owner commits.

### Phase 3: release (the owner's tags, after CI is green)

Exit criterion: no blocker; CI green on the pushed commit; the owner's tags
exist (~~`v1.37.0`~~ `v1.38.0` and `authcontract/v0.1.1`, DE55); the release
job ran for ~~`v1.37.0`~~ `v1.38.0` and CI for each tag; this PLAN and 0101's are updated as
DE32, DE33 and DE55 decide; the consumer note (step 7) is written.

*(2026-12-26, DE54: every `v1.36.0` of this phase as first written reads
`v1.37.0`; the steps below are restated with it.)*

*(2026-12-27, DE54's amendment: every `v1.37.0` of this phase reads
`v1.38.0`, and every `v1.36.0` that is the previous release reads `v1.37.0`;
the steps below are restated with it. The proxy read of `@v1.36.0` for 0101's
closure stays `v1.36.0`.)*

*(2026-12-29, cross-reference only; no step, decision or status of this PLAN changes.
`0107-MADR-injectable-kilo-verify-bound.md` (VB-Q2, ruled by the owner: "Ship
inside 0102's v1.38.0") ships in this release, and no release of its own is made.
Its two added names, `./llmprovider/x/signin.WithVerifyContext` (experimental) and
`./llmprovider/auth.WithRequestContext` (v1), will be on `main` before the step 1
run; this phase's `apidiff` expectation therefore gains those two lines, its
`[Unreleased]` holds 0107's two **Added** entries when step 2 writes the section,
and step 1's host runs include `-run '_0107$'` over `./llmprovider/x/signin` and
`./llmprovider/auth` with `-race -count=50` (0107-PLAN, Phase 3). The commits of
the two streams land on `main` in either order, with one writer at a time for the
shared documents. gobble-cli's pin bump to `v1.38.0` is 0107's Phase 4 hand-off.)*

1. Before the push: the full three-host run of "Host gates", and the global
   pre-push disclosure guard over the outgoing commits, each exit recorded. On
   the owner's push, CI's three `validate` jobs and Docs pass. Record the run
   ids. A failure stops here (a deviation).
2. Before the tags (R53): `CHANGELOG.md`'s `[Unreleased]` becomes
   ~~`## [v1.37.0] - <date>`~~ `## [v1.38.0] - <date>`, and, as DE55 rules,
   `authcontract/CHANGELOG.md`'s becomes `## [v0.1.1] - <the same date>`, each
   with a fresh empty `[Unreleased]` above it and its compare links (the root's
   ~~`[v1.37.0]` link is `v1.36.0...v1.37.0`~~ `[v1.38.0]` link is
   `v1.37.0...v1.38.0`); `README.md`'s status line reads
   ~~`v1.37.0`~~ `v1.38.0`, as v1.36.0's release changed it. `<date>` is the committer date of
   this commit, read after it is made with `git log -1 --format=%cs`; if it
   differs from the section's date, the section is corrected before any tag
   (MADR DE30, C52: v1.36.0's release job did not run for this reason). `make
   changelog-check` exits 0. This is a commit, the owner's.
3. **The owner tags ~~`v1.37.0`~~ `v1.38.0`** (and `authcontract/v0.1.1`, DE55) on that commit and pushes them, in the same turn as the ask. CI runs in
   full on each; the `release` job makes the GitHub Release from ~~`v1.37.0`'s~~ `v1.38.0`'s
   section, and does not run for the nested module's tag (C35).
4. Record each CI run id, and that the `release` job ran.
5. Through the proxy, `go list -m -json github.com/maccavelli/go-llmprovider-sdk@v1.38.0`
   (first `@v1.37.0`; re-targeted 2026-12-27) gives `"GoVersion": "1.27.5"`, and, for 0101's closure (DE55),
   `@v1.36.0` and `go list -m -json github.com/maccavelli/go-llmprovider-sdk/authcontract@v0.1.1`
   give the same (0101's Phase 2, step 2; DE33). Record each.
6. Set this PLAN `complete`, and, as DE55 rules, 0101's PLAN `complete` once the three proxy reads of step 5 are recorded, by
   `python3 -B tools/records.py status`; set this MADR `accepted` if it was
   not. Not before.
7. **Consumer note**, written into this execution record for the coordinator
   to send (the SDK does not edit another repository):
   * **mcp-server-magictools** pins `go-llmprovider-sdk v1.35.0` (MADR X5),
     and its 0045-MADR L20a and 0045-PLAN Phase 13 name this record's release
     as `v1.36.0` (X6, X7; also L20i and the PLAN's phase table). The release
     is ~~`v1.37.0`~~ `v1.38.0` (2026-12-27); magictools' own record re-targets those lines.
     Its bump then also takes `v1.37.0`, 0105's injectable listing bound and
     session seam, which it need not set. Its bump
     from `v1.35.0` also takes `v1.35.1`, `v1.35.2` and `v1.36.0`: the Go 1.27.5
     floor (its `go` line already says 1.27.5) and `v1.36.0`'s
     `auth.FileTokenStore` change, which it calls (`CHANGELOG.md`'s
     `## [v1.36.0]` **Changed** entry). What it sets: `Options.LocalServers`,
     `Options.LocalServerEndpoints` (or `LLMPROVIDER_DISCOVERY_ENDPOINTS`
     through its `LookupEnv`), and `Options.LocalServerProviders` with
     `llmprovider.ProviderOllama` (DE27, DE40); a saved `local-<port>` from an
     override needs the same override to resolve (DE38); its Prompter over
     pterm may grey a `Choice` whose `Unavailable` is set (DE47).
   * **gobble-cli, mcp-server-magicdev** and the other callers of
     `chatcompat.Discover`, `wizard.ConfigureLLM`, `wizard.ResolveCredential`
     and `wizard.Prompter` (the MADR's `informed`): no change unless they set
     the new names; a Prompter that ignores `Choice.Unavailable` is still safe,
     since the wizard enforces it (DE45).

## Verification

* The MADR's rows DE1 to DE30 and DE33 to DE53, each by its named test, seen
  red first and its plant seen to fail; the table of results is the execution
  record's.
* `make api-check`: no incompatible change; `tools/apidiff.py v1.36.0` (DE54;
  `v1.35.2` before 2026-12-26; `v1.37.0` from 2026-12-27): DE30's six additions
  (as restated after 0105's LB-Q3), line for line, no removal.
* `python3 -B tools/gate.py` exit 0 on this Mac under `run-heavy`, and on the
  Windows laptop before the push.
* The repeat-race run exits 0 at count 50 with `GOMAXPROCS=2`, on this Mac and
  on bare-metal Linux; the 0102 tests pass on native Windows.
* CI green on the pushed commit; the release job after ~~`v1.37.0`~~ `v1.38.0`; CI on
  `authcontract/v0.1.1` (DE55); the proxies' `GoVersion` 1.27.5.
* The default's tests (DE2, DE41) are green at the first step of Phase 1 and
  of Phase 1b, and at the last: the behaviour with nothing set did not move.

### Test map (added 2026-12-26)

One row of the MADR, one test. Where two rows share a test function, each
row is its own subtest, named here, so the map stays one to one. Plants are
the count the row names; each runs on a scratch clone (`tools/plant.py`) and
its FAIL line is recorded. DE27, DE31, DE32 and DE39 are statements or rulings
whose checks are other rows' or Phase 3's; DE29, DE30 and DE33 are checked by
the gates named in their rows. DE55 to DE60 are ruled (2026-12-26) and show
the test each ruled row names.

| Row | Phase | Test | Plants |
| :--- | :--- | :--- | :--- |
| DE1 | 1, 1b | `TestDiscoverEndpoints_Option_0102`, `TestLocalServerProviders_API_0102`; the `apidiff` comparison | 2 |
| DE2 | 1 | `TestDiscoverEndpoints_DefaultUnchanged_0102`, `TestLocalServerEndpoints_DefaultMenu_0102` | 1 (two variants) |
| DE3 | 1 | `TestDiscoverEndpoints_EmptyOption_0102` | 1 |
| DE4 | 1 | `TestLocalServerEndpoints_NilIsUnset_0102` | none named; seen red first |
| DE5 | 1 | `TestDiscoveryEndpointsFromEnv_Unset_0102` | none named; seen red first |
| DE6 | 1 | `TestDiscoveryEndpointsFromEnv_Malformed_0102` | 1 |
| DE7 | 1 | `TestDiscoverEndpoints_NonLoopbackRefused_0102` | 1 |
| DE8 | 1 | `TestDiscoverEndpoints_Forms_0102` | none named; seen red first |
| DE9 | 1 | `TestDiscoverEndpoints_URLRefused_0102` | 1 |
| DE10 | 1 | `TestDiscoverEndpoints_BadPort_0102` | 1 |
| DE11 | 1 | `TestDiscoverEndpoints_Duplicates_0102` (with the order case, 2026-12-26 code review) | 2 |
| DE12 | 1 | `TestDiscoverEndpoints_Cap_0102` (with the early-cap case, 2026-12-26 code review) | 2 |
| DE13 | 1 | `TestLocalServerEndpoints_Precedence_0102/precedence`, `TestDiscoverEndpoints_LaterOptionWins_0102` | 1 |
| DE14 | 1 | `TestLocalServerEndpoints_Precedence_0102/replace_not_merge` | 1 |
| DE15 | 1 | `TestLocalServerEndpoints_OffReadsNothing_0102` | 1 |
| DE16 | 1 | `TestLocalServerEndpoints_BadValueEndsRun_0102` | none named; seen red first |
| DE17 | 1 | `TestDiscoverEndpoints_SliceCopied_0102` | 1 |
| DE18 | 1 | `TestDiscoverEndpoints_NewRefuses_0102` | 1 |
| DE19 | 1 | `TestDiscoverEndpoints_AllAtOnce_0102`, `TestDiscoverEndpoints_BoundPerAsk_0102`, `TestDiscoverEndpoints_EndedContext_0102` | 2 |
| DE20 | 1 | `TestDiscoverEndpoints_IPv6_0102`, `TestDiscoverEndpoints_IPv6Listener_0102` | 1 |
| DE21 | 1 | `TestLocalServerEndpoints_PortCollision_0102` | none named; seen red first |
| DE22 | 1 | `TestLocalServerEndpoints_OllamaPortStillSkipped_0102`, `TestLocalServerEndpoints_StubIsAnotherRow_0102` | none named; seen red first |
| DE23 | 1 | `TestDiscoverEndpoints_NotOllama_0102` | 1 |
| DE24 | 1 | `TestDiscoverEndpoints_Concurrent_0102` | 1 |
| DE25 | 1 | `TestDiscoverEndpoints_ErrorNoEcho_0102` | 1 |
| DE26 | 1 | `TestDiscoverEndpoints_HostIndependent_0102` | 1 |
| DE28 | 1 | `TestLive_DiscoverEndpoints_0102` (live-tagged, by hand on this Mac) | 4 (2 from the 2026-12-26 code review) |
| DE34 | 1 | `TestLocalServerEndpoints_Precedence_0102/replaced_value` | 2 |
| DE35 | 1 | `TestLocalServerEndpoints_KnownIDReadsNothing_0102` | 1 |
| DE36 | 1 | `TestDiscoverEndpoints_Spellings_0102` | 2 |
| DE37 | 1 | `TestDiscoveryEndpointsFromEnv_NilReader_0102` | 1 |
| DE38 | 1 | `TestLocalServerEndpoints_SavedIDNeedsOverride_0102` | none named; seen red first |
| DE40 | 1b | `TestLocalServerProviders_Declared_0102` | 1 |
| DE41 | 1b | `TestLocalServerProviders_NilIsToday_0102` | 1 |
| DE42 | 1b | `TestLocalServerProviders_Identify_0102` | 2 |
| DE43 | 1b | `TestLocalServerProviders_OllamaRow_0102` | 2 |
| DE44 | 1b | `TestLocalServerProviders_Candidates_0102` | 1 |
| DE45 | 1b | `TestLocalServerProviders_Enforced_0102` | 1 |
| DE46 | 1b | `TestTextPrompter_Unavailable_0102` | 2 |
| DE47 | 1b | `TestLocalServerProviders_DetailCarriesReason_0102` | 1 |
| DE48 | 1b | `TestLocalServerProviders_ProbeTimeout_0102` | 1 |
| DE49 | 1b | `TestLocalServerProviders_LookAlike_0102` | none named; seen red first |
| DE50 | 1b | `TestLocalServerProviders_AllUnsupported_0102` | 1 |
| DE51 | 1b | `TestLocalServerProviders_Grammar_0102` | 1 |
| DE52 | 1b | `TestLocalServerProviders_ResolveByID_0102` | 1 |
| DE53 | 1b | `TestLocalServerProviders_ProbesAtOnce_0102`, `TestLocalServerProviders_EndedContext_0102` | 1 |
| DE54 | 1b, 2 | the `apidiff` comparison against `v1.36.0`; `git tag --list 'v1.37*'`. From 2026-12-27 (DE54's amendment): against `v1.37.0`; `git tag --list 'v1.38*'` | none |
| DE55 | 3 | the proxy reads and 0101's status (no test) | none |
| DE56 | 1 | `TestLocalServerEndpoints_BoundHook_0102` (with `internal/probebound`'s own test) | 1 |
| DE57 | 1b | `TestLocalServerProviders_RegistryPortNotOllama_0102` | 1 |
| DE58 | 1 | `TestDiscoverEndpoints_SilentIsNoServer_0102` (fake dialer, all OSes); `TestDiscoverEndpoints_ClosedPortWindows_0102` (`//go:build windows`, Windows laptop only); the host gates | 2 (the second on the Windows laptop) |
| DE58, the Debug line | 1 | `TestDiscoverEndpoints_NoServerLogged_0102` (2026-12-26 code review) | 1 |
| DE59 | 1, 1b | `TestDiscoverEndpoints_EndedContext_0102/deadline_passed`, `TestLocalServerProviders_EndedContext_0102/deadline_passed` | 1 |
| DE60 | 1b | `TestLocalServerProviders_SavedUnavailableDefault_0102` | 1 |
| DE61 | 1 | `TestDiscoverEndpoints_RedirectNotFollowed_0102` (2026-12-26 code review) | 2 |
| DE62 | 1 | `TestDiscoverEndpoints_BracketedIPv4Refused_0102` (2026-12-26 code review) | 1 |
| DE63 | 1 | `make lint` ×5 with a fresh lint cache each on this Mac and on the Windows laptop, every run exit 0; `tools/gate.py`'s `lint` (2026-12-26, deviation D2) | 2 |
| DE64 | 1b | `TestLocalServerProviders_IdentifyRedirectNotFollowed_0102` (2026-12-26, deviation D2) | 2 |
| DE66 | 1b, pass 3 | `TestLocalServerProviders_KnownPort_0102` (2026-12-29) | 1 |
| DE67 | 1b, pass 3 | `TestLocalServerProviders_ProvidersWithoutOllama_0102` (2026-12-29) | 1 |

The DE19 and DE53 rows cover cancellation; DE59's `deadline_passed`
subtests are its own, so the map stays one to one.

## Rollout and Rollback

* **Rollout.** Phases 1, 1b and 2 are three commits on `main`, staged by the
  agent and committed by the owner; the owner pushes; Phase 3's section commit
  and tags are the owner's. No consumer is affected until it asks: the options,
  the helper, the fields and the constant are inert unless set, the variable
  acts only for a caller that passes a `LookupEnv`, and a Prompter that ignores
  `Choice.Unavailable` sees it only on a run that declares
  `LocalServerProviders`. mcp-server-magictools takes the release in its own
  record (Phase 3, step 7, is its consumer note: the pin from `v1.35.0`, its
  records' `v1.36.0` to re-target, and what it sets).
* **Rollback before a tag:** revert the phase's commit; nothing is published.
* **Rollback after a tag:** a published version cannot change. A defect ships
  as a patch release, ~~`v1.37.1`~~ `v1.38.1` (2026-12-27), by a record; the names added are not removed in
  a v1 line (R48), and `authcontract/v0.1.1` is not retracted for a defect in
  the root module. A consumer rolls back by keeping or restoring its pin
  (`v1.36.0`, or magictools' `v1.35.0`): nothing this record adds is stored or
  read by a release that lacks it, but a `local-<port>` id saved from an
  override names a server only a run with that override finds (DE38).

## Execution record

Not started. The MADR is `accepted`, with no open row (Q1 and Q2 ruled on
2026-12-13; R1, R2 and the unsupported-server ruling in record pass 2; DE54 to
DE60 ruled on 2026-12-26), and this PLAN was approved by the owner on 2026-12-26 ("approve the 0102 plan"); it stays `proposed` until Phase 0 starts, as this repository's PLAN statuses have no approved state. Each pass of each phase is numbered here when it
runs, with its commands, exit statuses and the plants' FAIL lines.

Record pass 2, 2026-12-13, read only but for a scratch clone: the six exported
names were added as stubs to a clone of the repository at the pass-1 commit,
and `python3 -B tools/apidiff.py v1.35.2` there exited 0 and printed
"Compatible changes:" with the six lines DE30 lists and no incompatible change.
The clone is not this tree; Phase 1b repeats the run at the built code.

### Re-ground (2026-12-26)

Records only: read-only investigation, then edits to this pair and their two
`docs/README.md` rows. No source, test, tag or release; nothing staged. The
owner's ruling, verbatim: "Re-ground 0102 now (Recommended)" (MADR DE54).
HEAD `71d7dfd` (`git status` clean on `main`, level with `origin/main`);
mcp-server-magictools read at `94ec0e4`. Phase 0 is not run by this entry: it
runs again at the build's HEAD.

**Counts.** 125 cites and stated facts: 114 held, 9 moved, 2 gone.

* **The MADR's evidence index, 47 rows** (`python3 -B tools/claims.py --rev
  self=HEAD --rev mcp-server-magictools=HEAD`, exit 1, "41 of 47 pass"): 41
  held, 6 moved, 0 gone. Moved: X1 383 to 442, X2 388 to 447, X3 390 to 449,
  X4 389 to 448 (magictools' 0045-MADR grew 59 lines above L20); R48 372 to
  377 and R55 439 to 444 (`api-standards.md`, 0103's R46 exception note). The
  index was corrected, its marker moved to `self=71d7dfd
  mcp-server-magictools=94ec0e4`, and 11 rows added for the re-ground (C50 to
  C57, X5 to X7); `tools/claims.py` on the MADR then exited 0, "58 of 58 pass",
  after one FAIL that caught a wrong line of the new X6 (571, blank; the text
  is on 573), corrected.
* **Other cites of the pair, 68** (a scratch Python script, read only): held
  68. Line cites outside the index: `wizard/localservers_0066_test.go:27`
  (`ports0066`), magictools `go.mod:17` (`v1.35.0`; its `go` line 1.27.5) and
  `config.go:657-671` (`configureTier` sets no `LocalServers`). Symbols:
  `askPort`, `Discover`, `withLocalServers` (`local_servers.go:19`),
  `localPort`, `chooseProvider` (`configure.go:593`), `choose`
  (`configure.go:1348`), `TextPrompter.Select` (`text_prompter.go:267`),
  `MultiSelect` (`:303`), `renderChoices`, `redact.StripControl`,
  `TestLocalServers_Offered_0066`, `_OffAsksNothing_0066`,
  `_NotRunningIsInvalidProvider_0066`, `kilo.WithOrganization`,
  `Options.LookupEnv`, `Options.LocalServers` (`configure.go:300`), the
  `Prompter` interface, `wizard.Choice` (still `Label` and `Detail` only), the
  live variables in `AGENTS.md`, R17, R35, R43, R47, R51, R52, R53 and R57 in
  `api-standards.md` (R30, R48 and R55 are index rows), `docs/architecture.md`'s `chatcompat` and
  `wizard` rows, `README.md`'s `LocalServers`, and the Makefile targets the
  PLAN runs (`pre-add-check`, `lint`, `api-check`, `coverage-check`,
  `contract-check`, `docs-check`, `parity-check`, `tables-check`,
  `changelog-check`, `links-check`, `disclosure-check`, `markdownlint`,
  `records-check`). Paths: `chatcompat` and `wizard`'s `control_0066_test.go`,
  `wizard/text_prompter_test.go`, `discover_0061_test.go`,
  `internal/ambientcheck`, `scripts/coverage-floors.txt`,
  `scripts/check_changelog.py`, `scripts/check_records.py`, `tools/apidiff.py`,
  `plant.py`, `redgreen.py`, `records.py`, `recordlint.py`, `denyscan.py`,
  `linkcheck.py`, `gate.py`, `claims.py`, `edit.py`, and 0005-, 0021-, 0059-,
  0061-, 0066- and 0090-MADR. The five test files this PLAN creates do not
  exist; the six names and `identifyBound` appear in no `.go` file.
* **Stated facts, 10:** 5 held, 3 moved, 2 gone. Held: `authcontract/v0.1.0`
  is the nested module's only tag and its `go.mod` says `go 1.27.4` (`git
  show`); `tools/records.py open` lists 0100's, 0101's and this PLAN; the
  index had 47 rows; magictools pins `v1.35.0` at `go 1.27.5`; its
  `configureTier` sets no `LocalServers`. Moved: the `apidiff` baseline
  (`v1.35.2` to `v1.36.0`), C26's latest tag (`v1.36.0`), DE30's release
  (`v1.36.0` to `v1.37.0`), all by DE54. Gone: Phase 0 step 1's "`v1.35.2`
  newest and no `v1.36.0`" (`v1.36.0` exists, locally and on the remote, naming
  commit 7b1b3dc); DE32's "`v1.36.0` carries both" (it shipped 0101's floor
  without 0102: 0103-PLAN lines 467 and 497, "no 0102 change").

**No code this record reads changed.** `git diff --stat 2f6982c HEAD --
wizard llmprovider/providers/chatcompat llmprovider/providers/ollama
llmprovider/catalog llmprovider/internal/compatdialect llmprovider/settings.go
llmprovider/options.go internal/nettest` printed nothing. Over the docs and
tooling the PLAN uses it lists `AGENTS.md`, `Makefile` (a comment),
`README.md`, `docs/architecture.md`, `docs/guides/api-standards.md`,
`scripts/check_coverage.py`, `check_generated.py`, `coverage-floors.txt`,
`test_gates.py`, `tools/_common.py`, `denyscan.py`, `gate.py` and
`test_tools.py`: 0103's `ownerperm` rows and 0104's Windows-capable
`tools/gate.py`. None changes a row; the host gates now use `gate.py` on the
Windows laptop.

**What `v1.36.0` (0103) changed that this record touches.** The version and
baseline (DE54); C26's tag; DE32's premise and so 0101's closure (DE55,
decided 2026-12-26);
DE33's "alongside v1.36.0" (annotated); its release-date deviation (0103-PLAN
line 505), which DE30 and Phase 3, step 2, now guard against. Its
`ownerperm` package and `FileTokenStore` change touch no row; they are in the
consumer note, since magictools' bump from `v1.35.0` takes them.

**Missing-case review.** The question asked of each area was only "which case
is missing?". Six rows were added, each `open` with three options, recommended
first with its cost: DE55 (0101's closure), DE56 (a bound the wizard's tests
cannot lengthen; DE48's plant line), DE57 (a non-Ollama on the Registry's
port, under a declaration), DE58 (how an ask fails on each OS; `127.0.0.2`
does not bind on this Mac, errno 49, probed), DE59 (a run deadline as against
a cancel), DE60 (a saved, now unavailable server answered by default in a
non-interactive run). The MADR went `proposed` again with a dated note; see
"Owner rulings (2026-12-26 missing-case review)" below.

**PLAN gaps filled.** Phase 0 restated for the re-target and for ruling the
open rows; a test map, one row to one test, with DE13, DE14 and DE34 split by
subtest; the re-ground rows' tests placed in Phases 1 and 1b; host gates for
darwin, bare-metal Linux (`-race -count=50`, `GOMAXPROCS=2`, required, not
"when offered") and native Windows, and the three-host run before the push;
Phase 3 restated for `v1.37.0`, with the section-date check, the README status
line and DE55's branches; a consumer note naming mcp-server-magictools; the
rollback of a consumer's pin. Already present and kept: plants per phase,
exit criteria per phase, the CHANGELOG steps.

### Owner rulings (2026-12-26 missing-case review)

Records only; no source, test, tag or release; nothing staged. The owner ruled
the six open rows, each recorded as its MADR row with the owner's words
verbatim:

* **DE55:** "Together with v1.37.0 (Recommended)". `authcontract/v0.1.1` is
  tagged in the same release step as `v1.37.0`; 0101 closes when 0102 ships.
  Phase 2 step 2 and Phase 3 stand with DE55 as decided.
* **DE56:** "Module-internal hook package (Recommended)". `internal/probebound`
  holds the bounds; the wizard's and `chatcompat`'s tests lengthen them to
  30 s for one test; no public API change; no wall-clock deadline decides a
  test. Phase 1 step 2 (code) and the scope list name it.
* **DE57:** "Probe and list as local-11434 (Recommended)". Phase 1b.
* **DE58:** "Fakes plus a Windows socket test". The fake-dialer test runs on
  all three OSes; one real-socket test runs on Windows only behind a build
  tag, and its red and plant run on the Windows laptop.
* **DE59:** "Pin both error kinds (Recommended)". `deadline_passed` subtests in
  Phases 1 and 1b.
* **DE60:** "Warn, use first available (Recommended)". Phase 1b.

The test map, the plants column, Phases 0, 1, 1b, 2 and 3, the host gates and
the scope list are updated to match. The PLAN stays `proposed`, awaiting the
owner's approval.

### Owner approval (2026-12-26)

The owner, verbatim: "approve the 0102 plan". No phase has started; Phase 0 begins on the owner's word to proceed.

### Phase 0, pass 1 (2026-12-26)

The owner's word: "Proceed with Phase 0 and 1 (Recommended)". HEAD `e42d17d` on
`main`, clean at the start; only records commits (`cb0a921`, `e42d17d`) landed
since the re-ground at `71d7dfd`. Read-only but for this PLAN's status
(`proposed` to `in-progress`, 2026-12-26, with its `docs/README.md` row, by
`python3 -B tools/records.py status --date 2026-12-26 <PLAN> in-progress`,
exit 0, "records-check: 0 problem(s)") and this entry. No source, test, tag or
release; nothing staged.

| Step | Command | Result |
| :--- | :--- | :--- |
| 1 | `git status --short`; `git log --oneline -3` | clean; `e42d17d`, `cb0a921`, `71d7dfd` |
| 1 | `git tag --list 'v1.3[6-9]*'`; `git tag --list 'authcontract/*'` | `v1.36.0` alone; `authcontract/v0.1.0` alone |
| 1 | `git ls-remote --tags origin 'v1.37*' 'authcontract/*'` (exit 0) | only `authcontract/v0.1.0`; no `v1.37.0`, no `authcontract/v0.1.1` |
| 2 | `python3 -B tools/claims.py <MADR>` (exit 0) | 58 of 58 pass |
| 2 | the same with `--rev self=HEAD --rev mcp-server-magictools=HEAD` (exit 0) | 58 of 58 pass |
| 2 | `git diff --stat 2f6982c HEAD -- wizard llmprovider/providers/chatcompat llmprovider/providers/ollama llmprovider/catalog llmprovider/internal/compatdialect llmprovider/settings.go llmprovider/options.go internal/nettest` (exit 0) | prints nothing |
| 2 | `git ls-files '*.go'` searched for the six names and `identifyBound` | no match: all absent |
| baseline | `python3 -B tools/apidiff.py v1.36.0` (exit 0) | no output: no change against `v1.36.0` |
| 5 | `python3 -B tools/records.py open` (exit 0) | 0100's, 0101's and this PLAN; nothing new |
| 7 | MADR status; open rows | `accepted`; 0 rows `open` (DE55 to DE60 `decided`) |

* **Step 3 (DE18's premise).** Holds at `HEAD`: `chatcompat.New` resolves
  twice, `ResolveOptions(scope, opts)` for the id (`chatcompat.go:229`) and
  `ResolveOptions(id, opts)` for the settings (`:238`); `discover.go:66` resolves
  `scope` too. `llmprovider.For` is at `settings.go:46`; a value wrapped in
  `For("chatcompat", ...)` reaches the first resolution.
* **Step 4.** `internal/ambientcheck` holds tests only (`doc.go`: no API);
  `scripts/check_tables.py` requires each `LLMPROVIDER_LIVE_*` variable a
  `llmprovider/**/live_*_test.go` reads to be named in `AGENTS.md`, and the
  reverse (lines 210 to 224): Phase 1 step 5 and Phase 2 step 4 stand.
* **Step 6.** 0101's MADR carries its 2026-12-13 pointers naming `v1.36.0`
  (lines 319 to 325, uncorrected); the dated correction is Phase 3's or a 0101
  pass's, as the step says. Not done here.
* **What moved: nothing.** No cite changed, no row changed, no blocker.

Exit criterion met: no blocker; every cited line holds at `HEAD`; DE55 to DE60
are ruled in their rows; the MADR is `accepted`; the PLAN is approved (the
owner's word recorded above) and is now `in-progress`. Phase 1 may start.

### Phase 1, pass 1 (2026-12-26)

The owner's word: "Proceed with Phase 0 and 1 (Recommended)". HEAD `4f8b865` on
`main`, clean at the start. Nothing staged or committed. Deviation D1 below
(a gate this phase runs failed on a doc table the PLAN put in no phase before
Phase 2) held the exit criterion until the owner ruled it the same day; it is
met, as the end of this entry says.

**Files.** New: `internal/probebound/probebound.go` and its test (DE56);
`llmprovider/providers/chatcompat/discover_endpoints.go` (the option, the
helper, the grammar), `discover_endpoints_0102_test.go`,
`discover_endpoints_0102_windows_test.go` (`//go:build windows`),
`live_discover_endpoints_0102_test.go` (`live_gateways`);
`wizard/local_server_endpoints_0102_test.go`. Changed:
`chatcompat/discover.go` (the list from the options, `askEndpoint`, the bound
from `internal/probebound`, `discoverBound` removed as DE56 says),
`chatcompat/chatcompat.go` (DE18's check under both resolutions; the package
and `New` docs), `wizard/configure.go` (`Options.LocalServerEndpoints` and its
doc, DE38's line in it), `wizard/local_servers.go` (`discoveryOption`, the
wrapped error naming the field). No existing test file changed.

**Rows built, each with its test (the test map):** DE1 to DE26 but DE22's
probe part (Phase 1b), DE28, DE34 to DE38, DE56, DE58, DE59's `Discover`
case: ~~38 tests (24 in `chatcompat`, 12 in `wizard`, 1 in `probebound`, and
the Windows-only test)~~ 39 tests (25 in `chatcompat`, 12 in `wizard`, 1 in
`probebound`, and the Windows-only test; the 38 of the green run below are
all but the Windows-only test), plus the live test. *(Corrected 2026-12-26 in
pass 2, from the Phase 1 code review: the count was miscounted; no test
changed.)* Notes on placement, none a change
of a row:

* `TestDiscoverEndpoints_ErrorNoEcho_0102` is in the `wizard` file: it calls
  `ConfigureLLM` as DE25 asks, and a `chatcompat` test cannot import `wizard`.
* DE2's order is pinned by the result: the asks are concurrent, so the test
  checks the seven requests as a set through a refusing transport, then the
  seven `BaseURL`s in C1's order through a transport answering all seven.
* DE15's and DE35's "blank `LocalServerProviders` entry" parts wait for the
  field, which Phase 1b adds (its step 2 names DE15 and DE35 for that check).
  Phase 1's two tests hold the field, the variable and the reader parts, and
  DE15's also checks that the bad field is found once `LocalServers` is on.
* `probebound.Identify` exists now, unread until Phase 1b's `identifyBound`.
* `Discover` logs a refused or silent endpoint at Debug, with the transport's
  error (DE58's plant needs that error to exist); the two request lines carry
  `//nolint:gosec // G704`, the host being a checked loopback literal (DE7).

**Red first.** The 35 tests that need the new code were run with `python3 -B
tools/redgreen.py --root <stub tree> red.json --expect fail`: exit 0, "35 of
35 fail as expected". The stub tree is HEAD with the test files and the names
as stubs that do nothing (bounds fixed at 300 ms, both options
`llmprovider.Option{}`, the field unread); each fails on its assertion (the
defaults asked where an override was given, no `ErrInvalidRequest`, the
deadline 300 ms). The default's three tests (`_DefaultUnchanged_0102`,
`_DefaultMenu_0102`, `_NilReader_0102`) were `--expect pass` on the stub tree:
exit 0, "3 of 3 pass"; they are seen red by their plants. At HEAD without the
stubs (`--rev HEAD`, the test files copied in) no package builds ("undefined:
Discover", "undefined: WithDiscoveryEndpoints"): exit 1, "missing (did not
build)", the build error's red the step allows. The Windows test was seen red
on the Windows laptop by a check run as a plant
(`WithDiscoveryEndpoints` as the stub): exit 0, caught, "dials map[...]; want
127.0.0.1:1 alone". That stub asks the seven defaults, and in that check
reached a server answering on the laptop's port 11434 with one `GET
/v1/models`; nothing else was sent.

**Green.** `redgreen.py green.json --expect pass` on the working tree: exit
0, "38 of 38 pass as expected" (`TestDiscoverEndpoints_IPv6Listener_0102`
passed, not skipped, here and on the Windows laptop). `go test -count=1
./internal/probebound ./llmprovider/providers/chatcompat ./wizard`: exit 0.
`make vet`: exit 0. `gofmt -l` on the three packages: nothing.

**Plants: 34 of 34 caught** (31 by `tools/plant.py`, one spec per row, on
the final tree, exit 0 each, "27 of 27 specs caught every plant"; 2 for
DE28; 1 on the Windows laptop). Each FAIL line:

| Row | Plant | FAIL |
| :--- | :--- | :--- |
| DE1 | `WithDiscoveryEndpoints` unexported | `chatcompat` and `wizard` `[build failed]`, "undefined: WithDiscoveryEndpoints" |
| DE2 | the default list reordered | `--- FAIL: TestDiscoverEndpoints_DefaultUnchanged_0102` |
| DE2 | 1234 dropped | `TestDiscoverEndpoints_DefaultUnchanged_0102`, `TestLocalServerEndpoints_DefaultMenu_0102` |
| DE3 | empty read as the default | `TestDiscoverEndpoints_EmptyOption_0102` |
| DE6 | a malformed variable falls back to the default | `TestDiscoveryEndpointsFromEnv_Malformed_0102` |
| DE7 | the loopback check removed | `TestDiscoverEndpoints_NonLoopbackRefused_0102` |
| DE9 | a path accepted and dropped | `TestDiscoverEndpoints_URLRefused_0102` |
| DE10 | `Atoi` alone | `TestDiscoverEndpoints_BadPort_0102` |
| DE11 | no dedupe | `TestDiscoverEndpoints_Duplicates_0102` |
| DE12 | the cap removed | `TestDiscoverEndpoints_Cap_0102` |
| DE13 | the variable beats the field | `TestLocalServerEndpoints_Precedence_0102/precedence` |
| DE14 | the list appended to the defaults | `TestLocalServerEndpoints_Precedence_0102/replace_not_merge` |
| DE15 | the variable read before the `LocalServers` test | `TestLocalServerEndpoints_OffReadsNothing_0102` |
| DE17 | the slice kept (`-race`) | `TestDiscoverEndpoints_SliceCopied_0102`, "after an edit: requests [127.0.0.1:24142 ...]" and a race report |
| DE18 | the type check removed | `TestDiscoverEndpoints_NewRefuses_0102` |
| DE19 | the asks made one after another | `TestDiscoverEndpoints_AllAtOnce_0102`, "barrier not met: 1 of 7" |
| DE19 | the `ctx.Err()` check after the wait removed | `TestDiscoverEndpoints_EndedContext_0102` (all three subtests) |
| DE20 | the host joined as `host + ":" + port` | `TestDiscoverEndpoints_IPv6_0102` |
| DE23 | any 200 labelled "Ollama" | `TestDiscoverEndpoints_NotOllama_0102` |
| DE24 | the caller's list in a package variable (`-race`) | `TestDiscoverEndpoints_Concurrent_0102`, a race report |
| DE25 | the entry echoed | `TestDiscoverEndpoints_ErrorNoEcho_0102` |
| DE26 | the override omitted | `TestDiscoverEndpoints_HostIndependent_0102`, "guard: a request to port 11434" |
| DE28 | a stub whose listing carries no Ollama marks | `TestLive_DiscoverEndpoints_0102`, "want one server labelled Ollama" |
| DE28 | a stub whose `/api/version` is `{"version":1}` | `TestLive_DiscoverEndpoints_0102`, "version 1; want a string such as 0.13.1" |
| DE34 | errors kept from a replaced value | `TestLocalServerEndpoints_Precedence_0102/replaced_value` |
| DE34 | an unset `FromEnv` replaces the earlier list with the default | `TestLocalServerEndpoints_Precedence_0102/replaced_value` |
| DE35 | the values checked before the known-id test | `TestLocalServerEndpoints_KnownIDReadsNothing_0102` |
| DE36 | the mapped refusal removed | `TestDiscoverEndpoints_Spellings_0102` |
| DE36 | the entry's own spelling kept | `TestDiscoverEndpoints_Spellings_0102` |
| DE37 | the reader called unchecked | `TestDiscoveryEndpointsFromEnv_NilReader_0102` (the panic) |
| DE56 | the hook not applied | `TestLocalServerEndpoints_BoundHook_0102`, a deadline under 20 s |
| DE58 | a refusal read as an error of `Discover` | `TestDiscoverEndpoints_SilentIsNoServer_0102` |
| DE58 | the Windows test's port bound and answering (Windows laptop) | `TestDiscoverEndpoints_ClosedPortWindows_0102`, "want no server and no error" |
| DE59 | the run's end told by `context.Canceled` alone | `TestDiscoverEndpoints_EndedContext_0102/deadline_passed` |

The DE28 plants replace the live test's switch with a stub server on a
scratch clone; a control run with an Ollama-shaped stub (`0.13.1`) passes, so
each plant fails for its own reason.

**Live test (DE28), by hand on this Mac:** with `LLMPROVIDER_LIVE_0102=1`,
exit 0, "live: 127.0.0.1:11434 is Ollama 0.40.19, 2 models"; switched off,
exit 0, SKIP "set LLMPROVIDER_LIVE_0102 to ...". `go vet -tags live_gateways`
is in the gate (`vet-*-live`, rc 0).

**`tools/apidiff.py v1.36.0`**, exit 0, the three names of DE30's six that
this phase adds, and nothing else (the other three are Phase 1b's):

```text
Compatible changes:
- ./llmprovider/providers/chatcompat.DiscoveryEndpointsFromEnv: added
- ./llmprovider/providers/chatcompat.WithDiscoveryEndpoints: added
- ./wizard.Options.LocalServerEndpoints: added
```

**Host gates.**

| Host | Command | Exit |
| :--- | :--- | :--- |
| this Mac | `make lint` (host and `GOOS=windows`, both modules) | 0, "0 issues" ×4 |
| this Mac | `make api-check`, `dep-check`, `docs-check`, `parity-check`, `generate-check`, `fixtures-check`, `changelog-check`, `records-check`; `go mod tidy -diff` | 0 each |
| this Mac | `python3 -B tools/claims.py` on the MADR | 0, "58 of 58 pass" |
| this Mac | `run-heavy -- env GOMAXPROCS=2 go test -race -count=50 -run '_0102$' ./wizard ./llmprovider/providers/chatcompat ./internal/probebound` | 0 |
| this Mac | `run-heavy -- python3 -B tools/gate.py`, after D1's rows | 0: 30 of 30 |
| this Mac | `run-heavy -- python3 -B tools/gate.py`, before D1's ruling | **1**: 28 of 30; `tables-check` rc 2 and `gate-selftest` rc 2 (D1); every other check rc 0, `test-race-cover`, `test-shuffle`, `test-repeat`, `coverage-check`, `markdownlint`, `links-check`, `disclosure-check` and `deny-scan` among them |
| the Linux machine (bare metal) | `run-on-host --race --with-git -- env GOMAXPROCS=2 go test -race -count=50 -run '_0102$'` over the three packages | 0, count 50 |
| the Windows laptop | `run-on-host --with-git -- go test -count=1 -v -run '_0102$\|_0066$\|_0061$' ./wizard ./llmprovider/providers/chatcompat` | 0, 130 PASS, `TestDiscoverEndpoints_ClosedPortWindows_0102` among them |
| the Windows laptop | `tools/plant.py` on DE58's Windows plant; the Windows red check | 0, caught; 0, caught |

**Deviation D1 (2026-12-26): `tables-check` needs rows for
`internal/probebound`.** DE56 adds a package, and `scripts/check_tables.py`
requires each package to have a row in `docs/architecture.md` and in
`docs/guides/api-standards.md`, and `chatcompat`'s row to name what it
imports. `make tables-check` exits 2 at the built code, pre-existing in no
sense (the package is new):

```text
check-tables: docs/architecture.md: llmprovider/providers/chatcompat: imports internal/probebound, which its row does not name
check-tables: docs/architecture.md: internal/probebound: no row
check-tables: docs/guides/api-standards.md: internal/probebound: no row
```

`gate-selftest`'s four failures are the same three lines, met by
`test_clean_copy_passes_every_gate` and three `tables-check` self-tests.
The PLAN puts the architecture and api-standards edits in Phase 2, and no
phase step names `internal/probebound`'s rows, so Phase 1's step 7 cannot
pass `tools/gate.py`. Nothing was changed for it; the decision is the
owner's. Not staged.

*Ruled 2026-12-26.* The owner's words, verbatim: "Add the rows in Phase 1
(Recommended)". Files added to Phase 1's scope: `docs/architecture.md` (the
`internal/probebound` line of the tree and its row in the package table, and
`internal/probebound` in `llmprovider/providers/chatcompat`'s row) and
`docs/guides/api-standards.md` (the `internal/probebound` row of the import
table). Phase 2's own edits of those files (R17, R30, R43) are unchanged. No
MADR decision or fact changes. `make tables-check` then: exit 0, "52
packages, 0 problem(s)". Re-run on this Mac, `run-heavy -- python3 -B
tools/gate.py`: exit 0, "gate: 30 of 30 passed" (`tables-check` and
`gate-selftest` rc 0); then `make records-check`, `markdownlint`,
`links-check` and `disclosure-check`, each exit 0.

**Exit criterion met (2026-12-26, after D1's ruling):** no blocker; every
decided row of this phase has its test, seen red without its code and green
with it; 34 of 34 plants caught; every pre-existing test of the two packages
green unchanged; DE56, DE58 and DE59 tested as ruled; the host gates green
on this Mac, the Linux machine and the Windows laptop. Ready to stage; the
owner commits.

**Follow-ups (out of the rows):** at the phase commit the MADR's evidence
index, checked with `--rev self=HEAD`, will find C3 gone (`discoverBound`,
replaced by DE56's hook) and C4, C7, C19, C20, C24 and C55 moved; the index
is pinned at `71d7dfd`, so `tools/claims.py` passes now, and the next
re-ground re-pins it.

### Phase 1, pass 2 (2026-12-26)

The code review of pass 1 (verdict FIX REQUIRED; no defect in parsing, the
loopback checks, precedence, cancellation or `internal/probebound`) and the
owner's three rulings on it, recorded in the MADR ("Owner rulings (2026-12-26,
Phase 1 code review)"; DE58's Debug-line sub-case, DE61, DE62; dated notes in
DE7, DE8, DE11, DE12 and DE28; evidence row C58). HEAD `4f8b865`, pass 1
uncommitted in the tree. Nothing staged or committed. **The pass stopped at
deviation D2 below** (a lint gate that does not give the same answer twice),
before the heavy gates; the exit criterion is not met.

**Files.** Changed in pass 2: `chatcompat/discover.go` (`noRedirects`, the
Debug line naming the endpoint alone, `askEndpoint` returning the server
only, the docs and the `G704` comments), `chatcompat/discover_endpoints.go`
(the cap checked as the list grows; `reasonBracket` and its check; docs),
`discover_endpoints_0102_test.go` (the guard's `location` and `refuseErr`;
DE11's order case; DE12's early-cap case; three new tests),
`live_discover_endpoints_0102_test.go` (the URL from `BaseURL`; the hook),
this pair. No other file.

**The review's items.**

| Item | Fix | Test | Plant |
| :--- | :--- | :--- | :--- |
| 1 (Important) DE11's order untested | none needed: the code kept the first | `_Duplicates_0102`: `"24121","24122","127.0.0.1:24121"` gives 24121 then 24122 | the last copy kept |
| 2 (Important) the Debug line ruled by no row | DE58's sub-case (ruled): `endpoint` alone, no error | `_NoServerLogged_0102` | the line deleted |
| 3 (Minor) dedupe before the cap, quadratic | the 33rd address ends the parse, "more than 32 endpoints" | `_Cap_0102`: 33 addresses then `abc` gives the cap's error | the check after the loop |
| 4 (Minor) the live test's URL and bound | the URL from `BaseURL` less `/v1`; `probebound.Lengthen` | `TestLive_DiscoverEndpoints_0102` | a bare-port variable with the old URL; a 1 s server, hook not applied |
| 5 (Minor) the count | pass 1's entry corrected: 39 tests, 25 in `chatcompat` | none | none |
| ruling DE61 redirects (pre-existing) | `Discover` asks through a copy of the client with `CheckRedirect` returning `http.ErrUseLastResponse` | `_RedirectNotFollowed_0102` | the copy not used; the caller's client changed in place |
| ruling DE62 bracketed IPv4 | refused, "an IPv4 address in brackets; brackets are for an IPv6 address only" | `_BracketedIPv4Refused_0102` | the check removed |

Item 4's old URL did not make a DNS lookup, as the review guessed, but
worse: with the variable `60958`, `"http://"+endpoint` dialled
`0.0.238.30:80` ("no route to host"), a non-loopback address. Tests now: 42
(28 in `chatcompat`, 12 in `wizard`, 1 in `probebound`, the Windows-only
test), plus the live test.

**Red first.** A scratch tree, the working tree with pass 2's code reverted
to pass 1's by 12 checked replacements (scratch script, exit 0, "12 of 12
reversals applied"), the tests as pass 2 wrote them: `python3 -B
tools/redgreen.py --root <that tree> red.json --expect fail` exit 0, "4 of 4
fail as expected" (`_Cap_`, `_NoServerLogged_`, `_RedirectNotFollowed_`,
`_BracketedIPv4Refused_`); `_Duplicates_0102` `--expect pass` exit 0, "1 of
1", since it pins pass 1's behaviour and is seen red by its plant. The red
lines show pass 1's defects: "a log line holds the transport's secret: ...
error=Get ...: dial tcp: refused by a proxy holding token sk-planted-0102";
"guard: a request to port 24232 (192.0.2.1:24232), which the test did not
name", the redirect followed off loopback; `[127.0.0.1]:1234` "\<nil\>;
want ErrInvalidRequest"; "endpoint 34: ...; want the cap's error".

**Green, this Mac.** `go test -count=1 ./llmprovider/providers/chatcompat/
./wizard/ ./internal/probebound/`: exit 0. The five new or changed tests
`-v`: 5 PASS. `go vet -tags live_gateways` over the three packages: exit 0.
`gofmt -l`: nothing. `tools/apidiff.py v1.36.0`: exit 0, the same three
lines as pass 1 and nothing else.

**Live test (DE28), by hand on this Mac:** with `LLMPROVIDER_LIVE_0102=1`
and `LLMPROVIDER_LIVE_0102_ENDPOINT=11434` (a bare port), exit 0, "live: 11434
(<http://127.0.0.1:11434>) is Ollama 0.40.19, 2 models"; switched off, exit 0,
SKIP.

**Plants: 41 of 41 caught on this Mac** (`tools/plant.py` on a scratch
clone of the final tree, each spec exit 0). Pass 1's 27 unit specs were
carried forward, three re-specified for the changed code (DE11's "no dedupe",
DE19's "one after another", DE58's "a refusal read as an error of
`Discover`", now a whole-file variant since `askEndpoint` returns no error):
"31 of 31 specs caught every plant", 37 plants; the Debug-line plant was
first caught by a build error (the loop index unused), re-specified to keep
it used, then caught on its assertion. Live: 4 of 4, with 3 controls that
must pass and did (each "NOT CAUGHT (exit 0)", so `plant.py` exit 1, as a
control spec should). The new FAIL lines:

| Row | Plant | FAIL |
| :--- | :--- | :--- |
| DE11 | the last copy kept, in its place | `_Duplicates_0102`, `Discover = ["http://127.0.0.1:24122/v1" "http://127.0.0.1:24121/v1"]; want [... 24121 ... 24122]` |
| DE12 | the cap after the loop, as pass 1 | `_Cap_0102`, "endpoint 34: a port that is not ...; want the cap's error, not the 34th entry's" |
| DE58 | a refusal read as an error of `Discover` (re-specified) | `_SilentIsNoServer_0102`, "Get ...: dial tcp: connection refused; want no server and no error" |
| DE58, Debug line | the line deleted | `_NoServerLogged_0102`, "no-server lines []; want [DEBUG ... endpoint=127.0.0.1:24241]" |
| DE61 | the copy not used | `_RedirectNotFollowed_0102`, "guard: a request to port 24232 (192.0.2.1:24232)", and the listing on 24233 found |
| DE61 | the caller's client changed in place | `_RedirectNotFollowed_0102`, "the caller's client was changed: CheckRedirect set" |
| DE62 | the bracket check removed | `_BracketedIPv4Refused_0102`, "option [127.0.0.1]:1234: \<nil\>; want ErrInvalidRequest" |
| DE28 | a bare-port variable, the URL built from it (pass 1's) | `TestLive_DiscoverEndpoints_0102`, `Get "http://60958/api/version": dial tcp 0.0.238.30:80: connect: no route to host` |
| DE28 | a server answering after 1 s, the hook not applied (pass 1's) | `TestLive_DiscoverEndpoints_0102`, "no server answered at 127.0.0.1:60975" then "the check skipped or stopped" |

Every carried plant failed as in pass 1, on its assertion, but DE1's, which
is a build failure by design. DE58's Windows plant was not re-run (the
Windows laptop's run waits on D2).

**Deviation D2 (2026-12-26): `make lint` does not give the same answer
twice on `discover.go`.** `make pre-add-check` on the four Go files exited 2,
and `make lint` exited 2: the host pass "0 issues", the `GOOS=windows` pass
`discover.go:137:91` and `:142:30`, "directive `//nolint:gosec // G704: ...`
is unused for linter "gosec" (nolintlint)". With both directives removed,
gosec reports `G704: SSRF via taint analysis` on both lines, on both GOOS.
Run again with a fresh `GOLANGCI_LINT_CACHE` each time (golangci-lint
2.15.0, scratch scripts): the working tree `GOOS=windows` 4 of 4 clean,
`GOOS=darwin` 4 of 5 clean and 1 with the two "unused" lines; a scratch clone
of the same tree `GOOS=windows` 2 of 3 with them; the tree with pass 1's code
restored, `GOOS=windows`, 2 of 5 with them. So gosec's G704 finding on these
two lines comes and goes from run to run, and the shared lint cache keeps
whichever answer it got first. **Pre-existing:** pass 1's code shows it
(pass 1's "0 issues" ×4 was a passing draw), and the lines are pass 1's;
HEAD's `discover.go` has no G704 directive, since its host and port were
constants. `tools/gate.py` runs `make lint`, so the gate's answer depends on
the draw. Nothing was changed for it. Not run, by the stop rule: `run-heavy
-- python3 -B tools/gate.py`, the race ×50 on this Mac and on the Linux
machine, the Windows laptop's run. The records checks, which read no Go, were run (below).

**Records checks, this Mac:** `make records-check`, `make markdownlint`,
`make links-check`, `make disclosure-check`, `python3 -B tools/recordlint.py
--changed`, `python3 -B tools/denyscan.py --changed`: exit 0 each; `python3 -B
tools/claims.py` on the MADR: exit 0, "59 of 59 pass" (C58 added).

*Open:* the owner's resolution is needed before the gates (the hand-back
carries the options).

*Ruled 2026-12-26.* The owner's words, verbatim: "Exclude G704 for
discover.go (Recommended)" (MADR DE63) and "Pass 3 yes; DE42 refuses
redirects (Recommended)" (a third build pass on Phase 1; MADR DE64, built in
Phase 1b). Files added to Phase 1's scope: `.golangci.yml` (one exclusion
rule, a config change; the scope list and step 6 name it). The MADR gains
DE63, DE64, C59, dated notes in DE42 and DE61, and the rulings' section. No
other decision or fact changes.

### Phase 1, pass 3 (2026-12-26)

The owner's words: "Exclude G704 for discover.go (Recommended)" and "Pass 3
yes; DE42 refuses redirects (Recommended)" (D2's ruling above; MADR DE63 and
DE64). The third and last build pass on this phase. HEAD `4f8b865`, passes 1
and 2 uncommitted in the tree. Nothing staged or committed. **The pass
stopped at deviation D3 below** (`make lint` cannot run its `GOOS=windows`
lines on the Windows laptop), so the exit criterion is not met.

**Files.** Changed in pass 3: `.golangci.yml` (the config change: one rule
in `linters.exclusions.rules`, linter `gosec`, path
`llmprovider/providers/chatcompat/discover\.go$`, text `G704`, with a comment
citing DE7, DE61 and DE63; nolintlint's `require-specific` and `allow-unused`
untouched); `chatcompat/discover.go` (the two `//nolint:gosec // G704`
directives removed; the comment above the two request lines names DE63);
this pair. No test file changed. DE64 is recorded for Phase 1b and not built.

**DE63's plants: 2 of 2 caught** (`tools/plant.py` on a scratch clone, each
spec exit 0; the check is a scratch script that lints `chatcompat` with a
fresh `GOLANGCI_LINT_CACHE` and prints each gosec finding at `discover.go`).
Control, on the tree: no gosec finding at `discover.go`, exit 0.

| Row | Plant | FAIL |
| :--- | :--- | :--- |
| DE63 | the rule removed | `discover.go:138:40` and `:143:24`, "G704: SSRF via taint analysis (gosec)", in run 1 of up to 3 |
| DE63 | a weak-credential constant planted in `discover.go`, the rule in place | `discover.go:129:7`, "G101: Potential hardcoded credentials (gosec)" |

**Lint stability.** `make lint` (host and `GOOS=windows`, both modules), five
times, each with its own fresh `GOLANGCI_LINT_CACHE` (a scratch script; the
shared cache untouched):

| Host | Exits | Result |
| :--- | :--- | :--- |
| this Mac | 0, 0, 0, 0, 0 | 5 of 5 exit 0, no issue line |
| the Windows laptop | 2, 2, 2, 2, 2 | **0 of 5** exit 0: in each run the first line (native Windows) printed "0 issues.", then the `GOOS=windows` line failed before linting, D3 |

**Gates run, all green:**

| Host | Command | Exit |
| :--- | :--- | :--- |
| this Mac | `run-heavy -- python3 -B tools/gate.py` | 0, "gate: 30 of 30 passed" (`lint` among them) |
| this Mac | `run-heavy -- env GOMAXPROCS=2 go test -race -count=50 -run '_0102$' ./wizard ./llmprovider/providers/chatcompat ./internal/probebound` | 0, count 50 |
| the Linux machine (bare metal) | `run-on-host --race --with-git --` the same command | 0, count 50 |
| this Mac | `python3 -B tools/claims.py` on the MADR | 0, "60 of 60 pass" (C59 added) |
| this Mac | `python3 -B tools/apidiff.py v1.36.0` | 0, the same three "added" lines as passes 1 and 2, nothing else |
| this Mac | `gofmt -l` on `discover.go` | nothing |
| this Mac, after this entry | `make records-check markdownlint links-check disclosure-check`; `python3 -B tools/recordlint.py --changed`; `python3 -B tools/denyscan.py --changed`; `tools/claims.py` again | 0 each |

**Not run, by the stop rule:** the Windows laptop's `go test -count=1 -run
'_0102$|_0066$|_0061$' ./wizard ./llmprovider/providers/chatcompat`
(`TestDiscoverEndpoints_ClosedPortWindows_0102` among them) and DE58's
Windows plant.

**Deviation D3 (2026-12-26): `make lint` cannot run its `GOOS=windows` lines
on the Windows laptop.** In all five runs `Makefile:46` (`GOOS=windows
$(GOLANGCI_LINT) run ...`) failed with:

```text
/usr/bin/sh: line 1: C:Users<user>go/bin/golangci-lint: No such file or directory
make: *** [makefile:42: lint] Error 127
```

`GOLANGCI_LINT` is `$(shell go env GOPATH)/bin/golangci-lint`, which on that
host is `C:\Users\<user>\go/bin/golangci-lint`. Make runs the first recipe
line directly, so it works ("0 issues."). The second line starts with a
variable assignment, so it goes through `sh`, which drops the backslashes.
**Pre-existing:** the `Makefile` has not changed since `4f8b865`. It is not
DE63's: the line fails before `golangci-lint` starts. No earlier pass ran
`make lint` on the Windows laptop (pass 1's Windows rows are `go test` and a
plant; pass 2's "Windows" lint runs were `GOOS=windows` on this Mac). The
native Windows pass gave "0 issues." in 5 of 5 fresh-cache runs, but it is
the first line of `make lint`, not the brief's all-exit-0 measure. Nothing
was changed for it. Not staged.

*Open:* the owner's resolution is needed (the hand-back carries the options).
This is the last build pass the owner authorised for Phase 1.

*Resolved (2026-12-26):* the owner's words, "Fix the Makefile path (Recommended)", recorded as 0102-MADR-configurable-local-server-discovery.md DE65. Phase 1, pass 4 changes the `Makefile` only: `GOPATH_BIN` turns backslashes to forward slashes. The `Makefile` joins the phase's files.

### Phase 1, pass 4 (2026-12-26)

The owner's words: "Fix the Makefile path (Recommended)" (D3's ruling above;
MADR DE65). The fourth pass on this phase, authorised for D3 alone. HEAD
`4f8b865`, passes 1 to 3 uncommitted in the tree. Nothing staged or committed.

**Files.** Changed in pass 4: `Makefile` (one line: `GOPATH_BIN := $(subst
\,/,$(shell go env GOPATH))/bin`, with a comment naming DE65; `GOBIN` and the
other variables untouched); this pair (DE65 row, ruling bullet and the
Confirmation mapping in the MADR; this entry). No Go source or test changed.

**DE65's plant: caught.** On the Windows laptop, on the remote scratch copy,
the old line restored (`GOPATH_BIN := $(shell go env GOPATH)/bin`), `make
lint` with a fresh `GOLANGCI_LINT_CACHE`: the native line printed "0 issues.",
the `GOOS=windows` line failed with `/usr/bin/sh: line 1:
C:Users<user>go/bin/golangci-lint: No such file or directory`, `make: ***
[lint] Error 127` (make's own exit 2). With the fix, the same command exits 0
(runs below).

**Lint, `make lint` (host and `GOOS=windows`, both modules), each run with a
fresh `GOLANGCI_LINT_CACHE`:**

| Host | Exits | Result |
| :--- | :--- | :--- |
| the Windows laptop | 0, 0, 0, 0, 0 | 5 of 5 exit 0, "0 issues." on all four lines of each run; the golangci-lint path prints with forward slashes |
| this Mac | 0 | 1 run, no regression |

**Other gates, all green:**

| Host | Command | Exit |
| :--- | :--- | :--- |
| the Windows laptop | `run-on-host --with-git -- go test -count=1 -v -run '_0102$\|_0066$\|_0061$' ./wizard ./llmprovider/providers/chatcompat ./internal/probebound` | 0, 134 PASS, 0 FAIL, `TestDiscoverEndpoints_ClosedPortWindows_0102` among them |
| the Windows laptop | `tools/plant.py` on DE58's Windows plant | 0, caught (`TestDiscoverEndpoints_ClosedPortWindows_0102` FAIL) |
| this Mac | `run-heavy -- python3 -B tools/gate.py` | 0, "gate: 30 of 30 passed" |
| this Mac | `make records-check markdownlint links-check disclosure-check`; `python3 -B tools/recordlint.py --changed`; `python3 -B tools/denyscan.py --changed` | 0 each |
| this Mac | `python3 -B tools/claims.py` on the MADR | 0, "60 of 60 pass" |
| this Mac | `python3 -B tools/apidiff.py v1.36.0` | 0, the same three "added" lines, nothing else |

**Exit criterion: met.** No blocker; every decided row of Phase 1 tested
(DE1 to DE30 as built, DE56 to DE63, DE65); the plants caught (DE63's two in
pass 3, DE65's in this pass, DE58's Windows plant); `make lint` exits 0 on both
hosts; the gate is 30 of 30. DE64 is Phase 1b's. Not staged.

Review (2026-12-26): APPROVE; three Minor fixes applied (DE65 wording, rulings list, live test no-redirect).

### Re-target to v1.38.0 (2026-12-27), records only

The owner's words, on 0105-MADR-injectable-model-listing-bound.md's LB-Q1:
"Release 0105 first as v1.37.0 (Recommended)". The MADR's DE54 carries the
dated amendment: this record's release is `v1.38.0`, the version only. Changed
here: the Goal's tag line, the stop condition's and Phases 1b and 2's
`apidiff` base (`v1.37.0`), Phase 0 step 1's and step 6's tags, Phase 2
step 2's note, Phase 3's exit criterion and steps 2, 3, 5 and 7, the
Verification bullets, the DE54 test-map row and the rollback's patch version.
Each earlier value is struck through or kept beside its dated replacement.
Ordering: Phases 1b, 2 and 3 wait until `v1.37.0` (0105's) is served, then
resume with a Phase 0 re-ground at that `HEAD`. Open: whether `v1.37.0`
carries Phase 1's three names, which are already on `main`, is 0105's LB-Q3;
DE30's `apidiff` list against `v1.37.0` is restated when it is ruled. No
source, test, tag or release was made, and nothing was staged.

### Second amendment: DE30 split at v1.37.0 (2026-12-27), records only

The owner's words, on 0105-MADR-injectable-model-listing-bound.md's LB-Q3:
"v1.37.0 includes 0102 P1 (Recommended)". `v1.37.0`, tagged on `main`, carries
this PLAN's Phase 1 as committed (`7e60a67`), with a changelog entry that
0105's Phase 3 writes (0105's LB43). The MADR carries the matching "Second
amendment" section and a note on DE30's row. Changed here: the head note
(Phases 1b to 3 target `v1.38.0`, `apidiff` base `v1.37.0`, a three-line list:
`chatcompat.Family`, `wizard.Choice.Unavailable`,
`wizard.Options.LocalServerProviders`) and Phase 2 step 2's note. Not changed:
the phases' text, which the head note reads through. Decided: no experimental
label on the endpoint options in `v1.37.0` (0105's LB43); the marking follows
in `v1.38.0`. **Re-approval:** this PLAN needs the owner's re-approval before
Phases 1b to 3 resume; it cannot resume before `v1.37.0` is served by the
proxy in any case. No source, test, tag or release was made, and nothing was
staged.

### Owner re-approval (2026-12-27)

The owner, verbatim: "Approve both, build 0105 (Recommended)". It approves
0105-PLAN-injectable-model-listing-bound.md and re-approves this PLAN for
Phases 1b to 3 after `v1.37.0`, as the second amendment above requires. Phase 1
stays as committed (`7e60a67`) and ships in `v1.37.0`. Phases 1b to 3 do not
resume until `v1.37.0` is tagged and served by the proxy; they then start with a
re-ground at that `HEAD`, `apidiff` base `v1.37.0`. No source, test, tag or
release was made, and nothing was staged.

### Fix pass: DE19's barrier test flaked in CI (2026-12-28)

**The bug (live CI run).** `v1.37.0` push, run 52386406438, ubuntu-24.04,
gate-selftest step: `TestDiscoverEndpoints_AllAtOnce_0102` failed at
`barrier0102.await` with "Discover returned before the barrier: 32 of 32".
Owner's ruling, verbatim: "Fix the test, re-push (Recommended)".

**The cause, with evidence.** The coordinator's hypothesis (a per-ask deadline
expiring before the 32nd arrival) is refuted: the test calls
`probebound.Lengthen()`, so each ask's bound is 30 s, and the failure line
itself reports all arrived (32 of 32). The cause is a coin flip in `await`'s
`select`: the 32nd arrival closes `b.all`, `Discover` returns at once, and when
the waiting goroutine has not been scheduled before that, `b.all` and `done`
are both ready and `select` picks at random; picking `done` reported an early
return that was not early. No product code is involved; `Discover` is correct.

**The fix (test only).** When `done` is chosen, `await` checks `b.all` without
blocking: closed means the barrier was met (not an error); open means
`Discover` returned with fewer than N arrived, still the failure. DE19's row
carries the matching sentence. DE19's meaning is unchanged.

**Plants (scratch copy of the tree).** (1) Reproduction: with a 200 ms sleep
before `await` (both channels ready) and the old logic, the test failed
deterministically with the CI's exact line ("returned before the barrier: 7 of
7", "32 of 32"); with the fix and the same sleep it passed (`-count=3`). (2)
DE19's plant: the asks made one after another in `Discover`, with the fix:
FAIL, "barrier not met: 1 of 7" and "1 of 32". (3) The bound is shown
irrelevant: the 30 s bound is unreachable in the test, and the outcome reads
no clock but the 10 s broken-run guard.

**Gates.** `go test -count=1 ./llmprovider/providers/chatcompat` on this Mac:
ok. `GOMAXPROCS=2` and `GOMAXPROCS=1`, `go test -race -count=50 -run
AllAtOnce_0102` on the Linux machine through `run-on-host`: ok, ok (the flake did not
reproduce unplanted on this Mac at `GOMAXPROCS=1 -count=300`). `make
pre-add-check` on the test file: clean. No product change, tag or push.

### Phase 0 (resumed) and Phase 1b, pass 1 (2026-12-29)

The owner's words: "approved the PLAN and 0102" and, on 2026-12-29, "llmprovider 0102 phases (Recommended)"; the re-approval of 2026-12-27 ("Approve both, build 0105 (Recommended)") stands. The build is in a scratch clone on branch `b0102` at `a7d6d25`, with the live tree's 0102 PLAN copied in (it carries 0107's cross-reference). Nothing is pushed, tagged or staged outside the clone.

**Phase 0 at `a7d6d25` (read-only).**

| Step | Command | Result |
| :--- | :--- | :--- |
| 1 | `git tag --list 'v1.3[6-9]*'`; `git ls-remote --tags origin 'v1.38*' 'authcontract/*'` | `v1.36.0` and `v1.37.0` (0105's) exist; no `v1.38.0`; `authcontract/v0.1.0` alone, no `authcontract/v0.1.1` |
| 2 | `tools/claims.py` on the MADR, at its pins (`self=71d7dfd`) | exit 0, "60 of 60 pass" with `--repo mcp-server-magictools=<checkout>` |
| 2 | the same with `--rev self=HEAD` | exit 1, "26 of 60 pass" with the 8 magictools rows unchecked: 26 rows moved or gone, since 0105 and Phase 1 landed (`discover.go` rewritten, `wizard/configure.go` and `local_servers.go` grew, 0103 and 0105 changed `CHANGELOG.md`, the guide's line numbers) |
| 2 | `git diff --stat 7e60a67 HEAD -- wizard chatcompat ollama catalog compatdialect settings.go options.go internal` | only 0105's `catalog/` files and one line of Phase 1's `chatcompat` test (the barrier fix); no `wizard/` file changed after Phase 1 |
| 2 | `grep` of every `.go` file for `Unavailable`, `LocalServerProviders`, `identifyBound`, `Family` | none of the three Phase 1b names exists; `probebound.Identify` exists, unread |
| baseline | `tools/apidiff.py v1.37.0` (exit 0) | no output: `v1.37.0` carries Phase 1's three names (0105's LB-Q3), so the list this phase must add is exactly three |

**Re-pin (a records fix, no decision changes).** The MADR's index marker moves from `self=71d7dfd` to `self=a7d6d25`; 22 rows follow their text to the line it now sits on (`tools/claims.py --fixes`, applied with `tools/edit.py`), C3 (the constant `discoverBound`, replaced by DE56's hook) is re-pointed to `internal/probebound/probebound.go:28`, C4 and C5 to the new `Discover` lines, C43 to line 1314. `tools/claims.py` then: exit 0, "60 of 60 pass" (checkout of the other repository at `94ec0e4`, unchanged). The MADR's evidence rows are the only text changed in it.

**Phase 1b's input and state table.** Each MADR row (DE40 to DE53, DE57, DE59 to DE60, DE64) is `decided`; the table is the PLAN's test map for this pass, with the cases each row leaves to the build named, none contradicting a row. **Open: 0.** A case the table cannot decide from a row would be a stop; none was met.

| # | Input or state | Outcome (row) | Test |
| :--- | :--- | :--- | :--- |
| 1 | `LocalServerProviders` nil or empty (DE41) | today's menu, request for request: no `/api/version`, every found server a `local-<port>` row, none `Unavailable` | `TestLocalServerProviders_NilIsToday_0102` (nil and empty; a transport answering an Ollama-shaped server) |
| 2 | Declared `{ollama}`: identified Ollama; plain server (DE40, DE44) | the Ollama is the `ollama` row (selectable); the plain server is listed `Unavailable` ("this application cannot use a Chat Completions server") | `TestLocalServerProviders_Declared_0102`, `_Candidates_0102` |
| 3 | Declared `{chatcompat.Family}` (DE40) | both are `local-<port>` rows, selectable | same |
| 4 | Declared both (DE40, DE43) | the identified Ollama is the `ollama` row, not `local-<port>`; the plain server is `local-<port>` | same |
| 5 | A blank entry (empty or only blanks) in the declaration, under `LocalServers` (DE40, DE15, DE35) | `ErrInvalidRequest` wrapped "wizard: look for the servers on this machine (Options.LocalServerProviders)", before any question and any request; checked before `Discover`, so a run with a bad field and a blank entry ends with this error (either would be `ErrInvalidRequest`); with `LocalServers` off, or `ResolveCredential` with an id the Registry holds, never read or checked; a repeated entry counts once; an id no server can be (`claude`) is harmless | `_Declared_0102`; extended `TestLocalServerEndpoints_OffReadsNothing_0102` and `_KnownIDReadsNothing_0102` (the blank entry added to their inputs) |
| 6 | The caller's slice edited after the call (DE17) | copied; the caller's `Options` unchanged | `_Declared_0102` (the slice edited after the run starts; under `-race`) |
| 7 | Probe identification, the shape (DE42) | 200 and a body of at most 4 KiB, a JSON object whose `version` is a string starting `digits.digits.digits` (`0.13.1`, `0.5.7-rc1`, `0.0.0`) is Ollama; `{"version":"x"}`, `{"version":1}`, `[]`, an HTML 200, a 404, a body over 4 KiB, a refused connection are not; the request has no `Authorization` and the identity's User-Agent | `_Identify_0102` |
| 8 | A probe answered with a redirect (DE64) | a 3xx is the answer, not Ollama; the `Location` is never asked (a remote host, another loopback port, the same address); the caller's client unchanged | `_IdentifyRedirectNotFollowed_0102` |
| 9 | A probe that ends on its bound, is refused or fails (DE48) | identifies nothing: the server is DE44's row for a plain server; the request carries a deadline no later than its start plus `probebound.Identify()`, read on arrival | `_ProbeTimeout_0102` (no wait: the transport reads the deadline on arrival and fails the ask) |
| 10 | Look-alike: `/api/version` of Ollama's shape, `/api/tags` 404 (DE49) | an `ollama` row; choosing it warns as an unreachable listing does; `{"version":"ollama"}` is a plain server | `_LookAlike_0102` |
| 11 | The `ollama` row (DE43) | label "Ollama (host:port)", the found server's notes, after the Registry's rows, list order; the endpoint question pre-fills `http://host:port`, `Existing.BaseURL` only when `Existing.Provider` is `ollama` and its host and port are the row's; Result `Provider: "ollama"`, that `BaseURL`; `[::1]` gives `http://[::1]:<port>`; the default row when `Existing` is `ollama` at that host and port, or `local-<port>` with that port; two Ollamas on two ports are two rows; no `ollama` in the Registry gives the next candidate | `_OllamaRow_0102` |
| 12 | Which candidate and which reason (DE44) | `ollama`, then `chatcompat.Family`, else listed `Unavailable`: "this application cannot use Ollama" for an identified Ollama, else "this application cannot use a Chat Completions server"; `Detail` is today's notes, then "; unsupported: ", then the reason | `_Candidates_0102`, `_DetailCarriesReason_0102` (DE47) |
| 13 | A Prompter that ignores `Choice.Unavailable` returns an unavailable index (DE45) | `LevelWarn` "<label> cannot be chosen: <reason>", asked again; the third unavailable answer of one menu is a plain error naming the menu; the default is never an unavailable choice (`Existing` naming one: the first available); set only on the provider menu | `_Enforced_0102` |
| 14 | `Existing.Provider` names a found server now unavailable, the answer is the default (DE60) | before the menu, `LevelWarn` "<label> (saved) cannot be chosen: <reason>; the default is <first available label>", then the first available row; no new error | `_SavedUnavailableDefault_0102` (a `TextPrompter` on empty input; a fake returning the default) |
| 15 | Every row unavailable (DE50) | the Registry's rows stay selectable; found servers listed after them; when `Providers` leaves none selectable, a plain error "wizard: no provider in the menu can be chosen" before any `Select`; an id of `Providers` that names an unavailable row is not "left out of the menu" | `_AllUnsupported_0102` |
| 16 | `TextPrompter` (DE46) | an unavailable row keeps its number and ends " (unavailable)" after its detail, no escape sequence; an answer naming it is refused with "choice N is unavailable: <reason>" (control characters stripped) and asked again, on the input's last line a plain error; a default naming one moves to the first available, none available is a plain error before anything is printed; `MultiSelect` marks and refuses alike, a blank answer drops a preselected unavailable index, an unavailable row is never shown "(selected)" | `TestTextPrompter_Unavailable_0102` |
| 17 | Address grammar (DE51, DE20, DE36, DE21) | the probe goes to the server's own canonical address through the found `BaseURL` (`[::1]` kept bracketed), at most 32 and only found servers; of two endpoints with one port the first is probed and offered, the second neither | `_Grammar_0102` |
| 18 | The Registry's port under a declaration (DE57, restating DE22 and DE51) | probed; identified Ollama there: skipped; not Ollama: `local-11434` by DE44's candidates, and the Registry's Ollama row stays; undeclared: no probe, skipped (row 1) | `_RegistryPortNotOllama_0102` |
| 19 | `ResolveCredential` with an id, declared (DE52, DE35) | `ollama` and any Registry id skip discovery; `local-<port>` with `chatcompat.Family` declared resolves to the server found on that port as a Chat Completions server, whatever the probe says (an identified Ollama included); without `Family` it is `ErrInvalidProvider` "wizard: provider local-N is unavailable: <reason>"; a port with no server found stays DE38's plain `ErrInvalidProvider` | `_ResolveByID_0102` |
| 20 | Probes at once (DE53) | one goroutine each, after `Discover` and before the menu, no state between runs; the pass is the event "every probe arrived" (the last arrival closes the barrier; the test reads the barrier, never a `select` between it and the run's return); a broken run ends on a bounded wait with "barrier not met: k of N" | `_ProbesAtOnce_0102` (three servers; repeat-race) |
| 21 | An ended run context during the probes (DE53, DE59) | the run's error wrapping the context's own, by `ctx.Err()`, never by a probe's: `context.Canceled` and `context.DeadlineExceeded` each keep their own, `errors.Is` of the other false; no menu, nothing asked | `_EndedContext_0102/cancel`, `/deadline_passed` (a context that a held `/api/version` request ends with the one error) |
| 22 | The API names (DE1) | `chatcompat.Family`, `wizard.Choice.Unavailable`, `wizard.Options.LocalServerProviders` are used by a test; `apidiff v1.37.0` prints those three "added" and no incompatible change | `_API_0102`; the `apidiff` comparison |
| 23 | Menu layout, found rows (DE43, DE44) | Registry rows, then the registered `local-<port>` rows, then `ollama` rows, then unavailable rows, each group in list order; an identified Ollama offered as the `ollama` row has its `local-<port>` descriptor registered (so DE52 resolves it) and hidden from the menu | `_Candidates_0102`, `_ResolveByID_0102` |
| 24 | Found rows against `Options.Providers` (as today, 0066-MADR V5) | found rows are offered whatever `Providers` holds, and their ids join it, as today; since 2026-12-29 an `ollama` row needs `Providers` to allow `ollama` (row 27) | the existing 0066 tests, unchanged and green |
| 25 | A found `local-<port>` the caller registered itself (as today) | the caller's own stays; the server is neither probed nor offered | the existing 0066 behaviour, covered by `_Grammar_0102`'s caller-registered case |
| 26 | A server on the port of a local descriptor of the caller's Registry, under a declaration (DE66) | not the `ollama` descriptor's: neither probed nor listed, whatever it would answer, whether `Providers` keeps that descriptor or not, and also when `ollama` shares the port; `ollama`'s alone: row 18; not `IsLocal` or not loopback: holds no port; `ResolveCredential` of it: `ErrInvalidProvider` | `_KnownPort_0102` |
| 27 | `Options.Providers` set without `ollama`, an identified Ollama on another port (DE67) | no `ollama` row: with `chatcompat.Family` declared a listed `local-<port>` row, else unavailable, ~~"this application cannot use Ollama"~~ "Ollama is not enabled in this application" (2026-12-29, pass 4); `Providers` empty or holding `ollama`: the `ollama` row (row 11); on the Registry's own port: skipped (row 18) | `_ProvidersWithoutOllama_0102` |

Concurrency and environment cases: rows 6, 20, 21 (and `LLMPROVIDER_DISCOVERY_ENDPOINTS` through the caller's `LookupEnv`: rows 5 and 17 run with the endpoints from the variable as well as the field, `_Grammar_0102`). Timing: no wall-clock deadline decides a test (rows 9, 20, 21 read events and a request's deadline on arrival). Selects: every new `select` or barrier prefers the event when it and the run's return are both ready (the lesson of `cfd563c`): the barrier is read, not raced.

**Deviation D4 (2026-12-29): `tables-check` needs `internal/probebound` in
`wizard`'s rows.** The built `wizard` imports `internal/probebound` (row
DE56), the two package tables did not allow it, and this phase's file list
did not include them. The same class as D1. `make tables-check` at the built
code, before the two lines: exit 2:

```text
check-tables: docs/architecture.md: wizard: imports internal/probebound, which its row does not name
check-tables: docs/guides/api-standards.md: wizard: imports internal/probebound, which its row does not allow
check-tables: 52 packages, 2 problem(s)
```

*Ruled 2026-12-29.* The owner's words, verbatim: "Add the 2 doc lines to 1b
(Recommended)". Files added to Phase 1b's scope: `docs/architecture.md` (the
`wizard` row of the package table) and `docs/guides/api-standards.md` (the
`wizard` row of the import table), `internal/probebound` added to each. No
MADR decision or fact changes. `make tables-check` then: exit 0, "52
packages, 0 problem(s)".

### Phase 1b, pass 2 (2026-12-29)

In the same scratch clone on `b0102` at `a7d6d25`. Deviation D4's two lines
(above); one test fix; four plants re-specified. No production Go file
changed in this pass.

**The barrier's ordering (`barrier0102.arrive`).** A held probe whose `all`
was closed and whose context or timer was also ready could count `broken`,
since `select` picks at random among ready cases. It now reads `all` again
before counting (`letGo`). Shown on two scratch clones, a barrier already met
and a context already ended, 1,000 arrivals: the old body counted `broken`
494 times (test exit 1), the new body none (exit 0).

**Plants.** Three were caught only by a build failure, and now fail their own
assertions: DE42 "any 200" (`Identify_0102`: "identified as Ollama: true;
want false"), DE43 "another port's `Existing.BaseURL`" (`OllamaRow_0102`,
pre-fill), DE48 "bound removed" (`ProbeTimeout_0102`: "probes without a
deadline 1"). DE45 "an unavailable index accepted" also ended in an index
panic that stopped the test binary; it is now "an unavailable answer taken,
not asked again" and fails `Enforced_0102`'s two subtests with no panic.
`tools/plant.py`: exit 0, "all 33 plant(s) caught". One of the 33, DE1's
renamed field, is caught by the package not building, which is how a removed
exported name shows.

**Red and green after the edits.** `tools/redgreen.py` against the stubs:
"21 of 21 fail as expected"; on the built tree: "23 of 23 pass".

| Host | Command | Result |
| :--- | :--- | :--- |
| this Mac | `run-heavy -- env GOMAXPROCS=2 go test -race -count=50 -run '_0102$' ./wizard ./llmprovider/providers/chatcompat` | exit 0 |
| this Mac | `run-heavy -- python3 -B tools/gate.py` | exit 0, "gate: 30 of 30 passed" (`tables-check` among them) |
| this Mac | `tools/apidiff.py v1.37.0` | exit 0: `chatcompat.Family`, `wizard.Choice.Unavailable`, `wizard.Options.LocalServerProviders` added, nothing else |

Pass 1's host runs, on the built tree before this pass's test edit: the Linux
machine's repeat-race (`-count=50`, also over `internal/probebound`) exit 0;
the Windows laptop's `go test` exit 0. They are not repeated on the edited
test file: the host runs before the push cover it.

**Follow-up (Phase 2's docs).** `docs/architecture.md`'s `internal/probebound`
row says it is "read by `providers/chatcompat`"; `wizard` reads it too now.

### Phase 1b, pass 3 (2026-12-29)

In the same scratch clone on `b0102` at `df47ac2`. The owner's words,
verbatim: "Pass 3: fix all (Recommended)", "Skip known ports (Recommended)",
"Respect Options.Providers (Recommended)". The MADR's rows DE66 and DE67 and
the table's rows 26 and 27 were written before any test or code.

**Changes.** `wizard/local_servers.go`: the port of a local provider other
than `ollama`'s is skipped under a declaration too (DE66), and `ollama` rows
need `Options.Providers` to be empty or to hold `ollama` (DE67);
`configure.go`: the doc comment. Tests: `_KnownPort_0102`,
`_ProvidersWithoutOllama_0102`; row 5's variable case in `_Declared_0102`,
`_OffReadsNothing_0102` and `_KnownIDReadsNothing_0102`; `_ProbeTimeout_0102`
now refuses a deadline no further than `probebound.Production`, not one under
25 s, so a stall cannot fail it. `chatcompat.Family`'s rows are not changed:
found ids join `Providers` (0066-MADR V5, row 24).

**Red and green.** `tools/redgreen.py`: the two new tests at `df47ac2`, "2 of
2 fail as expected"; the three with row 5's case against the stub tree of
`a7d6d25`, "3 of 3 fail as expected", the variable read; on the built tree the
five and `_ProbeTimeout_0102`, "6 of 6 pass".

**Plants.** `tools/plant.py`: exit 0, "all 35 plant(s) caught", each on a
test's assertion: pass 1's but DE1's (DE57's re-anchored on the new line),
and DE66 (every known port probed), DE67 (the check removed) and row 5 (the
variable read before the declaration is checked). DE56's is still caught by
`_ProbeTimeout_0102` ("the probe's deadline is 299.99ms away"). DE1,
re-specified, renames `Unavailable` to `Disabled` in `configure.go`,
`prompter.go` and `text_prompter.go` on a scratch clone: `go build ./...` exit
0; `go vet ./wizard` exit 1 at `local_server_providers_0102_test.go:144`,
"unknown field Unavailable"; `apidiff v1.37.0` prints
`wizard.Choice.Disabled: added`.

| Host | Command | Result |
| :--- | :--- | :--- |
| this Mac | `make pre-add-check` | exit 0 |
| this Mac | `python3 -B tools/gate.py` | exit 0, "gate: 30 of 30 passed" |
| this Mac | `tools/apidiff.py v1.37.0` | exit 0: the same three additions, `chatcompat.Family`, `wizard.Choice.Unavailable`, `wizard.Options.LocalServerProviders` |
| the Linux machine | `env GOMAXPROCS=2 go test -race -count=50 -run '_0102$' ./wizard ./llmprovider/providers/chatcompat ./internal/probebound` | exit 0 |
| the Windows laptop | `go test -count=1 ./wizard ./llmprovider/providers/chatcompat ./internal/probebound` | exit 0 |

### Phase 1b, pass 4 (2026-12-29)

In the same scratch clone on `b0102` at `ed3abd2`. The owner's words,
verbatim: "Greyed, clearer reason text" (DE67) and "Keep DE57's exception
(Recommended)" (DE66).

**Changes.** An identified Ollama that `Options.Providers` leaves out, with no
`chatcompat.Family`, stays a greyed row; its reason is now "Ollama is not
enabled in this application" (the owner chose greyed with a reason over
hidden). DE44's "this application cannot use Ollama" stands when `Providers`
keeps `ollama`. DE66 is confirmed with no code change. The MADR's rows DE66
and DE67 and the table's row 27 carry the amendments.

**Red and green.** With the test's new expectation and the old code,
`_ProvidersWithoutOllama_0102/ollama_alone_declared` failed: `Unavailable
"this application cannot use Ollama"; want "Ollama is not enabled in this
application"`. `go test -count=1 ./wizard` then passed.

**Plants.** `tools/plant.py`: exit 0, "all 36 plant(s) caught", pass 3's (DE67's
re-anchored on the new line) and one that restores the old reason, each DE67
plant on the test's assertion.

| Host | Command | Result |
| :--- | :--- | :--- |
| this Mac | `go test -count=1 ./wizard` | exit 0 |
| this Mac | `make pre-add-check` | exit 0 |
| this Mac | `python3 -B tools/gate.py` | exit 0, "gate: 30 of 30 passed" |
| this Mac | `tools/apidiff.py v1.37.0` | exit 0: the same three additions |

The Linux race and Windows runs were not made: the change is a reason text.

### Phase 2, pass 1 (2026-12-29)

In the same scratch clone on `b0102` at `e1cee91`. Docs and doc comments only;
no behaviour, test, tag or release.

**Changed.** `CHANGELOG.md` (`[Unreleased]`, **Added**: `LocalServerProviders`,
`chatcompat.Family`, `Choice.Unavailable`, DE66 and DE67; Phase 1's names are
in `v1.37.0`'s section, as the second amendment says); `authcontract/CHANGELOG.md`
(**Security**, the 1.27.5 floor; `authcontract/v0.1.0`'s `go.mod` says 1.27.4);
`README.md` (the endpoints, the variable, the declaration and marking, the
`FromEnv` sentence); `docs/architecture.md` (the `wizard`, `chatcompat` and
`internal/probebound` rows, the last now naming `wizard` too, the ambient-state
line, the wizard section, `TextPrompter`); `docs/guides/api-standards.md`
(header list, R17, R30); `AGENTS.md` (`LLMPROVIDER_LIVE_0102` and its
endpoint). `docs/README.md` needed no change: the pair's rows stand.

**Doc comments made true** (DE29 and the exit criterion): `wizard/configure.go`
(`LocalServers` did not say a declaration changes the Ollama-port skip;
`LocalServerProviders` offered the `ollama` row without requiring the field to
name `ollama`; `ConfigureLLM` and `ResolveCredential` did not name the
unavailable-choice errors, nor the refused found id) and `chatcompat`'s
package comment.

| Command (this Mac) | Result |
| :--- | :--- |
| `make records-check docs-check parity-check tables-check changelog-check contract-check links-check disclosure-check markdownlint` | exit 0 |
| `run-heavy -- make pre-add-check` on the two Go files | exit 0 |
| `run-heavy -- python3 -B tools/gate.py` | exit 0, "gate: 30 of 30 passed" |
| `tools/apidiff.py v1.37.0` | exit 0: `chatcompat.Family`, `wizard.Choice.Unavailable`, `wizard.Options.LocalServerProviders` added, nothing else |

**Phase 3 (not started)** assembles `v1.38.0`'s section: this entry and
`0107`'s two **Added** lines from branch `b0107`, which is not merged here, so
its `apidiff` list gains `signin.WithVerifyContext` and
`auth.WithRequestContext`. It needs the owner's word and 0107 on `main`.

### Phase 3, step 1 (2026-12-30)

The `v1.38.0` assembly branch holds 0102 and 0107 on `main` at `a7d6d25`
and 0107's VB48 comment fix (`1aa6a89`). The first host run at `1aa6a89`
passed on this macOS machine (`go test -shuffle=on ./...`, exit 0) and on the
Linux machine (`go test -race -shuffle=on ./...`, exit 0). On the Windows
laptop, `go test -shuffle=on ./...` exited 1: the child of
`TestFileTokenStore_AdministratorsDefaultOwnerProcess` crashed with
`Exception 0xc0000005` in 0103's test fixture (`opApplySDDL`). The fault was
pre-existing, in test code only. The owner ruled "Fix it first
(Recommended)". The fix is `7fc3236`, recorded as
0103-PLAN-export-the-owner-permission-package.md's "Deviation, 2026-12-30".
It adds `TestSyscallPointerArgs_0103`, a test for every OS, so the full
suites were run again on this macOS machine and the Linux machine.

Every leg below ran at `7fc3236`, one heavy run per host at a time. Logs are
in the release run's scratch log directory, named in the last column.

| Host | Command | Exit | Log |
| :--- | :--- | :--- | :--- |
| the Windows laptop | `run-on-host --no-wsl --with-git -- go test -shuffle=on -timeout 60m ./...` | 0, 47 packages `ok` (`llmprovider/auth` and `llmprovider/ownerperm` among them) | `leg-win-gotest.log` |
| the Windows laptop | `run-on-host --no-wsl --with-git -- go -C authcontract test -shuffle=on ./...` | 0, 3 packages `ok` | `leg-win-authcontract.log` |
| the Windows laptop | `run-on-host --no-wsl --with-git -- python3 -B tools/gate.py` | **2**: "gate: cannot make the scratch clone: [WinError 5] Access is denied" on a read-only `.git\objects` file of an earlier run's `gate-copy` in the user's temporary folder; no check ran | `leg-win-gate.log` |
| this macOS machine | `run-heavy -- go test -shuffle=on -timeout 60m ./...` | 0, 47 packages `ok` | `leg-mac-gotest.log` |
| this macOS machine | `run-heavy -- go -C authcontract test -shuffle=on ./...` | 0, 3 packages `ok` | `leg-mac-authcontract.log` |
| this macOS machine | `run-heavy -- python3 -B tools/gate.py` | 0, "gate: 30 of 30 passed" | `leg-mac-gate.log` |
| this macOS machine | `run-heavy -- env GOMAXPROCS=2 go test -race -count=50 -timeout 60m -run '_0107$' ./llmprovider/x/signin ./llmprovider/auth` | 0 | `leg-mac-0107race.log` |
| the Linux machine | `run-on-host --no-wsl --race --with-git -- go test -race -shuffle=on -timeout 90m ./...` | 0, 47 packages `ok` | `leg-linux-race.log` |
| the Linux machine | `run-on-host --no-wsl --with-git -- go -C authcontract test -shuffle=on ./...` | 0, 3 packages `ok` | `leg-linux-authcontract.log` |
| the Linux machine | `run-on-host --no-wsl --race --with-git -- env GOMAXPROCS=2 go test -race -count=50 -timeout 60m -run '_0107$' ./llmprovider/x/signin ./llmprovider/auth` | 0, at the full count of 50 | `leg-linux-0107race.log` |

The first run at `1aa6a89` is in `mac-gotest.log`, `first-linux-race.log`
and `win-gotest.log`. 0103's stress repro is in `stress-before.log` and
`stress-after.log`.

**The Windows gate is not green (open; the owner's ruling is needed).** The
failure is item 8 of 0105-PLAN-injectable-model-listing-bound.md's "Phase 4,
pass 2": `tools/_common.py` removes the gate's copy with `shutil.rmtree` and
no error handler, which fails on read-only git object files. It is
pre-existing and unchanged since `v1.36.0`. Once the copy is made, that
record's items 1 to 7 remain: `v1.37.0`'s Windows gate was "23 of 30 passed",
and its owner's ruling, "Ship now + Windows tooling record (Recommended)",
covered that release only. Nothing in this release touches `tools/` or
`scripts/`. No workaround was tried, such as deleting the leftover copy on
the laptop. The Windows evidence above is `go test`, `authcontract`, and
0103's stress test before and after the fix.

**The disclosure guard.** The global pre-push guard was fed the GitHub
remote and `cfd563c`, the remote `main`. Over the 14 outgoing commits
`cfd563c..7fc3236` it exited 0 (`guard-1.log`). The commit that adds this
entry is checked the same way before the push. Steps 2 to 7 are not started.
No push and no tag.

### Phase 3, step 2 (2026-12-30)

`CHANGELOG.md`: `[Unreleased]` became `## [v1.38.0] - 2026-12-30`, with a
fresh empty `[Unreleased]` above it and the `[v1.38.0]` compare link
`v1.37.0...v1.38.0`. `authcontract/CHANGELOG.md`: `## [v0.1.1] - 2026-12-30`
under a fresh `[Unreleased]`; that file has no compare links, so none was
added. `README.md`: the status line reads `v1.38.0`. `make changelog-check`
exit 0 (55 release sections, 53 compared, 0 problems) and `make pre-add-check`
exit 0. The date is read against `git log -1 --format=%cs` after the commit.
No tag and no push.
