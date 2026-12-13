---
status: accepted
date: 2026-12-11
decision-makers: repository owner
consulted: "govulncheck v1.8.0, CI's pin, run on 2026-12-11 over this repository at 1bbd0b8, under Go 1.27.4 and under Go 1.27.5, in the root module and in authcontract; the setup-go source at CI's pinned commit, read through the GitHub API on the same day; a scratch pair of modules built under Go 1.27.5; 0077-MADR-go-1-27-4-for-go-2026-6859.md, 0055-MADR-go-1-27-3-and-the-v1-20-0-release.md and 0029-MADR-go-1-27-2-for-standard-library-fixes.md, the three earlier raises; gobble-cli at 8aa992e4 and magic-cli-remote at b1815e31, read on 2026-12-11"
informed: consumers of go-llmprovider-sdk v1, gobble-cli and magic-cli-remote among them
---

<!-- markdownlint-disable MD013 MD024 -->

# Require Go 1.27.5 for the Standard Library Advisories of 2026-12-11

## Context and Problem Statement

`go.mod` and `authcontract/go.mod` say `go 1.27.4`, with no `toolchain` line
(C1, C2). Both workflows install the version `go.mod` names (C3, C4). A Go
security release, 1.27.5, landed on 2026-12-11 and fixes standard-library
advisories that govulncheck reports as called from this repository's own
packages when it is built with Go 1.27.4 (F2). CI's govulncheck step would
fail on the next push that runs it, and on the weekly run on `main`, as
0029-MADR, 0055-MADR and 0077-MADR found for 1.27.2, 1.27.3 and 1.27.4.

The owner's words, relayed by the coordinator: "i had to update the go version
and toolkits to 1.27.5 due to a CVE vulnerability that just came out. i want
the environment assessed, documentation updated, and stable before we resume
real coding work." The owner's standing ruling: "There is no need for
backwards compatibility engineering."

Two things decide this record, and the owner has ruled on both (2026-12-11):
whether the raise is the `go` line or a `toolchain` line (O1), and whether it
needs a release (O2). On the owner's prompt "Accept all eight (Recommended)":
item 3, "go-llmprovider-sdk raises its `go` line to 1.27.5 in both modules, no
`toolchain` line (S1 option A)", decides O1-A; item 2, "no library tags now:
go-llmprovider-sdk, go-tui-lib, acp-go-sdk2 and go-mcp-lib floors ride their
next releases", decides O2-A. Everything else is decided below, the way
0077-MADR decided it.

### Facts (observed 2026-12-11, at `1bbd0b8`)

| # | Observation | Source |
| :--- | :--- | :--- |
| F1 | Root `go.mod` says `go 1.27.4` (C1); `authcontract/go.mod` says `go 1.27.4` (C2). No `go.work` exists. No `toolchain` line in either (`toolchain` has no match in the two `go.mod` files, `Makefile`, `tools/`, `scripts/` or `.github/`). | `git grep`, `find -name go.work` |
| F2 | govulncheck `v1.8.0`, CI's pin (C5), through `go run`, under a Go 1.27.4 toolchain with `GOTOOLCHAIN=local`. Root module: govulncheck exits 3 (`go run` reports it as exit 1, after printing "exit status 3"); four stdlib advisories called: GO-2026-7052 (`net/http/internal/http2`, traces from `llmtest.bodyTracker.RoundTrip` and `localonly.Guard.Stop`), GO-2026-7051 (`net/http`, from `catalog.fetchKiloCatalog` through `http.Client.Do`), GO-2026-7049 (`net/http`, from the same call), GO-2026-7038 (`encoding/json`, from `messages.Decode`, `CommandToken.MarshalJSON`, `ResultContent.MarshalJSONTo`, `catalog.decodeStreamed`). "Found in …@go1.27.4", "Fixed in …@go1.27.5" for each. Two more, GO-2026-7039 (`mime/multipart`) and GO-2026-7037 (`net/http`, `net/http/httputil`, `mime/multipart`), are in imported packages and not called. Nothing in a required module. | the run; output kept in the session's scratch directory, not committed |
| F3 | The same command in `authcontract`, under 1.27.4: one called advisory, GO-2026-7038, from `internal/schemacheck` (C23), an internal package no consumer imports. Under 1.27.5 both modules: "No vulnerabilities found.", exit 0. | the runs |
| F4 | `go list -m all` in the root lists the root, `authcontract v0.1.0`, `golang.org/x/sys v0.47.0` and `golang.org/x/term v0.43.0`; in `authcontract` it lists itself only. `go mod why -m golang.org/x/net golang.org/x/crypto` says the main module needs neither. The coordinator's advisories GO-2026-7051/7052 name `golang.org/x/net` below v0.64.0 and GO-2026-5932 names `golang.org/x/crypto`; neither module is in either graph, so there is nothing to bump. | the commands |
| F5 | CI (`ci.yml`): one `validate` job over `ubuntu-24.04`, `macos-15` and `windows-2025` (C6), `actions/setup-go` at a pinned commit, `v7.0.0` (C7), with `go-version-file: go.mod` (C3). No `go-version`, no matrix of Go versions, no `GOTOOLCHAIN` setting, no container image, no floor job. Race runs on Linux only (C8); govulncheck runs on Linux, root and `authcontract` (C5). `docs.yml`'s single `docs` job on `ubuntu-24.04` reads `go.mod` the same way (C4). golangci-lint is installed at `v2.15.0` in both (C9). | the files |
| F6 | **What `go-version-file: go.mod` reads.** The pinned commit's `src/installer.ts`, `parseGoVersionFile`, reads, for a file named `go.mod`: first, when the `GOTOOLCHAIN` environment variable is not `local`, a `toolchain goX.Y.Z` line; failing that, the `go` line. `src/main.ts` calls `resolveVersionInput()` (which parses the file) before `setGoToolchain()` (which then sets `GOTOOLCHAIN=local`), so at parse time the variable is the runner's, not `local`. So with a `toolchain` line CI installs the toolchain line's version, and without one it installs the `go` line's. This replaces 0077-MADR's "Not verified" for option B. | the source at the pinned commit, through `gh api` |
| F7 | **Who inherits what.** A scratch module whose dependency's `go.mod` says `go 1.27.0` and `toolchain go1.99.0` builds under Go 1.27.5 with `GOTOOLCHAIN=local`, exit 0: the dependency's `toolchain` line is ignored. The same dependency with `go 1.99.0` fails: "module ../dep requires go >= 1.99.0 (running go 1.27.5; GOTOOLCHAIN=local)". So a consumer inherits this module's `go` line and never its `toolchain` line. The installed SDK's documentation does not state it: `go help toolchain` is not a topic here, and `alldocs.go` only points to go.dev/doc/toolchain, which was not read here. 0029-MADR says the same of a dependency (C10). The Go documentation itself is quoted, with go.dev/ref/mod and go.dev/doc/toolchain, in go-tui-lib's `0033-MADR-raise-go-line-to-1-27-5.md` (E2); this record does not re-read it. | the scratch experiment, on go1.27.5; not committed; go-tui-lib `0033-MADR-raise-go-line-to-1-27-5.md` E2 |
| F8 | Both consumers' `go.mod` say `go 1.27.4` and require `go-llmprovider-sdk v1.35.2` and `authcontract v0.1.0` (C11 to C14). The root's latest tag is `v1.35.2`; the only `authcontract` tag is `authcontract/v0.1.0`. Library code is compiled by the consumer's toolchain, so a consumer's binary is fixed by its own toolchain and its own patch release, not by this module's tag (the owner's ruling of 2026-12-11, relayed in the program brief). | `git show`, `git tag -l` |
| F9 | Every dev host runs go1.27.5 and persists the exact pin `GOTOOLCHAIN=go1.27.5`, so a local build ignores any `toolchain go1.27.4` line and uses 1.27.5; CI reads the repository's pins (the coordinator's measurement of 2026-12-11; `go env GOTOOLCHAIN` on this macOS machine gives `go1.27.5`). Local runs therefore pass whatever the repository's pins say, which is the state 0029-MADR and 0077-MADR F6 describe. | the coordinator; `go env GOTOOLCHAIN` |
| F10 | **go1.27.4 is installed on this macOS machine,** in the module cache: `GOTOOLCHAIN=local "$(go env GOMODCACHE)/golang.org/toolchain@v0.0.1-go1.27.4.darwin-arm64/bin/go" version` prints `go version go1.27.4 darwin/arm64`, exit 0. `GOTOOLCHAIN=go1.27.4` fails here with "not downloaded" only because an empty `golang.org/dl` wrapper under `~/go/bin` shadows the cached toolchain; the wrapper is not this repository's to remove. Every red-first check below runs through the cached path, so none needs a download. | the command |

### The rules that apply

* **R54** of the standards guide: "The Go floor is `go 1.27.4`, with no
  `toolchain` line, and CI builds with the version `go.mod` names … The floor
  is raised with each Go security patch." (C15, C16; cited decisions
  0048-MADR D6 and A1, 0055 and 0077.)
* **0029-MADR, 0055-MADR and 0077-MADR** raised the floor by the same option
  for 1.27.2, 1.27.3 and 1.27.4, and rejected a `toolchain` line, a pin in
  CI's `setup-go` alone, and an exclusion. 0029-MADR's amendment says a
  toolchain move checks the linter pin too (C17).
* **0077-MADR D3** shipped the 1.27.4 raise in the next release, with no tag
  of its own, because a consumer's safety is decided by the toolchain it
  builds with (C18).
* **R53:** every release has a changelog section.

## Decision Drivers

* CI is red on the next code push and on the weekly run until its Go has the
  fix (F2, F5, F9).
* govulncheck reports four advisories as called through this module's own
  production code (F2): `catalog` and `messages` are not test code.
* R54 asks for the raise, and three records set the pattern.
* A raised floor is a requirement imposed on every consumer (F7); both known
  consumers already build with 1.27.5 (F8, F9).
* The owner's standing ruling: no compatibility engineering.
* The owner wants the environment stable before real coding resumes.

## Considered Options

For O1, the form of the raise:

* **A. Raise `go.mod`'s and `authcontract/go.mod`'s `go` line to `go 1.27.5`,**
  no `toolchain` line.
* **B. Keep `go 1.27.4` and add `toolchain go1.27.5`** to both.
* **C. Change neither file** and pin CI's `setup-go` with a `go-version` of
  `1.27.5`.

For O2, the release, see the state table.

## Decision Outcome

The owner has chosen **O1-A** and **O2-A** (2026-12-11, S1 and S16). O1-A is
R54's rule applied as 0029-MADR, 0055-MADR and 0077-MADR applied it; it is the
only option that protects a consumer (F7); and its one cost, a raised minimum
for consumers, falls on two repositories that already build with 1.27.5 and
bump by their own records (F8, F9). O2-A is no tag: the floor rides the next
release. The record was `proposed` until the owner accepted it; it is
`accepted` (2026-12-11).

Every other row is decided below on the evidence above. O1-B, O1-C, O2-B and
O2-C are kept below as the options considered and rejected; the PLAN is
written for O1-A and O2-A only.

### State table

Each row is `decided`, `out of scope` or `open`. A decided row names the check
or test that pins it; "Gate" is `python3 -B tools/gate.py`.

| # | Input or state | Status | Outcome and pinning check |
| :--- | :--- | :--- | :--- |
| S1 | Root `go.mod`'s directive (O1) | decided | O1-A: `go 1.27.5`, no `toolchain` line. Owner, 2026-12-11: "Accept all eight (Recommended)", item 3, "go-llmprovider-sdk raises its `go` line to 1.27.5 in both modules, no `toolchain` line (S1 option A)". Pin: `git grep -n '^go ' -- go.mod` shows `go 1.27.5`; `git grep -n '^toolchain'` finds none; the cached go1.27.4 refuses to build the module (Confirmation, V4). |
| S2 | `authcontract/go.mod`'s directive | decided | Takes whatever S1 decides, in the same commit, so the two modules never differ (0073-MADR D1 gives the nested module the root's floor). Pin: `git grep -n '^go ' -- go.mod authcontract/go.mod` shows one version on both lines; `go -C authcontract mod tidy -diff` exits 0. |
| S3 | A `toolchain` line | decided | None (O1-A, S1). Pin: `git grep -n '^toolchain'` finds none. |
| S4 | `ci.yml` `validate`, the three-OS matrix | decided | No edit to the workflow under O1-A or O1-B: `go-version-file: go.mod` reads the new line (F6). Pin: the owner's push; each of the three jobs' "Set up Go" step log names go1.27.5, and each job passes. If a job installs another version, stop (PLAN Rollout). |
| S5 | `docs.yml` `docs` job | decided | Same as S4. Pin: the same push's Docs run. |
| S6 | A floor job (a CI job on the lowest supported Go) | out of scope | None exists (F5). This record adds none. |
| S7 | CI's govulncheck pin `v1.8.0` | decided | Unchanged: it already lists the advisories under 1.27.4 (F2). Pin: Phase 1's `make vuln` exit 0 under 1.27.5. |
| S8 | golangci-lint `v2.15.0` under 1.27.5 | decided | The PLAN runs `make lint`, host and `GOOS=windows`, before staging; a failure stops the PLAN (0029-MADR's amendment, C17). Not assumed. |
| S9 | The advisories reached | decided | Root: GO-2026-7038, 7049, 7051, 7052 called; 7037, 7039 imported and not called. `authcontract`: 7038 called. After the change `govulncheck ./...` in each module exits 0, "No vulnerabilities found." Pin: `make vuln`. |
| S10 | `golang.org/x/net`, `golang.org/x/crypto` | decided | In neither module's graph (F4): nothing to change. Pin: `go list -m all` in each module shows neither; the PLAN re-runs it. |
| S11 | `golang.org/x/term`, `golang.org/x/sys` | out of scope | No advisory reaches them (F2, F3); a move of a requirement is its own change (0077-MADR D4). `go.sum` does not change. |
| S12 | Current-state documentation: `AGENTS.md:11-13`, `README.md:20` and the second sentence of `README.md:754`, `docs/architecture.md:11`, R54 (`docs/guides/api-standards.md:432-437`) and its index row (`:488`), `docs/guides/migrating-from-mcplib.md:46` | decided | Each states the new floor; R54 names the 2026-12-11 advisories as the patch's reason and, under O1-B, drops "with no `toolchain` line"; its index row's "which CI's `go-version-file` reads" is made exact from F6 (C19). Pin: `git grep -n "1\.27\.4" -- ':!docs/decisions' ':!docs/reports'` lists only history (S13) after the change, seen to list the statements before it. |
| S13 | History: records; `CHANGELOG.md`'s sections at `:955-961` and `:1577-1584`; the titles of 0077's rows in `docs/README.md` | decided | Unchanged: they say what ran then. Pin: the same `git grep` lists exactly these. |
| S14 | Record amendments | decided | 0048-MADR gains A7 (its A6 is the last), 0055-MADR and 0077-MADR each an amendment saying the floor is raised again by this record, each a pointer, earlier text unchanged (0077-MADR D2's practice). Pin: `python3 -B tools/claims.py` on each amended record; `make records-check`. |
| S15 | Test data naming a Go version | decided | `scripts/test_gates.py:207`'s scratch `go 1.27.1` states nothing about this module and stays (0055-MADR D1, 0077-MADR D2). Pin: `git grep -n "1\.27\.1" -- scripts tools` still lists it and `gate-selftest` passes. |
| S16 | Release (O2) | decided | O2-A: no tag now; the floor rides the next release. Owner, 2026-12-11: "Accept all eight (Recommended)", item 2, "no library tags now: go-llmprovider-sdk, go-tui-lib, acp-go-sdk2 and go-mcp-lib floors ride their next releases". Pin: `git tag -l 'v1.35.3'` is empty after the build; `[Unreleased]` carries the Security entry (S17); `python3 -B tools/apidiff.py v1.35.2` prints nothing. |
| S17 | Changelog | decided | An entry under `[Unreleased]`'s `### Security` (C20): the module requires Go 1.27.5 (or, O1-B, builds with it), the advisories by id, that a consumer at a lower `go` line raises its own to take the next release, and that no exported name changes. Released sections are not edited (R53, 0094-MADR). Pin: `make changelog-check`; `python3 -B tools/apidiff.py v1.35.2` prints nothing. |
| S18 | Linux, macOS and Windows | decided | The change is a directive and prose: no Go source changes, so no platform-specific behaviour changes. CI's three-OS matrix is the check (S4); race on Linux only (C8). The local full gate runs on the host `pick-host` prints, through `run-on-host`; **no `-race` on WSL**, one heavy run per host at a time. Pin: the gate's exit status and CI. |
| S19 | The dirty-tree rule | decided | The tree at `1bbd0b8` was clean when this record was written. The build worker checks `git status --porcelain` first; if `docs/README.md` or any file it changes is then modified, it stages only its own hunk through `git update-index --cacheinfo`, shows `git diff --cached -- <path>`, and confirms it holds only its lines. |
| S20 | Local builds ignore the pins | decided | Every dev host persists `GOTOOLCHAIN=go1.27.5` (F9), so no local run can show a `toolchain` or `go` mismatch; the red checks run with the cached go1.27.4 by its path (`GOTOOLCHAIN=local "$(go env GOMODCACHE)/golang.org/toolchain@v0.0.1-go1.27.4.darwin-arm64/bin/go"`, F10), never `GOTOOLCHAIN=go1.27.4`, which fails here for the wrong reason; the proof of CI's Go is the owner's push (S4). Pin: Phase 1 steps 1 and 6. |
| S21 | Consumers' own floors | out of scope | gobble-cli and magic-cli-remote move by their own records; both are at `go 1.27.4` (F8) and raise their line when they take an SDK at 1.27.5. |
| S23 | Which host runs the full gate | decided | `tools/gate.py` runs `-race` in `test-race-cover` without a race word on its command line, so `run-on-host` cannot detect it: it is dispatched as `run-on-host --race -- python3 -B tools/gate.py` (never WSL), or on this macOS machine as `run-heavy -- python3 -B tools/gate.py`. Pin: the PLAN's Hosts rule and Phase 1 step 6. |
| S22 | Rollback | decided | Before any tag: revert the commit; CI's govulncheck then fails again on the next run until another fix lands. After a tag: a published version cannot change; a revert ships as a new release, by a record. Pin: PLAN, Rollout and Rollback. |

### O1. The form of the raise

* **O1-A (chosen by the owner). `go 1.27.5`, no `toolchain` line, in both modules.**
  Cost: every consumer's minimum becomes 1.27.5 from the next release that
  carries it (F7); gobble-cli and magic-cli-remote, at `go 1.27.4`, raise
  their own line when they bump, a one-line change each that `go get` makes
  and `GOTOOLCHAIN=auto` satisfies; anyone built with `GOTOOLCHAIN=local` on
  1.27.4 cannot build the release, which is the intended signal. One line sets
  CI's Go, the minimum and every consumer's; R54 stays as written but for the
  number. Evidence of the pattern: three earlier raises.
* **O1-B. Keep `go 1.27.4` and add `toolchain go1.27.5`** to both files.
  Cost: consumers get nothing, since a dependency's `toolchain` line is ignored
  (F7): a consumer at 1.27.4 builds this module with the vulnerable standard
  library and is told nothing. CI does get 1.27.5, because `setup-go` reads the
  `toolchain` line first (F6), so only this repository's own builds are
  protected. R54's "with no `toolchain` line" and its cited decisions
  change first; two lines carry the Go version thereafter. Gain: consumers'
  minimum stays 1.27.4, which matters to no consumer the owner has (F8).
* **O1-C. Change neither file; pin CI's `setup-go` to `go-version: 1.27.5`.**
  Cost: the repository states Go in two places and they can drift (0029-MADR
  and 0055-MADR rejected this for that reason); `go.mod` and every local run
  would still say 1.27.4; consumers get nothing; R54 and the index row's
  "which CI's `go-version-file` reads" would be wrong and rewritten. Gain: the
  smallest diff, one workflow line in each of two files.

### O2. The release

* **O2-A (chosen by the owner). No tag.** `[Unreleased]` carries the Security entry
  and the raise ships in the next release, as 0077-MADR D3 decided for 1.27.4
  (C18). Cost: until then no tag carries the floor, so a consumer learns of it
  from `[Unreleased]` or from its own govulncheck; the README's first sentence
  names `v1.35.2`, whose floor is 1.27.4, beside a second sentence naming
  1.27.5 (0077-PLAN left the first sentence a release's to change). Evidence:
  the proxy-served `v1.35.2` builds under 1.27.5 as it is, and each consumer's
  safety is its own toolchain's (F8).
* **O2-B. A patch tag, `v1.35.3`,** carrying the raise and nothing else. Cost:
  a release with no code change (R48 holds: no export changes); a changelog
  section, the owner's tag, and CI's `release` job; consumers see a version
  whose only content is a raised minimum. Gain: the floor is in a tag
  immediately, as 0055-MADR's `v1.20.1` was.
* **O2-C. `v1.35.3` and `authcontract/v0.1.1`.** Cost: O2-B's, plus a second
  tag for a nested module whose only change is its `go` line and whose one
  called advisory is in an internal package (F3, C23); the root's `require`
  of `authcontract` is then moved to it in a third change. Gain: consumers
  who import `authcontract` alone see 1.27.5 in its tagged `go.mod`.

## Consequences

For the chosen options (O1-A, O2-A):

* Good, because CI's govulncheck step passes with no exclusion, and CI and the
  dev hosts run the same toolchain again (F9).
* Good, because the four called advisories (F2) are fixed in this repository's
  own builds and tests.
* Good, because the change is directive and prose only: no export, golden or
  test changes.
* Bad, because a consumer at a lower `go` line must raise its own to take the
  next release (F7, F8); the only known consumers already build with 1.27.5.
* Bad, because between this commit and the next tag no release carries the
  floor (O2-A).
* Neutral, because `go.sum` and the requirements do not change (S10, S11).

### Confirmation

* `git grep -n '^go ' -- go.mod authcontract/go.mod` shows `go 1.27.5`
  on both lines; `go mod tidy -diff` and `go -C authcontract mod tidy -diff`
  exit 0 and `go.sum` is unchanged.
* `make vuln` exits 0 with "No vulnerabilities found." for both modules; the
  same command under the cached go1.27.4 (F10) on the tree before the change
  exits non-zero with F2's four advisories (seen to fail first).
* After the change, the cached go1.27.4 run as `GOTOOLCHAIN=local
  "$(go env GOMODCACHE)/golang.org/toolchain@v0.0.1-go1.27.4.darwin-arm64/bin/go"
  build ./...` exits non-zero with "go.mod requires go >= 1.27.5"; the message
  is read, not only the exit status.
* `make lint` for the host and for `GOOS=windows` reports no findings under
  1.27.5.
* `git grep -n "1\.27\.4" -- ':!docs/decisions' ':!docs/reports'` lists only
  S13's history, and the new text names 1.27.5.
* `python3 -B tools/gate.py` passes, through `run-on-host --race` or
  `run-heavy` (S23).
* CI on the owner's push: all three `validate` jobs and Docs pass, and each
  job's setup step log names go1.27.5.
* `python3 -B tools/claims.py` passes on this record and on its PLAN.

## Pros and Cons of the Options

### A. `go 1.27.5`, no `toolchain` line

* Good, because one line sets CI's Go, the module's minimum and its
  consumers' (F6, F7).
* Good, because it is R54's rule and the three earlier raises' option.
* Neutral, because `go.sum` and the requirements do not change.
* Bad, because every consumer must be at 1.27.5 to take the next release.

### B. `go 1.27.4` and `toolchain go1.27.5`

* Good, because consumers' minimum is unchanged, and CI gets 1.27.5 (F6).
* Neutral, because acp-go-sdk2 keeps a lower floor behind a `toolchain` line
  (0077-MADR F8), but this module needs Go 1.27 (0048-MADR A1): both lines
  would name 1.27 patches, and the lower keeps only a patch that lacks the fix.
* Bad, because a dependency's `toolchain` line is ignored by consumers (F7),
  so it protects only this repository's builds and tells consumers nothing.
* Bad, because R54 says "with no `toolchain` line" and its cited decisions
  would change first.

### C. Pin CI's `setup-go` alone

* Good, because the diff is two workflow lines.
* Bad, because the version is then stated twice, and `go.mod` and CI disagree
  as soon as either moves.
* Bad, because consumers get nothing and R54 and its index row are wrong.

## More Information

* The PLAN:
  [0101-PLAN-go-1-27-5-for-the-december-2026-standard-library-advisories.md](0101-PLAN-go-1-27-5-for-the-december-2026-standard-library-advisories.md).
  It is `in-progress` (2026-12-11); the decision has no open row.
* The earlier raises:
  [0077-MADR-go-1-27-4-for-go-2026-6859.md](0077-MADR-go-1-27-4-for-go-2026-6859.md),
  [0055-MADR-go-1-27-3-and-the-v1-20-0-release.md](0055-MADR-go-1-27-3-and-the-v1-20-0-release.md)
  and
  [0029-MADR-go-1-27-2-for-standard-library-fixes.md](0029-MADR-go-1-27-2-for-standard-library-fixes.md).
* R54 and R53:
  [0048-MADR-adopt-go-sdk-best-practices.md](0048-MADR-adopt-go-sdk-best-practices.md)
  (D6, A1, A3; D5).
* The advisory texts were not read: this record quotes govulncheck's titles
  and its "Found in" and "Fixed in" lines (F2), and the coordinator's list of
  advisories for the `x/` modules (F4), which govulncheck did not report here.

### Not verified

* The advisories' own entries in the vulnerability database, so no affected
  range is stated beyond govulncheck's "Found in" and "Fixed in".
* go.dev/doc/toolchain and go.dev/ref/mod were not read here: F7 rests on the
  scratch experiment under Go 1.27.5, on 0029-MADR's statement (C10), and on
  go-tui-lib's `0033-MADR-raise-go-line-to-1-27-5.md` (E2), which quotes
  them; the installed SDK's documentation does not carry the rule.
* golangci-lint `v2.15.0` under Go 1.27.5 (S8): the PLAN measures it.
* Whether any third party consumes the SDK: only gobble-cli and
  magic-cli-remote were read.

### Code claims

<!-- claims: self=1bbd0b8 gobble-cli=8aa992e4 magic-cli-remote=b1815e31 -->

| Id | Claim | Location | Text |
| :--- | :--- | :--- | :--- |
| C1 | The root's Go line | `go.mod:3` | `go 1.27.4` |
| C2 | The nested module's Go line | `authcontract/go.mod:3` | `go 1.27.4` |
| C3 | CI installs the version `go.mod` names | `.github/workflows/ci.yml:44` | `go-version-file: go.mod` |
| C4 | and so does the Docs workflow | `.github/workflows/docs.yml:37` | `go-version-file: go.mod` |
| C5 | CI's govulncheck pin | `.github/workflows/ci.yml:59` | `govulncheck@v1.8.0 ./...` |
| C6 | CI's OS matrix | `.github/workflows/ci.yml:34` | `os: [ubuntu-24.04, macos-15, windows-2025]` |
| C7 | The pinned setup-go | `.github/workflows/ci.yml:42` | `actions/setup-go@b7ad1dad31e06c5925ef5d2fc7ad053ef454303e # v7.0.0` |
| C8 | Race runs on Linux only | `.github/workflows/ci.yml:54` | `go test -race -shuffle=on ./...` |
| C9 | The linter's pin | `.github/workflows/ci.yml:68` | `golangci-lint@v2.15.0` |
| C10 | 0029-MADR on a dependency's `toolchain` line | `docs/decisions/0029-MADR-go-1-27-2-for-standard-library-fixes.md:120` | `in a dependency is ignored by consumers` |
| C11 | gobble-cli's Go line | `gobble-cli:go.mod:3` | `go 1.27.4` |
| C12 | and its requirement of the SDK | `gobble-cli:go.mod:16` | `github.com/maccavelli/go-llmprovider-sdk v1.35.2` |
| C13 | magic-cli-remote's Go line | `magic-cli-remote:go.mod:3` | `go 1.27.4` |
| C14 | and its requirement of the SDK | `magic-cli-remote:go.mod:12` | `github.com/maccavelli/go-llmprovider-sdk v1.35.2` |
| C15 | R54's floor | `docs/guides/api-standards.md:432` | `R54. The Go floor is` |
| C16 | R54's rule for a security patch | `docs/guides/api-standards.md:437` | `The floor is raised with each Go security patch.` |
| C17 | 0029-MADR's linter amendment | `docs/decisions/0029-MADR-go-1-27-2-for-standard-library-fixes.md:153` | `move checks the linter pin too.` |
| C18 | 0077-MADR D3 ships the raise with no tag | `docs/decisions/0077-MADR-go-1-27-4-for-go-2026-6859.md:145` | `No tag for the floor alone.` |
| C19 | R54's index row | `docs/guides/api-standards.md:488` | `which CI's` |
| C20 | The changelog's open section | `CHANGELOG.md:20` | `## [Unreleased]` |
| C21 | A called advisory in production code, `net/http` | `llmprovider/catalog/discovery.go:1661` | `cfg.HTTPClient.Do(req)` |
| C22 | A called advisory in production code, `encoding/json` | `llmprovider/internal/wire/messages/messages.go:316` | `json.NewDecoder(body).Decode(&m)` |
| C23 | authcontract's one called advisory | `authcontract/internal/schemacheck/schemacheck.go:342` | `dec.Decode(&v)` |

## Amendment 2026-12-11: the "no `toolchain` line" pin is narrowed

S1 and S3 pin "no `toolchain` line" as `git grep -n '^toolchain'`. That command
cannot pass: it hits prose at
`docs/decisions/0010-MADR-windows-stdio-oauth-tokenstore-ci.md:181`. The owner,
2026-12-11, on the builder's two departures: "Accept both, record them
(Recommended)". The pin of S1 and S3 is now `git grep -n '^toolchain' -- go.mod
authcontract/go.mod Makefile tools scripts .github`, which finds none. The
earlier text above is unchanged. The PLAN's execution record, deviations D1 and
D2, holds both departures.

## Amendment 2026-12-13: the next release is 0102's `v1.36.0`

S16's "the floor rides the next release" now names it. The owner, 2026-12-13, ruling on go-llmprovider-sdk's 0102-MADR-configurable-local-server-discovery.md DE32: "v1.36.0 carries both, closes 0101 (Recommended)". `v1.36.0` carries 0102's feature and 0101's Go 1.27.5 Security entry, and 0101 closes on that tag. The earlier text above is unchanged. 0102-PLAN-configurable-local-server-discovery.md Phase 3 sets this record's PLAN `complete` after the tag.

## Amendment 2026-12-13: the nested module's tag closes it too

The owner, 2026-12-13, ruling R2 of go-llmprovider-sdk's 0102-MADR-configurable-local-server-discovery.md record pass 2 (its DE33), verbatim: "Also tag authcontract/v0.1.1 (Recommended)", whose text reads "Phase 3 tags authcontract/v0.1.1 alongside v1.36.0 with a changelog line, so both modules publish the 1.27.5 floor and 0101 closes fully." `authcontract/go.mod` has said `go 1.27.5` since this record's build, and its only tag, `authcontract/v0.1.0`, says `go 1.27.4`. This record therefore closes on two tags, `v1.36.0` and `authcontract/v0.1.1`, once the proxy shows `GoVersion` 1.27.5 for each. The amendment above is unchanged but for that second tag.
