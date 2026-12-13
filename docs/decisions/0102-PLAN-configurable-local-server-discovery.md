---
status: proposed
date: 2026-12-13
associated-madr: "0102-MADR-configurable-local-server-discovery.md"
decision-makers: repository owner
---

<!-- markdownlint-disable MD013 MD024 -->

# Implement Configurable Local-Server Discovery

Associated MADR: [0102-MADR-configurable-local-server-discovery.md](0102-MADR-configurable-local-server-discovery.md)

## Goal

The MADR's decided rows DE1 to DE30, once the owner has set the MADR `accepted`. The
owner ruled its two questions on 2026-12-13: DE31 (discovery only; the
magictools record handles the pre-fill) and DE32 (`v1.36.0` carries both and
closes 0101).

* `chatcompat.WithDiscoveryEndpoints`, `chatcompat.DiscoveryEndpointsFromEnv`
  and `wizard.Options.LocalServerEndpoints` exist, with the validation,
  precedence and limits of the rows.
* With nothing set, `Discover` and the wizard ask the same seven ports in the
  same order as at `2f6982c`.
* Docs and `CHANGELOG.md` say so, and a minor release, `v1.36.0`, is tagged
  by the owner after CI is green.

This PLAN is `proposed`. It is not approved, and the MADR is `proposed`: no
phase starts until the owner sets the MADR `accepted`, approves this PLAN, and
says `proceed` or `do phase N`.

## Scope

### In scope

* `llmprovider/providers/chatcompat/` (the option, the helper, `Discover`'s
  resolution of its list) and its tests.
* `wizard/` (`Options.LocalServerEndpoints`, `withLocalServers`) and its tests.
* One live-tagged test, `TestLive_DiscoverEndpoints_0102` (DE28).
* `README.md`, `docs/architecture.md`, `docs/guides/api-standards.md` (R17, R30
  lists, by an amendment citing the MADR), `AGENTS.md` (the two live variables),
  `CHANGELOG.md`, `docs/README.md`, and this pair.
* `scripts/coverage-floors.txt` only if a floor must change, by this record.

### Out of scope

* The magictools record and harness, and its `go.mod` bump (MADR C14, DE27).
* Discovery of a server on another host (MADR option D, refused).
* A provider's default-endpoint override and the Ollama pre-fill (MADR DE31:
  the owner ruled them magictools' concern).
* The tag: it is the owner's, in Phase 3.

## Rules for every phase

* **Approval.** The owner approves this PLAN, whole or by phase, after the MADR
  is `accepted`. A phase that finds a decided row wrong stops and records a
  dated deviation here and an amendment in the MADR before going on.
* **Red first, with plants.** A test is written before its code and seen to
  fail at the code that lacks it: `python3 -B tools/redgreen.py SPEC.json
  --expect fail` on a scratch clone, then `--expect pass` with the code. Each
  plant the MADR's rows name is run with `python3 -B tools/plant.py SPEC.json`
  on a scratch clone, never in the tree, and its FAIL line is recorded.
* **Tests do not depend on the host (DE26).** No new test dials a default
  port for real. A listener uses `internal/nettest.Port(t)`; a port that need
  not be real uses a recording transport. A guard fails a test on any
  request to a port it did not name.
* **Hosts.** Local checks run on this Mac. A heavy run, `python3 -B
  tools/gate.py` or any `-race` or `-count` run, goes through
  `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- <command>` on this
  Mac, or `~/.agents/skills/available-dev-hosts/scripts/run-on-host --race --
  <command>` on the host `pick-host` prints, which keeps the run off WSL. Never
  WSL, never a bare `run-on-host`, one heavy run per host at a time. The
  repeat-race run for the concurrency tests (DE19, DE24) is `GOMAXPROCS=2 go
  test -race -count=50 -run '_0102$' ./wizard ./llmprovider/providers/chatcompat`,
  through `run-heavy` here and through `run-on-host --race` on a Linux host
  when `pick-host` offers one; no wall-clock deadline decides any of them.
  `make lint` and `make vuln` are light and may run here.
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
  existing test of `discover_0061_test.go`, `control_0066_test.go` or
  `localservers_0066_test.go` must change to pass (DE2); `make api-check`
  lists a removal; a new test is seen to pass before its code; a plant is not
  caught; a third build pass on one phase. On any, stop and record a dated
  deviation here, with an MADR amendment where a decision or fact changes.

## Implementation Steps

### Phase 0: re-ground

Exit criterion: no blocker; every cited line holds at `HEAD`; DE31 and DE32 are
decided and recorded in the MADR (done 2026-12-13); the MADR is `accepted`; this PLAN is approved.

1. `git status --short` is clean but for this pair; `git log --oneline -3`;
   `git tag --sort=-v:refname | head -3` shows `v1.35.2` newest and no
   `v1.36.0`.
2. `python3 -B tools/claims.py docs/decisions/0102-MADR-configurable-local-server-discovery.md`
   exits 0 at its pin. At `HEAD`, re-read each cited line; a row that moved is
   corrected in the MADR's index by an amendment.
3. Read how `chatcompat.New` resolves its scope, so that DE18 is pinned
   (a scoped option of `chatcompat` is refused by every `New`, `chatcompat.New`
   included), and read `ResolveOptions`' handling of an error an option
   carries; record both in the execution record. If `chatcompat.New` would
   accept the option, stop: DE18 is amended first.
4. Read `internal/ambientcheck` and `scripts/check_tables.py` for the rules the
   new names and the two live variables meet (R30; AGENTS.md's live list).
5. `python3 -B tools/records.py open` shows this pair and 0100's and 0101's
   plans open, and nothing else new.
6. Confirm DE32: the owner's ruling (`v1.36.0` carries both and closes 0101)
   is in the MADR, and 0101's MADR and PLAN carry their dated pointer to it.

### Phase 1: the API and its tests, red first, with plants (DE1 to DE26, DE28)

Exit criterion: no blocker; every decided row DE1 to DE26 has its test, seen
red at the code that lacks it and green with it; every plant named in the
rows is caught (its FAIL line recorded); every pre-existing test of the two
packages is green unchanged; `make api-check` lists three additions and no
removal.

1. **Tests first.** Write each test the MADR names, `Test<Subject>_<Case>_0102`,
   in `llmprovider/providers/chatcompat/discover_endpoints_0102_test.go` and
   `wizard/local_server_endpoints_0102_test.go`: DE1 and DE2 (the default's
   test first: it must be green before any code, since it pins today's
   behaviour; it is the one test not seen red at the old code, and instead
   seen red by its plant), then DE3 to DE26. Hosts are free ports or recording
   transports (DE26). Run them against the unchanged code: the
   `redgreen.py --expect fail` spec lists each, and the tests that name a
   missing symbol fail to build, which is a red the record counts only for the
   build error's own reason; the default's test alone is `--expect pass`.
2. **Code.** In `chatcompat`: `WithDiscoveryEndpoints` as a scoped option of
   the scope `chatcompat`; `DiscoveryEndpointsFromEnv(lookup)` reading
   `LLMPROVIDER_DISCOVERY_ENDPOINTS`; one function that parses and validates a
   list (DE3, DE6 to DE12, DE25), copies it (DE17) and holds it in the call's
   resolved settings, never in a package variable (DE24); `Discover` asks
   `net.JoinHostPort(host, port)` for each (DE20), all at once under the same
   bound (DE19); with no list set it asks the seven defaults in their order
   (DE2). In `wizard`: the field `LocalServerEndpoints`; `withLocalServers`
   resolves DE13 and passes one option, reading neither when `LocalServers` is
   off (DE15), and returns the error wrapped before any question (DE16). The
   `wizard`'s `localPort` rule and the id scheme are not changed (DE21, DE22).
   Every doc comment names the kinds returned (R52) and the concurrency (R51).
3. **Green.** `redgreen.py --expect pass` on the same spec; `go test
   ./llmprovider/providers/chatcompat ./wizard` and `go vet ./...` here.
4. **Plants**, one spec each, on a scratch clone: DE1 (a name unexported), DE2
   (list reordered; 1234 dropped), DE3, DE6, DE7, DE9, DE10, DE11, DE12, DE13,
   DE14, DE15, DE17, DE18, DE19 (sequential asks), DE20 (a joined host without
   brackets), DE23, DE24 (a package variable), DE25, DE26 (an omitted override),
   DE28 (a stub with no marks). Each must FAIL, naming its test.
5. **Live test (DE28).** `TestLive_DiscoverEndpoints_0102`, tagged
   `live_gateways`, switched on by `LLMPROVIDER_LIVE_0102`, endpoint by
   `LLMPROVIDER_LIVE_0102_ENDPOINT`; `go vet -tags live_gateways ./...` exits 0.
   On this Mac, where an Ollama answers, run it once by hand with the switch on
   and record its result line; with the switch off it skips with a reason.
6. **Repeat-race** for DE19 and DE24 as the rules say; record the counts.
7. **Checks** of "Rules for every phase": `make pre-add-check`, `make lint`,
   `make api-check`, `make coverage-check` (R47: no floor falls), then
   `run-heavy -- python3 -B tools/gate.py`, exits recorded.
8. Stage the Go files, `git status --porcelain` shown; the owner commits.

### Phase 2: docs and the changelog (DE29, DE30)

Exit criterion: no blocker; every doc statement of discovery is true at the
built code; `make docs-check parity-check tables-check changelog-check
links-check disclosure-check markdownlint records-check` exit 0; `python3 -B
tools/apidiff.py v1.35.2` prints exactly the three additions.

1. `CHANGELOG.md`, `[Unreleased]`: a `### Added` entry with the three names,
   the variable, the grammar, the precedence, and the statement that with
   nothing set the seven ports are asked as before; it cites the MADR. The
   existing `### Security` entry stays. No released section is touched.
2. `README.md`'s wizard section: the field, the variable, the default's
   statement. `docs/architecture.md`: the `chatcompat` row (the option and
   helper) and the `wizard` row (R43). `docs/guides/api-standards.md`: R17's list
   of options and R30's list of `FromEnv` helpers, by an amendment citing the
   MADR, and the guide's header list of the records it cites.
3. `AGENTS.md`: `LLMPROVIDER_LIVE_0102` and `LLMPROVIDER_LIVE_0102_ENDPOINT` in
   the live-tests section, as `scripts/check_tables.py` requires.
4. `docs/README.md`: the pair's rows and the record count, by `tools/records.py`.
5. The checks of "Rules for every phase"; `python3 -B tools/gate.py` through
   `run-heavy`; stage; the owner commits.

### Phase 3: release (the owner's tag, after CI is green)

Exit criterion: no blocker; CI green on the pushed commit; the owner's tag
exists; the release job ran; this PLAN and 0101's are updated as DE32 decided.

1. On the owner's push, after the disclosure guard, CI's three `validate` jobs
   and Docs pass. Record the run ids. A failure stops here (a deviation).
2. Before the tag (R53): `[Unreleased]` becomes `## [v1.36.0] - <date of the
   tag's commit>` with a fresh empty `[Unreleased]` above it and the compare
   links; `make changelog-check` exits 0. This is a commit, the owner's.
3. **The owner tags `v1.36.0`** and pushes it, in the same turn as the ask. CI
   runs in full, and its `release` job makes the GitHub Release from the
   section.
4. `go list -m -json github.com/maccavelli/go-llmprovider-sdk@v1.36.0` through
   the proxy gives `"GoVersion": "1.27.5"` (0101's Phase 2, step 2). Record it.
5. Set this PLAN `complete`, and, as DE32 decided, 0101's PLAN `complete`
   (the tag carries the floor), by `python3 -B tools/records.py status`; set this MADR `accepted` if it was not. Not
   before.

## Verification

* The MADR's rows DE1 to DE30, each by its named test, seen red first and its
  plant seen to fail; the table of results is the execution record's.
* `make api-check` and `tools/apidiff.py v1.35.2`: three additions, no removal.
* `python3 -B tools/gate.py` exit 0 on this Mac under `run-heavy`.
* The repeat-race run exits 0 at count 50.
* CI green on the pushed commit; the release job after the tag.
* The default's test (DE2) is green at the first step of Phase 1 and at the
  last: the behaviour with nothing set did not move.

## Rollout and Rollback

* **Rollout.** Phases 1 and 2 are two commits on `main`, staged by the agent and
  committed by the owner; the owner pushes; Phase 3's section commit and tag
  are the owner's. No consumer is affected until it asks: the option, the
  helper and the field are inert unless set, and the variable acts only for a
  caller that passes a `LookupEnv`. mcp-server-magictools takes the release in
  its own record.
* **Rollback before a tag:** revert the phase's commit; nothing is published.
* **Rollback after a tag:** a published version cannot change. A defect ships
  as a patch release, by a record; the names added are not removed in a v1
  line (R48).

## Execution record

Not started. The MADR is `proposed`, with no open row (Q1 and Q2 ruled on
2026-12-13), and this PLAN is not approved. Each pass of each phase is numbered here when it runs, with
its commands, exit statuses and the plants' FAIL lines.
