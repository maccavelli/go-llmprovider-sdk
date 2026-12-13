---
status: proposed
date: 2026-12-13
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
  tags `v1.36.0` and `authcontract/v0.1.1` after CI is green.

This PLAN is `proposed`. It is not approved, and the MADR is `proposed`: no
phase starts until the owner sets the MADR `accepted`, approves this PLAN, and
says `proceed` or `do phase N`.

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

* `llmprovider/providers/chatcompat/` (the option, the helper, the constant,
  `Discover`'s resolution of its list, `New`'s type check) and its tests:
  `discover_endpoints_0102_test.go`, and the live test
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
  (DE2, DE41); `make api-check` or `tools/apidiff.py v1.35.2` lists a removal
  or an incompatible change, or any addition other than DE30's six; a new test
  is seen to pass before its code; a plant is not caught; a third build pass on
  one phase. On any, stop and record a dated deviation here, with an MADR
  amendment where a decision or fact changes.

## Implementation Steps

### Phase 0: re-ground

Exit criterion: no blocker; every cited line holds at `HEAD`; the MADR is
`accepted`; this PLAN is approved.

1. `git status --short` is clean but for this pair; `git log --oneline -3`;
   `git tag --sort=-v:refname | head -3` shows `v1.35.2` newest and no
   `v1.36.0`; `git tag --list 'authcontract/*'` shows `authcontract/v0.1.0`
   alone.
2. `python3 -B tools/claims.py docs/decisions/0102-MADR-configurable-local-server-discovery.md`
   exits 0 at its pins (47 rows at record pass 2, magictools' included). At
   `HEAD`, re-read each cited line; a row that moved is corrected in the MADR's
   index by an amendment.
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

### Phase 1: discovery endpoints, red first, with plants (DE1 to DE26, DE28, DE34 to DE38)

Exit criterion: no blocker; every decided row of this phase has its test, seen
red at the code that lacks it and green with it; every plant named in the
rows is caught (its FAIL line recorded); every pre-existing test of the two
packages is green unchanged.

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
7. **Checks** of "Rules for every phase": `make pre-add-check`, `make lint`,
   `make api-check`, `make coverage-check` (R47: no floor falls), then
   `run-heavy -- python3 -B tools/gate.py`, exits recorded.
8. Stage the Go files, `git status --porcelain` shown; the owner commits.

### Phase 1b: the servers a consumer cannot run, red first, with plants (DE39 to DE53)

Exit criterion: no blocker; every decided row DE40 to DE53 has its test, seen
red at the code that lacks it and green with it; every plant named in the rows
is caught; every pre-existing test of `wizard` and `chatcompat`, the 0066 tests
and `text_prompter_test.go` among them, is green unchanged; `python3 -B
tools/apidiff.py v1.35.2` prints DE30's six lines and nothing else.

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
   renamed), DE40, DE41 (the probe sent with no declaration), DE42 (two), DE43
   (two), DE44, DE45, DE46 (two), DE47, DE48, DE50, DE51, DE52, DE53. Each must
   FAIL, naming its test.
5. **Repeat-race** for DE53 as the rules say; record the counts.
6. **Checks** as in Phase 1, step 7, and `python3 -B tools/apidiff.py v1.35.2`,
   its output compared line for line with DE30's six.
7. Stage the Go files; the owner commits.

### Phase 2: docs and the changelogs (DE29, DE30, DE33)

Exit criterion: no blocker; every doc statement of discovery and of the
unsupported marking is true at the built code; `make docs-check parity-check
tables-check changelog-check contract-check links-check disclosure-check
markdownlint records-check` exit 0; `python3 -B tools/apidiff.py v1.35.2`
prints exactly DE30's six additions.

1. `CHANGELOG.md`, `[Unreleased]`: a `### Added` entry with the six names,
   the variable, the grammar, the precedence, the probe and the marking, and
   the statement that with nothing set the seven ports are asked as before and
   a run with no declaration is unchanged; it cites the MADR. The existing
   `### Security` entry stays. No released section is touched.
2. `authcontract/CHANGELOG.md`, `[Unreleased]`: a `### Security` line, the `go`
   directive 1.27.5 for 0101-MADR's advisories, citing 0101-MADR and this
   record's DE33. No released section is touched.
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

Exit criterion: no blocker; CI green on the pushed commit; both of the owner's
tags exist; the release job ran for `v1.36.0` and CI for both tags; this PLAN
and 0101's are updated as DE32 and DE33 decided.

1. On the owner's push, after the disclosure guard, CI's three `validate` jobs
   and Docs pass. Record the run ids. A failure stops here (a deviation).
2. Before the tags (R53): `CHANGELOG.md`'s `[Unreleased]` becomes
   `## [v1.36.0] - <date of the tag's commit>`, and `authcontract/CHANGELOG.md`'s
   becomes `## [v0.1.1] - <the same date>`, each with a fresh empty
   `[Unreleased]` above it and its compare links; `make changelog-check` exits
   0. This is a commit, the owner's.
3. **The owner tags `v1.36.0` and `authcontract/v0.1.1`** on that commit and
   pushes them, in the same turn as the ask. CI runs in full on each; the
   `release` job makes the GitHub Release from `v1.36.0`'s section, and does
   not run for the nested module's tag (C35).
4. Record both CI run ids.
5. Through the proxy, `go list -m -json github.com/maccavelli/go-llmprovider-sdk@v1.36.0`
   and `go list -m -json github.com/maccavelli/go-llmprovider-sdk/authcontract@v0.1.1`
   each give `"GoVersion": "1.27.5"` (0101's Phase 2, step 2; DE33). Record both.
6. Set this PLAN `complete`, and, as DE32 and DE33 decided, 0101's PLAN
   `complete` (both tags carry the floor), by `python3 -B tools/records.py
   status`; set this MADR `accepted` if it was not. Not before.

## Verification

* The MADR's rows DE1 to DE30 and DE33 to DE53, each by its named test, seen
  red first and its plant seen to fail; the table of results is the execution
  record's.
* `make api-check`: no incompatible change; `tools/apidiff.py v1.35.2`: DE30's
  six additions, line for line, no removal.
* `python3 -B tools/gate.py` exit 0 on this Mac under `run-heavy`.
* The repeat-race run exits 0 at count 50.
* CI green on the pushed commit; the release job after `v1.36.0`; CI on
  `authcontract/v0.1.1`; both proxies' `GoVersion` 1.27.5.
* The default's tests (DE2, DE41) are green at the first step of Phase 1 and
  of Phase 1b, and at the last: the behaviour with nothing set did not move.

## Rollout and Rollback

* **Rollout.** Phases 1, 1b and 2 are three commits on `main`, staged by the
  agent and committed by the owner; the owner pushes; Phase 3's section commit
  and tags are the owner's. No consumer is affected until it asks: the options,
  the helper, the fields and the constant are inert unless set, the variable
  acts only for a caller that passes a `LookupEnv`, and a Prompter that ignores
  `Choice.Unavailable` sees it only on a run that declares
  `LocalServerProviders`. mcp-server-magictools takes the release in its own
  record.
* **Rollback before a tag:** revert the phase's commit; nothing is published.
* **Rollback after a tag:** a published version cannot change. A defect ships
  as a patch release, by a record; the names added are not removed in a v1
  line (R48), and `authcontract/v0.1.1` is not retracted for a defect in the
  root module.

## Execution record

Not started. The MADR is `proposed`, with no open row (Q1 and Q2 ruled on
2026-12-13; R1, R2 and the unsupported-server ruling in record pass 2), and
this PLAN is not approved. Each pass of each phase is numbered here when it
runs, with its commands, exit statuses and the plants' FAIL lines.

Record pass 2, 2026-12-13, read only but for a scratch clone: the six exported
names were added as stubs to a clone of the repository at the pass-1 commit,
and `python3 -B tools/apidiff.py v1.35.2` there exited 0 and printed
"Compatible changes:" with the six lines DE30 lists and no incompatible change.
The clone is not this tree; Phase 1b repeats the run at the built code.
