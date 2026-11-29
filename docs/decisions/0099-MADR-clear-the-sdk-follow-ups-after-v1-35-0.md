---
status: accepted
date: 2026-11-29
decision-makers: repository owner
consulted: "the owner's instruction of 2026-11-29, relayed by the coordinator and quoted below; the fleet follow-up list (<gitrepos>/docs/follow-ups.md, outside any repository), its go-llmprovider-sdk section, read in full; this repository at c2dfd89 (v1.35.0 plus the records commit), read only, and a scratch clone of it at the same commit for the reproductions below"
informed: "the records each item comes from (0091, 0092, 0095 to 0098); gobble-cli, whose consumer of the SDK sees any OQ1 to OQ3 option that changes behaviour"
---

<!-- markdownlint-disable MD013 MD024 -->

# Clear the SDK Follow-ups Left After v1.35.0: Close What Landed, Build the Mechanical Ones, Put Three Behaviour Questions to the Owner

Associated PLAN: [0099-PLAN-clear-the-sdk-follow-ups-after-v1-35-0.md](0099-PLAN-clear-the-sdk-follow-ups-after-v1-35-0.md)

*(2026-11-29, first draft. The tree is clean at `c2dfd89` on `main`; `v1.35.0` is tagged on `89b6242`, and `c2dfd89` adds only records to it (`git diff --stat v1.35.0 HEAD`: six files under `docs/`). `python3 -B scripts/check_records.py --next` printed `0099`. Three rows are open, F11, F14 and F17, waiting for the owner's rulings on OQ1 to OQ3.)*

*(2026-11-29, amendment 1, at the end of this record: the owner ruled OQ1 to OQ3, so F11, F14 and F17 are decided. The missing-cases review's fixes B1 to B7 are recorded there too. F06's plant is replaced, F16 gains two cases, F17 is scoped to `message_stop` with a held-call case, and gobble-cli's use is recorded for F11, F14 and F17. Every row is decided, so the record is `accepted`. The text above is unchanged except the claims marker, which gains gobble-cli's revision.)*

## Context and Problem Statement

The owner's instruction, quoted exactly: **"Do them all now, one record per repo"**. The option the owner picked read: "Clear the whole list in this program, including the leak fix and SDK questions." This record is the go-llmprovider-sdk part: every item under the `go-llmprovider-sdk` heading of the fleet follow-up list, `<gitrepos>/docs/follow-ups.md`, which is kept outside any repository.

The list has thirteen bullets. Some name more than one finding, so this record splits them into eighteen rows. Several were marked "v1.35.0 prep", and some of the list's premises predate v1.35.0's release prep and an earlier record's rulings. So each row was re-grounded at HEAD before it was sorted.

### How each item was re-grounded

* Each cited `path:line` was read at `c2dfd89`, and the same file was read at `v1.35.0` where the item says "v1.35.0 prep". `CHANGELOG.md`'s `[v1.35.0]` section and the release-prep entries were read for each item: 0095-PLAN:201 to :206, 0098-PLAN:293 to :331, 0096-PLAN:301, and 0097-MADR:95.
* A claim that an item had landed was checked in the file itself, not only in the record that says so. One such claim is false: F05 below.
* Where the item is a behaviour question, today's behaviour was reproduced on a scratch clone of `c2dfd89`. Those test files sit in the scratch directory and never in the tree.

### Kinds

* **(a)** docs, test, script or record only, with no change to what the SDK sends or returns. This record decides it, because it has one right answer, and the PLAN builds it.
* **(b)** a change to production behaviour. Its reproduction, its evidence and three options are given, and the row is built only as the owner rules.
* **(d)** already done, or already ruled. The evidence is given; nothing is built.

No row needs a live measurement.

### Reproductions (2026-11-29, scratch clone of `c2dfd89`, never the tree)

| Id | What | Result |
| :--- | :--- | :--- |
| RP1 | `TestRepro_ItemOrder_0099` (`internal/wire/messages`): a text block the stream never stopped, then a `tool_use` block started and stopped, on `tool_use` | exit 1: `repro_order_0099_test.go:33: text left open, then a call stopped: events ["text_delta:Hi" "item:FunctionCallItem" "item:MessageItem" "done"]; ... want EventDone's output in order, [{Role:assistant Text:Hi} {CallID:toolu_1 ...}]` |
| RP2 | `TestRepro_EN5OtherWires_0099` (`providers`), with no facts: a request with `Budget` 2000 and no `Effort`, first with no `WithReasoning`, then under `WithReasoning{EffortNone}` | exit 0, logged per wire: `openai` sends `effort:medium summary:auto` with no option and `effort:none` under it; `grok` sends `effort:high`, then nothing; `gemini` sends no level, then `thinking_level:none`; `kilo` (`reasoning` route) and `together` send `reasoning:{enabled:true}`, then nothing; `huggingface` and `ollama` send `reasoning_effort:medium`, then `none` |
| RP3 | `repro_tables.py`: a test file holding `ZZ_TEST_COMMENT_ONLY` only inside a `//` comment, in backquotes, and an `AGENTS.md` line naming it | `scripts/check_tables.py` exit 0, `0 problem(s)`; the row wants exit 1, `named, and no test file holds it` |
| RP4 | `repro_notice_order.py`: `wizard/configure.go`'s control-character notice moved after the `Confirm` call | `TestEnvKeyControlNotice_0095` exit 0 (`ok .../wizard`): the existing test does not hold the order |
| RP5 | `TestRepro_HuggingFaceLiveBeatsDocument_0099` (`providers`): a document stating a window of 1,000,000, the cached listing's live windows 1,048,576 and 262,144 | exit 0 at the base, a guard. With `rankDocument` planted at 6000, above `rankService`: exit 1, `repro_hf_live_0099_test.go:34: document window 1,000,000, live windows 1,048,576 and 262,144: sent 384000; want 258047`. `TestOutputLimit_HuggingFaceWindow_0096` hands in no document window, so it cannot see this plant |

A read-only scan (`comment_held.py`) found that of the 944 `*_test.go` files `check_tables.py` reads, six `*_TEST_*` names are held. All six are still held with Go comments stripped, and no file holds a name only in a comment. So the F16 fix changes no result in the tree today.

## Decision Drivers

* **Nothing recorded is lost.** Each item is a row here with its source and its evidence at HEAD. A row already closed elsewhere says where.
* **Re-ground, do not trust the list.** A premise in the list or the brief is checked against the file. One that does not hold is recorded as such (F05, F07, F08).
* **Measured, not assumed** (0091-MADR's driver): a behaviour no measured service shows is not built on without the owner's word.
* **Red first.** A (b) option that changes behaviour starts from its reproduction, already red. A guard of behaviour that is already right takes its red from its plant.
* **Released text is frozen** (0094-MADR). Nothing here edits `[v1.35.0]` or an earlier section; a new entry goes under `[Unreleased]`.

## Considered Options

* A. One record that sorts every item into (a), (b) or (d), builds the (a) rows, and puts the (b) rows to the owner
* B. Amend each item's owning record (0091, 0092, 0095 to 0098) in place
* C. Leave the list as it is, and strike the landed items in the list alone

## Decision Outcome

Chosen option: "A", because the owner asked for one record per repository, and one table lets the owner rule on the three (b) rows in one prompt. Option B spreads the work over six records and six PLANs, five of them already `complete`. Option C leaves the four (a) rows unbuilt, and leaves a false claim in 0096-PLAN:301 standing.

### D1. The rows

The state table holds one row per item. Each row gives its condition (the item, its source and what holds at HEAD), its status, its outcome, the test that pins it and its plant.

* A (d) row is decided: closed, with evidence of what landed and where, or with the ruling already given.
* An (a) row is decided by this record, with its test and its plant.
* A (b) row stays open until the owner picks one of its three options. That option then becomes its outcome, with its reproduction as its red test.

### D2. Owning records

This record does not edit the records the items come from, except for one dated line where a row is built or corrected. The PLAN adds that line, as the records rule allows (additions only):

* 0096-PLAN gets one line for F05 and F06.
* 0095-PLAN gets one line for F15 and F16.
* 0098-MADR gets one line for F14, once it is ruled.
* 0097-MADR gets one line for F11, once it is ruled.
* 0095-MADR, whose FU01 built the never-stopped block's yield, gets one line for F17, once it is ruled.

A (d) row whose closure its own record already holds gets no line.

### D3. The fleet list

`<gitrepos>/docs/follow-ups.md` is the coordinator's, outside git. This record does not edit it. The hand-back names each row to strike, with its evidence.

### Consequences

* Good, because eleven of the eighteen rows close on evidence, with no work: v1.35.0's prep and record 0095's rulings had already done them.
* Good, because the three (b) rows reach the owner with their reproductions, and with what each option does to the wire and to the golden files.
* Bad, because the record stays `proposed` until OQ1 to OQ3 are ruled.
* Neutral, because no (a) row changes an exported name or a golden file.

### Confirmation

* `python3 -B tools/claims.py` on this record passes, and planted false rows are caught (`tools/claims.py --plants`).
* Each (a) row's test is red at the phase base, or red from its plant on a scratch clone through `tools/plant.py`, and green after.
* Each (b) row the owner rules to build is red at the phase base through its reproduction, green after, with its plants caught.
* `tools/apidiff.py v1.35.0` lists exactly the exported changes the rulings name. That is none, unless OQ1 (3) is chosen.
* `tools/goldendiff.py --rev <phase base>` finds 0 findings: no option here changes a golden file.

## State Table

| Row | Condition: the item, its source, and what holds at `c2dfd89` | Kind, status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| F01 | v1.35.0 prep: `api_error.go`'s quota comment should say the limit bounds the kept list. It does, at `llmprovider/api_error.go:128` to `:133` (E1) | (d) decided: closed | Landed in `89b6242`, the v1.35.0 prep commit (0095-PLAN:205) | E1, by `tools/claims.py` | a claims plant of E1 (PLAN Phase 0) |
| F02 | v1.35.0 prep: the CHANGELOG's FU13 entry should say `APIError.Limit.PerDay` is now true on every service. It does, at `CHANGELOG.md:110` to `:112`, inside `[v1.35.0]` (E2) | (d) decided: closed | Landed in `89b6242`; the section is now frozen (0094-MADR) | E2; `TestPerDayQuota_PastTheCap_0095` holds the behaviour | 0095-PLAN:117's plant (the read capped again) |
| F03 | v1.35.0 prep: `tools/claims.py:312`'s `--rev` branch was untested. `not revs` is at `:312` (E3), and `test_changed_record_with_no_marker_is_checked_under_rev` is at `tools/test_tools.py:1264` (E4) | (d) decided: closed | Landed in `89b6242` (0095-PLAN:206) | `TestClaims.test_changed_record_with_no_marker_is_checked_under_rev` (`tools/test_tools.py`) | `not revs and` dropped from `:312`, caught (0095-PLAN:206) |
| F04 | v1.35.0 prep: `docs/guides/api-standards.md` should say OpenCode Go's chat route was not measured. It does, at `:131` and `:132` (E5) | (d) decided: closed | Landed in `89b6242` (0098-PLAN:302) | E5 | a claims plant of E5 |
| F05 | v1.35.0 prep: the README's output-limit sentence should say the same. **It does not.** `README.md:277` names "OpenCode's chat route" with no measurement (E6), and the README holds no "measur" at all. Yet 0096-PLAN:301 says "README and api-standards say Go's chat route is not measured" (E7): a false claim in a `complete` record | (a) decided | The README sentence at `:277` to `:281` gains what `api-standards.md:130` to `:132` say: the three measured wires (Together, Hugging Face, OpenCode Zen's chat route), and that OpenCode Go's chat route was not measured (0096-MADR OC6). 0096-PLAN gains a dated line correcting :301's README half and pointing here | a claims row on the new README text, added to this record's index at the build | that row planted false, caught by `tools/claims.py --plants` |
| F06 | Optional 0096 test: no test shows the live window beating a larger document window. `TestOutputLimit_HuggingFaceWindow_0096` hands in no document window (`output_limit_0096_test.go:234`, `docLayer(..., 384000, 0)`, E8). The ranks are service 5000 and document 3000 (`llmprovider/catalog/limits.go:114`, `:116`, E9, E10) | (a) decided | Built: one guard test, as RP5. The document's window is 1,000,000; the live windows are 1,048,576 and 262,144; the request sends `room(262144)` | `TestOutputLimit_HuggingFaceLiveBeatsDocument_0099` (`llmprovider/providers`): green at the base, a guard of what 0096 HF4 decided | `rankDocument` at 6000, above `rankService`: `sent 384000; want 258047` (RP5) |
| F07 | 0092: when the server's last call is dropped as incomplete, `lastIndex` falls back to the response's own last item. **No longer true.** `responses.go:1457` to `:1459` (E11) returns -1 for a last call the response does not hold | (d) decided: closed | Built as 0095-MADR FU02, on the owner's "Cut nothing else (Recommended)" (0095-MADR:198), in `08d3b77`, shipped in v1.35.0 | `TestTerminalFill_LastCallDropped_0095` (`last_call_dropped_0095_test.go:14`, E12) | the fallback restored, caught (0095-PLAN:108) |
| F08 | 0091: an item streamed with both summary and raw reasoning deltas keeps only the summary in the final item. **Still true, and already ruled.** `responses.go:619` and `:620` read `reasoning_text` only when the summary holds none (E13, E14) | (d) decided: closed | Ruled as 0095-MADR FU03: OQ3's option (1), "Leave it, recorded" (E16), under the owner's "Accept all recommended (Recommended)" (E15); 0091-MADR:1392 carries the pointer. For a reopening: option (2) of 0095's OQ3, "Keep both", changes no request (`:620`: the text is never sent back), so the wire is unchanged. Only `Response.Output`'s `ReasoningItem.Text`, for a server that sends both, would change. No golden changes either, because every recorded Responses reply carries a summary alone (`wirecase.go:117`, E58) | none: a stated limit | none |
| F09 | `terminal_0092_test.go`: guard and message | (d) decided: closed | Fixed in v1.34.0 (`8f88c9b`), recorded as 0095-MADR FU25 (E17). The message is at `:511` (E18) | the message check at `terminal_0092_test.go:511`, E18 | 0095-MADR FU25's three plants |
| F10 | 0095 FU21 (ii) part (2): a provider-build failure's text is not kept by the error recorder | (d) decided: closed | Ruled: "Leave it, recorded (Recommended)" (0095-MADR:281, E19), a stated limit of the 0084 recorder | none: a stated limit | none |
| F11 | 0097 IK23 and IK24: stated exceptions to the `ItemKey` promise, out of scope (0097-MADR:238, :239, E20, E21), named in `Event.ItemKey`'s doc (`llmprovider/stream.go:45` to `:55`, E22) | (b) open: OQ1 | | per the option | per the option |
| F12 | 0097 D2 and `stream.go:45-53` omit the nameless case: two messages with no id, index or `added`, B's deltas arriving before A's `.done`. **No longer true.** The doc names it at `stream.go:53` to `:55` (E23), and 0097-MADR's D2 note (:95, E24) and IK24 (:239) name it. The cause is at `responses.go:921` to `:924` (E25) | (d) decided: closed | Landed in `89b6242`, before the tag (0098-PLAN:301). Whether to change the behaviour is F11 | none: a stated limit | none |
| F13 | v1.35.0 prep, 0098 docs: (i) EN5 in the CHANGELOG, the README and the Claude and OpenCode package docs; (ii) `contract.go:75`, `:110`, `:240` on a nil `Reasoning` with no `WithReasoning`; (iii) `kilo.go:47`'s "with none"; (iv) EN21's 1,024 | (d) decided: closed | Each landed in `89b6242`: (i) `README.md:245` to `:250` (E26); (ii) `contract.go:110` (E27), with `:76` and `:240` pinned by 0098-MADR F1 and F3; (iii) `kilo.go:47` (E28); (iv) `CHANGELOG.md:59` (E29) and 0098-MADR amendment 6. 0098-MADR's amendment 7 pins all twelve sentences (F1 to F12) | 0098-MADR F1 to F12, by `tools/claims.py` | 0098-PLAN:339's two plants |
| F14 | 0098 EN5 on the wires that send no budget: a budget-only request under `WithReasoning{EffortNone}` still inherits none on `openai`, `chatcompat`, `grok`, `gemini`, `kilo`, `together`, `huggingface` and `ollama` (0098-MADR:418, E30). The README calls it "a recorded follow-up" (`:250`). Reproduced by RP2 | (b) open: OQ2 | | per the option | per the option |
| F15 | 0095 FU08's test, `TestEnvKeyControlNotice_0095`, checks that a notice appears, not that it comes before the question (`env_key_notice_0095_test.go:35` reads `seenNotify` alone, E31). The code notifies first (`wizard/configure.go:1000`, then `:1002`, E32, E33). RP4: with the notice moved after the question, the test still passes | (a) decided | Built: a test that reads the fake prompter's `allText`, which `Confirm` and `Notify` both append to in call order (`fake_prompter_test.go:134`, `:177`, E34, E35). It asserts that the control-character notice comes before the "Use … from the environment" question; the fake is unchanged | `TestEnvKeyControlNoticeBeforeQuestion_0099` (`wizard`): green at the base, a guard | the notice moved after `Confirm` (RP4's change): caught by the new test, while the 0095 test stays green |
| F16 | `scripts/check_tables.py`'s `TEST_VAR` matches a backquoted name inside a Go comment (`:245` reads the whole file, E36), so a comment can hide FU18's "named, and no test file holds it" (`:260`, E37). Reproduced by RP3 | (a) decided | Built: Go comments, `//` and `/* */`, are blanked before `TEST_VAR` is matched. Interpreted, raw and rune literals are kept, so FU19's raw literal still counts. The scan above shows no change in the tree's result | `GateSelfTest.test_tables_check_test_variable_in_comment_only` (`scripts/test_gates.py`): red at the base (RP3: exit 0, want 1); `test_tables_check_test_variable_raw_literal` stays green | comment stripping bypassed: the new case fails |
| F17 | `messages.go:551/264`: at `message_stop`, held calls are yielded before unstopped blocks, so text left open and a later `tool_use` stopped yields the call before the text, the opposite of `Response.Output`. It still holds: `callHold.done` runs before `message.unstopped` (`llmprovider/internal/wire/messages/messages.go:550`, E38; `:637`, E39; `:580`, E40). The `:264` of the list is request assembly at HEAD, so only `:551` re-grounds (now `:550`). Reproduced by RP1 | (b) open: OQ3 | | per the option | per the option |
| F18 | `tools/test_tools` must be run from `tools/`; document it | (d) decided: closed | Landed in `89b6242`: `tools/README.md:105` to `:107` give both ways (E41; 0095-PLAN:206) | E41 | a claims plant of E41 |

Counts: 18 rows. 4 are (a) decided (F05, F06, F15, F16). 11 are (d) decided and closed (F01 to F04, F07 to F10, F12, F13, F18). 3 are (b) open (F11, F14, F17). The record is `proposed` until OQ1 to OQ3 are answered.

## Decisions Needed

Each question is put as three options, the recommended first, each with its cost and with what it does to the wire (the request bytes a service receives) and to the golden files (`llmprovider/providers/*/testdata/wire/`, which hold each scenario's requests and its `Generate` result). A ruling is quoted exactly, with its label, and becomes its row's outcome and test before any code.

### OQ1 (F11). 0097 IK23 and IK24, the nameless case included

Today the doc states both as exceptions, and no measured service sends either (0097-MADR F1, F2).

* **IK23** is a message named by id alone on some events and by `output_index` alone on others.
* **IK24** is messages named by neither id nor index. That includes two such messages with no `output_item.added` whose deltas interleave: B's deltas take A's open key until A's item is delivered.

`ItemKey` is the SDK's own and is never sent, so **no option changes the wire**. No golden records `ItemKey` or a stream's events (searched: no `testdata` file holds "itemkey"), so **no option changes a golden**.

| | Option | Cost |
| :--- | :--- | :--- |
| (1) | **Leave them stated exceptions** (Recommended). Nothing on the wire separates the nameless messages, and no measured service sends either case; the doc already names every case | None. Records only |
| (2) | **No key where it is ambiguous.** A nameless delta while another nameless item is open, and an id-alone event beside index-named events of a message, carry `ItemKey` "" | Amends 0097-MADR D1's promise that every text delta carries a non-empty key, and `Event.ItemKey`'s doc. gobble-cli's 0073 consumer, which joins text by key, needs a fallback for "". Tests and plants for each case in `internal/wire/responses` |
| (3) | **Report it.** Keys stay as today, and `EventDone`'s response carries a new `WarningItemKeyAmbiguous` when either case is seen | One exported constant (`tools/apidiff.py` shows it; a minor release). Detection code and its tests and plants. A consumer must read the warning to benefit |

### OQ2 (F14). EN5 on the wires that send no budget

Owner ruling quoted in 0098-MADR amendment 5: "A request's budget overrides a default 'off' (Recommended)". It was built on Claude and OpenCode (`wire.BudgetOverridesOff`, `effort.go:62`, E42; `claude.go:582`, `opencode.go:726`, E43, E44). The other eight providers take an empty request effort from `WithReasoning`. On `openai` that is `openai.go:589` (E45); on `chatcompat`, `grok`, `gemini`, `kilo`, `together`, `huggingface` and `ollama` the same merge sits at E46 to E52. So RP2's budget-only request sends what `EffortNone` sends. Each wire's own default for a request that names no effort is as follows:

* `openai`: `medium`, with summary (`:592`, E53)
* `chatcompat`, `huggingface`, `ollama`: `reasoning_effort` `medium`
* `grok`: `high` (`grok.go:449`, E54)
* `gemini`: no level
* `kilo`: `reasoning: {enabled: true}` on its reasoning route, `medium` on its `reasoning_effort` route (E55)
* `together`: `reasoning: {enabled: true}`

No golden scenario sets `WithReasoning`: `effort-none` and `effort-minimal` set the request's own effort (`wirecase.go:314`, E56). So **no option changes an existing golden**.

| | Option | Wire | Cost |
| :--- | :--- | :--- | :--- |
| (1) | **Extend EN5 to every provider** (Recommended). A request that names a `Budget` and no `Effort` does not inherit `WithReasoning`'s `EffortNone` anywhere: one rule for one request, as the ruling's wording reads | Only for that input, which now sends the wire's default above instead of none. For example, `openai` sends `reasoning: {effort: medium, summary: auto}` where it sent `{effort: none}`, and `gemini` sends no `thinking_level` where it sent `none` | `wire.BudgetOverridesOff` at eight call sites. `TestEffortNone_BudgetOverridesOff_OtherWires_0099`, red at the base by RP2's "option none" lines, with eight plants (one per provider, the inherited none restored). README `:248` to `:250`, each package doc's reasoning paragraph, and a **Changed** entry under `[Unreleased]` |
| (2) | **Leave it, a stated rule.** On a wire that carries no budget, a budget-only request has nothing that wire can send, so it inherits the option's effort. The README's "recorded follow-up" becomes that sentence | None | Docs only: README `:248` to `:250` and 0098-MADR's follow-up line. The same request still differs between Claude and OpenCode and the other eight providers |
| (3) | **Refuse it.** On those eight wires, a budget-only request under `WithReasoning{EffortNone}` is `ErrInvalidRequest` before the network, as EN4 refuses none with a budget | No request is sent for that input | Breaks a caller that sends a budget-only request today (it now gets an error, not none); a **Changed** entry; tests and plants per provider |

### OQ3 (F17). Messages item order at `message_stop`

Today, at `message_stop`, `callHold.done` yields the held calls, `hold.last` included, and then `message.unstopped` yields each block the stream never stopped (E38 to E40). So RP1's stream yields the call before the text, while `EventDone`'s `Response.Output` holds the text first. No measured stream leaves a text block open and stops a later block. `Stream`'s doc promises no order of `EventItem`s (`stream.go:20`, E57). The response is built from the blocks in order, and each golden holds requests and the `Generate` result, never a stream's events, so **no option changes the wire or a golden**.

| | Option | Cost |
| :--- | :--- | :--- |
| (1) | **Yield in block order** (Recommended). At `message_stop`, the held calls and the never-stopped blocks the response kept are yielded together, in block order, so `EventItem`s follow `Response.Output`, as 0095-MADR FU01's test already asks of its cases | One merge in `messages.go` (`callHold.done` and `unstopped`). `TestEvents_ItemOrder_0099` (`internal/wire/messages`), red at the base as RP1, with one plant (the old order back). A **Fixed** entry under `[Unreleased]` |
| (2) | **Leave it, documented.** `Events`' doc says that at `message_stop` held calls come before a never-stopped block's item, so the `EventItem` order can differ from `Response.Output`'s | A doc sentence in `messages.go` and one in `docs/architecture.md`'s Messages stream paragraph |
| (3) | **Promise the order on every wire.** `Stream`'s doc promises that `EventItem`s come in `Response.Output`'s order. Each native stream is tested for it: Messages fixed as in (1), plus Responses' held and terminal-taken items, Interactions and Chat Completions | An exported doc contract, four stream readers audited and tested, and any reader that breaks it fixed under its own row. A larger scope: each such fix is a deviation put to the owner |

## Pros and Cons of the Options

### A. One record that sorts every item, builds the (a) rows, and puts the (b) rows to the owner

* Good, because one table, one review and one prompt.
* Good, because the closed rows carry their evidence, so the list can be struck in one pass.
* Bad, because one record spans several subjects.

### B. Amend each item's owning record

* Good, because each change sits beside its decision.
* Bad, because six records are reopened, five of them `complete`, for one hand-back.

### C. Leave the list, strike the landed items

* Good, because nothing is written in the repository.
* Bad, because F05's false claim, F06, F15 and F16 stay open, and the three questions are not put.

## More Information

* The owner's ruling that this record rests on is quoted in the Context.
* The changelog freeze (0094-MADR) and R53's GitHub Releases rule bind any release these rows lead to; the PLAN's "Rollout and Rollback" says how.
* Scratch evidence: `<scratch>/fu-go-llmprovider-sdk/`: `clone/` (RP1, RP2 and RP5's test files, untracked there), `repro_order.out`, `repro_en5.out`, `repro_tables.py` and `.out`, `repro_notice_order.py` and `.out`, `plant_hf.py` and `.out`, `comment_held.py`, `lines.py`.

### Evidence index

<!-- claims: self=c2dfd89 gobble-cli=12240d6 go-llmprovider-sdk=4b6810b -->

| Id | Claim | Where | Text |
| :--- | :--- | :--- | :--- |
| E1 | the quota comment says every violation is still checked | `llmprovider/api_error.go:132` | `Every violation of a read entry is still checked for` |
| E2 | the FU13 changelog entry | `CHANGELOG.md:112` | `is now true, past the 32nd violation too (0095-MADR FU13).` |
| E3 | the `--rev` branch | `tools/claims.py:312` | `if record not in named and not revs and not MARKER.search(` |
| E4 | its test | `tools/test_tools.py:1264` | `def test_changed_record_with_no_marker_is_checked_under_rev(self) -> None:` |
| E5 | api-standards says Go's chat route was not measured | `docs/guides/api-standards.md:131` | `Together, Hugging Face and OpenCode Zen's chat route; OpenCode Go's chat` |
| E6 | the README names the chat route with no measurement | `README.md:277` | `it), Kilo, Together, Hugging Face and OpenCode's chat route send the` |
| E7 | 0096-PLAN claims the README says it | `docs/decisions/0096-PLAN-send-the-stated-output-limit-on-together.md:301` | `(README and api-standards say Go's chat route is not measured)` |
| E8 | the 0096 HF window test hands in no document window | `llmprovider/providers/output_limit_0096_test.go:234` | `docLayer(t, "huggingface", model, 384000, 0))` |
| E9 | the service's rank | `llmprovider/catalog/limits.go:114` | `rankService` |
| E10 | the document's rank | `llmprovider/catalog/limits.go:116` | `rankDocument` |
| E11 | `lastIndex` cuts nothing else for a dropped last call | `llmprovider/internal/wire/responses/responses.go:1458` | `response does not hold, as one dropped as incomplete, was the one cut: no` |
| E12 | its test | `llmprovider/internal/wire/responses/last_call_dropped_0095_test.go:14` | `func TestTerminalFill_LastCallDropped_0095(t *testing.T) {` |
| E13 | raw reasoning read only with no summary | `llmprovider/internal/wire/responses/responses.go:619` | `reasoning_text: it is read when the summary holds none (0091-MADR` |
| E14 | reasoning text never sent back | `llmprovider/internal/wire/responses/responses.go:620` | `Its text is never sent back; only encrypted content is.` |
| E15 | the owner's ruling on 0095 OQ3 to OQ15 | `docs/decisions/0095-MADR-clear-the-sdk-follow-ups.md:199` | `"Accept all recommended (Recommended)"` |
| E16 | 0095 OQ3's recommended option | `docs/decisions/0095-MADR-clear-the-sdk-follow-ups.md:154` | `**Leave it, recorded** (Recommended)` |
| E17 | 0095 FU25 closes the terminal test | `docs/decisions/0095-MADR-clear-the-sdk-follow-ups.md:128` | `Fixed in v1.34.0 (` |
| E18 | the terminal test's message | `llmprovider/internal/wire/responses/terminal_0092_test.go:511` | `15 MiB of reasoning and 10 MiB of text deltas` |
| E19 | the owner's ruling on FU21 (ii) part (2) | `docs/decisions/0095-MADR-clear-the-sdk-follow-ups.md:281` | `"Leave it, recorded (Recommended)"` |
| E20 | IK23 out of scope, unmeasured | `docs/decisions/0097-MADR-tie-each-text-delta-to-its-message-item.md:238` | `No measured stream names a message one way on some events and the other way on others` |
| E21 | IK24: nothing tells them apart | `docs/decisions/0097-MADR-tie-each-text-delta-to-its-message-item.md:239` | `With nothing naming them, no rule can tell them apart.` |
| E22 | the doc states the exceptions | `llmprovider/stream.go:45` | `The stated exceptions are streams no measured` |
| E23 | the doc names the interleaved nameless case | `llmprovider/stream.go:54` | `output_item.added whose deltas interleave, where the second's deltas` |
| E24 | 0097's D2 note on the nameless case | `docs/decisions/0097-MADR-tie-each-text-delta-to-its-message-item.md:95` | `IK24 also covers two interleaved nameless messages` |
| E25 | a nameless delta takes the open key | `llmprovider/internal/wire/responses/responses.go:922` | `k.open = k.anonymous()` |
| E26 | the README's EN5 follow-up | `README.md:250` | `that is a recorded follow-up.` |
| E27 | the nil `Reasoning` comment | `llmprovider/contract.go:110` | `A nil *Reasoning on a Request, with no WithReasoning, sends` |
| E28 | Kilo's wording | `llmprovider/providers/kilo/kilo.go:47` | `{enabled: true} with no effort named` |
| E29 | EN21's 1,024 held on Messages | `CHANGELOG.md:59` | `1,024 tokens, held on the Messages wire to the` |
| E30 | 0098's EN5 follow-up | `docs/decisions/0098-MADR-send-none-and-minimal-reasoning-efforts.md:418` | `It is recorded, not built.` |
| E31 | the 0095 test reads the notices alone | `wizard/env_key_notice_0095_test.go:35` | `for _, n := range f.seenNotify {` |
| E32 | the notice | `wizard/configure.go:1000` | `holds a control character, such as a line feed at its end` |
| E33 | then the question | `wizard/configure.go:1002` | `use, err := p.Confirm(` |
| E34 | `Confirm` records in order | `wizard/fake_prompter_test.go:134` | `f.record(question)` |
| E35 | `Notify` records in order | `wizard/fake_prompter_test.go:177` | `f.record(msg)` |
| E36 | `TEST_VAR` reads the whole file | `scripts/check_tables.py:245` | `for m in TEST_VAR.finditer(path.read_text(encoding="utf-8")):` |
| E37 | the reverse check | `scripts/check_tables.py:260` | `named, and no test file holds it` |
| E38 | held calls before unstopped blocks | `llmprovider/internal/wire/messages/messages.go:550` | `if hold.done(resp, yield) && m.unstopped(resp, texts, yield) {` |
| E39 | the last call yielded in `done` | `llmprovider/internal/wire/messages/messages.go:637` | `yield(llmprovider.Event{Type: llmprovider.EventItem, Item: h.last})` |
| E40 | unstopped blocks after | `llmprovider/internal/wire/messages/messages.go:580` | `func (m *message) unstopped(` |
| E41 | running `test_tools` without `make` | `tools/README.md:105` | `python3 -B -m unittest test_tools` |
| E42 | the EN5 helper | `llmprovider/internal/wire/effort.go:62` | `option.Effort == llmprovider.EffortNone` |
| E43 | Claude applies it | `llmprovider/providers/claude/claude.go:582` | `!wire.BudgetOverridesOff(req.Reasoning, p.reasoning)` |
| E44 | OpenCode applies it | `llmprovider/providers/opencode/opencode.go:726` | `!wire.BudgetOverridesOff(req.Reasoning, p.reasoning)` |
| E45 | openai takes the option's effort | `llmprovider/providers/openai/openai.go:589` | `case p.reasoning != nil && p.reasoning.Effort != "":` |
| E46 | chatcompat does too | `llmprovider/providers/chatcompat/chatcompat.go:482` | `case p.reasoning != nil && p.reasoning.Effort != "":` |
| E47 | grok does too | `llmprovider/providers/grok/grok.go:445` | `if want == "" && p.reasoning != nil {` |
| E48 | gemini does too | `llmprovider/providers/gemini/gemini.go:408` | `if out.Effort == "" && p.reasoning != nil {` |
| E49 | kilo does too | `llmprovider/providers/kilo/kilo.go:481` | `if e == "" && p.reasoning != nil {` |
| E50 | together does too | `llmprovider/providers/together/together.go:383` | `case p.reasoning != nil:` |
| E51 | huggingface does too | `llmprovider/providers/huggingface/huggingface.go:381` | `case p.reasoning != nil && p.reasoning.Effort != "":` |
| E52 | ollama does too | `llmprovider/providers/ollama/ollama.go:382` | `case p.reasoning != nil && p.reasoning.Effort != "":` |
| E53 | openai's default effort | `llmprovider/providers/openai/openai.go:592` | `return llmprovider.EffortMedium, true` |
| E54 | grok's default effort | `llmprovider/providers/grok/grok.go:449` | `want = llmprovider.EffortHigh` |
| E55 | kilo's `reasoning_effort` default | `llmprovider/providers/kilo/kilo.go:504` | `return string(llmprovider.EffortMedium), nil, nil` |
| E56 | the effort-none scenario sets the request's effort | `llmprovider/internal/wirecase/wirecase.go:314` | `{"effort-none", atEffort(llmprovider.EffortNone)},` |
| E57 | `EventItem`'s doc | `llmprovider/stream.go:20` | `EventItem carries one finished output item in Event.Item` |
| E58 | the recorded Responses reply's reasoning is a summary | `llmprovider/internal/wirecase/wirecase.go:117` | `"summary":[{"type":"summary_text","text":"thinking"}]` |

## Amendment 1 (2026-11-29): the owner's rulings, and the missing-cases review

Additions only; the sections above are unchanged except the claims marker, which gains `gobble-cli=12240d6`. The missing-cases review of the first draft returned NOT YET. Its seven fixes, B1 to B7, were each relayed by the coordinator as mechanical, and each is recorded below.

### Owner rulings (2026-11-29, AskUserQuestion, relayed by the coordinator)

| Question | Ruling, quoted with its label | Option text, quoted | Option |
| :--- | :--- | :--- | :--- |
| OQ1 (F11) | "Leave them as stated exceptions (Recommended)" | (the label alone was relayed) | (1) |
| OQ2 (F14) | "Send what it would without the default (Recommended)" | "Extend the rule you gave for Claude/OpenCode to these eight: the budget-only request is treated as if no 'off' default were set." | (1) |
| OQ3 (F17) | "Report items in reply order at the end of a message (Recommended)" | "At message end, items come out in the order the reply had them; mid-stream timing unchanged." | (1) |

### The rows decided

| Row | Status | Outcome | Test, and its red | Plant |
| :--- | :--- | :--- | :--- | :--- |
| F11 | decided *(2026-11-29: the owner's ruling)* | IK23 and IK24 stay stated exceptions, the nameless case included. No code changes. 0097-MADR gains one dated line citing this ruling | none: records only | none |
| F14 | decided *(2026-11-29: the owner's ruling)* | On `openai`, `chatcompat`, `grok`, `gemini`, `kilo`, `together`, `huggingface` and `ollama`, a request that names a `Budget` and no `Effort` does not inherit `WithReasoning`'s `EffortNone`. Each wire sends what that request sends with no `WithReasoning` (RP2's "no option" lines; `chatcompat` as `huggingface`), through `wire.BudgetOverridesOff`. A request with no `Reasoning` still inherits none. An option naming any other effort is still inherited (B4) | `TestEffortNone_BudgetOverridesOff_OtherWires_0099` (`providers`). One case per provider, each red at the base on RP2's "option none" line, plus the guard cases of B4 | one per provider (eight), the inherited none restored; and B4's |
| F17 | decided *(2026-11-29: the owner's ruling, scoped by B2)* | At `message_stop`, the items not yet yielded come out in the reply's block order, so the `EventItem`s follow `Response.Output`. An item that stops after a held call is held behind it (B2) | `TestEvents_ItemOrder_0099` (`internal/wire/messages`): `/text_open_then_call` (RP1, red at the base) and `/held_call_then_text` (RP6, red at the base). `TestEvents_UnstoppedBlock_0095` stays green | (a) `callHold.done` run before `unstopped` again: caught by `/text_open_then_call`; (b) an item behind a held call yielded at its own stop: caught by `/held_call_then_text` |

### The review's fixes

* **B1, F06's plant.** The first draft's plant, `rankDocument` at 6000, is not unique: the review found it also fails `TestDiscover_Conflict_0089` and `TestWithMetadata_LimitsRank_0093`. It is replaced by a plant on the Hugging Face live-window path: the listing's extra window added at `rankRemembered` instead of `rankService`, at `llmprovider/catalog/limits.go:542` (E59 is `:541`, the branch). On a scratch clone with RP5's test present, `run-heavy -- go test -count=1 ./...` failed in one package for this plant: `repro_hf_live_0099_test.go:34: ... sent 384000; want 258047`. The only other failure was RP1's reproduction, which is red at the base without the plant. `TestOutputLimit_HuggingFaceWindow_0096` stayed green. F06's outcome and test are unchanged.
* **B2, F17's scope.** The ruling's "at the end of a message" is `message_stop`. Today a non-whole call that a later block shows was not last is held until `message_stop` (`messages.go:617` to `:625`; `h.held.Hold(item)` at `:624`, E61). A later stopped block's item is yielded at its own stop (`:524` to `:529`, E60). So the call comes out after an item that follows it in the reply. RP6 shows it (`TestRepro_HeldCallThenText_0099`, scratch clone): with the call's input `[1]`, the events are `["text_delta:Hi" "item:MessageItem" "item:FunctionCallItem" "done"]` and the output is `[call, text]`. The outcome keeps that call held, as 0088-MADR ST80 requires, and holds each later item behind it until `message_stop`. The later item's deltas still stream as they arrive, and an item with no held call before it keeps its timing. The only change in timing is an item waiting behind a held call, so that reply order can hold at `message_stop`.
* **B3, OQ1 option (2)'s cost, corrected for the record.** The owner chose (1), so this is history only. gobble-cli marks a key as shown on any non-empty delta (`keyed[ev.ItemKey] = true`, gobble `llm/provider/provider.go:462`, E62), and re-shows a message item only when its key is unmarked (`:477`, `:592`, E63, E64). Under (2), every ambiguous delta would mark the key "", so any later item carrying "" would read as shown, and an ambiguous item whose text no delta showed would be dropped. gobble would have to treat "" as unkeyed in both places.
* **B4, gobble and OQ2.** gobble-cli is unaffected. At `12240d6`, its only reasoning option is `WithReasoningRefusals` (`llm/provider/provider.go:253`, E65), and its request's `Reasoning` names an effort alone (`:846`, E66). Its working tree, with the uncommitted 0073 and 0074 changes, sets no `Budget` either, and its 0074-PLAN's rows show `Budget:0` throughout. F14 gains two guard cases:
  * a budget-only request under `WithReasoning{Effort: EffortLow}` still sends `low`, on every one of the eight;
  * a case with model facts listing efforts, where the budget-only request under the option's none takes the ladder as a request with no `WithReasoning` does.

  The plant is `BudgetOverridesOff` matching any option effort (`effort.go:62` without its `EffortNone` term, E42), caught by the `EffortLow` case. The PLAN records any older test that also catches it.
* **B5, no consumer depends on the order.** gobble's agent loop appends text deltas to the turn's text and calls to its call list separately (`agent/agent.go:986`, `:1010`, E67, E68), so it keeps no order between a message item and a call.
* **B6, F16's cases.** Two cases are added to `GateSelfTest`. Each is green under the tokenizer, and a regex plant fails it (seen on fixtures in `strip_cases.py`):
  * `test_tables_check_test_variable_after_slashes_in_a_string`: a line holding `"http://host"` before a held `"ZZ_TEST_..."`;
  * `test_tables_check_test_variable_after_comment_open_in_raw_string`: a raw string holding `/*` before a held name.

  The plant is a regex blanking of `//.*$`. **Consequence, stated:** a `*_TEST_*` name that a test file holds only inside a comment no longer counts as held, so it need not be named in `AGENTS.md`. If `AGENTS.md` names it, the check reports `named, and no test file holds it`.
* **B7, the release step.** `tools/consumer.py` runs against a clean clone of gobble-cli at its HEAD, not its working tree. The PLAN says so.

### Evidence, amendment 1

| Id | Claim | Where | Text |
| :--- | :--- | :--- | :--- |
| E59 | the listing's extra window, the live-window path | `llmprovider/catalog/limits.go:541` | `if w, ok := extra.window(model); hasExtra && ok {` |
| E60 | a stopped block's item yielded at its stop | `llmprovider/internal/wire/messages/messages.go:529` | `return !yield(llmprovider.Event{Type: llmprovider.EventItem, Item: item, ItemKey: messageKey(item, t)}), nil` |
| E61 | a non-whole call held until the message stops | `llmprovider/internal/wire/messages/messages.go:624` | `h.held.Hold(item)` |
| E62 | gobble marks a key shown | `gobble-cli:llm/provider/provider.go:462` | `keyed[ev.ItemKey] = true` |
| E63 | gobble re-shows an unmarked item | `gobble-cli:llm/provider/provider.go:477` | `if recovered(it, keyed[ev.ItemKey]) {` |
| E64 | an item is recovered when unmarked | `gobble-cli:llm/provider/provider.go:592` | `return it.Role == llmprovider.RoleAssistant && it.Text != "" && !keyed` |
| E65 | gobble's only reasoning option | `gobble-cli:llm/provider/provider.go:253` | `llmprovider.WithReasoningRefusals(reasoningRefusals(o.Refusals)...)` |
| E66 | gobble's request names an effort alone | `gobble-cli:llm/provider/provider.go:846` | `return &llmprovider.Reasoning{Effort: effort}` |
| E67 | gobble's loop takes text deltas | `gobble-cli:agent/agent.go:986` | `case llm.TextDelta:` |
| E68 | and calls, separately | `gobble-cli:agent/agent.go:1010` | `r.calls = append(r.calls, ev)` |
| E69 | *(2026-11-29, F05's built README sentence; the row waited for a revision, 0099-PLAN)* the README says OpenCode Go's chat route was not measured | `go-llmprovider-sdk:README.md:283` | `OpenCode Go's chat route was not measured), and` |

Counts after this amendment: 18 rows, 18 decided, 0 open. The record is `accepted`.

## Amendment 2 (2026-11-29): the owner's ruling on F17's item timing

Additions only. B2's outcome makes the finished-item event of a block that stops after a held call wait until `message_stop`. The coordinator put that timing to the owner, because OQ3's option text says "mid-stream timing unchanged".

### Owner ruling (2026-11-29, AskUserQuestion, relayed by the coordinator)

| Question | Ruling, quoted with its label | Option text, quoted |
| :--- | :--- | :--- |
| F17's item timing | "Accept: only the item report waits (Recommended)" | "Text deltas stream as now; just the finished-item event for that block moves to message end." |

| Row | Input or state | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| F17a | A block that stops after a held call (a non-whole call held until `message_stop`) | decided *(2026-11-29: the owner's ruling)* | Its text deltas stream as they arrive. Its `EventItem` waits, with every later item, until `message_stop`, where the items come out in block order. A block with no held call before it keeps its item's timing | `TestEvents_ItemOrder_0099/held_call_then_text`, which also checks that the text delta comes before any item | an item behind a held call yielded at its own stop, caught by that case |

The approval of the PLAN, quoted from the same prompt: "Approve the plan and build now (Recommended)". It is recorded in the PLAN.

## Amendment 3 (2026-11-29): the code review's test gaps under F17a

Additions only. The code review of build pass 1 returned FIX REQUIRED. It found the code correct, and found gaps in the tests and in one statement. The coordinator directed every fix as mechanical. The rows below add to F17 and F17a; their outcomes are unchanged.

**A consequence of the owner's F17a ruling, stated:** a stream that fails after a call is held never yields the items waiting behind it. Their text deltas were yielded as they arrived, and the stream ends with its error. What a stream yielded before an error is not a response (0031-MADR D4).

| Row | Input or state | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| F17b | An item waiting behind a held call | decided | Its `EventItem` carries the key its deltas carried, `block:<index>` (0097-MADR IK4) | `TestEvents_ItemOrder_0099/held_call_then_text` asserts that the delta's and the `MessageItem`'s `ItemKey` are both `block:1` | the waiting item's key dropped, ~~caught by that case only~~ *(2026-11-29, pass 3, a correction: caught by `/held_call_then_text` and by `/held_call_then_whole_call_then_text`, whose text item also waits; both are cases of `TestEvents_ItemOrder_0099`, F17's test)* |
| F17c | A held call, then a whole call, then a text block | decided | The whole call waits behind the held one; at `message_stop`, the three items come out in block order | `TestEvents_ItemOrder_0099/held_call_then_whole_call_then_text` | the whole call yielded at once at the later block's start, caught |
| F17d | A stream error after a held call | decided *(follows from the owner's F17a ruling)* | The waiting items are never yielded: the text delta, then the error | `TestEvents_HeldThenError_0099` | the waiting check off (F17a's plant), caught |

The follow-up of 0099-PLAN's build pass 1 stays named: Messages blocks that interleave, such as a `tool_use` started before a text block that stops after it, can still come out of order. No measured stream interleaves blocks.
