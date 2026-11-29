---
status: complete
date: 2026-11-28
associated-madr: "0097-MADR-tie-each-text-delta-to-its-message-item.md"
decision-makers: repository owner
---

<!-- markdownlint-disable MD013 MD024 -->

# Implement: Tie Each Text Delta to Its Message Item

Associated MADR: [0097-MADR-tie-each-text-delta-to-its-message-item.md](0097-MADR-tie-each-text-delta-to-its-message-item.md)

*(2026-11-27, first draft, written with the MADR at `08d3b77`. Phase 0 is the records and the owner's answers to OQ1 to OQ3; Phase 1 builds, on the commit that holds 0096's change, never beside it. The steps are written for the recommended options; an answer that picks another is recorded as a dated MADR amendment and this PLAN is amended before Phase 1 starts.)*

## Goal

After this PLAN, every built-in provider's stream and `Stream`'s `Generate` fallback set `Event.ItemKey` on each text delta and on the `EventItem` of the message item it builds, equal within a stream (0097-MADR D1 to D3), so that gobble-cli's 0073 pass 3 can match a recovered message by item on `v1.35.0`. Nothing else the SDK does changes.

## Scope

* Phase 0: `docs/decisions/0097-MADR-*`, `docs/decisions/0097-PLAN-*`, `docs/README.md` (two index rows and the count, by `tools/records.py add`, after 0096's rows are in).
* Phase 1, production: `llmprovider/stream.go`; `llmprovider/internal/wire/responses/responses.go`; `llmprovider/internal/wire/messages/messages.go` and `structured.go`; `llmprovider/internal/wire/chatcompletions/chatcompletions.go`; `llmprovider/internal/wire/generatecontent/generatecontent.go`; `llmprovider/providers/gemini/interactions.go`.
* Phase 1, tests, all new files: `llmprovider/itemkey_0097_test.go`; `llmprovider/internal/wire/responses/itemkey_0097_test.go`; `llmprovider/internal/wire/messages/itemkey_0097_test.go`; `llmprovider/providers/itemkey_0097_test.go`; the plant spec `<scratch>/itemid/plants-0097.json`, not committed.
* Phase 1, docs: the doc comments named in step 1.9; `docs/architecture.md`; `CHANGELOG.md` `[Unreleased]`.
* Not in scope: any existing `_test.go` or golden (IK16: a needed change is a stop); `llmtest` (IK20); gobble-cli; a tag or release (the owner's, IK22); reasoning or call keys unless OQ2 is answered (b) or (c).

## Rules for Every Phase

* **Re-ground first.** Step 1.0 reads every `path:line` the MADR cites (F1 to F11, IK16's tests) at the phase's base and records each that moved (text unchanged) or changed (a stop).
* **Red from plants.** The tests pin new API, so each takes its red from its plant: one production change on a scratch clone through `tools/plant.py`, caught only by its own row's test; the failing line is quoted in the execution record.
* **Heavy runs** (`go test ./...`, any `-race`, `make pre-add-check`, `tools/gate.py`) go through `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- <command>` or `scripts/run-on-host`, one at a time per host; `-race` on Linux through `run-on-host --need linux --race` on the Linux machine, never WSL; a single-package `-race` run included.
* **Staged only, by the coordinator.** No commit, tag or push here.
* **Stops**, with evidence and three options, recommended first: a cited line changed; an existing test or golden needing a change; an exported change other than IK1's; a row that cannot be met as written; a lint finding fixable only by a suppression; the same step failing twice; a third build pass of the phase.

## Implementation Steps

### Phase 0: the records

1. Write this pair. Gates on a scratch clone with both records copied in: `scripts/check_records.py` (after `tools/records.py add` there), `tools/recordlint.py` on the two files, `markdownlint-cli2` with the repository's config.
2. Put OQ1 to OQ3 to the owner in one prompt. Record each answer, quoted exactly with its label, as a dated MADR amendment that turns IK1, IK9 and IK15 into decided rows; set the MADR `accepted` and this PLAN's status by `tools/records.py status`.
3. Once 0096's pair is in the index, `tools/records.py add` both records in the tree; `make records-check`.

Exit: the MADR `accepted`, no open row; the owner's word to build.

### Phase 1: build (base: the commit holding 0096's change)

| Step | Row | Change |
| :--- | :--- | :--- |
| 1.0 | all | Re-ground F1 to F11 and IK16's tests at the base; measure IK19's base: `AllocsPerRun` for 10 and 1,000 deltas on today's Responses reader, recorded |
| 1.1 | IK1, D1 | `Event` gains `ItemKey string`, its doc comment saying D1 and D2 |
| 1.2 | IK2, IK3 | Responses: the delta struct also reads `item_id` and `output_index`; `streamState` gains the bindings (id to key, index to key, which keys are positional, the latest announced message's key), bounded by `wire.MaxStreamIndex`; `output_item.added` of a message binds; the delta (`responses.go:782`), the `.done` item (`:954`) and each taken message (`:1206`, its terminal position as its index, computed in `takeTerminal`) carry the resolved key |
| 1.3 | IK4 | Messages: `block:<index>` on the `text_delta` (`messages.go:501`), on the block's item at its stop (`:524`) and in `unstopped` (`:583`) |
| 1.4 | IK13 | `StructuredStream`: clears `ItemKey` on an item it turns into the call (`structured.go:168`) |
| 1.5 | IK5 | Chat Completions: `choice:0` on each text and refusal delta (`chatcompletions.go:785`) and on the `MessageItem` at `[DONE]` (`:698`) |
| 1.6 | IK6 | generateContent: `part:<n>` on the delta, `n` the last part's place after `parts.add` (`generatecontent.go:329-331`); the stream's items from an unexported variant of `response` that also returns each item's part, which `response` calls and drops, so `Decode` is unchanged |
| 1.7 | IK7 | Interactions: `step:<index>` on the text delta (`interactions.go:350`); the items from an unexported variant of `interaction.response` that also returns each item's step, as in 1.6 |
| 1.8 | IK8 | `responseEvents`: `out:<n>` on a message's delta and item (`stream.go:76`, `:86`) |
| 1.9 | IK21 | Doc comments: `Event`, `EventTextDelta`, `EventItem` and `Stream` (`stream.go:9-48`); each `Events` (`responses.go:744-760`, `chatcompletions.go:652-661`, `messages.go:447-460`, `generatecontent.go:289-301`, `interactions.go:278-289`); `docs/architecture.md:461-476`, one sentence on the key and its sources; `CHANGELOG.md` `[Unreleased]`, a new **Added** section before **Changed**, with one entry: "`Event.ItemKey`: within one stream, each text delta and the `EventItem` of the message item it builds carry the same non-empty key, on every built-in provider and on `Stream`'s fallback, so a caller can tell a message item no delta showed, such as one a Responses stream recovered from its terminal response ([0097-MADR](0097-MADR-tie-each-text-delta-to-its-message-item.md))." *(2026-11-27: the link here now resolves from this record's directory; `links-check` refused the changelog's path in this record. `CHANGELOG.md` carries the changelog's path.)* |

### Tests and plants

| Row | Test | Plant (one production change, caught only by this test) |
| :--- | :--- | :--- |
| IK1 | `tools/apidiff.py v1.34.0`: only `Event.ItemKey` added; `make api-check` | none applies: an API listing |
| IK2 | `TestItemKey_Responses_0097`, the MADR's four cases | P2a: clause 2 dropped (an id never adopts a positional key); P2b: clause 5's latest announced key replaced by `at:-` |
| IK3 | `TestItemKey_ResponsesBound_0097` | P3: the bound check removed, so a binding past it is made |
| IK4 | `TestItemKey_Wires_0097`, Messages route | P4: the item at `unstopped` keyed by its place in the output, not its block |
| IK5 | `TestItemKey_Wires_0097`, Chat Completions route | P5: the item's key left empty |
| IK6 | `TestItemKey_Wires_0097`, generateContent route | P6: the delta keyed by the part count before `parts.add` |
| IK7 | `TestItemKey_Wires_0097`, Interactions route | P7: the item keyed by its place in `Response.Output` |
| IK8 | `TestStream_FallbackItemKey_0097` | P8: the fallback keys each event by its own place |
| IK9 | `TestItemKey_Wires_0097`: every other event's key is empty | P9: the reasoning delta on Messages given its block's key |
| IK10 | `TestItemKey_Probe_0097` | P10: a taken item whose id is unbound keyed by the latest delta's key (clause 3 for taken items) |
| IK11 | `TestItemKey_M1_0097` | P11: clause 4 reads only bindings an id-less event made, so an index an id bound is unbound to it |
| IK12 | `TestItemKey_S13_0097` | P12: a taken item whose id is bound keyed by the latest announced message's key (clause 1 for taken items) |
| IK13 | `TestStructuredStream_ItemKey_0097` | P13: the key kept on the converted call |
| IK14 | `TestItemKey_Wires_0097` through each provider, and one route through `WithStreamRetry` | P14: `NameRefusedStream` rebuilds the event without the key |
| IK15 | `TestItemKey_Wires_0097` over all five routes, and IK8 | covered by P4 to P8 |
| IK16 | the whole suite, unchanged; `git diff --stat <base> -- '*_test.go'` lists only the new files | none applies: no existing test may change |
| IK19 | `TestItemKey_NoAllocPerDelta_0097` | P19: the delta's key built by concatenation on every delta |

The plant spec runs every `_0097` test for each plant and lists which fail. A plant that its own row's test does not catch is a stop. A plant that another row's test also catches is narrowed to one production change that only its own row's catches, with both runs quoted in the execution record; one that cannot be narrowed is a stop.

`TestItemKey_Wires_0097` reuses the cross-wire builders of `providers/cut_answer_0088_test.go` where they fit, without changing that file: each route streams reasoning, text, a call, and text, and the test checks D2 on the events, that the two messages' keys differ, and IK9. It runs one subtest per row (`IK4` to `IK7`, `IK9`, `IK14`), and a plant counts as caught by the subtest that fails.

### Verification

Each gate's command, host and exit code go in the execution record.

* `gofmt -l`, `go vet ./...`, `make pre-add-check` (through `run-heavy`).
* `go test -count=1 ./...` through `run-heavy` on this Mac and through `run-on-host` on the Linux machine and the Windows laptop; `go test -race ./...` through `run-on-host --need linux --race`.
* `tools/plant.py <scratch>/itemid/plants-0097.json`: every plant caught, each failing line quoted.
* `make api-check`; `tools/apidiff.py v1.34.0` shows exactly `Event.ItemKey`.
* `make docs-check changelog-check links-check markdownlint records-check`; `tools/recordlint.py --changed`; `tools/denyscan.py --changed`; the redact dry run.

Exit: no blocker; every decided row tested; every plant caught; the gates exit 0.

## Rollout and Rollback

* Rollout: the coordinator stages; the owner commits and tags `v1.35.0` with 0095, 0096 and this change under it (IK22); gobble-cli's 0073 pass 3 then bumps to `v1.35.0` and replaces `recovered` with the MADR's check.
* Rollback: before the tag, revert the change; after it, removing `ItemKey` would break v1 (R48), so a fault is fixed forward under a new record.

## Execution Record

### Phase 0 (2026-11-27)

* Step 1: the pair written at `08d3b77`. Gates on a scratch clone of HEAD with the 0096 and 0097 records copied in: `tools/records.py add` exit 0; `scripts/check_records.py` exit 0; `tools/recordlint.py` on the pair exit 0; `tools/denyscan.py` on the pair exit 0. recordlint was seen to fail (exit 1; MD009, MD012, MD022) on the clone's copy with a broken heading planted.
* Step 2: the owner chose (a) on OQ1, OQ2 and OQ3 (0097-MADR Amendment 1, quoted there); the MADR is `accepted`, set in its front matter. This PLAN stays `proposed` until the owner approves it. `tools/records.py status` was not run, because the index does not yet hold 0097's rows (step 3).
* Step 3: not done. It waits for 0096's rows in `docs/README.md`, which another agent holds.
* Phase 1: not started. It waits for 0096's commit.

### Phase 0, step 3, and Phase 1, pass 1 (2026-11-27, base `277fc9d`)

*(2026-11-27: the coordinator directed the build, relaying the owner's ruling "Hold v0.12.0 for SDK v1.35.0" as the approval of this PLAN; `tools/records.py status` set it `in-progress`. 0096's change is `277fc9d`, on `main`, and the tree held only this pair, untracked, before the build.)*

* **Phase 0, step 3.** `tools/records.py add` indexed both records in `docs/README.md` (205 records), exit 0, records-check 0 problems.
* **Step 1.0, re-ground.** No file the MADR cites changed between `08d3b77` and `277fc9d` (`git diff --stat 08d3b77 277fc9d` names none of them), and every citation was read at `277fc9d`: none moved, none changed. The evidence index below holds them, checked by `tools/claims.py`. gobble-cli's `llm/provider/provider.go:589-591` (`recovered`) and `:471-472` are uncommitted in that tree at `68cc159`, so no claims row can pin them; both were read there, text as the MADR quotes.
* **Step 1.0, IK19's base.** `testing.AllocsPerRun(20)` over `Events`, on a stream of N text deltas to one message, each carrying `item_id` and `output_index`, at `277fc9d` (a scratch clone, no key read): 49 allocations for 10 deltas, 1,041 for 1,000, a difference of 992.
* **Change.** Steps 1.1 to 1.9 as written. `Event.ItemKey` is the struct's last field. Responses: `streamState` holds `itemKeys` (`byID`, `byIndex` with whether an id-less event bound it, `latest`), each map bounded at `wire.MaxStreamIndex`; the delta is read into a `deltaEvent` reused from delta to delta, with `item_id` and `output_index` kept raw, so a delta's key allocates nothing; `takeTerminal` also returns each taken item's key. Messages: each block's key is made once in `at`; `unstopped` takes the blocks' keys. Chat Completions: the constant `choiceKey`. generateContent: `streamParts.keys`, and `responseParts`, which `response` calls. Interactions: `interactionStream.keys`, and `responseSteps`, which `response` calls. The fallback: `out:<n>`.
* **The test names.** As the PLAN names them, with one subtest added: `TestItemKey_Wires_0097` runs `IK4` (Messages, Claude), `IK5` (Chat Completions, Kilo), `IK6` (generateContent, OpenCode's google route), `IK7` (Interactions, Gemini), `IK15` (Responses, OpenAI: the fifth wire, which IK15's test names and the PLAN's subtest list left out), `IK9` and `IK14` (the Responses route through `WithStreamRetry`). Each route's stream holds an item that makes a message's place in the output differ from the place the wire names it by (an empty text block; a thought step with no summary; text streamed in two parts that join), so P4, P6 and P7 are seen. The files are the four the PLAN names.
* **Red.** Every new test reads `Event.ItemKey`, which the base does not have, so `tools/redgreen.py --expect fail --rev 277fc9d` does not apply (a build failure is not a red); each takes its red from its plant, below. **Green:** `tools/redgreen.py <scratch>/0097/green-0097.json --expect pass`: 9 of 9 pass.
* **IK16.** `git diff --stat 277fc9d -- '*_test.go'` lists nothing: the only test files are the four new ones, untracked.

**Plants.** `tools/plant.py` under `run-heavy`, on a scratch clone, each plant one production change; the command (`<scratch>/0097/run0097.py`) runs every `_0097` test in the four packages and names the failing tests and subtests. Specs: `<scratch>/0097/plants-0097.json` and `plants-0097-rerun.json`; output `plants1.out`, `plants2.out`.

| Plant | Row | Failing tests | Failing line |
| :--- | :--- | :--- | :--- |
| P2a: clause 2 dropped | IK2 | `TestItemKey_Responses_0097` | "clause 2: an id-less added, deltas by output_index, a .done with an id: text delta 0's key \"at:0\"; want the item's, \"id:msg_a\"" |
| P2b: clause 5's latest key replaced by `at:-` | IK2 | `TestItemKey_Responses_0097` | "clause 5: a delta with neither, after an added with an id: text delta 0's key \"at:-\"; want the item's, \"id:msg_a\"" |
| P3: `bindIndex`'s bound check removed | IK3 | `TestItemKey_ResponsesBound_0097` | "past the bound: text delta 0's key \"id:msg_late\"; want the item's, \"at:4106\"" |
| P4: `unstopped`'s item keyed by its place in the output | IK4 | `TestItemKey_Wires_0097/IK4` | "messages: message item \"B\" has the key \"block:3\", whose deltas join to \"\"" |
| P5: the Chat Completions item's key left empty | IK5 | `TestItemKey_Wires_0097/IK5` | "chat completions: message item \"A1A2B\" has no key" |
| P6: the delta keyed by the part count before `parts.add` | IK6 | `TestItemKey_Wires_0097/IK6` | "generatecontent: message item \"A1A2\" has the key \"part:1\", whose deltas join to \"A1\"" |
| P7: the Interactions item keyed by its place in `Response.Output` | IK7 | `TestItemKey_Wires_0097/IK7` | "interactions: message item \"A1A2\" has the key \"step:0\", whose deltas join to \"\"" |
| P8: the fallback keys each event by its own place | IK8 | `TestStream_FallbackItemKey_0097` | "message A: delta key \"out:2\", item key \"out:3\"; want one non-empty key" |
| P9: the Messages reasoning delta given its block's key | IK9 | `TestItemKey_Wires_0097/IK9` | "messages: event 3 (reasoning_delta, \<nil\>) carries the key \"block:2\"" |
| P10: a taken item whose id is unbound keyed by the latest message's key | IK10 | `TestItemKey_Probe_0097` | "message 2's key \"id:msg_1\", message 1's \"id:msg_1\"; want a non-empty key of its own" |
| P11: clause 4 reads only bindings an id-less event made | IK11 | `TestItemKey_M1_0097` | "M1: text delta 0's key \"at:0\"; want the item's, \"id:msg_1\"" |
| P12: a taken item whose id is bound keyed by the latest announced message's key | IK12 | `TestItemKey_S13_0097` | "S13, A: text delta 0's key \"id:msg_a\"; want the item's, \"id:msg_b\"" |
| P13: the key kept on the converted call | IK13 | `TestStructuredStream_ItemKey_0097` | "the call: the call carries the key \"block:0\"; want none" |
| P14n: `WithStreamRetry` rebuilds the event without the key | IK14 | `TestItemKey_Wires_0097/IK14` | "responses through WithStreamRetry: events [... \"text_delta\|A1\|\<nil\>\|\" ...]; want them as the provider yields them" |
| P19: clause 1's key built by concatenation on every delta | IK19 | none: **not caught** | see the stop below |

* P4 was first written with its block index unused, and the four packages did not build; it was rewritten to use it and caught.
* P10 keys the taken item by `itemKeys.latest`, the latest announced message's key, which in the probe is the latest delta's: the reader keeps no latest delta key to plant.
* P14 as the PLAN writes it (`NameRefusedStream` rebuilds the event) was caught by `IK14`, and also by `IK4`, `IK6`, `IK7` and `IK15`, since four of the five routes pass through `NameRefusedStream`. By the PLAN's rule it was narrowed to the wrapper only `IK14` runs through, `WithStreamRetry` (`retry.go:347`), and caught by `IK14` alone.

**Stop: P19 is not caught (IK19).** At `277fc9d` each delta cost one allocation (the delta's decode struct, `var delta struct{…}`, which escapes), so the base's difference was 992. The build reads each delta into one reused `deltaEvent`, which removes that allocation: on the built tree the same measurement is 48 and 50, a difference of 2. P19 adds one allocation per delta, and the difference becomes 992 (measured on a scratch copy of the tree with P19 applied: 59 and 1,051), which IK19's bound, "no larger than at the base", admits. The row's outcome holds (a delta adds no allocation for its key); its test as written cannot see a breach of it.

The race detector adds about one allocation per delta of its own, at the base and on the tree alike, so the base's plain figure also fails the test under `-race` on this Mac, though no key allocates. Measured by `<scratch>/0097/measure_race.py` and `measure_control.py` (scratch clones; output `measure_race.out`, `measure_control.out`), differences between 1,000 deltas and 10:

| Tree | Plain | `-race` |
| :--- | :--- | :--- |
| base `277fc9d` | 992 | 1,996 |
| built | 2 | 975 (990, 1,000 and 1,017 in other runs) |
| built, with P19 | 992 | 1,979 |

So `make pre-add-check` and `tools/gate.py`'s `pre-add-check` and `test-race-cover` fail on this one test ("allocations: 89 for 10 deltas, 1089 for 1,000, a difference of 1000; want at most 992, the base's"), and the Linux `-race` run passed it. A control stream whose deltas name no item does not isolate the key's cost (plain: 992 with or without P19), so it is not offered. Every other plant is caught, and no other case is open. The build stops here for the owner's ruling on IK19's test; no further pass was started.

### Gates, pass 1 (2026-11-27)

| Gate | Host | Exit |
| :--- | :--- | :--- |
| `go build ./...`; `gofmt -l llmprovider/` | this Mac | 0; one file reformatted, then clean |
| `tools/redgreen.py green-0097.json --expect pass` | this Mac | 0 (9 of 9) |
| `run-heavy -- tools/plant.py plants-0097.json`, then `plants-0097-rerun.json` | this Mac | 1 (P19 not caught; P4's first form did not build); 0 (P4, P14n caught) |
| `run-heavy -- make pre-add-check` | this Mac | 2: `TestItemKey_NoAllocPerDelta_0097` under `-race`, the stop above |
| `run-heavy -- go test -count=1 ./...` | this Mac | 0 (46 packages ok) |
| `run-on-host --need linux --race -- go test -race -count=1 ./...` | the Linux machine (not a fallback) | 0 (46 packages ok) |
| `run-heavy -- make parity-check … gate-selftest` (CI's set) | this Mac | first run 2 (`links-check`: this PLAN's step 1.9 link, fixed above); rerun 0 (records-check 205 records; gate-selftest 103 tests OK) |
| `run-heavy -- tools/gate.py` | this Mac | 1: 28 of 30; `pre-add-check` and `test-race-cover`, the IK19 test under `-race` |
| `tools/apidiff.py v1.34.0` | this Mac | 0: one compatible change, `./llmprovider.Event.ItemKey: added` |
| `tools/goldendiff.py --rev 277fc9d` | this Mac | 0: changed 0, unchanged 316, new 0; 0 findings |
| `tools/claims.py` on this PLAN, with the sibling checkouts | this Mac | 0 (33 of 33); 4 claim plants, 4 caught |
| `tools/recordlint.py --changed`; `tools/denyscan.py --changed`; the redact dry run | this Mac | 0 (no rule rose); 0 (0 hits in 17 files); 0 (would edit 0 files) |

**Docs (IK21).** `llmprovider/stream.go:14-50` (`EventTextDelta`, `EventItem`, `Event.ItemKey`), `:60-63` (`Stream`), `:89-91` (`responseEvents`) — fixed; each wire's `Events`: `responses.go:756-760`, `messages.go:455-457`, `chatcompletions.go:656-658`, `generatecontent.go:308-311`, `interactions.go:294-296` — fixed; `structured.go:148-153` — fixed; `docs/architecture.md:476-482` — fixed; `docs/guides/adding-a-provider.md:386-390` — fixed (a new built-in wire joins `TestItemKey_Wires_0097`); `CHANGELOG.md:22-29` — an **Added** entry under `[Unreleased]`. Searched `README.md`, `CHANGELOG.md`, `docs/guides/`, `docs/architecture.md`, `llmprovider/doc.go` and the wire packages for `EventTextDelta`, `EventItem` and the `Event` fields; `README.md` and `docs/guides/api-standards.md` name no `Event` field, so they are unchanged. The exported name `Event.ItemKey` (R55) is needed at gobble-cli's `recovered` (`llm/provider/provider.go:589`), which 0073's pass 3 replaces with the MADR's check.

### Deviation 1 (2026-11-27): IK19's bounds, the coordinator's call; pass 1 continued

*(Resolved by the coordinator, who ruled IK19's bound test design and theirs to decide: "Take your option (1), tightened so P19 is caught in both modes", plain bound at most 10, race bound between the build's figures and P19's, with the `race` build tag in two small files, the test never skipped. Recorded in 0097-MADR Amendment 2.)*

* **P19 under race, first.** `<scratch>/0097/measure_race.py` on a scratch clone of the tree with P19 applied, under `run-heavy`: 1,963 under `-race` (1,979 in the earlier control run), against the build's 975 to 1,017: clearly above. The bound is 1,500, with margins of about 480 below and 460 above.
* **Change.** `TestItemKey_NoAllocPerDelta_0097` compares the difference with `allocBound0097`, which `responses/itemkey_norace_0097_test.go` (`//go:build !race`, 10) and `responses/itemkey_race_0097_test.go` (`//go:build race`, 1,500) define. Two test files join the phase's scope. No production file changed.
* **P19, caught by IK19's own test in both modes** (`tools/plant.py` under `run-heavy`; specs `plants-0097-p19-plain.json` and `plants-0097-p19-race.json`, the second running `go test -race`; output `plants_p19_plain.out`, `plants_p19_race.out`):
  * plain: "itemkey_0097_test.go:274: allocations: 59 for 10 deltas, 1051 for 1,000, a difference of 992; want at most 10";
  * `-race`: "itemkey_0097_test.go:274: allocations: 104 for 10 deltas, 2096 for 1,000, a difference of 1992; want at most 1500".

**Gates, pass 1 after deviation 1 (2026-11-27).** Every plant is now caught by its own row's test. Pass 1 met its exit: no blocker, every decided row tested, every plant caught.

| Gate | Host | Exit |
| :--- | :--- | :--- |
| `run-heavy -- make pre-add-check` | this Mac | 0 (1163 files clean, and `authcontract`) |
| `run-heavy -- go test -count=1 ./...` | this Mac | 0 (46 packages ok) |
| `run-on-host --need linux --race -- go test -race -count=1 ./...` | the Linux machine (not a fallback) | 0 (46 packages ok) |
| `run-heavy -- tools/gate.py` | this Mac | 0 (30 of 30) |
| `tools/apidiff.py v1.34.0` | this Mac | 0: only `./llmprovider.Event.ItemKey: added` |
| `tools/goldendiff.py --rev 277fc9d` | this Mac | 0: 0 findings |
| `tools/claims.py` on this PLAN, with the sibling checkouts | this Mac | 0 (33 of 33) |
| `tools/recordlint.py --changed`; `tools/denyscan.py --changed`; the redact dry run; `scripts/check_records.py`; `tools/linkcheck.py` | this Mac | 0; 0 (0 hits in 19 files); 0 (would edit 0 files); 0; 0 |

### Deviation 2 (2026-11-28): pass 2, the review's Responses cases

*(The review of pass 1 returned READY with notes. The owner ruled on its main finding, relayed by the coordinator and quoted exactly: "Fix them in the SDK". 0097-MADR Amendment 3 records the ruling: it amends IK2 and IK3, adds IK23 to IK27, and annotates D2. The coordinator also took the review's minor note on `deltaEvent.id()`'s untested branches into this pass (IK27). This is Phase 1's second build pass.)*

Pass 2's scope:

* Production: `responses.go` (`itemKeys`: find, adopt or make; the open message's key; the list of open anonymous keys) and `stream.go`'s `Event.ItemKey` doc.
* Tests: `responses/itemkey_0097_test.go` gains `TestItemKey_Anonymous_0097` and `TestItemKey_DeltaID_0097`, and `TestItemKey_ResponsesBound_0097` changes to IK3's amended outcome.
* Plants: IK3's (the old id form past the bound, and the bound check removed), IK25's, IK26's, and IK27's two. The plants of pass 1 are re-run on the new code.

### Execution Record, Phase 1, pass 2 (2026-11-28)

* **Red first.** The new and changed cases were written before the code. `tools/redgreen.py red-pass2.json --expect fail` on the tree: `TestItemKey_ResponsesBound_0097` failed ("past the bound: text delta 0's key \"at:4106\"; want the item's, \"id:msg_late\"") and so did `TestItemKey_Anonymous_0097` ("(b) no added, two messages in turn: message \"Hello\" has the key \"id:msg_a\", whose deltas join to \"\""), 2 of 2. `TestItemKey_DeltaID_0097` passed: it covers branches that already worked, so it takes its red from P27a and P27b.
* **Change.** `itemKeys` resolves by find, adopt, or make (0097-MADR Amendment 3). `key` serves deltas, `announce` serves `output_item.added`, and `item` serves `.done` and taken items. A delivered item closes its key, and `anon` lists the open anonymous keys, bounded at `wire.MaxStreamIndex`. `make` keys past the bound by `at:<n>`. `Event.ItemKey`'s doc and the Responses `Events` doc state the exceptions.
* **Test changes.**
  * `TestItemKey_S13_0097` gains a second case, A announced and streamed with no id and no index, which P12 needs.
  * IK27's escaped `item_id` is built in Go (`"msg" + "\\" + "u005f" + "a"`). Written as a literal, the escape was decoded on its way into the file, so the first P27a ran against no escape and was not caught; it is caught on the built escape.
  * IK27's null case is two messages, each announced with no id at its index. That shape keeps it off the paths that P11, P2b and P25 plant.
* **Plants.** Run with `tools/plant.py` under `run-heavy`; specs `plants-0097-pass2.json` and `plants-0097-pass2-p19-race.json`, output `plants_pass2c.out` and `plants_pass2_p19race.out`. All 20 plain plants are caught, each by its own row's test only: pass 1's P4 to P9, P13 and P14n unchanged, and the Responses plants on the new code. P19 under `-race` is also caught. The failing lines of the new and re-targeted plants:
  * P2b, the announced key not opened: "clause 5: a delta with neither, after an added with an id: text delta 0's key \"new:0\"; want the item's, \"id:msg_a\"";
  * P3a, past the bound an id keeps `id:<id>`: "past the bound: text delta 0's key \"at:4106\"; want the item's, \"id:msg_late\"";
  * P3, `bindIndex`'s bound removed: "after 8192 items and deltas: 4096 ids and 16384 indexes bound; want 4096 of each";
  * P10, an unbound item takes the previous index's key: "message 2's key \"id:msg_1\", message 1's \"id:msg_1\"; want a non-empty key of its own";
  * P12, a found item closes every open anonymous key: "S13, A named by nothing, A: text delta 0's key \"new:0\"; want the item's, \"id:msg_a\"";
  * P25, `at:-` for a nameless delta with nothing open: "(b) no added, two messages in turn: message \"Hello\" has the key \"id:msg_a\", whose deltas join to \"\"";
  * P26, a bare `added` takes the open key: "(c) bare added, the second announced before the first is delivered: message \"Hello\" has the key \"new:0\", whose deltas join to \"HelloBye\"";
  * P27a, raw escaped bytes: "an escaped item_id: message \"Hello\" has the key \"id:msg_a\", its delta \"id:msg\\\\u005fa\"";
  * P27b, null read as an id: "a null item_id: message \"Bye\" has the key \"at:1\", its delta \"at:0\"";
  * P19, plain: "a difference of 992; want at most 10"; `-race`: "allocations: 97 for 10 deltas, 2093 for 1,000, a difference of 1996; want at most 1500".
  * P10 and P12 are re-targeted. Their PLAN text names the `latest` key, which pass 2 replaces with the open key that delivery closes, so each plants the nearest fault of the new code that only its own row's test catches.

**Gates, pass 2.** Pass 2 met its exit: no blocker, every decided row tested, every plant caught.

| Gate | Host | Exit |
| :--- | :--- | :--- |
| `run-heavy -- make pre-add-check` | this Mac | 0 |
| `run-heavy -- go test -count=1 ./...` | this Mac | 0 (46 packages ok; IK19 plain) |
| `run-on-host --need linux --race -- go test -race -count=1 ./...` | the Linux machine (not a fallback) | 0 (46 packages ok; IK19 under `-race`) |
| `run-heavy -- tools/gate.py` | this Mac | 0 (30 of 30; `test-race-cover` holds IK19 under `-race` here) |
| `tools/apidiff.py v1.34.0` | this Mac | 0: only `./llmprovider.Event.ItemKey: added` |
| `tools/goldendiff.py --rev 277fc9d` | this Mac | 0: 0 findings |
| `tools/claims.py` on this PLAN, with the sibling checkouts; recordlint; denyscan; the redact dry run | this Mac | 0 (33 of 33); 0; 0 (0 hits in 21 files); 0 (would edit 0 files) |
| `scripts/check_records.py`; `tools/linkcheck.py`, after the gate | this Mac | 1 and 1, each on another record only: 0098's pair, untracked, appeared in the tree during this pass (not indexed; one link in 0098-MADR). `tools/gate.py`'s copy, taken before it appeared, passed both |

### Deviation 3 (2026-11-28): pass 3, narrow

*(The delta check on pass 2 returned FIX REQUIRED with two Important gaps. The owner ruled, relayed by the coordinator and quoted exactly: "Allow a narrow third pass (Recommended)". Recorded in 0097-MADR Amendment 4. This is Phase 1's third build pass, allowed by the owner, against the rule that a third pass stops.)*

**Why the record missed them.** Amendment 3 wrote make's id form as "while ids can be bound" and keyed it on `byID` alone. IK3's test filled both maps together, with every message carrying an id and an index, so the case where the indexes fill first was never built. The unit check filled `byID` only through `make`, which checked `byID`'s size before calling `bindID`. So `bindID`'s own guard was never the one that held, and no plant on it was written. The record decided the outcome, both sides agreeing past the bound, but its test cases did not reach either ordering.

**Scope, and nothing else.**

* `responses.go`: in `make`, the id form when `index < 0 || len(k.byIndex) < wire.MaxStreamIndex`.
* `TestItemKey_ResponsesBound_0097`: the index-first ordering, red first; a check that new ids at an index bound earlier leave `byID` at the bound; the unit check of each map is read as at or below the bound.
* Plants: the old condition (P3c), and `bindID`'s guard removed (P3b).
* `stream.go:45-50`'s exceptions worded as IK23 and IK24 now read.

### Execution Record, Phase 1, pass 3 (2026-11-28)

* **Red first.** `tools/redgreen.py red-pass3.json --expect fail`, before the fix: 1 of 1, "past the bound, indexes filled first: text delta 0's key \"at:4106\"; want the item's, \"id:msg_late\"".
* **Change.** `make`'s condition is now `len(id) > 0 && (index < 0 || len(k.byIndex) < wire.MaxStreamIndex)`, with its doc. `stream.go`'s exceptions are reworded, and D2 is annotated.
* **Plants.** `tools/plant.py` ran `plants-0097-pass3.json` under `run-heavy`: all 22 caught, each by its own row's test only. Output is in `plants_pass3.out`.
  * P3b, `bindID`'s guard removed: "after 8192 new ids at one index bound with no id: 8192 ids bound; want at most 4096".
  * P3c, the pass 2 condition: "past the bound, indexes filled first: text delta 0's key \"at:4106\"; want the item's, \"id:msg_late\"".
  * P19 under `-race`: "a difference of 1969; want at most 1500".

| Gate | Host | Exit |
| :--- | :--- | :--- |
| `run-heavy -- make pre-add-check` | this Mac | 0 (1163 files clean) |
| `run-heavy -- go test -count=1 ./...` | this Mac | 0 (46 packages ok; IK19 plain) |
| `run-heavy -- tools/gate.py --src <gate copy without 0098>` | this Mac | 0 (30 of 30; `test-race-cover` runs IK19 under `-race`) |
| `run-on-host --need linux --race -- go test -race -count=1 ./...` | the Linux machine | **not run to a result**: the build failed with "no space left on device". The machine's `/data` is 100% full (40M free; `/data/cache/go` 54G, `tmp` 2.0G). No test ran. Nothing was cleaned there: the files are not this build's. *(2026-11-28, the stop resolved: on the owner's word, the coordinator cleared that machine's Go build cache (49 GB) and stale Go temp folders (2 GB), leaving 52 GB free on `/data`.)* |
| `run-on-host --need linux --race -- go test -race -count=1 ./...`, rerun on a cold cache | the Linux machine (not a fallback) | 0 (46 packages ok; IK19 under `-race`; 295 s) |
| `scripts/check_records.py`; `tools/linkcheck.py`, on the gate copy | this Mac | 0 (205 records); 0 |
| `tools/apidiff.py v1.34.0`; `tools/goldendiff.py --rev 277fc9d` | this Mac | 0, only `Event.ItemKey`; 0 findings |

### Evidence index (re-ground at `277fc9d`)

<!-- claims: self=277fc9d opencode=4ce137b39e -->

| Id | Claim | Where | Text |
| :--- | :--- | :--- | :--- |
| R1 | `Event` is `{Type, Text, Item, Response}` (MADR Context) | `llmprovider/stream.go:28` | `type Event struct {` |
| R2 | `MessageItem` is `{Role, Text}` | `llmprovider/item.go:22` | `type MessageItem struct {` |
| R3 | F1: the delta yields `{Type, Text}` | `llmprovider/internal/wire/responses/responses.go:782` | `return !yield(llmprovider.Event{Type: deltaType, Text: delta.Delta}), nil` |
| R4 | F1: the text delta types | `llmprovider/internal/wire/responses/responses.go:1280` | `"response.output_text.delta":` |
| R5 | F1: a recorded delta names its item | `llmprovider/providers/openai/testdata/chatgpt-text.sse:14` | `{"type":"response.output_text.delta","content_index":0,"delta":"ok","item_id":` |
| R6 | F2: the item's id is read | `llmprovider/internal/wire/responses/responses.go:522` | `// ID is the item's own id, which a stream's events name it by.` |
| R7 | F2: `output_index` is read | `llmprovider/internal/wire/responses/responses.go:675` | `OutputIndex json.RawMessage` |
| R8 | F2: a `.done` item is yielded with no key | `llmprovider/internal/wire/responses/responses.go:954` | `return !yield(llmprovider.Event{Type: llmprovider.EventItem, Item: s.result.Output[n]})` |
| R9 | F2: a taken item is yielded with no key | `llmprovider/internal/wire/responses/responses.go:1206` | `if slices.Contains(resp.Output, item) && !yield(llmprovider.Event{Type: llmprovider.EventItem, Item: item}) {` |
| R10 | F2: the pairing passes | `llmprovider/internal/wire/responses/responses.go:966` | `func pairRefs(a, b []ref, oq5 bool) (match []int, ambiguous map[string]bool) {` |
| R11 | F2: terminal positions | `llmprovider/internal/wire/responses/responses.go:1024` | `func terminalRefs(output []outputItem) []ref {` |
| R12 | F3: `announceKey` | `llmprovider/internal/wire/responses/responses.go:915` | `func announceKey(item outputItem, index int) string {` |
| R13 | F3: 0092's deltas carry `output_index` and no `item_id` | `llmprovider/internal/wire/responses/terminal_0092_test.go:97` | `tfEvent("response.output_text.delta"` |
| R14 | F4: one choice is read | `llmprovider/internal/wire/chatcompletions/chatcompletions.go:729` | `choice := chunk.Choices[0]` |
| R15 | F4: a text or refusal delta | `llmprovider/internal/wire/chatcompletions/chatcompletions.go:785` | `if !s.yield(llmprovider.Event{Type: llmprovider.EventTextDelta, Text: part.text}) {` |
| R16 | F4: the items at `[DONE]` | `llmprovider/internal/wire/chatcompletions/chatcompletions.go:698` | `if !s.yield(llmprovider.Event{Type: llmprovider.EventItem, Item: item}) {` |
| R17 | F5: the block's `index` is read | `llmprovider/internal/wire/messages/messages.go:421` | `Index   int` |
| R18 | F5: a `text_delta` | `llmprovider/internal/wire/messages/messages.go:501` | `return !yield(llmprovider.Event{Type: llmprovider.EventTextDelta, Text: ev.Delta.Text}), nil` |
| R19 | F5: the item at the block's stop | `llmprovider/internal/wire/messages/messages.go:524` | `return !yield(llmprovider.Event{Type: llmprovider.EventItem, Item: item}), nil` |
| R20 | F5: a block never stopped, at `message_stop` | `llmprovider/internal/wire/messages/messages.go:583` | `if !yield(llmprovider.Event{Type: llmprovider.EventItem, Item: item}) {` |
| R21 | F5: upstream names the block by its index | `opencode:packages/ai/test/tool-runtime.test.ts:577` | `{ type: "content_block_delta", index: 0, delta: { type: "thinking_delta", thinking: "thinking" } },` |
| R22 | F6: a text part's delta | `llmprovider/internal/wire/generatecontent/generatecontent.go:331` | `!yield(llmprovider.Event{Type: llmprovider.EventTextDelta, Text: part.Text}) {` |
| R23 | F6: the items at the `finishReason` chunk | `llmprovider/internal/wire/generatecontent/generatecontent.go:345` | `if !yield(llmprovider.Event{Type: llmprovider.EventItem, Item: item}) {` |
| R24 | F7: a `model_output` step's delta | `llmprovider/providers/gemini/interactions.go:350` | `return !s.yield(llmprovider.Event{Type: llmprovider.EventTextDelta, Text: ev.Delta.Text}), nil` |
| R25 | F7: the items at `interaction.completed` | `llmprovider/providers/gemini/interactions.go:399` | `if !s.yield(llmprovider.Event{Type: llmprovider.EventItem, Item: item}) {` |
| R26 | F8: the fallback's message delta | `llmprovider/stream.go:76` | `events = append(events, Event{Type: EventTextDelta, Text: it.Text})` |
| R27 | F8: the fallback's item | `llmprovider/stream.go:86` | `events = append(events, Event{Type: EventItem, Item: item})` |
| R28 | F9: structured outputs turn the item into the call | `llmprovider/internal/wire/messages/structured.go:168` | `ev.Item = call` |
| R29 | F10: `WithStreamRetry` yields each event as it came | `llmprovider/retry.go:347` | `if !yield(ev, err) {` |
| R30 | IK16: the goldens test | `llmprovider/internal/wire/responses/events_0031_test.go:45` | `func TestEvents_Goldens(t *testing.T) {` |
| R31 | IK16: the structured stream test | `llmprovider/internal/wire/messages/structured_0034_test.go:105` | `func TestStructuredStream_0034(t *testing.T) {` |
| R32 | IK16: the fallback tests | `llmprovider/stream_test.go:24` | `func TestStream_FallbackEmitsTheResponse(t *testing.T) {` |
| R33 | IK21: the architecture's stream paragraph | `docs/architecture.md:476` | `(0031-MADR D2, E3). A Chat Completions stream asks for its usage` |

### Release and post-release checks for v1.35.0 (2026-11-28)

`v1.35.0` is tagged on `89b6242`. Its tag CI passed: run 46214728039, with validate on ubuntu, windows and macos, and release, all succeeded. The GitHub Release was published at 2026-11-29T02:23:12Z (the 2026-11-28 evening, local). v1.29.0's Release was then deleted under the keep-six rule (R53); its tag stays. `run-heavy -- python3 -B tools/consumer.py v1.35.0 --dependent <gitrepos>/gobble-cli` on this Mac: exit 0, "consumer: every step passed" (scratch consumer of every public package on six platforms; the dependent built, vetted for three platforms, tested, tested with `-race`, and linted with 0 issues). The dependent was gobble-cli's working tree as it stands, copied by the tool without its `.git`; the tool never changes the source, and no clean clone was needed. `python3 -B tools/offline.py v1.35.0` on this Mac: exit 0, "offline: every step passed", its one plant caught (`FAIL: the counting transport saw 1 request(s), want 0`). The rollout clause (the owner tags `v1.35.0` with 0095, 0096 and this change under it) is met; gobble-cli's 0073 pass 3 is that record's work. Status set `complete`.
