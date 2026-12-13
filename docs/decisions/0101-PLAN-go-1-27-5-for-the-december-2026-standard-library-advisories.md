---
status: in-progress
date: 2026-12-11
associated-madr: "0101-MADR-go-1-27-5-for-the-december-2026-standard-library-advisories.md"
decision-makers: repository owner
---

<!-- markdownlint-disable MD013 MD024 -->

# Implement Go 1.27.5 as the Floor

Associated MADR: [0101-MADR-go-1-27-5-for-the-december-2026-standard-library-advisories.md](0101-MADR-go-1-27-5-for-the-december-2026-standard-library-advisories.md)

## Goal

The MADR's decided rows. The owner chose, on 2026-12-11, **O1-A** (`go 1.27.5`,
no `toolchain` line) and **O2-A** (no tag now) with "Accept all eight
(Recommended)", items 3 and 2 (MADR S1, S16). This PLAN is written for those
two choices only. This PLAN has no predecessor: it depends on no other
repository's build.

* Both modules require Go 1.27.5, CI builds with it, and govulncheck passes in
  each module with no exclusion.
* Every current statement of the floor says 1.27.5.
* No exported name, golden or test changes.

The MADR is `accepted`, with no open row. This PLAN is `in-progress`: the owner
approved it on 2026-12-11 ("Approve all, in waves (Recommended)"); see the
execution record.

## Scope

### In scope

Every place the floor is written outside the records, found on 2026-12-11 at
`1bbd0b8` (P1 to P13):

* `go.mod:3` (P1) and `authcontract/go.mod:3` (P2); `go.sum` does not change;
* `AGENTS.md:10-13` (P3, P4);
* `README.md:20` (P5) and the second sentence of `README.md:754` (P6);
* `docs/architecture.md:11` (P7);
* `docs/guides/api-standards.md`: R54, `:432-437` (P8, P9), and its index row,
  `:488` (P10);
* `docs/guides/migrating-from-mcplib.md:46` (P11);
* `CHANGELOG.md`'s `[Unreleased]` (P12): a Security entry;
* a pointer amendment in each of `0048-MADR-adopt-go-sdk-best-practices.md`
  (A7), `0055-MADR-go-1-27-3-and-the-v1-20-0-release.md` and
  `0077-MADR-go-1-27-4-for-go-2026-6859.md` (MADR S14);
* this pair and its two rows in `docs/README.md`.

### Out of scope

* **Any exported name, golden or test** (`tools/apidiff.py v1.35.2` prints
  nothing).
* **A tag** (O2-A, MADR S16): none now; the floor rides the next release.
* **The workflows.** `ci.yml` and `docs.yml` read `go.mod` (MADR F5, F6), so
  neither changes under O1-A.
* **`golang.org/x/term`, `golang.org/x/sys`** (MADR S11) and the absent
  `x/net` and `x/crypto` (S10).
* **Records and history** (MADR S13): `CHANGELOG.md:955-961` and
  `:1577-1584`, the titles of 0077's rows in `docs/README.md`, every record's
  earlier text.
* **`scripts/test_gates.py:207`'s scratch `go 1.27.1`** (MADR S15).
* **gobble-cli and magic-cli-remote** (MADR S21).
* **The owner's Go environment.** The dev hosts already persist
  `GOTOOLCHAIN=go1.27.5` (MADR F9); no command here changes it.

## Rules for every phase

* **Approval.** The owner approves this PLAN, whole or by phase.
* **No new gate, assertion or test.** This PLAN adds none, so it has no plant
  of its own. Two checks are seen to fail first, on purpose: Phase 1 step 1's
  `make vuln` under a 1.27.4 toolchain, and step 5's build under 1.27.4 after
  the change. A new assertion would be a deviation, recorded here first and
  seen to fail with `python3 -B tools/plant.py SPEC.json` on a scratch clone.
* **Hosts (MADR S23).** The full gate, `python3 -B tools/gate.py`, is a heavy
  run whose `test-race-cover` runs `-race` without showing it on the command
  line, so `run-on-host` cannot see the race. Dispatch it as
  `~/.agents/skills/available-dev-hosts/scripts/run-on-host --race --
  python3 -B tools/gate.py` (the host `pick-host` prints; `--race` keeps it
  off WSL), or on this macOS machine as
  `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- python3 -B
  tools/gate.py`. Never a bare `run-on-host` and never WSL. One heavy run per
  host at a time. `make vuln` and `make lint` are light and may run here.
* **The 1.27.4 toolchain** is the cached one (MADR F10): `GOTOOLCHAIN=local
  "$(go env GOMODCACHE)/golang.org/toolchain@v0.0.1-go1.27.4.darwin-arm64/bin/go"`,
  called `GO127_4` below. `GOTOOLCHAIN=go1.27.4` is not used: on this machine
  it fails "not downloaded" because of the `golang.org/dl` wrapper, which is
  the wrong reason.
* **Checks before staging**, each exit status captured before any filter:
  `python3 -B tools/gate.py` (the change holds `go.mod`, so `--markdown`
  refuses it); `python3 -B tools/claims.py` on this pair and on the three
  amended records; `make records-check`; `python3 -B tools/recordlint.py
  --changed`; `python3 -B tools/denyscan.py --changed`; `python3 -B
  tools/linkcheck.py`.
* **Stage, then the owner commits** with `git commit --no-edit`; the
  disclosure guard runs over the outgoing commits; the push is on the owner's
  word.
* **Stop conditions.** A fact of the MADR no longer holds; golangci-lint
  `v2.15.0` fails under 1.27.5; govulncheck reports anything under 1.27.5;
  `go mod edit` changes more than the one line per module, or `go.sum`
  changes; an exported name, golden or test would change; a CI job fails or
  installs a Go other than 1.27.5. On any, stop, record a dated deviation
  here (with an MADR amendment where a decision or fact changes), and wait.

## Implementation Steps

### Phase 0: re-ground, and records

Exit criterion: no blocker; every cited line below found at HEAD, or the
difference recorded.

1. `git status --porcelain` is empty, or each modified file is listed and
   handled by the MADR's S19 (stage only your own hunk through
   `git update-index --cacheinfo`; never touch a file you did not change).
2. Re-run `python3 -B tools/claims.py` on this pair at its `self=` revision,
   and read each P row's line at HEAD (`git show HEAD:<path>`); any
   difference is a deviation.
3. Re-run, from the root and from `authcontract/`, `go list -m all` and `go
   mod why -m golang.org/x/net golang.org/x/crypto`: neither module appears
   (S10). If one does, stop.
4. The MADR's status is `accepted` (S1 and S16 are decided rows, the owner's
   words quoted). If it is not, stop: Phase 1 starts after it.

### Phase 1: the floor (MADR S1 to S3, S7 to S18, S20)

Exit criterion: no blocker; every decided row of the MADR checked by the
command in its "pinning check"; the red checks seen to fail first.

1. **Red first**, on the tree before step 2, each exit status captured: with
   `GO127_4` first on `PATH` (the directory of the cached toolchain's `bin/`)
   and `GOTOOLCHAIN=local` (the dev hosts persist `go1.27.5`, MADR F9),
   `make vuln` fails with GO-2026-7038, 7049, 7051 and 7052 called in the root
   and 7038 in `authcontract` (MADR F2, F3); under 1.27.5, `make vuln` exits 0.
   `git grep -n "1\.27\.4" -- ':!docs/decisions' ':!docs/reports'` lists the
   statements of "In scope" (and, as history, the `CHANGELOG.md` lines of
   S13). The toolchain is on this machine (MADR F10); a run that could not
   find it is reported, not skipped. Outputs are recorded here.
2. **The directive** (O1-A): `go mod edit -go=1.27.5` in the root and
   `go -C authcontract mod edit -go=1.27.5`. Assert that `git diff go.mod
   authcontract/go.mod` is exactly one `go 1.27.4` to `go 1.27.5` line per
   file, that no `toolchain` line exists, and that `go.sum` is unchanged.
3. **The statements**, each old text asserted present once, replaced, the
   diff read back, nothing else on the line: P3, P4 (`AGENTS.md`: "Requires
   Go 1.27.5: Go 1.27 for `encoding/json/v2`, and the `.5` patch for the
   standard library's security fixes, the last of 2026-12-11 (the standards
   guide's R54)."), P5, P6 (second sentence only; its first names the
   current release), P7, P11; R54 (P8, P9) names the advisories of
   2026-12-11 as the `.5` patch's reason and keeps "The floor is raised with
   each Go security patch"; its index row (P10) says "`go.mod`'s `go` line,
   which CI's `go-version-file` reads", exact under O1-A because no
   `toolchain` line exists (`setup-go` reads one first, MADR F6).
4. **The amendments**, dated the day they are written: 0048-MADR "### A7
   (date): the floor is `go 1.27.5`"; 0055-MADR and 0077-MADR each "##
   Amendment (date): the floor is raised again, to `go 1.27.5`", each one
   paragraph pointing to this MADR; earlier text unchanged.
5. **`CHANGELOG.md`**, `[Unreleased]`, `### Security` (P12): the module
   requires Go 1.27.5 for the standard-library advisories GO-2026-7038,
   GO-2026-7049, GO-2026-7051 and GO-2026-7052, which govulncheck reports as
   called through `catalog`, `messages`, the `llmtest` transport wrapper and
   the loopback test guard; a consumer at a lower `go` line raises its own
   to take the release, and `GOTOOLCHAIN=auto`, the default, fetches the
   toolchain; no exported name changes. The MADR is linked. `make
   changelog-check` is run.
6. **The checks**, each exit status captured before any filter:
   * `go mod tidy -diff` and `go -C authcontract mod tidy -diff`: 0;
   * `make vuln`: 0, "No vulnerabilities found." for both modules (S9);
   * `make lint`: 0, host and `GOOS=windows`, "0 issues." each; a failure
     stops the PLAN (S8);
   * `GO127_4 build ./...` (the cached path, `GOTOOLCHAIN=local`): fails with
     "go.mod requires go >= 1.27.5" (S1, S20); the message is read, since the
     `GOTOOLCHAIN=go1.27.4` form fails here for another reason (MADR F10);
   * `git grep -n "1\.27\.4" -- ':!docs/decisions' ':!docs/reports'` lists
     only S13's history, and `git grep -n '^go ' -- go.mod authcontract/go.mod`
     shows 1.27.5 on both lines (S2);
   * `git grep -n '^toolchain'` finds none (S3);
   * `git tag -l 'v1.35.3'` is empty: no tag (S16);
   * `go list -m all` in each module: neither `x/net` nor `x/crypto` (S10);
   * `python3 -B tools/apidiff.py v1.35.2`: no output;
   * `make pre-add-check`, over every tracked Go file, since no Go file
     changed;
   * the full gate, `python3 -B tools/gate.py`, through `run-on-host --race
     --` or `run-heavy --` (Hosts rule; MADR S23), and the record checks of
     "Rules for every phase", each exit 0.
7. **The built-binary check** does not apply: this repository ships no binary
   (`AGENTS.md`). The consumers' `go version -m` check is their own PLANs'.
8. **Stage by path** the files of "In scope", `git status --porcelain` shown,
   `git diff --cached -- docs/README.md` shown to hold only the two rows and
   the count. The owner commits.

### Phase 2: CI on the owner's push, and close

Exit criterion: no blocker; V6 met on the pushed commit.

1. On the owner's push (a push is the owner's word, after the disclosure
   guard), CI's three `validate` jobs and Docs pass, govulncheck included.
   Each job's "Set up Go" step log names go1.27.5; record the run ids. **If a
   job installs another version, or govulncheck fails**, stop: record a
   deviation here and in the MADR (F6 is then wrong), and do not edit the
   workflow to compensate until the owner picks the resolution.
2. There is no tag now (O2-A, MADR S16). After the next release's tag, `go list -m
   -json github.com/maccavelli/go-llmprovider-sdk@<tag>` through the proxy
   gives `"GoVersion": "1.27.5"`; record it, and set this PLAN `complete`
   (`python3 -B tools/records.py status`) then, not before.

## Verification

| # | Criterion | MADR rows | Check |
| :--- | :--- | :--- | :--- |
| V1 | Both modules' `go` lines say 1.27.5 (or O1's other form); tidy; `go.sum` unchanged | S1, S2, S3 | `git diff go.mod authcontract/go.mod go.sum`; both `mod tidy -diff` |
| V2 | govulncheck fails under 1.27.4, passes under 1.27.5, in both modules | S7, S9 | Phase 1 step 1 and step 6, `make vuln` |
| V3 | The linter works on 1.27.5 | S8 | `make lint`, host and Windows |
| V4 | A 1.27.4 toolchain refuses the module (O1-A) | S1, S20 | `GO127_4 build ./...` (cached path, `GOTOOLCHAIN=local`), the message read |
| V5 | No current statement names 1.27.4; history stays | S12, S13 | the `git grep`, seen to list them first |
| V6 | CI installs 1.27.5 and passes on all three OSes | S4, S5, S18 | the owner's push; the run ids |
| V7 | No exported name changes; the gate passes | S15, S17, S18 | `tools/apidiff.py v1.35.2`; `tools/gate.py` |
| V8 | The amended records are consistent | S14 | `tools/claims.py`, `make records-check` |
| V9 | Neither `x/net` nor `x/crypto` is in either graph | S10 | `go list -m all` |
| V10 | The tree was handled by the dirty-tree rule | S19 | `git diff --cached` of each shared file |

Each V maps to decided rows; S6, S11 and S21 are out of scope. S16 is pinned
by step 6's `git tag -l 'v1.35.3'` and V7's `tools/apidiff.py`.

## Rollout and Rollback

* **Rollout.** Two commits on `main`, staged by the agent and committed by
  the owner: Phase 0's records (this pair, which may share Phase 1's commit
  only if the owner says so), then Phase 1. No tag (O2-A, MADR S16): a tag
  of any kind is a deviation, recorded here first.
* **If CI picks a different Go** (Phase 2 step 1): stop, record the log line
  that names the version, and put the resolution to the owner with its cost.
  The MADR's rejected options O1-B and O1-C are not applied unasked.
* **Rollback before a tag:** revert Phase 1's commit. CI's govulncheck step
  then fails again on the next run, until another fix lands.
* **Rollback after a tag:** a published version cannot change; a revert ships
  as a new release, by a record.

## Code claims

Each place the floor is written, and the lines left as they are, checked by
`tools/claims.py`.

<!-- claims: self=1bbd0b8 -->

| Id | Claim | Location | Text |
| :--- | :--- | :--- | :--- |
| P1 | The root's Go line | `go.mod:3` | `go 1.27.4` |
| P2 | The nested module's Go line | `authcontract/go.mod:3` | `go 1.27.4` |
| P3 | AGENTS.md's requirement | `AGENTS.md:11` | `1.27.4: Go 1.27 for` |
| P4 | and the advisory it names | `AGENTS.md:12` | `standard library's security fixes, the last GO-2026-6859` |
| P5 | The README's requirement | `README.md:20` | `It requires Go 1.27.4.` |
| P6 | The README's Status | `README.md:754` | `The module requires Go 1.27.4.` |
| P7 | The architecture's requirement | `docs/architecture.md:11` | `1.27.4` |
| P8 | R54's floor | `docs/guides/api-standards.md:432` | `R54. The Go floor is` |
| P9 | R54's patch and its advisory | `docs/guides/api-standards.md:435` | `from Go 1.27.0. The patch,` |
| P10 | R54's row in the index | `docs/guides/api-standards.md:488` | `which CI's` |
| P11 | The migration guide's requirement | `docs/guides/migrating-from-mcplib.md:46` | `The module requires Go 1.27.4` |
| P12 | The changelog's open section | `CHANGELOG.md:20` | `## [Unreleased]` |
| P13 | A gate test's scratch module, left | `scripts/test_gates.py:207` | `go 1.27.1` |
| P14 | 0048-MADR's last amendment | `docs/decisions/0048-MADR-adopt-go-sdk-best-practices.md:493` | `### A6 (2026-11-11): the floor is` |
| P15 | History left: the 1.27.4 changelog entry | `CHANGELOG.md:955` | `The module requires Go 1.27.4` |

## Execution record

The owner approved this PLAN on 2026-12-11 ("Approve all, in waves"). `python3
-B tools/records.py status RECORD accepted` and `... in-progress --date
2026-12-11` set the MADR and this PLAN, with their rows in `docs/README.md`
(`records-check: 0 problem(s)`). Nothing is committed; the owner commits.

### Phase 0 (2026-12-11)

Run on `main` at `b97917b`, tree clean (`git status --porcelain` empty).

* `python3 -B tools/claims.py` on this PLAN: "15 of 15 pass"; on the MADR:
  "23 of 23 pass".
* `go list -m all` in the root: the root, `authcontract v0.1.0`,
  `golang.org/x/sys v0.47.0`, `golang.org/x/term v0.43.0`; in `authcontract`:
  itself only. `go mod why -m golang.org/x/net golang.org/x/crypto`, both
  modules: "main module does not need module" for each (S10).
* Consumer fact for the delta review: mcp-server-magictools also requires this
  module (its `go.mod:18`, `v1.35.0`), besides gobble-cli and magic-cli-remote
  (MADR F8). It is not a new row; its own PLAN moves its line.

### Phase 1 (2026-12-11)

Run at `b97917b`, `go version` "go1.27.5 darwin/arm64" (`GOTOOLCHAIN=go1.27.5`).

* Step 1, red first, before step 2, with the cached go1.27.4 first on `PATH`
  and `GOTOOLCHAIN=local` (`go version` "go1.27.4 darwin/arm64"):
  * `make vuln`: exit 2, govulncheck's "exit status 3"; "Vulnerability #1:
    GO-2026-7052", "#2: GO-2026-7051", "#3: GO-2026-7049", "#4:
    GO-2026-7038", each "Found in" `@go1.27.4` (`net/http/internal/http2`,
    `net/http` twice, `encoding/json`). The root fails first, so the
    `authcontract` run was made alone: exit 1, "Vulnerability #1:
    GO-2026-7038", "exit status 3".
  * `git grep -n "1\.27\.4" -- ':!docs/decisions' ':!docs/reports'`: 13
    12 lines (`w2-llm-grep-before.log`), the statements of
    "In scope" and S13's history (`CHANGELOG.md` two lines, `docs/README.md`
    two rows).
* Step 2: `go mod edit -go=1.27.5` and `go -C authcontract mod edit
  -go=1.27.5`. `git diff` is one line per file, "-go 1.27.4", "+go 1.27.5";
  `git diff --stat go.sum` is empty; no `toolchain` line in either `go.mod`
  (nor in `Makefile`, `tools`, `scripts`, `.github`).
* Step 3: P3 to P7, P8, P9, P11 replaced by `Edit` (each old text unique).
  R54 names the 2026-12-11 advisories as the `.5` patch's reason, cites
  0101, and keeps "The floor is raised with each Go security patch." The
  index row (P10) was already exact under O1-A and is unchanged. The migration
  guide's parenthetical now cites 0101-MADR in place of 0077-MADR.
* Step 4: 0048-MADR A7, and a dated amendment in 0055-MADR and 0077-MADR
  (appended after its Code claims), each one paragraph pointing to the 0101
  MADR; earlier text unchanged.
* Step 5: `CHANGELOG.md` `[Unreleased]` gains `### Security` with the entry;
  `make changelog-check`: exit 0, "51 release section(s), 51 compared, 0
  problem(s)".
* Step 6, checks:
  * `go mod tidy -diff`, root and `authcontract`: exit 0 each.
  * `make vuln` (go1.27.5): exit 0, "No vulnerabilities found." for both
    modules.
  * `make lint`: exit 0, "0 issues." for the host, `GOOS=windows`, and both
    for `authcontract`.
  * The cached go1.27.4, `GOTOOLCHAIN=local ... build ./...`: "go: go.mod
    requires go >= 1.27.5 (running go 1.27.4; GOTOOLCHAIN=local)" (V4).
  * `git grep -n "1\.27\.4" -- ':!docs/decisions' ':!docs/reports'` after:
    `CHANGELOG.md:966`, `:972`, `docs/README.md:173`, `:174` only (S13).
  * `git grep -n '^go '` shows 1.27.5 on both `go.mod` lines;
    `git tag -l v1.35.3` is empty (S16); neither `x/net` nor `x/crypto` in
    either `go list -m all` (S10).
  * `python3 -B tools/apidiff.py v1.35.2`: exit 0, no output.
  * `make pre-add-check` through `run-heavy` (`w2-llm-preadd.log`): exit 0,
    "1186 file(s) clean", "nested module(s) clean: authcontract".
  * `git grep 1\.27\.1 -- scripts tools` (S15, run 2026-12-11 in the fix
    pass): one line, `scripts/test_gates.py:207`, the scratch module's
    `go 1.27.1`, left as P13 and S15 say.
  * Full gate, `run-on-host --need linux --race -- python3 -B tools/gate.py`,
    on the Linux machine: exit 0, remote status 0, elapsed 1656 s; every
    stage line "rc=0".
  * Record checks: `make records-check` ("213 records, 0 problem(s)"),
    `make markdownlint` (0 issues), `tools/recordlint.py --changed`,
    `tools/denyscan.py --changed` ("0 hit(s) in 14 file(s)"),
    `make links-check` ("0 problem(s)") and `scripts/check_changelog.py`,
    each exit 0; `tools/claims.py` on this pair and the three amended
    records: all rows pass.
* Step 7: not applicable (no binary).
* No new gate, assertion or test was added, so there is no plant of its own;
  the two red checks above (`make vuln` under 1.27.4, `build` under 1.27.4
  after the change) were seen to fail.

### Deviations

* **D1 (2026-12-11): the "no `toolchain` line" check is narrowed.** MADR S1
  and S3 and step 6 pin it as `git grep -n '^toolchain'`, which cannot pass:
  it hits prose at
  `docs/decisions/0010-MADR-windows-stdio-oauth-tokenstore-ci.md:181`
  ("toolchain to 1.26.6 ..."). The builder narrowed it to `go.mod`,
  `authcontract/go.mod`, `Makefile`, `tools`, `scripts` and `.github`
  (`git grep -n '^toolchain' -- go.mod authcontract/go.mod Makefile tools
  scripts .github`: no match). The owner, 2026-12-11, on the builder's two
  departures: "Accept both, record them (Recommended)". MADR S1 and S3 are
  amended by the dated amendment in the MADR.
* **D2 (2026-12-11): two edits not in step 3.** The migration guide's
  "(0077-MADR)" became "(0101-MADR)", and "; 0101" was added to R54's
  citations (`docs/guides/api-standards.md:438`); step 3 specified neither.
  Commit `ef432b7` (the 1.27.4 raise) is the precedent: it updated R54's
  citations and its index row together. The index row's "From" column took
  `, 0101-MADR` for the same reason. The owner's ruling is the one quoted in
  D1: "Accept both, record them (Recommended)".

### Phase 2

Waits on the owner's commit and push (CI run ids), and on the next release's
tag (O2-A). This PLAN stays `in-progress`.

Step 1, 2026-12-11. The owner committed the build as `be11608` and pushed it.
CI run 48911192270 on `be11608` ended `success`: `validate (ubuntu-24.04)`,
`validate (windows-2025)` and `validate (macos-15)` passed, and each job's
setup step printed "Successfully set up Go version 1.27.5"; govulncheck in
the Ubuntu job printed "No vulnerabilities found." for both modules; the
`release` job was skipped (no tag). The Docs run 48911192280 on the same
commit ended `success`. The previous CI run on `1bbd0b8` had ended
`startup_failure`; this one started normally. Step 1 is met. Step 2 waits on
the next release's tag.

### Amendment 2026-12-13: the tag that closes this PLAN

Phase 2, step 2 waits on "the next release's tag". That release is `v1.36.0`, which also carries 0102-MADR-configurable-local-server-discovery.md's feature: the owner's ruling of 2026-12-13 (that record's DE32), "v1.36.0 carries both, closes 0101 (Recommended)". `v1.36.0` carries 0102's feature and 0101's Go 1.27.5 Security entry, and 0101 closes on that tag. This PLAN stays `in-progress` until that tag; 0102-PLAN-configurable-local-server-discovery.md Phase 3 sets it `complete` after the proxy shows `GoVersion` 1.27.5 at `v1.36.0`.

### Amendment 2026-12-13: the nested module's tag too

The owner, 2026-12-13, ruling R2 of 0102-MADR-configurable-local-server-discovery.md record pass 2 (its DE33), verbatim: "Also tag authcontract/v0.1.1 (Recommended)". 0102-PLAN-configurable-local-server-discovery.md Phase 3 tags `authcontract/v0.1.1` alongside `v1.36.0`, with an `authcontract/CHANGELOG.md` line, since `authcontract/go.mod` says `go 1.27.5` and its only tag, `authcontract/v0.1.0`, says `go 1.27.4`. This PLAN stays `in-progress` until both tags exist and the proxy shows `GoVersion` 1.27.5 for each; that Phase 3 then sets it `complete`. The amendment above is unchanged but for that second tag.
