---
status: accepted
date: 2026-11-28
decision-makers: repository owner
consulted: "the owner's ruling of 2026-11-28, relayed by the coordinator and quoted below; gobble-cli's 0074-MADR-leave-room-for-reasoning-in-the-title-cap.md (untracked in that tree at 68cc159, read only) and gobble-cli at 68cc159, read only; OpenAI's reasoning guide, read 2026-11-28; one public read of https://models.dev/api.json on 2026-11-28, effort lists and option types only; docs/reports/0062-REPORT-thinking-refusals.md; this repository at 277fc9d, read only"
informed: "every caller that sets Reasoning; gobble-cli, whose v0.12.0 maps its off and minimal levels onto the new names"
---

<!-- markdownlint-disable MD013 MD024 -->

# Send None and Minimal Reasoning Efforts

Associated PLAN: [0098-PLAN-send-none-and-minimal-reasoning-efforts.md](0098-PLAN-send-none-and-minimal-reasoning-efforts.md)

Extends [0062-MADR-learn-thinking-parameters-from-refusals.md](0062-MADR-learn-thinking-parameters-from-refusals.md) D3's ladder below `low`. Every effort from `low` to `max` keeps D3 exactly as written.

*(2026-11-28, amendment 1, at the end of this record: the owner answered OQ1 to OQ4, which decides EN20, EN21, EN25 and EN27. OQ4's measurement ran. OpenAI and Gemini refused `none` in forms the SDK reads. xAI refused it in a form no matcher reads, now row EN34 and question OQ5, so the record stays `proposed`. The text above is unchanged.)*

*(2026-11-28, amendment 2, at the end of this record: the owner answered OQ5 with "Send 'none' only when listed (Recommended)", which decides EN34. Every row is decided, so the record is `accepted`.)*

## Context and Problem Statement

gobble's `off` thinking level does not turn reasoning off on GPT-5.6. gobble maps `off` to a nil `Reasoning` (E48), and every SDK wire then sends no reasoning setting (E10 to E12), so the service's default applies. OpenAI's reasoning guide, read 2026-11-28: "If you omit `reasoning.effort`, GPT-5.6 defaults to `medium` in both modes." gobble also sends its `minimal` level as `low` (E49), because the SDK has no `minimal`.

The coordinator asked the owner: "'thinking off' isn't sent as off. On GPT-5.6 (models listing none, low, medium…), gobble's 'off' sends no reasoning setting, so the model reasons at its default, medium … Should the SDK send the model's real lowest setting?"

### The owner's ruling (2026-11-28)

Quoted exactly: **"Yes, send none/minimal in SDK v1.35.0 (Recommended)"**.

### The SDK's effort API today (277fc9d)

* **Exported names.** `llmprovider.Effort` is a string type with five constants, `EffortLow` to `EffortMax` (E1). `Effort.valid` accepts those five only (E2), and `Reasoning.check`, which request validation and `WithReasoning` both run, refuses any other value with `ErrInvalidRequest` (E3). So a caller cannot send `"none"` or `"minimal"` today: it is refused before the network.
* **"No reasoning" is a nil `Reasoning`.** The doc comment says "A nil *Reasoning on a Request means none" (E4), but every wire reads nil as "send no reasoning setting", which is the service's default, not off (E10 to E12 for OpenAI; the same shape on every provider). A request's nil also falls back to `WithReasoning`'s value, so a caller with a provider default cannot turn reasoning off for one request.
* **The ladder.** `wire.Ladder` orders `low < medium < high < xhigh < max` (E5); an effort outside that order has no rungs and is left out of the request (E6). Every provider runs its effort through `Learner.Effort`, which calls the ladder over the model's facts and the refusals learned (0062-MADR D2, D3).
* **The facts already carry `none` and `minimal`.** models.dev's effort values become `ModelReasoning.Efforts` as given, its null as `"none"` (E27); the field's comment says `llmprovider.Effort` holds them "without constants" (E28). xAI's listing is read the same way (E30). Anthropic's listing names `low` to `max` only (E29).
* **Refusal lists drop them.** A refusal's list is read by `effortsOf`, which keeps only values in the ladder's order (E8), though `none` and `minimal` are known effort words (E7). `TestEffortLists_0062` pins that drop (E31, E32).

### How each wire sends an effort today

| Wire | Providers and routes | Field | Off today | Evidence |
| :--- | :--- | :--- | :--- | :--- |
| Responses | `openai` (key, ChatGPT session, plan session), `grok`, OpenCode's responses route, `chatcompat` with `WithResponses` | `reasoning.effort`; `openai` and OpenCode add `summary: "auto"` | nil: no `reasoning` | E10 to E15 |
| Chat Completions | `chatcompat`, `huggingface`, `ollama`, OpenCode's chat route, `kilo` (`reasoning_effort` models), `together` | `reasoning_effort` | nil: no field | E16 |
| Kilo's `reasoning` route | `kilo` models that take `reasoning` | `reasoning: {"effort": e}`, else `{"enabled": true}` when the ladder leaves none | nil: no object | E25, E52 |
| Together | `together` | `reasoning: {"enabled": true}` plus `reasoning_effort` | nil: neither | E26 |
| Messages | `claude`, OpenCode's messages route | `thinking` (`adaptive` with `output_config.effort`, or `enabled` with `budget_tokens`); a budget for `low` is 1,024, else 4,096 | nil: no `thinking`, and the request counts as not thinking for forced tool choice | E17 to E21 |
| generateContent | OpenCode's google route | `thinkingConfig.thinkingLevel`, or `thinkingBudget` (1,024 for `low`, else 4,096) | nil: no `thinkingConfig` | E22, E23 |
| Interactions | `gemini` | `generation_config.thinking_level`; no budget | nil: no level | E24 |

### What the services take (recorded refusals, 0062-REPORT)

| Wire | Model | Listed values | Evidence |
| :--- | :--- | :--- | :--- |
| Responses (OpenAI) | `gpt-6-luna` | `none`, `minimal`, `low` … `max` | E35 |
| Responses (OpenCode Zen) | `gpt-5.5` | `none`, `low`, `medium`, `high`, `xhigh` | E36 |
| Responses (OpenAI) | `gpt-4.1-mini` | refuses the field: `unsupported_parameter` | E37 |
| Responses (xAI) | `grok-4.3` | no list: "Invalid reasoning effort." | E43 |
| Interactions | `gemini-3.8-flash` | `minimal`, `low`, `medium`, `high`; no `none` | E38, E47 |
| Chat Completions (Hugging Face) | `DeepSeek-V4.1-Flash` | `minimal` … `max`, and `none` | E39 |
| Kilo `reasoning.effort` | `openai/gpt-6-luna` | `none`, `minimal`, `low` … `max` | E40 |
| Together | `openai/gpt-oss-120b` | accepts any value, `bogus` included | E41 |
| Ollama | `gpt-oss:20b` | `minimal` … `max`, and `none` | E42 |
| Messages | Claude | `low`, `medium`, `high`, `xhigh`; no `none` | E44 |

OpenAI's guide (2026-11-28) adds: supported values "can include `none`, `minimal`, `low`, `medium`, `high`, `xhigh`, and `max`"; some models reject `none` ("GPT-6.2 Astra and GPT-6.2 Sol … reject requests that set `reasoning.effort` … to `none`"); "check the relevant model page".

### What the models list (models.dev, read 2026-11-28)

| Provider | Effort lists among reasoning models |
| :--- | :--- |
| `openai` | 16 list `none` (`gpt-5.6-luna`: `none, low, medium, high, xhigh, max`; `gpt-5.5`: `none … xhigh`); 3 start at `minimal` (`gpt-5-mini`: `minimal, low, medium, high`); 10 start at `low` (`o3`: `low, medium, high`); 3 start at `medium`; 1 lists `high` only; 13 do not reason (`gpt-4.1`) |
| `xai` | 1 lists `none`; 4 start at `low` |
| `anthropic` | none lists `none`; 5 list efforts with no `toggle` option (`claude-opus-5-5`, `claude-sonnet-5-5`, `claude-fable-5`, `claude-fable-5-1`, `claude-fable-5-2`), 13 have a `toggle` |
| `google` | none lists `none`; 9 start at `minimal`; 2 have a budget and a toggle, 1 a budget alone |

The SDK reads a `toggle` option as `ModelReasoning.Toggle`, and marks it known whenever the entry has options (E53); Anthropic's own listing sets it from `thinking.types.disabled` (E54). So "the facts say this model's thinking cannot be turned off" is already in `ModelInfo`.

## Decision Drivers

* The ruling: an off request sends the model's real lowest setting, `none` or `minimal` where that is it, in v1.35.0.
* Additive: a caller that changes nothing sends exactly what it sends today; only new names are exported (the standards guide's R42, R48).
* The model's facts decide, then what it refused, then the request (0062-MADR D2), with no rule of model names.
* No new request where the facts answer; where they do not, the existing refusal-learning path (0062-MADR D4 to D6) and its bound of 7 sends.
* gobble's v0.12.0 can map `off` and `minimal` one-to-one.

## Considered Options

* A. Two new constants, `EffortNone` and `EffortMinimal`, below `low` on the ladder, which steps up from them; a nil `Reasoning` unchanged
* B. A nil `Reasoning` sends the model's lowest setting; no new names
* C. A separate switch, `Reasoning.Off bool`, that each wire maps to its off

## Decision Outcome

Chosen option: "A. Two new constants below `low`, stepping up; nil unchanged", because it is additive, it uses the vocabulary the services and the facts already use (E7, E27, E35 to E42), and the ladder and the learner carry it to every wire with one rule. B changes every existing caller's requests, including callers that never asked about reasoning and non-reasoning models (E37). C adds a field whose meaning overlaps `Effort` and still needs a lowest-effort rule.

Four cases are open below (OQ1 to OQ4), so this record is `proposed`.

### The rule

1. `EffortNone` (`"none"`) and `EffortMinimal` (`"minimal"`) are `Effort` constants, accepted by request validation and `WithReasoning`.
2. The ladder's order becomes `none < minimal < low < medium < high < xhigh < max`.
3. `none` and `minimal` step **up** only: `none` tries `none`, `minimal`, `low`, `medium` … in turn; `minimal` tries `minimal`, `low`, `medium` …, never `none`. An effort the facts do not list (when they list efforts) or the model refused is skipped, as today. So a request for `none` is sent the lowest effort the model takes.
4. An effort from `low` to `max` never steps down to `minimal` or `none`: its rungs are exactly 0062-MADR D3's.
5. A model whose facts say it does not reason is sent no reasoning setting for `none`, and no warning: it is already off.
6. A request for `none` that ends with nothing sent (the model refused the field) carries no `WarningEffortDegraded`.

### Consequences

* Good, because GPT-5.6 is sent `"effort": "none"` when the caller asks `EffortNone`, and `gpt-5-mini` is sent `"minimal"`, with no request added when the facts are known.
* Good, because existing callers see no change on the wire: no golden changes.
* Neutral, because a model whose lowest effort is `low` or `medium` is sent that, with `WarningEffortDegraded`; for a model whose lowest is `medium` this is the service's default made explicit.
* Bad, because with no facts a request for `none` to a model that refuses it costs a refused request first (one per process and model, learned), or more where the refusal lists nothing (xAI: `none`, then `minimal`, then `low`).
* Bad, because a refusal of `none` in a form 0062 did not record is returned as an error (OQ4).
* Bad, because the Messages and generateContent budget wires have no `none` value, so "lowest" needs a per-wire rule (OQ1, OQ2).

### Confirmation

* The PLAN's tests, one per decided row, each new name's red taken from its plants on a scratch clone.
* `tools/apidiff.py` from the build's base to the tree shows exactly `EffortNone` and `EffortMinimal` added.
* No existing golden changes; the new goldens are the two scenarios EN28 names.
* `python3 -B tools/claims.py` on this record passes, with planted false rows caught.
* An independent review (`code-reviewer`) of the build finds no blocker.

## State Table

| Row | Input or state | Status | Outcome | Decided by | Test, and its plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| EN1 | A caller asks `EffortNone` for a model whose facts list `none` (`gpt-5.6-luna`) | decided *(2026-11-28: the owner's ruling)* | `none` sent, no warning | "Yes, send none/minimal in SDK v1.35.0 (Recommended)" | `TestEffortNone_Responses_0098`, listed case; plant: `none` left out of the ladder's order |
| EN2 | `Reasoning.Effort` `"none"` or `"minimal"` in a request or `WithReasoning` | decided | accepted; was `ErrInvalidRequest` (E3) | the ruling; rule 1 | `TestEffort_NoneMinimal_0098`; plant: `valid` without `EffortNone` |
| EN3 | No `Reasoning` and no `WithReasoning` (nil) | decided | unchanged on every wire: no reasoning setting, the service's default | driver "additive" | every existing golden unchanged under `TestWireGoldens`; plant: nil read as `EffortNone` in `openai` |
| EN4 | `EffortNone` with `Budget > 0` in the same `Reasoning` | decided | `ErrInvalidRequest` before the network, from request validation and from `WithReasoning` | the contradiction has no wire form | `TestEffort_NoneMinimal_0098`, budget case; plant: the check removed |
| EN5 | A request's `EffortNone` while `WithReasoning` names an effort or a budget | decided | the request's `none` wins; `WithReasoning`'s budget is not applied | the request outranks the option, as every provider's effort fallback does (E10, E17) | `TestEffortNone_Fallback_0098` on `openai` and `claude`; plant: `claude` takes the option's budget |
| EN6 | The ladder for `none` | decided | `none`, `minimal`, `low`, `medium`, `high`, `xhigh`, `max`, less the unlisted (facts known) and the refused | rule 3; the ruling's "real lowest setting" | `TestLadder_NoneMinimal_0098`; plant: `none`'s rungs step down past the order's start |
| EN7 | The ladder for `minimal` | decided | `minimal`, `low`, `medium` …; never `none` | rule 3: `minimal` asks for some reasoning | `TestLadder_NoneMinimal_0098`; plant: `none` among `minimal`'s rungs |
| EN8 | The ladder for `low` to `max` | decided | 0062-MADR D3's rungs exactly; never `minimal` or `none` | rule 4 | `TestLadder_Rungs_0062` unchanged (E33), plus a `TestLadder_NoneMinimal_0098` row: `low`, listed `none` and `medium`, sends `medium`; plant: lower rungs taken from the whole order |
| EN9 | `EffortNone`, facts list no `none`, lowest `minimal` (`gpt-5-mini`) | decided | `minimal` sent, `WarningEffortDegraded` "reasoning effort none is not offered for gpt-5-mini; sent minimal" | the ruling | `TestEffortNone_Responses_0098`, minimal case; plant: the warning dropped |
| EN10 | `EffortNone`, lowest listed `low` (`o3`) or `medium` | decided | that effort sent, with the warning | the ruling | `TestEffortNone_Responses_0098`, low and medium cases; plant: an empty ladder sends nothing |
| EN11 | `EffortMinimal`, facts list `minimal` | decided | `minimal` sent, no warning | the ruling | `TestEffortMinimal_0098`; plant: `minimal` left out of the order |
| EN12 | `EffortMinimal`, facts list no `minimal` (`gpt-5.6-luna`) | decided | `low` sent, with the warning | rule 3 | `TestEffortMinimal_0098`; plant: `minimal` steps to `none` |
| EN13 | `EffortNone` or `EffortMinimal`, no facts | decided | sent as asked; a refusal in a recorded form is learned and the request resent up the ladder, at most 7 sends (0062-MADR D5), with `WarningReasoningLearned` | rule 3; 0062-MADR D4 | `TestEffortNone_Learned_0098`: Responses `unsupported_value` with a list, xAI's "Invalid reasoning effort.", Interactions' level form; plant: the matcher's list dropped |
| EN14 | `EffortNone`, the facts say the model does not reason (`FieldReasoning` known, `Supported` false: `gpt-4.1`) | decided | no reasoning setting, no warning, no request added | rule 5 | `TestEffortNone_NotReasoning_0098`; plant: the check removed (the body carries `none`) |
| EN15 | `EffortNone`, no facts, the model refuses the field (`unsupported_parameter`, E37) | decided | learned as today (E9); resent with no reasoning setting; `WarningReasoningLearned`, no `WarningEffortDegraded` | rule 6 | `TestEffortNone_Learned_0098`, field case; plant: the degraded warning kept |
| EN16 | A refusal that lists `none` or `minimal` | decided | kept among the efforts learned for the model; `TestEffortLists_0062`'s "quoted" and "plain" rows change to expect `[none low high]` and `[minimal medium max]` (E31, E32) | rule 2: the list feeds the ladder for `none` | the two changed rows; plant: `effortsOf` keeps the old order |
| EN17 | `WithReasoningRefusals` passes back a refusal of `none` or `minimal` | decided | never sent for that model, as any refused effort | 0062-MADR D6 | `TestEffortNone_Learned_0098`, passed case; plant: passed refusals ignored |
| EN18 | Responses wire: `openai` (key, ChatGPT session, plan session), `grok`, OpenCode's responses route, `chatcompat` `WithResponses` | decided | `reasoning.effort` is the effort sent; where the effort sent is `none`, `openai` and OpenCode send no `summary` (no reasoning to summarise); any other effort keeps `summary: "auto"` | rules 1 to 3 | `TestEffortNone_Responses_0098` on each provider; goldens `effort-none`, `effort-minimal`; plant: `summary` kept under `none` |
| EN19 | Chat Completions `reasoning_effort`: `chatcompat`, `huggingface`, `ollama`, OpenCode's chat route, `kilo`'s `reasoning_effort` models | decided | `reasoning_effort` is the effort sent (E39, E42: these services list `none` and `minimal`) | rules 1 to 3 | `TestEffortNone_Chat_0098`; goldens; plant: `chatcompat` maps `none` to "" |
| EN20 | Kilo's `reasoning` route and Together's `reasoning.enabled` switch under `none` | open | OQ3 | | |
| EN21 | Messages (`claude`, OpenCode's messages route) under `none` | open | OQ1 | | |
| EN22 | Messages under `none` where no thinking is sent | decided | the request counts as not thinking: forced tool choice is sent as asked, and `ToolChoiceWarning` warns of nothing (E18, E19) | the API refuses a forced tool only while thinking | `TestEffortNone_Messages_0098`, forced case; plant: `thinking` read from `Reasoning != nil` |
| EN23 | Interactions (`gemini`) | decided | `thinking_level` by the ladder: the lowest listed (`minimal` on `gemini-3.8-flash`); no facts sends `none`, whose refusal (E47's form) is learned with its list and resent at `minimal` | rules 1 to 3 | `TestEffortNone_Interactions_0098`; goldens; plant: the level dropped under `none` |
| EN24 | generateContent level shape (OpenCode's google route) | decided | `thinkingLevel` by the ladder, as EN23 | rules 1 to 3 | `TestEffortNone_Google_0098`, level case; plant: as EN23 |
| EN25 | generateContent budget shape under `none` | open | OQ2 | | |
| EN26 | `EffortMinimal` on a budget shape (Messages or generateContent) | decided | the `low` budget, 1,024 (E21, E23), held to the facts' bounds | `minimal` is below `low`; no smaller budget has a source | `TestEffortMinimal_0098`, budget cases; plant: `minimal` takes 4,096 |
| EN27 | Refusal risk: `none` sent with no facts to a model that refuses it in a form not recorded | open | OQ4 | | |
| EN28 | Goldens | decided | two new `wirecase` scenarios, `effort-none` and `effort-minimal`, recorded for every case; no existing golden file changes | driver "additive" | `TestWireGoldens`; `git diff --stat` on `testdata/wire` lists additions only |
| EN29 | Exported API | decided | exactly `llmprovider.EffortNone` and `llmprovider.EffortMinimal` added | rule 1; R48 | `tools/apidiff.py BASE`, the two names and nothing else |
| EN30 | Existing callers | decided | no wire change for a caller that changes nothing; the **Changed** text below for the two values now accepted | driver "additive" | EN3's pin; `make changelog-check` |
| EN31 | Docs | decided | `contract.go`: the constants, `Reasoning`'s "nil means none" corrected to "nil sends no reasoning setting; the service's default applies" (E4); `ModelReasoning.Efforts`' comment (E28); each provider's package doc on reasoning; the README's reasoning section; `docs/architecture.md`'s G-wire scenario list and count (E45) and `Ladder`'s description; an **Added** and a **Changed** entry under `[Unreleased]` | the docs rule | `tools/claims.py` rows on the new sentences, planted false; `make docs-check`, `make changelog-check` |
| EN32 | Concurrency | out of scope | no new state: a `Learner` serves one request, and the memo's lock is unchanged | 0062-MADR D5 | |
| EN33 | gobble's mapping | out of scope | gobble's v0.12.0, listed under "gobble's side" below | the owner's split | |

Counts: 27 decided, 2 out of scope (EN32, EN33), 4 open (EN20, EN21, EN25, EN27); 33 rows.

### Changelog text (EN30)

Under `[Unreleased]`, for v1.35.0:

**Added**

* `llmprovider.EffortNone` and `llmprovider.EffortMinimal`. `EffortNone` asks for the model's lowest reasoning setting: `none` where the model's facts list it, else the lowest effort they list, with a `WarningEffortDegraded` naming what was sent; a model whose facts say it does not reason is sent no reasoning setting. `EffortMinimal` asks for `minimal`, and steps up to `low` where the model does not take it. With no facts, either is sent as asked and a refusal is learned, as for any effort ([0098-MADR](0098-MADR-send-none-and-minimal-reasoning-efforts.md)).

*(2026-11-28, during the build: links-check found the link above written as the changelog's, from the repository root. It now resolves from this record. The changelog's own entry keeps the root-relative path.)*

**Changed**

* `Reasoning.Effort` values `"none"` and `"minimal"`, which request validation and `WithReasoning` refused with `ErrInvalidRequest`, are now accepted and sent as above. A request with no `Reasoning` is unchanged: it sends no reasoning setting, and the service's default applies, which on GPT-5.6 is `medium`, not off. A refusal that lists `none` or `minimal` now keeps them among the efforts learned for the model, and a `WarningReasoningLearned`'s `Refused` may name either (0098-MADR).

## Owner Questions

Three options each, the recommended first.

| Question | Options (recommended first) | Cost of each | Rows |
| :--- | :--- | :--- | :--- |
| OQ1. Messages has no `none` effort (E44). What does `EffortNone` send to `claude` and OpenCode's messages route? | (1) **Off where the model can be off, else its lowest effort.** Facts unknown, or facts with a toggle: no `thinking` field, the body a nil `Reasoning` sends today. Facts that list efforts and no toggle (`claude-opus-5-5`, `claude-sonnet-5-5`, the three `claude-fable-5` ids): adaptive thinking at the lowest listed effort (`low`), with the warning. (2) **Send `"thinking": {"type": "disabled"}`** where the facts state a toggle; otherwise as (1). (3) **No `thinking` field always.** | (1) no new field on the wire; on the five no-toggle models a request sends `low` where nil sends the service's default. (2) a field the SDK has never sent and 0062 never measured, on Anthropic and both OpenCode gateways; changes the `effort-none` goldens only. (3) on the five no-toggle models the service's default effort applies, which is not the lowest setting the ruling asks. | EN21 |
| OQ2. generateContent's budget shape has no level. What does `EffortNone` send there (OpenCode's google route, a Gemini model with a budget)? | (1) **The same rule as OQ1 (1) in budget terms:** facts with a toggle send `thinkingBudget: 0`; without one, the facts' `BudgetMin`, else 1,024. (2) **1,024 always**, the `low` budget. (3) **No `thinkingBudget`**: the service's default. | (1) `thinkingBudget: 0` is unmeasured through OpenCode's gateway, and a refusal of it matches no recorded form (E22's matcher reads the level only), so it would be returned as an error. (2) never off on a model that can be off. (3) the service's dynamic default, not the lowest. | EN25 |
| OQ3. Kilo's `reasoning` route and Together send an on switch, `{"enabled": true}` (E25, E26). What do they send for `EffortNone`? | (1) **Never an on switch under `none`.** Kilo sends `{"effort": <sent>}` (E40: Kilo takes `none`) and no object when nothing is left; Together sends `reasoning: {"enabled": false}` and no `reasoning_effort` when the effort sent is `none`, and `{"enabled": true}` with the effort when the ladder stepped up. (2) **The effort only, no switch, on both.** (3) **As a nil `Reasoning` on both**: nothing sent. | (1) Together's `enabled: false` is unmeasured; Together accepts unknown values (E41), so a refusal is unlikely, but that it turns thinking off is not shown: one request measures it (OQ4). (2) Together may ignore `none` and think at its default. (3) off means the service's default on these two. | EN20 |
| OQ4. With no facts, `none` reaches models that refuse it (OpenAI's guide names GPT-6.2 Astra and Sol). Measure the refusal forms first? | (1) **Measure before the build**, six requests, keys by name, allowlisted output only (status, error code, whether the message matches the wire's recorded form, reasoning token count): `OPENAI_API_KEY` three (`gpt-5.6-luna` at `none` with no `summary`; `o3` at `none`; `gpt-4.1` at `none`); `XAI_API_KEY` one (a Grok model listing no `none`, at `none`); `GEMINI_API_KEY` one (`gemini-3.8-flash` on Interactions at `none`); `TOGETHER_API_KEY` one (`openai/gpt-oss-120b` with `enabled: false`, under OQ3 (1)). (2) **Build on the recorded forms only**: the `unsupported_value`, xAI and Interactions templates (E36, E43, E47) are assumed to hold for `none`. (3) **Measure after release**, in gobble's v0.12.0 live run. | (1) six short billed requests and one stop before Phase 2; the ChatGPT and plan sessions stay unmeasured (they need a sign-in, the owner's). (2) none; a request with no facts to a model that refuses `none` in a new form fails where nil succeeds today; gobble hands in a document, so its models with facts never send an unlisted `none`. (3) a form found then needs a v1.35.x. | EN27, EN20 under (1) |

## gobble's side (for its v0.12.0; not built here)

| Item | What gobble changes | Evidence at gobble 68cc159 |
| :--- | :--- | :--- |
| GB1 | Require the SDK at v1.35.0 | `go.mod` requires v1.33.0 at HEAD (E51); the uncommitted 0073 work moves it to v1.34.0 |
| GB2 | `reasoningFor`: `off` maps to `&Reasoning{Effort: EffortNone}`; `""` stays nil (the session's default) | E48: `""` and `off` both map to nil |
| GB3 | `reasoningFor`: `minimal` maps to `EffortMinimal`, not `EffortLow` | E49 |
| GB4 | Show or log `WarningEffortDegraded` when `off` is sent as `minimal`, `low` or `medium` | gobble names the kind (`llm/event.go:99`) |
| GB5 | gobble-cli's 0074-MADR O2: option 1 becomes buildable; the title asks `off`, now sent as `none` on GPT-5.6 | 0074-MADR F5, O2 |
| GB6 | Tests: `reasoningFor`'s table for `off` and `minimal`; a request-body test on GPT-5.6 facts (`none`) and `gpt-5-mini` facts (`minimal`) | |
| GB7 | gobble's **Changed** entry: turns at `off` on a model that lists `none` are sent `none` (before: the service's default, `medium` on GPT-5.6); on a model whose lowest is `low`, `low` | |

gobble offers `off` for a reasoning model only when its efforts list `none` (E50), and `minimal` only when listed, so with a document GB2 and GB3 send a listed value; an unknown model offers both, and EN13 applies.

## Pros and Cons of the Options

### A. Two constants below `low`, stepping up

* Good, because it is additive and uses the services' own words.
* Good, because one rule in `wire.Ladder` serves every wire that carries an effort string.
* Bad, because the budget and Messages wires need per-wire rules (OQ1, OQ2).

### B. Nil sends the lowest setting

* Good, because callers need no change.
* Bad, because every caller's requests change, a non-reasoning model with no facts gets a refused request (E37), and a caller loses "the service's default" as a choice.

### C. A `Reasoning.Off` switch

* Good, because it names off apart from efforts.
* Bad, because `Off` with an `Effort` is a contradiction to validate, and the lowest-effort rule is still needed where a model cannot be off.

## More Information

### Relation to other records

* 0062-MADR-learn-thinking-parameters-from-refusals.md: D3's ladder extended below `low`; D2, D4 to D6 apply unchanged.
* 0097-MADR-tie-each-text-delta-to-its-message-item.md: in the same release; its build touches the Responses, Messages, generateContent and Chat Completions wire files, so this PLAN re-grounds after it lands.
* gobble-cli's 0074-MADR-leave-room-for-reasoning-in-the-title-cap.md: its O2 asks for this record.

### What could not be established

* Whether OpenAI accepts `summary: "auto"` with `none` (the guide does not say); EN18 omits it, so no request depends on it.
* The refusal text OpenAI, xAI and Google send for `none` on a model that does not take it (OQ4).
* Whether Together's `enabled: false` stops reasoning (OQ3, OQ4).
* What Anthropic's no-toggle models do when `thinking` is omitted; OQ1 (1) does not omit it there.

### Line numbers in gobble

The task brief's `llm/provider/provider.go:836-845` and `:838` are the lines in gobble's working tree, which carries the uncommitted 0073 change. At gobble's HEAD, 68cc159, `reasoningFor` is at lines 812 to 822 and the `minimal` mapping at line 815 (E48, E49).

### Evidence index

<!-- claims: self=277fc9d gobble-cli=68cc159 go-llmprovider-sdk=89b6242 -->

| Id | Claim | Where | Text |
| :--- | :--- | :--- | :--- |
| E1 | the effort constants | `llmprovider/contract.go:70` | `EffortLow Effort = effortLow` |
| E2 | valid accepts five | `llmprovider/contract.go:88` | `case EffortLow, EffortMedium, EffortHigh, EffortXHigh, EffortMax:` |
| E3 | other efforts refused | `llmprovider/contract.go:357` | `unknown reasoning effort %q` |
| E4 | the nil comment | `llmprovider/contract.go:96` | `A nil *Reasoning on a Request means none` |
| E5 | the ladder's order | `llmprovider/internal/wire/effort.go:11` | `var effortOrder = []llmprovider.Effort{llmprovider.EffortLow, llmprovider.EffortMedium, llmprovider.EffortHigh,` |
| E6 | an effort outside it has no rungs | `llmprovider/internal/wire/effort.go:21` | `at := slices.Index(effortOrder, want)` |
| E7 | none and minimal are effort words | `llmprovider/internal/wire/learn.go:157` | `var effortWords = []string{"none", "minimal", "low", "medium", "high", "xhigh", "max"}` |
| E8 | a refusal's list keeps the order's values only | `llmprovider/internal/wire/learn.go:196` | `slices.Contains(effortOrder, e) && !slices.Contains(out, e)` |
| E9 | a field refusal lists none | `llmprovider/internal/wire/learn.go:317` | `accepted, listed = nil, true` |
| E10 | openai's effort | `llmprovider/providers/openai/openai.go:548` | `want, _ := p.effort(req)` |
| E11 | openai's reasoning body | `llmprovider/providers/openai/openai.go:554` | `body["reasoning"] = map[string]any{"effort": effort, "summary": "auto"}` |
| E12 | nil sends none | `llmprovider/providers/openai/openai.go:570` | `return "", false` |
| E13 | grok's reasoning body | `llmprovider/providers/grok/grok.go:411` | `body["reasoning"] = map[string]any{"effort": effort}` |
| E14 | OpenCode's responses body | `llmprovider/providers/opencode/opencode.go:810` | `body["reasoning"] = map[string]any{"effort": effort, "summary": "auto"}` |
| E15 | chatcompat's Responses body | `llmprovider/providers/chatcompat/responses.go:107` | `body["reasoning"] = map[string]any{"effort": string(effort)}` |
| E16 | Chat Completions' field | `llmprovider/providers/chatcompat/chatcompat.go:435` | `chatcompletions.Opts{ReasoningEffort: string(effort),` |
| E17 | claude's effort | `llmprovider/providers/claude/claude.go:570` | `effort, warnings := learner.Effort(effort, info.Reasoning.Efforts` |
| E18 | claude's thinking flag | `llmprovider/providers/claude/claude.go:366` | `thinking := req.Reasoning != nil \|\| p.reasoning != nil` |
| E19 | OpenCode's thinking flag | `llmprovider/providers/opencode/opencode.go:835` | `thinking := c.reasoning != nil` |
| E20 | Messages' adaptive shape | `llmprovider/internal/wire/messages/messages.go:735` | `fields := map[string]any{keyThinking: map[string]any{wire.KeyType: "adaptive"}}` |
| E21 | Messages' low budget | `llmprovider/internal/wire/messages/messages.go:745` | `if effort == string(llmprovider.EffortLow) {` |
| E22 | generateContent's level | `llmprovider/internal/wire/generatecontent/generatecontent.go:486` | `cfg["thinkingLevel"] = effort` |
| E23 | generateContent's low budget | `llmprovider/internal/wire/generatecontent/generatecontent.go:492` | `if effort == string(llmprovider.EffortLow) {` |
| E24 | Interactions' level | `llmprovider/providers/gemini/gemini.go:346` | `level, warnings = learner.Effort(r.Effort, facts.Reasoning.Efforts, len(facts.Reasoning.Efforts) > 0)` |
| E25 | Kilo's on switch | `llmprovider/providers/kilo/kilo.go:485` | `return "", map[string]any{"enabled": true}, warnings` |
| E26 | Together's on switch | `llmprovider/providers/together/together.go:350` | `o.Reasoning = map[string]any{"enabled": true}` |
| E27 | models.dev's null is none | `llmprovider/catalog/metadata_document.go:255` | `v = "none"` |
| E28 | the facts' comment | `llmprovider/catalog/model_info.go:61` | `llmprovider.Effort holds without constants` |
| E29 | Anthropic's listing levels | `llmprovider/catalog/listing_metadata.go:221` | `{{"low", e.Low}, {"medium", e.Medium}` |
| E30 | xAI's efforts as given | `llmprovider/catalog/listing_metadata.go:266` | `b.info.Reasoning.Efforts[i] = llmprovider.Effort(e)` |
| E31 | the quoted list's pin | `llmprovider/internal/wire/learner_0062_test.go:143` | `[]e{llmprovider.EffortLow, llmprovider.EffortHigh}, true},` |
| E32 | the plain list's pin | `llmprovider/internal/wire/learner_0062_test.go:147` | `[]e{llmprovider.EffortMedium, llmprovider.EffortMax}, true},` |
| E33 | the ladder's pin | `llmprovider/internal/wire/learn_0062_test.go:28` | `{"high, no facts: lower first, then higher"` |
| E34 | the effort-max scenario | `llmprovider/internal/wirecase/wirecase.go:309` | `{"effort-max", func(` |
| E35 | OpenAI lists none and minimal | `docs/reports/0062-REPORT-thinking-refusals.md:194` | `Supported values are: 'none', 'minimal', 'low', 'medium', 'high', 'xhigh', and 'max'.` |
| E36 | OpenCode Zen's gpt-5.5 list | `docs/reports/0062-REPORT-thinking-refusals.md:197` | `Unsupported value: 'max' is not supported with the 'gpt-5.5' model.` |
| E37 | a model that takes no effort | `docs/reports/0062-REPORT-thinking-refusals.md:193` | `Unsupported parameter: 'reasoning.effort' is not supported with this model.` |
| E38 | Interactions' list | `docs/reports/0062-REPORT-thinking-refusals.md:219` | `Supported values: 'minimal', 'low', 'medium', 'high'.` |
| E39 | Hugging Face's list | `docs/reports/0062-REPORT-thinking-refusals.md:256` | `Input should be 'minimal', 'low', 'medium', 'high', 'xhigh', 'max' or 'none'` |
| E40 | Kilo's list | `docs/reports/0062-REPORT-thinking-refusals.md:258` | `Invalid option: expected one of "none"` |
| E41 | Together accepts any value | `docs/reports/0062-REPORT-thinking-refusals.md:261` | `accepted (38 reasoning tokens)` |
| E42 | Ollama's list | `docs/reports/0062-REPORT-thinking-refusals.md:286` | `"max", or "none")` |
| E43 | xAI's refusal has no list | `docs/reports/0062-REPORT-thinking-refusals.md:189` | `Invalid reasoning effort.` |
| E44 | Messages' list | `llmprovider/providers/learn_0062_test.go:28` | `output_config.effort: Input should be 'low', 'medium', 'high' or 'xhigh'` |
| E45 | the golden count | `docs/architecture.md:1681` | `280 golden files` |
| E46 | the Responses refusal reader | `llmprovider/internal/wire/responses/refusal.go:40` | `is not supported with the '"); ok {` |
| E47 | the Interactions refusal reader | `llmprovider/providers/gemini/refusal.go:30` | `is not supported for 'generation_config.thinking_level'. Supported values:` |
| E48 | gobble's off is nil | `gobble-cli:llm/provider/provider.go:812` | `doc); "" and "off" ask for none.` |
| E49 | gobble's minimal is low | `gobble-cli:llm/provider/provider.go:815` | `"minimal": llmprovider.EffortLow, "low": llmprovider.EffortLow` |
| E50 | gobble offers off when none is listed | `gobble-cli:llm/catalog/catalog.go:51` | `if listed("none") {` |
| E51 | gobble's SDK requirement | `gobble-cli:go.mod:16` | `github.com/maccavelli/go-llmprovider-sdk v1.33.0` |
| E52 | Kilo's effort object | `llmprovider/providers/kilo/kilo.go:483` | `return "", map[string]any{"effort": string(e)}, warnings` |
| E53 | models.dev's toggle is known with any option | `llmprovider/catalog/metadata_document.go:246` | `known = append(known, FieldReasoningToggle)` |
| E54 | Anthropic's toggle | `llmprovider/catalog/listing_metadata.go:211` | `b.info.Reasoning.Toggle = c.Thinking.Types.Disabled.Supported` |

## Amendment 1 (2026-11-28): the owner's answers, and OQ4's measurement

Additions only; the sections above are unchanged.

### Owner rulings (2026-11-28)

Each answer is the owner's, relayed by the coordinator, its label quoted exactly.

| Question | The owner's answer | Option taken | Rows it decides |
| :--- | :--- | :--- | :--- |
| OQ1 | "No thinking where possible (Recommended)" | (1) | EN21 |
| OQ2 | "Send no budget" | (3) | EN25 |
| OQ3 | "Send what 'no setting' sends" | (3) | EN20 |
| OQ4 | "Measure first (Recommended)" | (1), less its Together request, which OQ3's answer leaves with nothing to measure | EN27 |

### The rows decided

| Row | Input or state | Status | Outcome | Decided by | Test, and its plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| EN20 | Kilo's `reasoning` route and Together under `EffortNone` | decided *(2026-11-28: the owner's answer to OQ3)* | each sends exactly the body a nil `Reasoning` sends: no `reasoning` object, no `reasoning_effort`, no `enabled` switch. **Consequence: on Kilo's `reasoning` route and on Together, off still runs at the service's default.** Kilo's `reasoning_effort` models stay under EN19. `EffortMinimal` on both runs the ladder as any effort does | "Send what 'no setting' sends" | `TestEffortNone_KiloTogether_0098`: each body equals the nil body; plant: Kilo sends `{"effort": "none"}` |
| EN21 | Messages (`claude`, OpenCode's messages route) under `EffortNone` | decided *(2026-11-28: the owner's answer to OQ1)* | facts unknown, or facts with a toggle: no `thinking` field, the body a nil `Reasoning` sends. Facts that list efforts and state no toggle (`claude-opus-5-5`, `claude-sonnet-5-5`, the three `claude-fable-5` ids): adaptive thinking at the lowest listed effort, with `WarningEffortDegraded`. EN22 applies wherever no thinking is sent | "No thinking where possible (Recommended)" | `TestEffortNone_Messages_0098`: toggle, unknown and no-toggle cases on `claude` and OpenCode messages; plant: the no-toggle case sends no `thinking` |
| EN25 | generateContent budget shape (OpenCode's google route) under `EffortNone` | decided *(2026-11-28: the owner's answer to OQ2)* | no `thinkingBudget`; the `thinkingConfig` keeps `includeThoughts`, as for any request that reasons, so the service's default budget applies. The level shape stays under EN24 | "Send no budget" | `TestEffortNone_Google_0098`, budget case; plant: `thinkingBudget` 0 sent |
| EN27 | `none` sent with no facts to a model that does not take it | decided for OpenAI and Gemini *(2026-11-28: the owner's answer to OQ4 and its measurement)* | OpenAI's refusals match the recorded `unsupported_value` form, with a list, and the `unsupported_parameter` form. Gemini's matches the Interactions level form, with a list. Each is learned and resent as EN13 and EN15 say. xAI's is EN34 | "Measure first (Recommended)" | `TestEffortNone_Learned_0098`; plant: the matcher's list dropped |
| EN34 | xAI refuses `none` (`grok-4.5`, facts unknown) with HTTP 400, code `invalid-argument`, in a message that matches neither recorded xAI form ("Invalid reasoning effort.", "… does not support parameter reasoningEffort.") | open | OQ5 | | |

Counts: 31 decided, 2 out of scope (EN32, EN33), 1 open (EN34); 34 rows.

### The measurement (OQ4 (1))

Run 2026-11-28 by a scratch driver, Python standard library, one attempt per case, no retries. The keys were read from the environment by name and never printed. Each request sent one user message, "Reply with one word: ok", with `max_output_tokens` 256, `store` false and no `summary`. Output was allowlisted: status, error code and type, which recorded refusal form the message matches (computed in the driver; the message itself was never written), the effort words of a matched list, and reasoning tokens. Before the run, the driver's form readers passed 8 offline cases, including two texts they had to report as unmatched.

| Case | Key | Wire | Sent | Status | Outcome | Error code / type | Form matched | Listed | Reasoning tokens |
| :--- | :--- | :--- | :--- | ---: | :--- | :--- | :--- | :--- | ---: |
| `gpt-5.6-luna` | `OPENAI_API_KEY` | Responses | `reasoning.effort` "none" | 200 | accepted, `completed` | | | | 0 |
| `o3` | `OPENAI_API_KEY` | Responses | `reasoning.effort` "none" | 400 | refused | `unsupported_value` / `invalid_request_error` | `unsupported_value`, with a list | `low`, `medium`, `high` | |
| `gpt-4.1` | `OPENAI_API_KEY` | Responses | `reasoning.effort` "none" | 400 | refused | `unsupported_parameter` / `invalid_request_error` | `unsupported_parameter`: the model takes no effort | | |
| `grok-4.5` | `XAI_API_KEY` | Responses | `reasoning.effort` "none" | 400 | refused | `invalid-argument` / none | **none of the recorded forms** | | |
| `gemini-3.8-flash` | `GEMINI_API_KEY` | Interactions | `generation_config.thinking_level` "none" | 400 | refused | `invalid_request` / none | the level form, with a list | `minimal`, `low`, `medium`, `high`, `xhigh` | |

What it shows:

* GPT-5.6 takes `none` with no summary and reasons for 0 tokens: EN1 and EN18 as written.
* `o3` and `gpt-4.1` refuse in forms `responses.MatchRefusal` reads. With no facts, a request for `none` costs one refused request, learned, then sends `low` (`o3`) or no reasoning (`gpt-4.1`).
* `gemini-3.8-flash` now lists `xhigh` among its levels; 0062-REPORT's capture listed `minimal` to `high`. With no facts, `none` costs one refused request, then sends `minimal`.
* xAI's refusal of `none` is not read, so with no facts a Grok request for `none` would be returned as an error. With facts, the ladder never sends an unlisted `none`: models.dev lists `low` to `xhigh` for `grok-4.5`.

### OQ5

| Question | Options (recommended first) | Cost of each | Rows |
| :--- | :--- | :--- | :--- |
| OQ5. xAI refuses `none` in a message no matcher reads (EN34). What does a Grok request for `none` do when the facts do not list efforts? | (1) **Read the form, then match it.** One more `XAI_API_KEY` request to `grok-4.5` at `none`, with the owner's leave to record the message text, redacted, in 0062-REPORT's style. The form becomes a case of `responses.MatchRefusal`, learned as an effort's refusal and resent up the ladder, as EN13 says. (2) **Grok sends `none` only when its facts list it.** With no facts, `none` sends what a nil `Reasoning` sends, and `minimal` sends `low`. (3) **Take any xAI `invalid-argument` 400 to an effort as a refusal of that effort**, with no list. | (1) one short billed request and the owner's leave to keep the text; Grok then behaves like every other Responses provider. (2) no request; with no facts, off on Grok runs at the service's default, and Grok gets a rule of its own. (3) no request; but `invalid-argument` is also the code of a refused tool schema (0062-REPORT's `grok-string-schema-tool`), so a schema refusal would be read as an effort's and resent up the ladder until the bound of 7. 0062-MADR D4 matches on text for that reason | EN34 |

### Changelog text, amended (EN30)

The **Added** entry above gains a sentence: "On the Messages wire, `EffortNone` sends no thinking where the model can be off, and its lowest effort where its facts say it cannot be. On Kilo's `reasoning` route and on Together, it sends nothing, and the service's default applies." The OpenCode google route's budget shape is named the same way: "sends no `thinkingBudget`".

### gobble's side, amended

GB7's **Changed** entry also says that on Kilo's `reasoning` route and on Together, `off` still runs at the service's default (EN20).

## Amendment 2 (2026-11-28): the owner's answer to OQ5

Additions only; the sections above are unchanged.

### Owner ruling (2026-11-28)

| Question | The owner's answer | Option taken | Rows it decides |
| :--- | :--- | :--- | :--- |
| OQ5 | "Send 'none' only when listed (Recommended)" | (2) | EN34 |

### The row decided

| Row | Input or state | Status | Outcome | Decided by | Test, and its plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| EN34 | `grok` under `EffortNone` or `EffortMinimal` | decided *(2026-11-28: the owner's answer to OQ5)* | `none` is sent only when the model's facts list it. Facts that list efforts without `none` send the lowest listed, as EN9 and EN10 say. Facts that list no efforts send what a nil `Reasoning` sends: no `reasoning` field, so **off runs at the service's default** and no warning is given. `EffortMinimal` is sent only when listed. With no listed efforts it sends `low`, which the existing ladder and xAI's recorded "Invalid reasoning effort." form already handle. No new matcher form is added, and no further live request is made | "Send 'none' only when listed (Recommended)" | `TestEffortNone_Grok_0098`: listed `none` sends it; `low…xhigh` sends `low` with the warning; no facts sends no `reasoning` field and one POST; `minimal` with no facts sends `low`. Plant: Grok sends `none` with no facts |

This is Grok's own rule. EN13 still holds on every other provider: with no facts, `none` and `minimal` are sent as asked and a refusal is learned.

Counts: 32 decided, 2 out of scope (EN32, EN33), 0 open; 34 rows. The record is `accepted`.

### Changelog text, amended (EN30)

The **Added** entry gains: "On Grok, `none` and `minimal` are sent only when the model's facts list them; with no listed efforts, `EffortNone` sends nothing, so the service's default applies, and `EffortMinimal` sends `low`."

## Amendment 3 (2026-11-28): EN16's tests, named

Additions only; the sections above are unchanged.

The build's first pass found that EN16's rule also changes `TestRefusal_Fixtures_0062` in three packages, a test EN16 did not name (0098-PLAN, "Phase 2, pass 1: stopped"). The coordinator ruled that this is the coordinator's call, since the outcome follows from the owner-decided EN16 and only test expectations change, not behaviour. The coordinator chose the PLAN's option (1).

| Row | Addition |
| :--- | :--- |
| EN16 | *(2026-11-28, the coordinator's call)* The changed tests also include `TestRefusal_Fixtures_0062` in `internal/wire/responses` (3 cases), `internal/wire/chatcompletions` (2 cases) and `providers/gemini` (3 cases). In each, the expected `Accepted` list gains `none` and `minimal` exactly as the service's recorded list holds them, and nothing else in those tests changes. Plant: `effortsOf` drops `none` and `minimal` from refusal lists; all four tests catch it. |

## Amendment 4 (2026-11-28): the code review's findings

Additions only; the sections above are unchanged.

| Row | Addition |
| :--- | :--- |
| EN19 | *(2026-11-28, the code review)* On OpenCode's chat route, the efforts come from the handed-in document itself, where models.dev's null reads as `""`. That `""` is read as `none`, as the facts path already reads it. The wording is unchanged; `TestEffortNone_Chat_0098` pins it, with a plant that restores the old reading. |
| EN21 | *(2026-11-28, the coordinator's call)* "The lowest listed effort" is sent in the model's own shape, which the facts decide (0062-MADR D2). Where they give a budget, Claude is sent `enabled` with the low budget, 1,024, not adaptive thinking. `TestEffortNone_Fallback_0098` pins it. *(2026-11-28, release prep: the 1,024 is held to the model's stated bounds, as every enabled budget on the Messages wire is; E55.)* |
| EN5 | *(2026-11-28, the code review; open)* Before 0098, a request's `Reasoning` fell back to `WithReasoning`'s field by field, on purpose (0015-PLAN Step 2). So a request with `{Budget: 2000}` under `WithReasoning{Effort: EffortNone}` merges to none with a budget of 2000, and the budget is then dropped. Which wins is put to the coordinator with three options; until then, EN5 is decided only for a request that names its own none. |

## Amendment 5 (2026-11-28): the owner's ruling on EN5

Additions only; the sections above are unchanged.

### Owner ruling (2026-11-28)

Quoted exactly: **"A request's budget overrides a default 'off' (Recommended)"**.

| Row | Input or state | Status | Outcome | Decided by | Test, and its plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| EN5 | A request's `Reasoning` names a `Budget` and no `Effort`, while `WithReasoning` names `EffortNone` | decided *(2026-11-28: the owner's ruling)* | the request does not inherit the option's `none`. Its budget is sent at the wire's default effort for a budget: on Claude and OpenCode's messages route, thinking with that budget and no effort. Every other fallback is unchanged: a request with no `Reasoning` still inherits `none`, and an empty effort still takes any other option effort. 0015-PLAN Step 2's field-by-field rule carries a dated note naming this one exception | "A request's budget overrides a default 'off' (Recommended)" | `TestEffortNone_BudgetOverridesOff_0098` on `claude` and OpenCode messages, with an inherit case. Plant per provider: the inherited `none` restored |

The other providers that merge an empty request effort with `WithReasoning`'s are `openai`, `chatcompat`, `grok`, `gemini`, `kilo`, `together`, `huggingface` and `ollama`. They send no budget, so a budget-only request under the option's `none` still sends `none` there. That is a **follow-up** outside this ruling's named scope (Claude and OpenCode). It is recorded, not built.

Counts: every row decided; the record is `accepted`.

## Amendment 6 (2026-11-28): release prep

Additions only; the sections above are unchanged.

* EN21's note in amendment 4 gains that the low budget is held to the model's stated bounds. Its evidence is E55, pinned at the marker's revision, where the bound already applied to every enabled budget.
* EN5 on every OpenCode route: the row below.

| Id | Claim | Where | Text |
| :--- | :--- | :--- | :--- |
| E55 | an enabled budget is held to the facts' bounds | `llmprovider/internal/wire/messages/messages.go:752` | `budget = max(budget, facts.BudgetMin)` |

### EN5's scope on OpenCode (2026-11-28, the coordinator's reading of the owner's ruling)

The owner's ruling, "A request's budget overrides a default 'off' (Recommended)", named OpenCode, not only its messages route. OpenCode's `effectiveReasoning` merges once for every route, which matches that reading. It is not a new decision.

| Row | Input or state | Status | Outcome | Decided by | Test, and its plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| EN5 | OpenCode's responses, chat and google routes: a request's `Reasoning` names a `Budget` and no `Effort`, while `WithReasoning` names `EffortNone` | decided *(2026-11-28: the coordinator's reading of the owner's ruling)* | the request does not inherit the option's `none`, as on the messages route. The responses route sends its default effort, `medium`. The chat route sends no reasoning setting. The google route sends the request's budget as `thinkingBudget` on a budget shape | "A request's budget overrides a default 'off' (Recommended)" | `TestEffortNone_BudgetOverridesOff_OpenCodeRoutes_0098`. One plant per route restores the inherited `none`, and each is caught |

## Amendment 7 (2026-11-28): claims rows for the new doc-comment sentences

Additions only; the sections above are unchanged. The build entry of 0098-PLAN said the doc-comment sentences written in Phases 2 to 4 had no claims rows, because their pins needed a commit. The commits exist: `b808763` and `89b6242` (release prep, which holds the final wording of every sentence below). The marker above gains `go-llmprovider-sdk=89b6242`: a name the tool finds as a directory beside this checkout, so this repository's own files can be pinned at a second revision while `self` stays at `277fc9d`. The rows below use that name.

| Id | Claim | Where | Text |
| :--- | :--- | :--- | :--- |
| F1 | EffortNone's comment limits the nil case to no WithReasoning | `go-llmprovider-sdk:llmprovider/contract.go:76` | `WithReasoning, sends, and the Messages wire sends no thinking` |
| F2 | Reasoning's comment: nil with no WithReasoning sends no setting | `go-llmprovider-sdk:llmprovider/contract.go:110` | `A nil *Reasoning on a Request, with no WithReasoning, sends` |
| F3 | Request.Reasoning's comment: the same | `go-llmprovider-sdk:llmprovider/contract.go:240` | `Reasoning requests extended reasoning. Nil, with no WithReasoning,` |
| F4 | WithReasoning's comment: nil asks for no setting | `go-llmprovider-sdk:llmprovider/settings.go:130` | `none. Nil asks for no reasoning setting, so the service's default applies;` |
| F5 | README: no Reasoning with no WithReasoning sends no setting | `go-llmprovider-sdk:README.md:232` | `sends no reasoning setting, so` |
| F6 | README: a budget-only request does not inherit EffortNone | `go-llmprovider-sdk:README.md:246` | `does not inherit` |
| F7 | README: other wires still inherit EffortNone | `go-llmprovider-sdk:README.md:250` | `that is a recorded follow-up.` |
| F8 | Claude's package doc: a budget-only request does not inherit EffortNone | `go-llmprovider-sdk:llmprovider/providers/claude/claude.go:67` | `Budget and no Effort does not inherit WithReasoning's EffortNone:` |
| F9 | OpenCode's package doc: no inheritance on every route | `go-llmprovider-sdk:llmprovider/providers/opencode/opencode.go:58` | `whose facts say it does not reason is sent nothing. On every route, a` |
| F10 | OpenCode's package doc: the responses route sends medium | `go-llmprovider-sdk:llmprovider/providers/opencode/opencode.go:63` | `responses route its default effort, medium, and the chat route no` |
| F11 | Kilo's package doc: EffortNone sends what no Reasoning sends | `go-llmprovider-sdk:llmprovider/providers/kilo/kilo.go:42` | `EffortNone sends what no Reasoning sends where the model accepts` |
| F12 | Kilo's package doc: enabled with no effort named | `go-llmprovider-sdk:llmprovider/providers/kilo/kilo.go:47` | `{enabled: true} with no effort named, when the model accepts "reasoning"; else` |

*(2026-11-29: amendment 5's follow-up, EN5 on the eight wires that send no budget, is built by [0099-MADR-clear-the-sdk-follow-ups-after-v1-35-0.md](0099-MADR-clear-the-sdk-follow-ups-after-v1-35-0.md) F14, on the owner's ruling "Send what it would without the default (Recommended)": a budget-only request there sends what it would with no WithReasoning.)*
