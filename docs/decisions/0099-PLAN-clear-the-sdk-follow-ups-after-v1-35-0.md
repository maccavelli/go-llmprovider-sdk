---
status: complete
date: 2026-11-29
associated-madr: "0099-MADR-clear-the-sdk-follow-ups-after-v1-35-0.md"
decision-makers: repository owner
---

<!-- markdownlint-disable MD013 MD024 -->

# Implement: Clear the SDK Follow-ups Left After v1.35.0

Associated MADR: [0099-MADR-clear-the-sdk-follow-ups-after-v1-35-0.md](0099-MADR-clear-the-sdk-follow-ups-after-v1-35-0.md)

*(2026-11-29, first draft, written with the MADR at `c2dfd89`. The phases are:*

* *Phase 0: the records and the owner's prompt.*
* *Phase 1: the four (a) rows, F05, F06, F15 and F16.*
* *Phase 2: the three (b) rows, F11, F14 and F17, once ruled.*
* *Phase 3: a release, if the owner tags one.*

*Nothing after Phase 0 starts until the owner rules on OQ1 to OQ3, the MADR is `accepted`, this PLAN is approved, and the owner says to proceed.)*

*(2026-11-29, record pass 2: the owner ruled option (1) on OQ1 to OQ3, and the MADR is `accepted` (its amendment 1). "Amendment 1" at the end of this PLAN gives the ruled Phase 2, F06's new plant, F16's two new cases, and the clean gobble clone for the release check. Cells it supersedes are annotated where they stand. This PLAN stays `proposed` until the owner approves it.)*

*(2026-11-29, approved. The owner's ruling, relayed by the coordinator from AskUserQuestion, quoted exactly: "Approve the plan and build now (Recommended)". The same prompt ruled F17's item timing, "Accept: only the item report waits (Recommended)", recorded as row F17a in MADR amendment 2. `tools/records.py status` set this PLAN `in-progress`. Build pass 1 covers Phases 1 and 2 and the release checks short of the tag. No tag, no push, nothing staged.)*

*(2026-11-29, Phase 3 ruled. The owner's ruling, relayed by the coordinator from AskUserQuestion, quoted exactly: "v1.35.1 now (Recommended)", whose option text reads "A patch release by the repo's precedent for behaviour-only fixes; closes plan 0099." The version is **v1.35.1**. "Phase 3, release prep for v1.35.1" in the execution record carries the ruling's row and the steps up to the tag.)*

## Goal

After this PLAN:

* every row of the MADR is closed on its evidence, built, or ruled and built;
* each built or corrected row's owning record carries one dated line pointing here;
* the coordinator has, for the fleet list, the rows to strike and why.

## Scope

* **Phase 0:** `docs/decisions/0099-MADR-*`, `docs/decisions/0099-PLAN-*`, and `docs/README.md` (two index rows and the count, through `tools/records.py add`).
* **Phase 1:**
  * F05: `README.md:277` to `:281`, and one dated line in `docs/decisions/0096-PLAN-send-the-stated-output-limit-on-together.md`.
  * F06: one new test file, `llmprovider/providers/output_limit_0099_test.go`.
  * F15: one new test file, `wizard/env_key_notice_order_0099_test.go`.
  * F16: `scripts/check_tables.py` and `scripts/test_gates.py`.
  * One dated line in 0095-PLAN for F15 and F16 (MADR D2).
  * The MADR's evidence index gains F05's README row.
* **Phase 2, as ruled:** only the files the chosen option names in the MADR's question, plus:
  * their tests;
  * `CHANGELOG.md` `[Unreleased]`, for a change a consumer sees;
  * the docs and doc comments the change makes false;
  * one dated line in the owning record (MADR D2).

  A ruling that reaches a file the option does not name is a deviation, put to the owner before it is built.
* **Phase 3:** the owner's release steps, listed in "Rollout and Rollback". No agent tags, pushes or edits a GitHub Release.
* **Not in scope:**
  * any (b) row before its ruling;
  * the (d) rows, which are closed on evidence and need nothing;
  * `<gitrepos>/docs/follow-ups.md`, the coordinator's (MADR D3);
  * gobble-cli;
  * any live provider call.

## Rules for Every Phase

* **Re-ground first.** Each phase starts with `python3 -B tools/claims.py` on the MADR at the phase's base, run with `--rev self=<base>`, and reads each `path:line` its rows cite. A line that moved with its text unchanged is recorded. A line that changed is a stop.
* **Red, then green.** A test of existing behaviour fails at the phase base on its assertion, not on a build error. A guard of behaviour that is already right (F06, F15) takes its red from its plant. A new check (F16) is red at the base by `tools/redgreen.py --expect fail --rev <base>`, or for `scripts/test_gates.py`, by the tree's case run on a clone at the base.
* **Plants.** Each plant is one production change, made on a scratch clone through `tools/plant.py` and caught only by its own row's test. The failing line is quoted. Nothing is planted in the tree.
* **Heavy runs, one at a time per host.** These are `go test ./...`, any `-race` (a single package or a `-run` filter included), `make pre-add-check`, `tools/gate.py` and `make check-test-isolation`. Each goes through `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- <command>` on this Mac, or through `scripts/run-on-host`. `-race` on Linux uses `run-on-host --need linux --race` on the Linux machine, never WSL. A run that `run-on-host` reports as a fallback to this Mac does not count for another host. A miss is recorded here as a breach.
* **Output.** Long output goes to a scratch file under `<scratch>/fu-go-llmprovider-sdk/`, and each exit code is captured before any filter.
* **Staging.** The coordinator stages; the owner commits, tags and pushes. No `git add`, commit, stash, checkout, restore, reset or clean in the tree.
* **Stops.** Each stop comes with evidence and three options, the recommended first, none a workaround. A stop is any of the following:
  * a cited line changed;
  * an existing test, golden or fixture needs a change no row names;
  * an exported-API change is not recorded;
  * a row cannot be met as written;
  * a lint finding can be fixed only by a suppression;
  * the same step fails twice;
  * a phase needs a third build pass.

## Implementation Steps

### Phase 0: the records

1. Write this pair. Index both with `tools/records.py add`. Check them with `tools/claims.py` on the MADR, which must pass 58 of 58 at `c2dfd89`.
2. Run the gates on a copy, never in the tree:
   * `run-heavy -- python3 -B tools/gate.py --markdown --out <scratch>/...`, which clones the working tree itself and runs CI's docs gates (`records-check`, `markdownlint`, `links-check`, `tables-check`, `changelog-check`, `parity-check`, `disclosure-check`, `gate-selftest`), the identifier scan, `recordlint --changed` and the changed records' claims;
   * then `tools/denyscan.py --changed` and `python3 ~/.global-git-hooks/github-disclosure.py redact`, a dry run, both in a scratch clone with the two records copied in. The dry run reads `git ls-files` only and always exits 0. Its verdict is its "would edit N file(s)" count, so the new records are marked intent-to-add (`git add -N`) in the scratch clone first, never in the tree.

   Each gate must also be seen failing on a planted fault in a scratch copy: an index row's status mismatched, a markdownlint fault in `docs/README.md`, a record lint fault, a claims row made false, and a real home path for the identifier scan and the guard.
3. Put OQ1 to OQ3 to the owner in one prompt, each with its three options, recommended first. Record each answer, quoted exactly with its label, as a row outcome in a dated MADR amendment, before any Phase 2 code. Then `tools/records.py status` sets the MADR `accepted` and this PLAN `in-progress`.

### Phase 1: the (a) rows

| Step | Row | Change | Test or check, and its red | Plant (one production change, scratch clone) |
| :--- | :--- | :--- | :--- | :--- |
| 1.1 | F05 | `README.md`'s output-limit sentence names the three measured wires and says OpenCode Go's chat route was not measured, matching `docs/guides/api-standards.md:130` to `:132`. 0096-PLAN gains one dated line: the README half of :301 was not true at `89b6242` and is fixed here | a new claims row in the MADR's index for the README text, pinned at the build commit once it exists, with the marker gaining a revision as 0098-MADR amendment 7 did. `make markdownlint links-check docs-check` | the row's text made false, caught by `tools/claims.py --plants` |
| 1.2 | F06 | `TestOutputLimit_HuggingFaceLiveBeatsDocument_0099`, RP5's case: the document's window 1,000,000 (handed in with `catalog.WithMetadata`); the cached listing's live windows 1,048,576 and 262,144; the request sends `room(262144)` | green at the base, a guard: its red is its plant | ~~`rankDocument` at 6000 in `llmprovider/catalog/limits.go:116`: `sent 384000; want 258047` (seen on a scratch clone, MADR RP5)~~ *(2026-11-29: superseded, the plant is not unique; see amendment 1, B1)* |
| 1.3 | F15 | `TestEnvKeyControlNoticeBeforeQuestion_0099`: the line-feed value; in the fake prompter's `allText`, the control-character notice's index is below the "Use TOGETHER_API_KEY from the environment" question's. The fake is unchanged | green at the base, a guard: its red is its plant | `configure.go`'s notice moved after the `Confirm` call: the new test fails, and `TestEnvKeyControlNotice_0095` stays green (MADR RP4) |
| 1.4 | F16 | `scripts/check_tables.py`: a function blanks Go `//` and `/* */` comments, keeping interpreted, raw and rune literals, before `TEST_VAR` is matched at `:245`. The docstring of `check_test_variables` names 0099-MADR F16. `AGENTS.md`'s sentence on `*_TEST_*` literals already says "string literal", so it stays true | `GateSelfTest.test_tables_check_test_variable_in_comment_only`, red at the base (MADR RP3: exit 0, `0 problem(s)`; want exit 1 and `AGENTS.md: ZZ_TEST_...: named, and no test file holds it`). `test_tables_check_test_variable_raw_literal` and `_unnamed` stay green | the comment blanking bypassed (`TEST_VAR` given the raw text again): the new case fails. *(2026-11-29: amendment 1, B6, adds two cases and a regex plant)* |
| 1.5 | F15, F16 | one dated pointer line in 0095-PLAN | `make records-check`; `tools/recordlint.py --changed` | none applies |

Exit: no blocker; every Phase 1 row tested; every plant caught; the gates below exit 0.

Docs rows to return (`path:line — fixed` or `— open: <reason>`):

* `README.md:277` (F05)
* `docs/decisions/0096-PLAN-send-the-stated-output-limit-on-together.md:301`, by the dated line (F05)
* `scripts/check_tables.py`, the docstring of `check_test_variables` (F16)
* `docs/decisions/0095-PLAN-clear-the-sdk-follow-ups.md`, by the pointer (F15, F16)

Search `README.md`, `AGENTS.md`, `CHANGELOG.md`, `docs/architecture.md`, `docs/guides/` and `tools/README.md`. No **Changed** entry is needed: no row changes what the SDK sends or returns.

### Phase 2: the (b) rows, as ruled

Each option the owner rules builds as follows. An option that leaves the code as it is gets its records and docs, and no red test. *(2026-11-29: ruled option (1) on each row. Amendment 1 gives the build for F14 and F17, which adds B4's guard cases and B2's held-call case. The (2) and (3) rows are not chosen and stay as history.)*

| Row | Option | Change | Test, and its red | Plants | Docs |
| :--- | :--- | :--- | :--- | :--- | :--- |
| F11 | (1) | none | none | none | 0097-MADR: one dated line under IK23 and IK24, citing this ruling |
| F11 | (2) | `internal/wire/responses`' `itemKeys`: a delta or item in either case gets "" | `TestItemKey_AmbiguousNoKey_0099`, one case per form of IK23 and IK24, red at the base (each takes a key today) | each case's empty key restored to today's | `Event.ItemKey`'s doc, `docs/architecture.md`, a **Changed** entry; 0097-MADR D1 amended by a dated line |
| F11 | (3) | a new `WarningItemKeyAmbiguous` constant; detection in `itemKeys` | `TestItemKey_AmbiguousWarned_0099`, red from its plants (the name is new) | the warning not added, per case | the constant's doc, an **Added** entry; `tools/apidiff.py v1.35.0` must list exactly the constant |
| F14 | (1) | `wire.BudgetOverridesOff` applied where `openai`, `chatcompat`, `grok`, `gemini`, `kilo`, `together`, `huggingface` and `ollama` take the option's effort (MADR E45 to E52) | `TestEffortNone_BudgetOverridesOff_OtherWires_0099` (`providers`), one case per provider. Each is red at the base on RP2's "option none" line, and each wants that wire's no-option value from RP2 (`chatcompat` as `huggingface`). A case with no `Reasoning` still inherits none | eight, one per provider, the inherited none restored | `README.md:248` to `:250`, each provider's package doc on reasoning, a **Changed** entry, and a dated line in 0098-MADR |
| F14 | (2) | none | none | none | `README.md:248` to `:250` states the rule; a dated line in 0098-MADR |
| F14 | (3) | `ErrInvalidRequest` before the network on those eight wires | `TestEffortNone_BudgetOnlyRefused_0099`, red at the base (a request is sent today) | eight, one per provider | README, the package docs, a **Changed** entry, and the R52 error lists of the functions that can now return it |
| F17 | (1) | at `message_stop`, held calls and never-stopped blocks yielded together in block order (`messages.go:550`, `:580`, `:632`) | `TestEvents_ItemOrder_0099` (`internal/wire/messages`), RP1's case, red at the base: `events ["text_delta:Hi" "item:FunctionCallItem" "item:MessageItem" "done"]`. `TestEvents_UnstoppedBlock_0095` stays green | the old order restored | `Events`' doc comment, a **Fixed** entry, and a dated line in 0095-MADR |
| F17 | (2) | none | none | none | `Events`' doc and `docs/architecture.md`'s Messages stream paragraph |
| F17 | (3) | as (1), plus each other native stream's order | `TestStream_ItemOrder_0099` per wire, red where a wire breaks it | one per wire that changes | `Stream`'s doc promises the order; a **Changed** entry |

Exit, beyond Phase 1's:

* `tools/apidiff.py v1.35.0` lists exactly the exported changes the rulings name (none, unless OQ1 (3));
* `tools/goldendiff.py --rev <phase base>` finds 0 findings (no option changes a golden; a golden that changes is a stop).

### Phase 3: a release, if the owner tags one

Phases 1 and 2 put no entry in a released section. Only the owner tags. The steps of a release are listed under "Rollout and Rollback".

## Verification

**Phase 0** (this Mac):

* `tools/claims.py` on the MADR;
* `run-heavy -- python3 -B tools/gate.py --markdown`;
* `tools/denyscan.py --changed` and the redact dry run, on a scratch clone;
* each gate seen failing on its plant in a scratch copy.

**Phases 1 and 2:**

* `run-heavy -- make pre-add-check FILES="<changed Go files>"`.
* `run-heavy -- go test -count=1 ./...` on this Mac.
* `run-on-host --need linux --race -- go test -race -shuffle=on -count=1 ./...` on the Linux machine, not a fallback.
* `go vet -tags live_gateways ./...`.
* `make gate-selftest tools-test`, and `run-heavy -- python3 -B tools/gate.py` (the full gate, on its own scratch clone).
* `tools/plant.py` for each plant.
* `tools/redgreen.py --expect fail --rev <base>` for the red tests, and `--expect pass` in the tree.
* `tools/claims.py --changed`, `tools/recordlint.py --changed`, `tools/denyscan.py --changed`, and the redact dry run, read by its count with new files marked intent-to-add, as Phase 0 step 2 says.

**Review.** An independent `code-reviewer` review of Phases 1 and 2 finds no blocker.

## Rollout and Rollback

**The (a) rows.** No (a) row changes what the SDK sends or returns. F05 is a README sentence, and F06, F15 and F16 are tests and a CI gate script. They ship with whatever the owner tags next, and need no release of their own.

**The (b) rows.** A (b) option that changes behaviour (OQ1 (2) or (3), OQ2 (1) or (3), OQ3 (1) or (3)) goes under `[Unreleased]` and ships with the owner's next tag. OQ1 (3) adds an exported name, so that tag is a minor version. The owner names the version.

**The changelog freeze (0094-MADR; the standards guide's R53).**

* `[v1.35.0]` and every earlier section, with its tag's compare link, are frozen. `make changelog-check` compares each with its text at the first tag that carries it, and fails an edit.
* Every entry from this PLAN goes under `[Unreleased]`.
* Nothing here corrects a released section. A correction would need an `ACCEPTED` entry in `scripts/check_changelog.py`, naming the tag, the reviewed commit and its record. That record's PLAN would list `gh release edit` for the tag's Release as an owner step, and the fix commit would land before its entry or with it.
* Before the tag, the date step turns `[Unreleased]` into `## [vX.Y.Z] - <date>` under a new empty `[Unreleased]`, with the compare links `v1.35.0...vX.Y.Z` and `vX.Y.Z...HEAD`. `[v1.35.0]`'s body and link must stay byte-identical to the `v1.35.0` tag's (a scratch check, as 0098-PLAN:304 made).
* `tools/releasewindow.py` runs only if `scripts/check_changelog.py` or its cases change, and no row here changes them.

**GitHub Releases (R53).**

* CI's `release` job makes the new tag's Release, with that tag's changelog section as its notes.
* The release then deletes the Release of the tag that falls to seventh. At the next tag that is `v1.30.0`'s, since v1.29.0's was deleted at v1.35.0 (0098-PLAN:335). The tag and its section stay.
* After the tag:
  * `run-heavy -- python3 -B tools/consumer.py vX.Y.Z --dependent <gitrepos>/gobble-cli`; *(2026-11-29: superseded by amendment 1, B7: the dependent is a clean clone of gobble-cli at its HEAD)*
  * `python3 -B tools/offline.py vX.Y.Z`;
  * a check that the tag's CI run and its Release succeeded.

  Each result is recorded here.

**Before the owner pushes.** The disclosure guard runs over the outgoing commits (`AGENTS.md`'s Identifiers section).

**Rollback.** Revert the phase's commit. The records stay, with a dated line naming the revert.

## Amendment 1 (2026-11-29): the rulings, and the review's fixes

Additions only. The owner's rulings and B1 to B7 are quoted and decided in the MADR's amendment 1. This section gives what changes in the steps.

**Phase 1, F06 (B1).** The plant is the Hugging Face live-window path: in `llmprovider/catalog/limits.go:542`, the listing's extra window is added at `rankRemembered`, not `rankService`. On a scratch clone with the test present, `run-heavy -- go test -count=1 ./...` showed the new test as the only catch: `sent 384000; want 258047`. The only other failure was RP1's reproduction, which is red without the plant. The build runs that plant through `tools/plant.py` over `./...` and requires that only `TestOutputLimit_HuggingFaceLiveBeatsDocument_0099` fails.

**Phase 1, F16 (B6).**

* Two cases are added beside step 1.4's: `test_tables_check_test_variable_after_slashes_in_a_string` and `test_tables_check_test_variable_after_comment_open_in_raw_string`. In each, a fixture test file holds a name after `"http://host"` on one line, or after a raw string holding `/*`. `AGENTS.md` names the name, and the gate must pass with exit 0.
* Second plant: the tokenizer replaced by a regex blanking of `//.*$` (and `/\*.*?\*/`). Both new cases fail on it (seen on fixtures, `strip_cases.py`).
* Docs row: `scripts/check_tables.py`'s docstring, and `AGENTS.md`'s paragraph on `*_TEST_*` literals, say that a name held only in a comment does not count as held, so it need not be named there.

**Phase 2, as ruled.**

| Row | Change | Test, and its red | Plants | Docs |
| :--- | :--- | :--- | :--- | :--- |
| F11 | none | none | none | 0097-MADR: one dated line under IK23 and IK24 citing the ruling |
| F14 | `wire.BudgetOverridesOff` applied in `openai`, `chatcompat`, `grok`, `gemini`, `kilo`, `together`, `huggingface` and `ollama`, where each takes the option's effort (MADR E45 to E52) | `TestEffortNone_BudgetOverridesOff_OtherWires_0099` (`providers`). (a) One case per provider, red at the base on RP2's "option none" line, wanting RP2's "no option" value. (b) No `Reasoning`: still none. (c) B4: a budget-only request under `WithReasoning{Effort: EffortLow}` sends `low` on each, green at the base, a guard. (d) B4: with facts listing efforts (`gpt-5-mini`'s `minimal, low, medium, high`), a budget-only request under the option's none sends what it sends with no option | eight, one per provider, the inherited none restored; and `BudgetOverridesOff` matching any option effort (`effort.go:62` without its `EffortNone` term), caught by (c). Any older test that also catches a plant is listed in the execution record | `README.md:245` to `:250`; the reasoning paragraph of each of the eight package docs; a **Changed** entry under `[Unreleased]`; a dated line in 0098-MADR. gobble-cli: none, it sets no `WithReasoning` and no `Budget` (MADR B4) |
| F17 | At `message_stop`, the items not yet yielded come out in block order. An item that stops after a held (non-whole) call is held behind it until `message_stop`; deltas stream as they arrive (`messages.go:524` to `:529`, `:550`, `:580`, `:617` to `:625`, `:632`) | `TestEvents_ItemOrder_0099` (`internal/wire/messages`): `/text_open_then_call` (RP1) and `/held_call_then_text` (RP6: the call's input `[1]`, then a text block stopped; today `["text_delta:Hi" "item:MessageItem" "item:FunctionCallItem" "done"]`, output `[call, text]`). Both red at the base. `TestEvents_UnstoppedBlock_0095` and the 0088 ST80 and ST103 tests stay green | (a) `callHold.done` before `unstopped` again, caught by `/text_open_then_call`; (b) an item behind a held call yielded at its own stop, caught by `/held_call_then_text` | `Events`' doc comment; `docs/architecture.md`'s Messages stream paragraph; a **Fixed** entry under `[Unreleased]`; a dated line in 0095-MADR (FU01). gobble-cli: none, its loop keeps no order between text and calls (MADR B5) |

**Release (B7).** `tools/consumer.py vX.Y.Z --dependent <scratch>/gobble-cli-clean`, where the dependent is `git clone <gitrepos>/gobble-cli` at its HEAD into scratch. The shared gobble-cli working tree carries other uncommitted work and is never the dependent.

**Versioning.** F14 and F17 change behaviour and add no exported name, and OQ1's (1) adds none. `tools/apidiff.py v1.35.0` must report no exported change, and the owner names the version.

## Execution Record

### 2026-11-29: Phase 0, pass 1

Base `c2dfd89`, clean. `scripts/check_records.py --next` printed `0099`. `tools/records.py add` indexed the pair (`records-check: 0 problem(s)`). Nothing is staged. Scratch: `<scratch>/fu-go-llmprovider-sdk/`. Passes of this phase: 1.

**Re-ground.** Every item's cited line was read at `c2dfd89`. One citation did not re-ground: F17's `messages.go:264` is request assembly at HEAD; the order finding holds at `:550`. Three of the list's premises no longer hold, and the MADR records each:

* F05: the README does not say it, though 0096-PLAN:301 says it does;
* F07: fixed by 0095 FU02;
* F12: named before the tag.

The MADR's reproductions RP1 to RP5 ran on a scratch clone, and their test files stay there.

**Gates** (each exit taken before any filter):

| Gate | Where | Exit |
| :--- | :--- | :--- |
| `tools/claims.py` on the MADR | this Mac, read-only (`git show c2dfd89`) | 0, 58 of 58 |
| `run-heavy -- python3 -B tools/gate.py --markdown` | this Mac, on the tool's own scratch clone of the working tree | 0, "gate: 11 of 11 passed": `parity-check`, `records-check` (209 records, 0 problems), `tables-check`, `changelog-check`, `markdownlint`, `links-check`, `disclosure-check`, `gate-selftest`, `deny-scan` (0 hits in 3 files), `recordlint` (no rule rose), `claims` (58 of 58) |
| the redact dry run | this Mac, a scratch clone with the records copied in and marked intent-to-add | 0, "would edit 0 file(s)" |

**Plants.** Each gate was seen failing on a planted fault in a scratch clone (`gate_plants.py`, `redact_plant.py`, `claims_plants.json`). Each passed first on the clean copy.

| Gate | Plant | Planted result |
| :--- | :--- | :--- |
| `records-check` | the index row of the MADR set to `accepted` | exit 1: `docs/README.md: decisions/0099-MADR-...md indexed as 'accepted'; the file says 'proposed'` |
| `markdownlint` | `#Planted heading with no space` appended to `docs/README.md` | exit 2: `docs/README.md:311:1 error MD018/no-missing-space-atx` |
| `recordlint --changed` | the same line appended to the MADR | exit 1: `...0099-MADR-...md:268 MD018 No space after hash on atx style heading`, "a rule rose" |
| `disclosure-check` | a real home path appended to the MADR | exit 1: `...0099-MADR-...md:268: a macOS or Linux home path` |
| `tools/denyscan.py --changed` | the same | exit 1: `:268: the local account name`, `:268: a machine home path` |
| the redact dry run | the same | exit 0, "would edit 1 file(s)" (clean: 0). A first run without intent-to-add saw 0 files: the guard reads tracked files only, which step 2 now states |
| `tools/claims.py --plants` | E1's text made false; E41 moved to line 99; E38's order reversed | exit 0, "all 3 plant(s) caught" |

**Not done, and why.** Step 3, the owner's prompt on OQ1 to OQ3, is the coordinator's to put. Phases 1 to 3 wait for the rulings and the owner's word.

### 2026-11-29: Phase 0, record pass 2

The missing-cases review returned NOT YET with seven mechanical fixes, B1 to B7. The owner ruled option (1) on OQ1 to OQ3, through AskUserQuestion, relayed by the coordinator. Both are recorded in the MADR's amendment 1 and in this PLAN's amendment 1. `tools/records.py status` set the MADR `accepted`; this PLAN stays `proposed`. Nothing is staged. Passes of this phase: 2.

**New evidence** (scratch clone of `c2dfd89`, never the tree):

* RP6 (`TestRepro_HeldCallThenText_0099`): the order of a held call then a stopped text.
* B1's plant run across the module, through `run-heavy`: only the new test failed with it, apart from RP1, which is red without it.
* B6's fixtures (`strip_cases.py`): the tokenizer holds both new cases, and the regex plant fails both.
* gobble-cli's uses, read at `12240d6` and in its working tree: E62 to E68.

**Gates.**

| Gate | Where | Exit |
| :--- | :--- | :--- |
| `tools/claims.py` on the MADR | this Mac (`self=c2dfd89`, `gobble-cli=12240d6`) | 0, 68 of 68 |
| `run-heavy -- python3 -B tools/gate.py --markdown`, first run | this Mac, its own clone | 1, "10 of 11": `gate-selftest`'s three `ContractCheckTest` cases failed on `could not import internal/coverage/cfile (open <home>/go/pkg/build-cache/c7/...: no such file or directory)`. A shared Go build-cache entry was missing while other sessions' heavy runs used the cache. No Markdown is involved, and the same cases passed in pass 1 on the same scripts |
| the same, run once more | this Mac | 0, "gate: 11 of 11 passed" (`gate-selftest` OK, `claims` 68 of 68, `records-check` 0 problems, `deny-scan` 0 hits) |
| the plants of pass 1, again on a scratch clone with the pass-2 text | this Mac | records-check (index row flipped to `proposed`), markdownlint, recordlint, disclosure-check and denyscan: each passes clean and is caught when planted. The redact dry run reads "would edit 0", then "would edit 1". `claims --plants` (with `--repo gobble-cli=<gitrepos>/gobble-cli`): 3 of 3 caught |

### 2026-11-29: Phases 1 and 2, build pass 1

This entry is approved by the owner's "Approve the plan and build now (Recommended)", and F17a is decided by MADR amendment 2. The base is `c2dfd89`, with the records of Phase 0. Nothing is staged, tagged or pushed. Scratch: `<scratch>/fu-go-llmprovider-sdk/`. Passes of these phases: 1.

**Re-ground.** `tools/claims.py` on the MADR at the base passes 68 of 68 (with `gobble-cli=12240d6`). Every cited line held.

**Rows, tests, red and green.**

| Row | Test | Red at `c2dfd89` | Green in the tree |
| :--- | :--- | :--- | :--- |
| F05 | the README sentence at `README.md:281` to `:283`; its claims row, E69 (`README.md:283`, `OpenCode Go's chat route was not measured), and`) | the README held no such text (MADR F05) | E69 passes, 1 of 1, on a scratch commit of the built README (`f05_claims.py`). Its row joins the MADR's index once the owner's commit gives it a revision, as 0098-MADR amendment 7 did |
| F06 | `TestOutputLimit_HuggingFaceLiveBeatsDocument_0099` | a guard, so its red is its plant | pass |
| F11 | none (records only): 0097-MADR's dated line | | |
| F14 | `TestEffortNone_BudgetOverridesOff_OtherWires_0099`, cases (a) to (d) | `tools/redgreen.py --expect fail --rev c2dfd89`: fail. Eight (a) lines, such as `openai, a budget, no effort, under WithReasoning none: sent map[reasoning:map[effort:none]]; want map[reasoning:map[effort:medium summary:auto]]`, and (d): `openai gpt-5-mini ... sent ... effort:minimal ...; want ... effort:medium ...`. (b) and (c), the guards, passed at the base | pass |
| F15 | `TestEnvKeyControlNoticeBeforeQuestion_0099` | a guard, so its red is its plant | pass; `TestEnvKeyControlNotice_0095` passes |
| F16 | `GateSelfTest.test_tables_check_test_variable_in_comment_only`, `..._after_slashes_in_a_string`, `..._after_comment_open_in_raw_string` | the first, at the base script: `AssertionError: 0 != 1 : tables-check exit 0, want 1`; the other two are guards | 6 of 6 tables cases OK |
| F17, F17a | `TestEvents_ItemOrder_0099/text_open_then_call` and `/held_call_then_text` | `redgreen --expect fail --rev c2dfd89`: fail. `events ["text_delta:Hi" "item:FunctionCallItem" "item:MessageItem" "done"]` and `events ["text_delta:Hi" "item:MessageItem" "item:FunctionCallItem" "done"]` | pass; `TestEvents_UnstoppedBlock_0095` passes |

`tools/redgreen.py --expect pass` in the tree: 9 of 9, the 0095, 0096 and 0098 neighbours included.

**Plants.**

* Go: `tools/plant.py` over `./...`, through `run-heavy`, 13 of 13 caught. Each was caught only by its own row's test, except B4's *(2026-11-29, build pass 2, a correction: pass 1 ran 17 plants in all, 13 Go, 3 Python and F05's claims plant. `plant.py` prints at most 12 failing lines per plant, and only B4's catchers were then listed uncapped, so "only by its own row's test" was shown for B4 alone. Pass 2 lists every Go plant's catchers uncapped; see its entry)*:
  * F06, the live window at `rankRemembered`: `TestOutputLimit_HuggingFaceLiveBeatsDocument_0099`;
  * F17, the sort made a no-op: `TestEvents_ItemOrder_0099`;
  * F17a, the waiting check off: `TestEvents_ItemOrder_0099`;
  * F14, each of the eight providers inheriting none again: `TestEffortNone_BudgetOverridesOff_OtherWires_0099`;
  * B4, `BudgetOverridesOff` matching any option effort: the new test's (c) lines, and also the older `TestGenerate_Reasoning` in `gemini` and `kilo`. An uncapped run (`catchers.py`) listed those three only. Recorded as MADR B4 allows;
  * F15, the notice after the question: `TestEnvKeyControlNoticeBeforeQuestion_0099`.
* Python: `tools/plant.py` with the tables cases, 3 of 3 caught: comment blanking bypassed, caught by `_in_comment_only`; a `//.*$` regex, caught by `_after_slashes_in_a_string`; a `/\*.*?\*/` regex, caught by `_after_comment_open_in_raw_string`.
* F05's README row made false: `FAIL E69 README.md:283`, caught.

**Gates** (each exit taken before any filter):

| Gate | Host | Exit |
| :--- | :--- | :--- |
| `run-heavy -- make pre-add-check FILES="<13 Go files>"` | this Mac | 0, "13 file(s) clean (gofmt, golangci-lint, go vet, go test, govulncheck)" |
| `run-heavy -- go test -count=1 ./...` | this Mac | 0, 46 packages `ok` |
| `run-on-host --need linux --race -- go test -race -shuffle=on -count=1 ./...` | the Linux machine, not WSL, no fallback | 0, 46 `ok`, 0 `DATA RACE` |
| `go vet -tags live_gateways ./...` | this Mac | 0 |
| `run-heavy -- python3 -B tools/gate.py` | this Mac, its own clone | 0, "gate: 30 of 30 passed": the CI set, `gate-selftest`, `tools-test`, `markdownlint`, `links-check`, `records-check`, `disclosure-check`, `changelog-check` |
| `tools/apidiff.py v1.35.0` | this Mac | 0, no change printed: no exported change |
| `tools/goldendiff.py --rev c2dfd89` | this Mac | 0, "changed 0, unchanged 360, new 0"; no `testdata` file changed |
| `tools/claims.py --changed` | this Mac | 0: 0098-MADR 67 of 67, 0099-MADR 68 of 68 |
| `tools/recordlint.py --changed`; `tools/denyscan.py --changed` | this Mac | 0, "7 record(s); no rule rose"; 0, "0 hit(s) in 27 file(s)" |
| the redact dry run over the whole change | a scratch clone, 6 new files intent-to-add | "would edit 0"; with a home path planted, "would edit 1" |
| `run-heavy -- tools/consumer.py --replace` | this Mac | 0, "every step passed" (17 packages linked) |
| the gobble-cli dependent, a clean clone at `12240d6` with the SDK replaced by the working tree (`dependent_replace.py`) | this Mac, `run-heavy` | 0: build; vet for linux, darwin and windows; test. A first run failed only the linux vet, on cgo while cross-compiling; the harness lacked `CGO_ENABLED=0`, which `consumer.py` sets. A second run repeated it, because the fix had not been written. The third run, with the fix, passed |

**Deviation (2026-11-29): the consumer check before a tag.** `tools/consumer.py --dependent` needs a released VERSION. Before the tag, the consumer ran with `--replace` against the working tree, and the dependent ran from a clean clone of gobble-cli, replaced onto the tree. The release-time run, `consumer.py vX.Y.Z --dependent <clean clone>` (amendment 1, B7), stays in Phase 3, after the owner's tag.

**Docs**, each `path:line — fixed`:

* `README.md:245` to `:252` (F14), `:281` to `:283` (F05)
* `CHANGELOG.md:22` to `:46`, `[Unreleased]` only: **Changed** (F14), **Fixed** (F17)
* `docs/architecture.md:769` to `:775` (F17)
* `AGENTS.md:343` to `:347` (F16)
* the package docs of `openai`, `chatcompat`, `grok`, `gemini`, `kilo`, `together`, `huggingface` and `ollama` (F14)
* `messages.go`'s `Events` doc and its hold's comments (F17)
* `scripts/check_tables.py`'s docstring and `check_test_variables` (F16)
* the dated lines in 0095-MADR, 0095-PLAN, 0096-PLAN, 0097-MADR and 0098-MADR

Searched: `README.md`, `AGENTS.md`, `CHANGELOG.md`, `docs/architecture.md`, `docs/guides/`, `tools/README.md`, and the doc comments of every changed package. One docs row is open: the MADR's E69, which needs the owner's commit.

**Follow-up, recorded, not built.** On Messages, blocks that interleave can still come out of order: a `tool_use` started before a text block that stops after it. The hold covers a held call. No measured stream interleaves blocks.

**Breach, recorded.** One shell `for` loop ran in the tree: a read-only `awk` over eight package docs, against the brief's "no shell loops". It changed nothing, and every later read used the native tools.

**Not done.** The release, Phase 3: no tag, no push. E69's pin, after the commit. The independent `code-reviewer` review of the build is the coordinator's to run. This PLAN stays `in-progress`.

### 2026-11-29: Phases 1 and 2, build pass 2

**Deviation (2026-11-29): the code review returned FIX REQUIRED.** It found the code correct, with gaps in the tests and two wording faults. The coordinator directed every fix as mechanical, and MADR amendment 3 records rows F17b, F17c and F17d. Passes of these phases: 2.

* **F17b.** `/held_call_then_text` now asserts that the delta's and the waiting `MessageItem`'s `ItemKey` are both `block:1`. Every case of the test asserts its text block's key.
* **F17c.** A new case, `/held_call_then_whole_call_then_text`: a held `[1]` call, then a whole call, then a text block. All three come out in block order at `message_stop`.
* **F17d.** A new test, `TestEvents_HeldThenError_0099`: after a held call, a stream error leaves the waiting item unyielded. That is the consequence of the F17a ruling the MADR now states.
* **`CHANGELOG.md:41` to `:43`.** In the held case, the old code yielded the later block's item at its own stop and the call last. The entry now says so.
* **`kilo.go:49` to `:52`.** The sentence stands alone. A budget-only request sends `{enabled: true}` on the reasoning route and `medium` on the `reasoning_effort` route.
* **This PLAN's line 288.** A dated correction of its plant count and of what pass 1 showed.
* **The interleaved-blocks follow-up** stays named, in MADR amendment 3.

**Red at `c2dfd89`.** `tools/redgreen.py --expect fail --rev c2dfd89`, 2 of 2, with these lines:

* `/held_call_then_whole_call_then_text`: `events ["item:FunctionCallItem" "text_delta:Hi" "item:MessageItem" "item:FunctionCallItem" "done"] ... the text delta at 1; want it first`;
* `TestEvents_HeldThenError_0099`: `events ["text_delta:Hi" "item:MessageItem"], err ... overloaded_error ...; want only the text delta, then the error`.

Green in the tree.

**Plants.** All 15 Go plants ran through `run-heavy` with `catchers_all.py`, uncapped: one clone and `go test -count=1 ./...` per plant. 15 of 15 were caught.

| Plant | Every failing test |
| :--- | :--- |
| F17b, the waiting item's key dropped | `TestEvents_ItemOrder_0099` |
| F17c, a whole call after a held one yielded at once | `TestEvents_ItemOrder_0099` |
| F17, the sort a no-op | `TestEvents_ItemOrder_0099` |
| F17a, the waiting check off | `TestEvents_ItemOrder_0099`, `TestEvents_HeldThenError_0099` (both F17a's) |
| F06, the live window at `rankRemembered` | `TestOutputLimit_HuggingFaceLiveBeatsDocument_0099` |
| F14, each of the eight providers inheriting none again | `TestEffortNone_BudgetOverridesOff_OtherWires_0099` |
| B4, `BudgetOverridesOff` matching any option effort | that test, plus `TestGenerate_Reasoning` in `gemini` and in `kilo` (MADR B4) |
| F15, the notice after the question | `TestEnvKeyControlNoticeBeforeQuestion_0099` |

The F16 Python plants were caught 3 of 3 again. F05's claims plant is unchanged from pass 1, since the README did not change. In all, 19 plants.

**Gates (pass 2)**, each exit taken before any filter:

| Gate | Host | Exit |
| :--- | :--- | :--- |
| `run-heavy -- go test -count=1 ./...` | this Mac | 0, 46 `ok` |
| `run-on-host --need linux --race -- go test -race -shuffle=on -count=1 ./...` | the Linux machine, not WSL, no fallback | 0, 46 `ok`, 0 `DATA RACE` |
| `run-heavy -- make pre-add-check FILES="<the 2 Go files pass 2 changed>"` | this Mac | 0, "2 file(s) clean" |
| `run-heavy -- python3 -B tools/gate.py` | this Mac, its own clone | 0, "gate: 30 of 30 passed" |
| `make records-check changelog-check links-check disclosure-check docs-check tables-check markdownlint` | this Mac | 0: 209 records, 0 problems; 49 release sections compared, 0 problems; markdownlint "0 issues" |
| `tools/recordlint.py --changed`; `tools/claims.py --changed`; `tools/denyscan.py --changed` | this Mac | 0: no rule rose; 0098-MADR 67 of 67, 0099-MADR 68 of 68; 0 hits in 27 files |

No build-cache miss in this pass. Nothing is staged, tagged or pushed.

### 2026-11-29: pass 3, docs only

**Deviation (2026-11-29), approved by the owner,** relayed by the coordinator and quoted exactly: "Fix them now, then commit (Recommended)". The delta check of pass 2 returned READY with three minor wording faults. Each is fixed here; no code changes. Passes: 3.

* `CHANGELOG.md:43`: "the call last" read too strong. At the base, `done` yielded the held calls before the last call and before the never-stopped blocks' items. It now reads "the call after it, at `message_stop`".
* MADR amendment 3, F17b's plant cell, struck and annotated: the plant is caught by `/held_call_then_text` and by `/held_call_then_whole_call_then_text`.
* `kilo.go:49` to `:53` and `together.go:43` to `:46`: a budget-only request takes `WithReasoning`'s effort when the option sets one other than `EffortNone` (`low`, say). Only with no option, or under `EffortNone`, does it get the no-option behaviour. These are doc comments only, and pass 2's B4 case (c) already pins the behaviour.

**Gates (pass 3).**

| Gate | Exit |
| :--- | :--- |
| `make docs-check changelog-check records-check markdownlint links-check` | 0: 49 sections compared, 0 problems; 209 records; markdownlint "0 issues" |
| `tools/claims.py --changed`; `tools/recordlint.py --changed` | 0: 0098-MADR 67 of 67, 0099-MADR 68 of 68; no rule rose |
| `run-heavy -- tools/gate.py --markdown` | 1, "nothing run". It refuses because the uncommitted tree holds the Go changes of passes 1 and 2, and pass 3's two Go doc comments; such a change needs the full gate |
| `run-heavy -- tools/gate.py`, the full gate, in its place | 0, "gate: 30 of 30 passed" |

### 2026-11-29: the commit, and E69's pin

The owner committed the build as `4b6810b` (`fix(llmprovider): resolve post-v1.35.0 SDK follow-ups`). The CI run on `main` for that commit, 46288079680, completed with conclusion success.

E69 (F05, `README.md:283`) is pinned and indexed. 0099-MADR's marker gains `go-llmprovider-sdk=4b6810b` beside `self=c2dfd89`, as 0098-MADR amendment 7 did for `89b6242`: moving `self` itself to `4b6810b` fails 22 of the older rows, whose code lines the commit moved (checked, then reverted). The new row is `go-llmprovider-sdk:README.md:283`. `tools/claims.py` on the MADR with `--repo gobble-cli=<gitrepos>/go/gobble-cli --repo go-llmprovider-sdk=<this checkout>`: exit 0, 69 of 69 pass, E69 included. The open docs row of the Docs list above is closed.

Not done: Phase 3, the release, which waits for the owner's word. This PLAN stays `in-progress`.

### 2026-11-29: Phase 3, release prep for v1.35.1

Base `b468122`, clean. The owner's ruling, relayed by the coordinator from AskUserQuestion, quoted exactly: "v1.35.1 now (Recommended)" (option text: "A patch release by the repo's precedent for behaviour-only fixes; closes plan 0099."). Docs and records only; no Go file changes. Nothing is staged, tagged or pushed. Scratch: `<scratch>/sdk-v1351/`. Passes of this phase: 1.

| Condition | Outcome | Test |
| :--- | :--- | :--- |
| The next tag, after `4b6810b` (F14 and F17 change behaviour, no exported name; OQ1 (1) adds none) | `v1.35.1`, a patch, by the owner's "v1.35.1 now (Recommended)" | `tools/apidiff.py v1.35.0` prints no change, and `make api-check` reports 0 incompatible changes against `v1.35.0`; `make changelog-check` passes the date step |

**What changed.**

* **The date step (0094-MADR; R53).** `CHANGELOG.md`: `[Unreleased]`'s two entries, **Changed** (F14) and **Fixed** (F17), are now `## [v1.35.1] - 2026-11-29` under an empty `[Unreleased]`. The compare links are `v1.35.0...v1.35.1` and `v1.35.1...HEAD`. A scratch check (`freeze_check.py`) found `[v1.35.0]`'s section (6,008 bytes) and its link byte-identical to the `v1.35.0` tag's, and `[v1.35.1]`'s body byte-identical to `[Unreleased]`'s before the step.
* **The heading's date.** `check_changelog.py` holds a tagged section's date to `git log -1 --format=%cs <tag>`: the committer date of the commit the tag names, in the committer's own offset. The heading reads 2026-11-29, so the owner's commit must carry a 2026-11-29 committer date, and the tag must name that commit. A commit made on another day needs the heading changed to that day before the tag.
* **Version strings.** The module carries none in code: `git grep -F 1.35.0` outside the records and the changelog finds only `README.md:746`, which now reads "The current release is `v1.35.1`", as the v1.35.0 prep did at `89b6242`.
* **The release notes.** No report file, as at v1.35.0. CI's `release` job makes the Release with `scripts/check_changelog.py --section v1.35.1 --repo maccavelli/go-llmprovider-sdk` as its notes. In the tree, before the tag, that command refuses (`v1.35.1's section links docs/decisions/0099-MADR-...md, which v1.35.1 lacks`), because the tag does not exist yet. On a tagged scratch clone it exits 0 with the section, 1,577 bytes, its two 0099-MADR links rewritten to `blob/v1.35.1/` (`notes-v1.35.1.md`).
* **Not needed.** `tools/releasewindow.py`: `scripts/check_changelog.py` and its cases did not change (Rollout and Rollback). `docs/README.md`: no record is added and no status changes.

**The changelog check, planted** (`date_plants.py`; each case a scratch clone with this change committed by `git commit-tree` at the given committer date and tagged `v1.35.1` there):

| Case | Commit date (`%cs`) | Heading | Exit |
| :--- | :--- | :--- | :--- |
| clean | 2026-11-29 | 2026-11-29 | 0: `50 release section(s), 50 compared, ... 0 problem(s)` |
| the commit lands a day late | 2026-11-30 | 2026-11-29 | 1: `line 22: v1.35.1 is dated 2026-11-29; its tag's commit is 2026-11-30` |
| a wrong heading date | 2026-11-29 | 2026-11-28 | 1: `line 22: v1.35.1 is dated 2026-11-28; its tag's commit is 2026-11-29` |

In the tree, before the tag, the section is the one newer than every tag, which the check does not date (0094-MADR RS5, RS33).

**R53: keep six GitHub Releases.** The Releases are v1.35.0 to v1.30.0, six (`gh release list`, read-only). v1.35.1's makes seven, and v1.30.0's falls to seventh. Once v1.35.1's Release is published, the owner runs `gh release delete v1.30.0 --repo maccavelli/go-llmprovider-sdk --yes`, without `--cleanup-tag`, so the tag and its changelog section stay.

**The owner's steps after the commit.**

1. `git log -1 --format=%cs HEAD` prints `2026-11-29`. If not, the heading changes first.
2. `git tag -a v1.35.1 -m v1.35.1 HEAD`, the form of `v1.35.0`'s annotated tag.
3. `git push origin main`, then `git push origin v1.35.1`. The tag's CI run validates on three systems, and its `release` job creates the Release.
4. Once that Release is published, the R53 deletion above.

**The checks after the tag** (the coordinator's; each result is recorded here):

* the tag's CI run: `gh run list --repo maccavelli/go-llmprovider-sdk --branch v1.35.1`, then `gh run view <id>`; validate on ubuntu, windows and macos, and `release`, all succeeded;
* the Release: `gh release view v1.35.1 --repo maccavelli/go-llmprovider-sdk`, its notes the section; `gh release list` shows six, v1.35.1 to v1.31.0; `git ls-remote --tags origin v1.30.0` still lists the tag;
* the module proxy: `go list -m github.com/maccavelli/go-llmprovider-sdk@v1.35.1`, run outside any module, prints the version (the same command for v1.35.0 does today);
* `run-heavy -- python3 -B tools/consumer.py v1.35.1 --dependent <scratch>/gobble-cli-clean`, a fresh `git clone` of `<gitrepos>/go/gobble-cli` at its HEAD (amendment 1, B7);
* `python3 -B tools/offline.py v1.35.1`;
* then `tools/records.py status` sets this PLAN `complete`, every acceptance criterion met.

**Gates** (each exit taken before any filter):

| Gate | Host | Exit |
| :--- | :--- | :--- |
| `tools/apidiff.py v1.35.0` | this Mac | 0, no change printed |
| `make api-check changelog-check` | this Mac | 0: `against v1.35.0, 0 incompatible change(s)`; `50 release section(s), 49 compared, ... 0 problem(s)` |
| `tools/claims.py` on 0099-MADR, `--repo go-llmprovider-sdk=<scratch clone>` `--repo gobble-cli=<scratch clone>` | this Mac | 0, 69 of 69 |
| `make records-check changelog-check links-check markdownlint`; `tools/recordlint.py --changed` | this Mac | 0: 209 records, 0 problems; 50 sections, 0 problems; 1,642 links, 0 problems; 14 files, 0 issues; no rule rose |
| `tools/denyscan.py --changed`; the redact dry run (the three files are tracked, so intent-to-add marks none) | a scratch clone | 0, 0 hits in 3 files; "would edit 0". With a home path planted: exit 1, 2 hits; "would edit 1" |
| The full gate, as a split run: (1) `run-heavy -- python3 -B tools/gate.py`; (2) after `curl -sS -m 20 https://proxy.golang.org/` returned 200 (exit 0), `run-heavy -- make gate-selftest` on a scratch clone with this change | this Mac; (1) its own clone, (2) a scratch clone | (1) 1, "gate: 29 of 30 passed": every other check rc=0. `gate-selftest`'s `test_api_check_incompatible_change` got exit 2, not 1, because `go run golang.org/x/exp/cmd/apidiff@...` could not reach `proxy.golang.org` (`dial tcp ...:443: i/o timeout`). This change touches no Go file and no script. (2) 0, "Ran 106 tests ... OK". The coordinator directed the split run. The full gate did not run again |

### 2026-11-29: Phase 3, the release and the checks after the tag

The owner committed the release prep as `2e1c811` (`chore(release): prepare v1.35.1 release`), with committer date 2026-11-29 (`git log -1 --format=%cs v1.35.1`). The owner then pushed the annotated tag `v1.35.1`, which names `2e1c811`. So the heading `## [v1.35.1] - 2026-11-29` matches its tag's commit date.

| Check | Result |
| :--- | :--- |
| the tag's CI run, 46327815880 | conclusion success, for `v1.35.1` at `2e1c811`: validate passed, and the `release` job published the Release |
| the Release | `gh release view v1.35.1`: not a draft, not a prerelease, published 2026-11-30T00:26:12Z (the 2026-11-29 evening, local) |
| R53, keep six | the owner ran `gh release delete v1.30.0 --repo maccavelli/go-llmprovider-sdk --yes`. `gh release list` shows six, v1.35.1 to v1.31.0, and the `v1.30.0` tag stays on origin |
| the module proxy | `go list -m github.com/maccavelli/go-llmprovider-sdk@v1.35.1`, run outside any module, printed `v1.35.1` |
| `run-heavy -- python3 -B tools/consumer.py v1.35.1 --dependent <scratch>/sdk-v1351/gobble-cli-clean` | exit 0, "consumer: every step passed". The dependent was a fresh clone of gobble-cli at its HEAD (amendment 1, B7). The coordinator ran it |
| `python3 -B tools/offline.py v1.35.1` | this Mac: exit 0, "offline: every step passed". Its plant was caught: `FAIL: the counting transport saw 1 request(s), want 0` |

**Closing.** Every Goal item holds:

* every MADR row is closed, built, or ruled and built;
* each owning record carries its dated line;
* the rows to strike from the fleet list, each with its evidence, go to the coordinator in the hand-backs (MADR D3; the list sits outside git).

Every Verification item has its result: Phases 0 to 2 in the entries above, and the code review's READY in pass 3. Each step of Phase 3 that Rollout and Rollback lists is recorded here. `tools/records.py status` sets this PLAN `complete`.

Still open, recorded and not built: the interleaved-blocks follow-up on Messages (MADR amendment 3).
