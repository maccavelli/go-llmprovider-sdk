---
status: accepted
date: 2026-11-27
decision-makers: repository owner
consulted: "gobble-cli's 0073-MADR Amendments 2 and 3 and its 0073-PLAN deviation 2 and hold (records untracked in that tree at 68cc159, read only); gobble-cli's llm/provider/provider.go at 68cc159 with its uncommitted pass-2 change, read only; this repository at 08d3b77, read only, and a scratch clone of it for the record checks"
informed: "gobble-cli, whose 0073 waits on the release that carries this (0073-MADR S17, \"Hold v0.12.0 for SDK v1.35.0\")"
---

<!-- markdownlint-disable MD013 MD024 -->

# Tie Each Text Delta to Its Message Item: an Opaque Item Key on `Event`, Set on Every Wire

Associated PLAN: [0097-PLAN-tie-each-text-delta-to-its-message-item.md](0097-PLAN-tie-each-text-delta-to-its-message-item.md)

*(2026-11-27, first draft at `08d3b77` on `main`; `python3 scripts/check_records.py --next` printed `0097` there, with 0096's pair untracked in the tree. Three cases are open, OQ1 to OQ3, each with three options, recommended first; the rows below are written for the recommended options and say where another option changes them. The PLAN builds after 0096 lands.)*

*(2026-11-27, Amendment 1: the owner chose the recommended option of OQ1, OQ2 and OQ3; IK1, IK9 and IK15 are decided and the record is `accepted`. See "Amendment 1" at the end.)*

## Context and Problem Statement

gobble-cli's 0073 adopts SDK `v1.34.0`, whose Responses stream recovers a message the stream announced but never finished from the terminal response, and yields it as an `EventItem` with no text delta (0092-MADR D1). gobble shows text only from deltas, so it now also shows a message item that no delta showed. Its pass-2 guard decided that by text: a message item is shown when no delta came since the previous message item and its text is not already in the reply's delta text. gobble's delta check found that guard skips a real recovered message: message 1 streamed "Done. One.", message 2 ("One.") came only in the terminal response, and "One." is inside "Done. One.".

The owner's rulings, relayed by the coordinator and quoted exactly, with their labels:

* gobble 0073-MADR Amendment 2: **"Match by item, not text"**. gobble shows a message the SDK recovered only when no text delta came for that message item, decided by item identity.
* gobble 0073-MADR Amendment 3 (S17): **"Hold v0.12.0 for SDK v1.35.0"**. gobble's release waits for an SDK release that carries item identity on text deltas and message items.

The SDK gives no such identity. `Event` is `{Type, Text, Item, Response}` (`llmprovider/stream.go:28-33`) and `MessageItem` is `{Role, Text}` (`llmprovider/item.go:22-25`). The Responses decoder reads each item's id and `output_index` and drops them before it yields an event. This record decides what the SDK adds so that a caller can tie each text delta to the message item it builds, on every wire.

### Facts: the identity each wire gives (read at `08d3b77`)

| Id | Wire | What the server sends | What the decoder does with it |
| :--- | :--- | :--- | :--- |
| F1 | Responses, text delta | `response.output_text.delta` carries `item_id`, `output_index` and `content_index` (recorded: `llmprovider/providers/openai/testdata/chatgpt-text.sse:14`); `response.refusal.delta` is read the same way | decodes `delta` alone and yields `{Type, Text}` (`llmprovider/internal/wire/responses/responses.go:775-782`; the delta types at `:1279-1284`) |
| F2 | Responses, item | `output_item.added` and `.done` carry `item.id` and `output_index` (`chatgpt-text.sse:8`, `:23`); the terminal response's `output` carries each item's `id` at its position | reads both (`responses.go:522-523`, `:672-675`, `:794-800`); pairs `.done` and terminal items by id, then `output_index`, then order (`:966-1020`, terminal positions `:1024-1030`); yields a `.done` item (`:954`) and a taken terminal item (`:1205-1209`) as `{Type, Item}` with neither |
| F3 | Responses, compatible servers | an id may be missing: 0092 pairs an id-less item by `output_index` or order (0092-MADR E6, E37; `announceKey`, `responses.go:915-925`); the 0092 tests' deltas carry `output_index` 0 and no `item_id` (`terminal_0092_test.go:96-98`) | as F2 |
| F4 | Chat Completions | one choice per chunk; the chunk `id` is the response's, not an item's; `delta.content` and `delta.refusal` carry no index; `delta.tool_calls[]` carry `index` and `id` (measured: 0031-PLAN-native-streaming-on-the-other-wires.md:297-301) | reads `Choices[0]` only (`chatcompletions.go:587-614`, `:729`); yields each text and refusal piece as a text delta (`:777-788`); at `[DONE]` yields the one `MessageItem` the reply makes, at most one (`:559-562`, `:697-701`) |
| F5 | Messages | `content_block_start`, `content_block_delta` and `content_block_stop` (measured: 0031-PLAN-native-streaming-on-the-other-wires.md:295-296) each name the block by its `index` (upstream: `<gitrepos>/opencode` at `4ce137b39e`, `packages/ai/test/tool-runtime.test.ts:577`); a text block has no id; a `tool_use` block's id is its call id | reads `index` (`messages.go:421`) into the block it names (`:467-476`); yields a `text_delta` as `{Type, Text}` (`:498-501`); one `MessageItem` per text block (`:392-415`), yielded at the block's stop (`:510-524`) or, never stopped, at `message_stop` (`:574-588`) |
| F6 | generateContent | `candidates[].content.parts[]` with `text`, `thought`, `thoughtSignature`, `functionCall` (its `id` optional); no part id or index (measured: 0031-PLAN-native-streaming-on-the-other-wires.md:302, :315) | yields each non-thought text part as a delta (`generatecontent.go:328-334`); joins consecutive text parts into one part (`:365-376`); at the `finishReason` chunk yields one `MessageItem` per joined text part (`:250-260`, `:344-348`) |
| F7 | Interactions | `step.start` and `step.delta` (measured: 0031-PLAN-native-streaming-on-the-other-wires.md:304) name the step by its `index`, which the decoder grows its steps by (`interactions.go:326-337`); a step has an `id` only as a function call (`:157`, `:219`) | reads `index` (`interactions.go:251`, `:310-315`, `:341-351`); yields a `model_output` step's text delta as `{Type, Text}` (`:350`); at `interaction.completed` yields one `MessageItem` per `model_output` step with text (`:196-206`, `:398-402`) |
| F8 | `Generate` fallback | none: a whole response | `responseEvents` yields each message's delta, then its item, one message at a time (`llmprovider/stream.go:71-89`) |
| F9 | Messages structured outputs | as F5 | `StructuredStream` drops the text deltas and turns the message item into the forced call; an item that is not one JSON object stays a message, with no delta (`llmprovider/internal/wire/messages/structured.go:153-180`) |
| F10 | Wrappers | none | `WithStreamRetry` retries only before the first event and yields each event as it came (`llmprovider/retry.go:326-347`); `NameRefusedStream`, `FinishStream`, `WarnOnDone`, the limit rule and `Collect` pass events through or read them (`git grep 'for ev, err := range'`); no production code outside the decoders and `responseEvents` builds an `Event` literal |
| F11 | Calls and reasoning | a call's argument deltas are never yielded (0031-MADR Q4; `responses.go:755`); a call carries `CallID` in its item | no event type is a call delta |

So the Responses wire names every message item and every text delta, by id or by `output_index`; Messages and Interactions name each by a position the server gives; Chat Completions, generateContent and the fallback name none, but each makes its message items in an order the decoder knows.

### gobble's use (its 0073 S16)

The check gobble's pass 3 needs, per stream, with `keyed` a set reset for each `Stream` call:

```go
case llmprovider.EventTextDelta:
    if ev.Text != "" {
        keyed[ev.ItemKey] = true
    }
case llmprovider.EventItem:
    if it, ok := ev.Item.(llmprovider.MessageItem); ok &&
        it.Role == llmprovider.RoleAssistant && it.Text != "" && !keyed[ev.ItemKey] {
        // show it.Text: no delta of this item came
    }
```

It replaces gobble's `recovered(it, streamed, shown)` (`llm/provider/provider.go:589-591` in gobble). On the probe, "Done. One." streamed for message 1 and "One." only in the terminal response, message 2's key was never keyed, so "One." is shown. On gobble's S13 shape (message A's deltas, no `.done`, message B whole, then A taken from the terminal), A's taken item carries A's delta key, so A is not shown twice. An empty `Text` delta does not count, so a message whose only delta was empty is still shown. A fake `Streamer` that sets no key gives every event the key `""`, which gobble's tests must allow for; that is gobble's to record.

## Decision Drivers

* **The owner's ruling holds on every wire.** "Match by item, not text" is met where the SDK can say which item a delta builds; a wire left without identity leaves gobble a second, text- or order-based guard.
* **Additive only.** No exported name changes; `make api-check` passes against `v1.34.0`; `tools/apidiff.py` lists only the new names.
* **No existing behaviour changes.** Event order, `Text`, `Item`, `Response`, `ReadStream`, `Generate` and every existing test and golden stay as they are.
* **Smallest surface that meets the need.** gobble needs text deltas and message items; anything wider is a choice for the owner.

## Considered Options

* A. One opaque key on `Event`, `ItemKey string`, set on text deltas and message items on every wire: the service's identity where it gives one, the decoder's position where it does not
* B. As A, plus the service's id on `MessageItem` (`ID string`)
* C. Raw wire identity on `Event`: `ItemID string` and `OutputIndex int`, set where the wire gives them; the caller builds its key

## Decision Outcome

Chosen option, pending OQ1: "A", because it is the one new name that lets a caller match a delta to its item by equality alone, on every wire, with no change to any item, any response or any existing test. B adds a field that every decoded `Output` then carries, so existing tests that compare an `Output` with a literal change, and the request encoders must decide whether to send it back. C leaves each caller to rebuild the Responses resolution (id, else `output_index`) and to know that four wires give no identity, and an `int` whose zero value is index 0 makes every `Event` literal outside the decoders claim item 0.

### D1. The key

`Event` gains `ItemKey string`. On the events the contract names (D2), it is a non-empty opaque string. Within one stream, equal keys name one item; a caller compares keys for equality and does not parse them. A key is not stable across streams, a resend, or a retry, and is not the service's id as sent. On every other event it is empty.

### D2. The contract

Within one stream, on every built-in provider and on `Stream`'s `Generate` fallback: every `EventTextDelta` carries the non-empty `ItemKey` of the message item its text belongs to, and the `EventItem` that yields that `MessageItem` carries the same key; two message items of one stream carry different keys unless the service gave both one id. A `MessageItem` event whose key no text delta of the stream carried is one whose text no delta of the stream showed, except in the out-of-scope cases IK17 and IK18.

*(2026-11-28, Amendment 3: on the Responses wire D2 now also holds past the bound and for events that name no item; its stated exceptions are IK17, IK18, IK23 and IK24. See "Amendment 3".)*

*(2026-11-28, Amendment 4: IK23 and IK24 now read as Amendment 4 words them. IK23 covers a message named by id alone on some events, a delta or its `output_item.added`, and by `output_index` alone on others, and, past the index bound, any event with an id and no index. IK24 covers nameless messages whose deltas come after a later bare announcement.)*

*(2026-11-28, release prep: IK24 also covers two interleaved nameless messages with no `output_item.added`, where no event names an id or an index. B's deltas take A's open anonymous key (`responses.go` `itemKeys.key`, lines 921 to 924 at `b808763`) until A's item is delivered. `Event.ItemKey`'s doc comment names the case.)*

### D3. What each wire sets

| Wire | Key of a text delta | Key of its message item |
| :--- | :--- | :--- |
| Responses | resolved from its `item_id` and `output_index` by IK2's rule | resolved from the item's `id` and its `output_index` (a `.done`) or its position in the terminal `output` (a taken item) by the same rule |
| Messages | `block:<index>`, the content block's `index` | the same, for the block's item at its stop or at `message_stop` |
| Chat Completions | `choice:0`, the one choice | the same: the reply has at most one message |
| generateContent | `part:<n>`, the joined part's place in the reply's parts after the delta's part is added | the same `n`, for the item made from part `n` |
| Interactions | `step:<index>`, the step's `index` | the same, for the item made from that step |
| `Generate` fallback | `out:<n>`, the message's place in `Response.Output` | the same |

The forms are internal: the doc comment says the key is opaque, and only the tests read a form.

### Consequences

* Good, because gobble's S16 is met by equality on one field, on every wire, with no fallback guard.
* Good, because the S13 shape improves: a message whose deltas came and whose `.done` did not is never shown twice, whatever came between.
* Good, because no item, response, golden or existing test changes; `v1.35.0` is a minor release.
* Neutral, because the key is per stream only: a caller that stores items and wants identity across turns gets none from this.
* Bad, because every wire's stream reader carries a little more state (a key per message item and, on Responses, two small bounded maps), and each wire's decoder must keep its key logic in step with its item logic.

### Confirmation

The PLAN's tests, one per decided row, each with a plant caught only by its own test; the probe (IK10) as an SDK-side test; `tools/apidiff.py v1.34.0` listing only `Event.ItemKey`; `make api-check`; the existing suite unchanged and green; `make records-check` and `tools/recordlint.py` on this pair.

## State Table

Rows IK1 to IK22. A row marked "(OQn)" is written for that case's recommended option; the note says what another option changes.

| Row | Condition | Status | Outcome | Test |
| :--- | :--- | :--- | :--- | :--- |
| IK1 | The new name (OQ1) | open: OQ1 *(decided 2026-11-27, Amendment 1)* | `Event.ItemKey string` (D1); no other exported change. Under OQ1 (b), also `MessageItem.ID`; under (c), `Event.ItemID` and `Event.OutputIndex` in its place | `tools/apidiff.py v1.34.0` lists exactly the new names; `make api-check` |
| IK2 | Responses: the key of a text delta and of a message item (`.done` or taken from the terminal) | decided | One rule for both, from the event's id (a delta's `item_id`, an item's `id`) and its index (a delta's or `.done`'s `output_index`, a taken item's terminal position): (1) an id already bound gives its key; (2) else an id whose index is bound to a key an id-less event made takes that key, and binds the id to it; (3) else an id makes `id:<id>`, binding the id, and the index when unbound; (4) else an index bound gives its key, an unbound one makes `at:<n>` and binds it; (5) else, with neither, the latest `output_item.added` message's key, or `at:-` with none. Bindings come from message items and text deltas only | `TestItemKey_Responses_0097`, cases: `item_id` on the delta and an id on the `.done` (clauses 1, 3); an id-less `added`, deltas with `output_index` only, then a `.done` with an id (clause 2); a taken item with no id at its position (clause 4); neither on the delta (clause 5). Clause 4 after an `added` with an id is IK11's test |
| IK3 | Responses: past `wire.MaxStreamIndex` bindings | decided | no more bindings are made; an event's key is its clause-3 or clause-4 form unbound, still non-empty. The maps stay bounded as 0092's are (ST33) | `TestItemKey_ResponsesBound_0097` |
| IK4 | Messages | decided | D3's `block:<index>` on the `text_delta` and on its block's `MessageItem`, at `content_block_stop` and at `message_stop` for a block never stopped (0095-MADR FU01) | `TestItemKey_Wires_0097`, Messages route: two text blocks around a thinking block; and one never stopped |
| IK5 | Chat Completions | decided | `choice:0` on every content and refusal delta and on the one `MessageItem` | `TestItemKey_Wires_0097`, Chat Completions route |
| IK6 | generateContent | decided | `part:<n>` on the delta and on the item from joined part `n`; two text parts split by a call are two items with two keys | `TestItemKey_Wires_0097`, generateContent route: text, call, text |
| IK7 | Interactions | decided | `step:<index>` on a `model_output` step's text delta and on its item | `TestItemKey_Wires_0097`, Interactions route: thought, text, call, text |
| IK8 | The `Generate` fallback | decided | `out:<n>`, the message's place in `Response.Output`, on its delta and its item | `TestStream_FallbackItemKey_0097` |
| IK9 | Which events carry a key (OQ2) | open: OQ2 *(decided 2026-11-27, Amendment 1)* | `EventTextDelta` and the `EventItem` of a `MessageItem`; every other event's `ItemKey` is empty. Under OQ2 (b), reasoning deltas and reasoning items too; under (c), every `EventItem` | `TestItemKey_Wires_0097` checks every other event's key is empty |
| IK10 | The probe: message 1 streamed "Done. One." with its `.done`; message 2, "One.", only in the terminal response | decided | the delta and message 1's item share a non-empty key; message 2's item has a different non-empty key no delta carried; gobble's check (Context, "gobble's use"), run over the events, shows "One." alone | `TestItemKey_Probe_0097` (Responses), the deltas carrying `item_id` |
| IK11 | 0092's M1: an `added` with an id, deltas with `output_index` only, no `.done`, the message only in the terminal | decided | the taken item carries the deltas' key; gobble's check (Context, "gobble's use") shows nothing more | `TestItemKey_M1_0097` |
| IK12 | gobble's S13 shape: message A's deltas, no `.done`; message B's deltas and `.done`; A taken from the terminal | decided | A's taken item carries A's delta key, B's items B's; gobble's check (Context, "gobble's use") shows nothing more | `TestItemKey_S13_0097` |
| IK13 | Structured outputs on Messages | decided | the text deltas are dropped as today; an item turned into the call has its key cleared (IK9: a call carries none); an item left a message keeps its key, which no delta carried, so gobble's check (Context, "gobble's use") shows it | `TestStructuredStream_ItemKey_0097` |
| IK14 | Wrappers between the decoder and the caller | decided | each passes the key through unchanged (F10) | `TestItemKey_Wires_0097` runs through each route's provider, so through its wrappers, and through `WithStreamRetry` for one route |
| IK15 | Contract strength (OQ3) | open: OQ3 *(decided 2026-11-27, Amendment 1)* | D2 as written: every wire and the fallback. Under OQ3 (b), set only where the wire names the item (Responses, Messages, Interactions), empty elsewhere; under (c), Responses only | `TestItemKey_Wires_0097` over every route, and IK8 |
| IK16 | Existing behaviour | decided | unchanged: event order and count, `Text`, `Item`, `Response`, `ReadStream`, `Generate`, logs. No existing `_test.go` or golden changes; among those that must pass untouched: `TestEvents_Goldens` (`responses/events_0031_test.go:45`), every `TestTerminalFill_*_0092`, every `TestCutAnswer_*_0088` (`providers/cut_answer_0088_test.go`), `TestStream_Fallback*` (`stream_test.go:24-79`), `TestStructuredStream_0034` (`messages/structured_0034_test.go:105`), the `llmtest` conformance runs | the whole suite at the base and after; `git diff --stat <base> -- '*_test.go'` lists only new files |
| IK17 | Text that reaches an item with no delta inside a keyed item: a Messages `content_block_start` or an Interactions `step.start` carrying text, which no measured stream sent (F5, F7); Chat Completions content and refusal both sent, the item keeping the content | out of scope | the item carries the key its deltas carried, so a caller treats its text as shown; unchanged from today's data, and no measured stream does it | none |
| IK18 | A service that gives two message items one id, or a generateContent part with both text and a call | out of scope | the two share a key (the first is a malformed stream); the part's text has a key no delta carried, so a caller shows it, which is right, since no delta showed it | none |
| IK19 | Allocation per delta | decided | a key is made once per item and reused; a delta adds no allocation for its key | `TestItemKey_NoAllocPerDelta_0097`: `testing.AllocsPerRun` over a Responses stream of 10 and of 1,000 deltas to one item; the difference between the two is no larger than at the base, which the PLAN measures before the change |
| IK20 | The `llmtest` harness | decided | unchanged: the contract is pinned by this repository's route tests, so a third-party `Streamer` run through `llmtest` is not held to it | none: no change |
| IK21 | The changelog and docs | decided | `CHANGELOG.md` `[Unreleased]` gains an **Added** entry; the doc comments of `Event`, `EventTextDelta`, `EventItem`, `Stream` and each wire's `Events`, and `docs/architecture.md`'s stream paragraph, say what the key is and where it comes from | `make docs-check changelog-check markdownlint links-check` |
| IK22 | The release | decided | additive, so a minor release; the owner tags `v1.35.0` with 0095, 0096 and this record's changes under it. No tag here | none |

## Open Cases

*(2026-11-27: all three answered, (a) each; see Amendment 1.)*

### OQ1. The exported shape

* **(a) `Event.ItemKey string` alone (recommended).** One name; an opaque per-stream key. Cost: a caller that keeps only `Response.Output` gets no identity from it; gobble does not need one.
* **(b) `Event.ItemKey` and `MessageItem.ID string`, the service's id.** Gives identity on the response too. Cost: every decoded `Output` on Responses carries ids, so existing tests that compare an `Output` with a literal change (breaking IK16), and each request encoder must decide whether to send `ID` back when the item is replayed; the other wires would leave it empty.
* **(c) `Event.ItemID string` and `Event.OutputIndex int`, the wire's raw identity.** No synthesis in the SDK. Cost: two names; each caller rebuilds IK2's rule; Chat Completions, generateContent and the fallback give nothing, so gobble keeps a second guard; and `OutputIndex`'s zero value is index 0, so an `Event` built without it names item 0.

### OQ2. Which events carry the key

* **(a) Text deltas and message items (recommended).** What gobble's S16 needs. Cost: a later need for reasoning identity is another additive change.
* **(b) Also reasoning deltas and reasoning items.** Lets a caller show a reasoning summary recovered from the terminal response, which gobble does not show today (its `provider.go:471-472`). Cost: Chat Completions makes several reasoning items from `reasoning_details` while its reasoning deltas come from `reasoning_content` (`chatcompletions.go:542-557`, `:766-772`), so a rule for which item a delta builds is needed; about one more test and plant per wire.
* **(c) Every `EventItem`, calls included, and both delta kinds.** Uniform. Cost: the held calls (`wire.HeldCalls`, `finish.go:111`, `:125`; Messages' `callHold`) carry keys; a call already has `CallID`, and no call delta exists to match (F11).

### OQ3. How strong the contract is

* **(a) Every wire and the fallback, keys synthesised where the wire gives none (recommended).** D2 as written; gobble needs one guard. Cost: the synthesis code on four readers and the fallback.
* **(b) Only where the wire names the item: Responses, Messages and Interactions; empty elsewhere.** Less code. Cost: gobble keeps its order or text guard for an empty key, which is the guard the owner ruled out, on Chat Completions and generateContent, and the probe is met only on the named wires.
* **(c) Responses only, the one wire that yields an item no delta built (0092-MADR D1).** Least code. Cost: as (b), and a Messages structured item left a message (IK13) arrives with an empty key; a caller that reads an empty key as "had deltas" hides text no delta showed.

## More Information

* gobble-cli 0073-MADR Amendments 2 and 3 (rows S16, S17) and 0073-PLAN deviation 2 and its hold: the rulings and the probe.
* 0092-MADR D1, D2, ST11, ST33: the terminal fill, its pairing, and its bound, which IK2 and IK3 follow.
* 0031-MADR D2, D4, Q4, and 0031-PLAN-native-streaming-on-the-other-wires.md's measured shapes: the event model and the wire facts F4 to F7.

## Amendment 1 (2026-11-27): the owner's answers to OQ1 to OQ3

The owner chose among the open cases, relayed by the coordinator, quoted exactly with their labels:

* OQ1: **"One opaque key on events (Recommended)"**. Only `Event.ItemKey string`.
* OQ2: **"Text deltas and message items (Recommended)"**.
* OQ3: **"A key on every wire (Recommended)"**.

| Row | Condition | Status | Outcome | Test |
| :--- | :--- | :--- | :--- | :--- |
| IK1 | The new name | decided: "One opaque key on events (Recommended)" | `Event.ItemKey string` (D1), and no other exported change; `MessageItem` is unchanged | `tools/apidiff.py v1.34.0` lists only `Event.ItemKey`; `make api-check` |
| IK9 | Which events carry a key | decided: "Text deltas and message items (Recommended)" | `EventTextDelta` and the `EventItem` of a `MessageItem`; every other event's `ItemKey` is empty, reasoning deltas, reasoning items and calls included | `TestItemKey_Wires_0097`, subtest `IK9`: every other event's key is empty |
| IK15 | Contract strength | decided: "A key on every wire (Recommended)" | D2 as written: a non-empty key on every built-in provider's stream and on `Stream`'s `Generate` fallback, synthesised by D3 where the wire gives no identity | `TestItemKey_Wires_0097` over all five routes, and `TestStream_FallbackItemKey_0097` |

No row is open; the record is `accepted`. Options (b) and (c) of each case are not built.

## Amendment 2 (2026-11-27): IK19's bounds, the coordinator's call

The build found that IK19's test as written could not see its plant. At the base each delta cost one allocation for its decode struct, which the build removes, so a key made on every delta (P19) brings the difference back to the base's 992, which the bound "no larger than at the base" admits. The race detector also allocates about once a delta of its own, so the base's plain figure fails under `-race` with no key allocated. Measured as the difference between 1,000 deltas and 10: the base 992 plain and 1,996 under `-race`; the build 2 and 975 to 1,017; the build with P19 992 and 1,963 to 1,992 (0097-PLAN, deviation 1). IK19's outcome is unchanged. The coordinator ruled the bound test design and theirs to decide: option (1), tightened so that P19 is caught in both modes. This amends IK19's test.

| Row | Condition | Status | Outcome | Test |
| :--- | :--- | :--- | :--- | :--- |
| IK19 | Allocation per delta | decided (test amended 2026-11-27, the coordinator's call) | a key is made once per item and reused; a delta adds no allocation for its key | `TestItemKey_NoAllocPerDelta_0097`: `testing.AllocsPerRun` over a Responses stream of 10 and of 1,000 deltas to one item; the difference is at most 10 in a plain build and at most 1,500 with the race detector, the bound chosen by the `race` build tag in two test files; the test runs in both modes, and P19 fails it in each |

## Amendment 3 (2026-11-28): three Responses cases fixed in the SDK, the owner's ruling

The review of pass 1 found three Responses cases that break D2's promise, a delta and its item carrying one key and each message its own. (a) Past `wire.MaxStreamIndex` bindings, deltas named by `output_index` took `at:<n>` and the `.done` took `id:<id>` (IK3 as written). (b) A delta with no `item_id`, no `output_index` and no earlier `output_item.added` took `at:-`, which its item did not carry, and which a second such message shared. (c) An `output_item.added` with no id and no `output_index` took the previous message's key, so two such messages shared one. The owner ruled, relayed by the coordinator and quoted exactly:

* **"Fix them in the SDK"**.

IK2's rule becomes, for each message event with its id (none or one) and index (none or one): **find**, else **adopt**, else **make**.

* **Find:** (1) an id already bound gives its key. (2) Else an index already bound gives its key when the event has no id, or the index was bound by an event with no id, or the ids are past the bound; an id is bound to it while there is room.
* **Adopt:** a message item, from a `.done` or taken from the terminal, that finds nothing takes the oldest open anonymous key (below), and binds its id and index to it.
* **Make:** (3) an id makes `id:<id>` while ids can be bound, binding it, and the index when unbound. (4) Else an index makes `at:<n>`, bound while there is room, so past the bound both sides key by position without the maps. (5) With neither, a delta takes the open message's key: the latest announced message's, or the anonymous one an earlier such delta made. An `output_item.added` with neither, or such a delta with no message open, makes a new anonymous key, `new:<n>`, which opens and joins a first-in, first-out list of open anonymous keys. A delivered message item closes its key.

The maps and the list each stay bounded at `wire.MaxStreamIndex`. Bindings still come from message items and text deltas only. The rows below amend IK2 and IK3 and add IK23 to IK27.

| Row | Condition | Status | Outcome | Test |
| :--- | :--- | :--- | :--- | :--- |
| IK2 | Responses: the key of a text delta and of a message item | decided: "Fix them in the SDK" | the rule above | `TestItemKey_Responses_0097`, its cases as before |
| IK3 | Responses: past `wire.MaxStreamIndex` bindings | decided: "Fix them in the SDK" | no more bindings are made; an event with an index keys by `at:<n>` on both sides, a delta named by `output_index` and its `.done` named by id and index alike; the maps stay bounded | `TestItemKey_ResponsesBound_0097`: the late message's deltas and its `.done` share one key; and, on `itemKeys` itself, twice the bound of ids and indexes leave each map at the bound |
| IK23 | Past the bound, an event with an id and no `output_index` | out of scope | it takes `id:<id>`, unbound, so a delta named by `item_id` alone and its item named by index may differ. No measured stream sends a delta with `item_id` and no `output_index` (F1), and the bound is reached only past 4,096 items | none |
| IK24 | Messages named by neither id nor index whose items are delivered out of the order they were announced or streamed in | out of scope | an item that finds nothing takes the oldest open anonymous key, so two such items swap keys, and an item of another message that finds no binding while one is open takes it; with nothing naming them, no rule can tell them apart | none |
| IK25 | (b) deltas with no `item_id`, no `output_index` and no message open, then the item | decided: "Fix them in the SDK" | the deltas make an anonymous key and the item adopts it; a second such message makes its own | `TestItemKey_Anonymous_0097`, case (b), red before the fix |
| IK26 | (c) an `output_item.added` with no id and no `output_index`, its deltas naming neither, then the item | decided: "Fix them in the SDK" | each such message has an anonymous key of its own, which its item adopts, whether the first is delivered before the second is announced or after | `TestItemKey_Anonymous_0097`, case (c), in order and interleaved, red before the fix |
| IK27 | A delta's `item_id` with a JSON escape, or `null` | decided (the coordinator's review note) | an escaped id is decoded and matches the plain id of its item; `null` is no id | `TestItemKey_DeltaID_0097`: an `item_id` with a `\u` escape under clause 1; `"item_id":null` with an `output_index` |

## Amendment 4 (2026-11-28): pass 3, the delta check's two gaps, the owner's ruling

The delta check on pass 2 found two gaps in Amendment 3's rule. First, "make" chose `id:<id>` while ids could be bound, so when the indexes filled first, as after more than 4,096 messages with no id, an item with an id took `id:<id>` while its deltas, named by `output_index` alone, took `at:<n>`. Second, `bindID`'s own bound had no test. The owner ruled, relayed by the coordinator and quoted exactly:

* **"Allow a narrow third pass (Recommended)"**.

Amendment 3's make clause (3) is amended to read: an id makes `id:<id>` when the event has no index or indexes can still be bound, binding the id and the index. So the id form is chosen only where the index is bound beside it, and an item and the deltas named by its index agree whichever map fills first. IK3's test gains that ordering and a check of `bindID`'s bound. IK23 and IK24 are worded as the code behaves, and D2's exceptions read with them.

| Row | Condition | Status | Outcome | Test |
| :--- | :--- | :--- | :--- | :--- |
| IK3 | Responses: past `wire.MaxStreamIndex` bindings, either map first | decided: "Allow a narrow third pass (Recommended)" | as Amendment 3, and with the indexes full and the ids not, an item with an id and an index keys by `at:<n>`, as its deltas named by `output_index` do; new ids bound at an index bound earlier leave `byID` at the bound | `TestItemKey_ResponsesBound_0097`: the indexes filled first by 4,096 messages with no id, then a message with an id; and, on `itemKeys`, twice the bound of new ids at one index bound with no id |
| IK23 | A message some of whose events name it by id alone and others by `output_index` alone: a delta with `item_id` and no `output_index`, or an `output_item.added` with an id and no `output_index`, beside events named by index; and, past the index bound, any event with an id and no index | out of scope | the id-alone events take `id:<id>` and the index-alone events `at:<n>`, so they may differ. No measured stream names a message one way on some events and the other way on others (F1, F2) | none |
| IK24 | Messages named by neither id nor index: items delivered out of the order they were announced or streamed in, or deltas that arrive after a later bare `output_item.added` | out of scope | an item that finds nothing takes the oldest open anonymous key, and a delta naming nothing takes the latest open one, so two such messages may swap keys, or one may take the other's; an item of another message that finds no binding while one is open takes it. With nothing naming them, no rule can tell them apart. *(2026-11-28, release prep: this includes two messages with no id, no index and no `output_item.added` whose deltas interleave: B's deltas take A's open key until A's item is delivered; see D2's note.)* | none |

*(2026-11-29: IK23 and IK24, the nameless case included, stay stated exceptions by the owner's ruling "Leave them as stated exceptions (Recommended)"; see [0099-MADR-clear-the-sdk-follow-ups-after-v1-35-0.md](0099-MADR-clear-the-sdk-follow-ups-after-v1-35-0.md) F11.)*
