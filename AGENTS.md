# AGENTS.md

Instructions for AI coding agents working in this repository. All agents read
this file. A repository-local `CLAUDE.md` / `.claude/rules/` / `.grok/rules/` /
`.opencode/rules.md` wins only where it is more specific than this file.

`go-llmprovider-sdk` is a shared Go library
(`github.com/maccavelli/go-llmprovider-sdk`). It is a library only: no packaged
binary. LLM providers live in `llmprovider/`; the configuration wizard lives in
`wizard/`; secret redaction for both lives in `internal/redact/`. Requires Go
1.27.5: Go 1.27 for `encoding/json/v2`, and the `.5` patch for the
standard library's security fixes, the last of 2026-12-11 (the standards
guide's R54).

## API work

Every change to an exported API follows
[`docs/guides/api-standards.md`](docs/guides/api-standards.md). The guide is
normative: a change that breaks a rule is wrong, and the rule changes only by
amending the decision it cites. In the same change, update
[`docs/guides/migrating-from-mcplib.md`](docs/guides/migrating-from-mcplib.md)
for anything that replaces an `mcplib` identifier, and
[`docs/architecture.md`](docs/architecture.md) for the layout (R43). A PLAN
that adds an exported name lists each one, in its record, with the call
site that needs it (R55). A new
provider follows
[`docs/guides/adding-a-provider.md`](docs/guides/adding-a-provider.md), after
its MADR.

## Dependencies

The standard library, `golang.org/x/term` and `golang.org/x/sys` (direct since
0087-MADR, for `wizard`'s settle) only. Any other module needs a MADR in this repository
first. Never import `github.com/maccavelli/mcplib` or the MCP go-sdk: this
module exists so that callers can use the providers without either.
The nested module `authcontract` (0073-MADR) requires nothing; the root
module may require it at a tag.

`go.mod` and `go.sum` change with the code that needs them: a requirement is
added in the commit that adds its first import, and removed in the commit that
removes its last. `go mod tidy -diff` is clean at every commit.

## MADR and PLAN before mutating work

**Whenever the user asks for an MADR and a plan, load the
`madr-and-plan-writing` skill first** and follow it for authoring, naming and
review. This applies both to writing a fresh pair and to amending an existing
one.

The name is exact — it is the `name:` field of the skill. A mistyped call
returns `Unknown skill`, and an agent that proceeds without the skill writes
something shaped like a MADR while missing the required headings and the
directory rule below. Verify against the filesystem rather than memory:

```bash
ls -d ~/.claude/skills/*madr* && grep '^name:' ~/.claude/skills/*madr*/SKILL.md
```

**Read-only investigation is allowed with no pair.** Reading, searching,
`git log` / `git show` / `git diff`, and existing tests or diagnostics that
do not write the tree do not need a MADR.

**Mutating work is not.** Before the first write, name the
`docs/decisions/NNNN-MADR-*` / `docs/decisions/NNNN-PLAN-*` pair being
executed, or stop and write one.

Mutating means: creating, editing, or deleting files; staging or committing
(except the bootstrap exception below); dependency or lockfile changes;
CI / config / hook changes; builds or installers that write the tree,
`$HOME`, or a live service; generating committed artifacts.

Order:

1. Investigate (read-only).
2. Write or amend the MADR (`status: proposed` unless the owner already
   decided). Present it. Do not implement.
3. Write or amend the PLAN. Present it.
4. Mutate **only after** the owner explicitly approves execution
   (`proceed`, `execute the plan`, `do phase N`). Stay inside that PLAN.
5. Anything discovered mid-execution that is out of scope waits: amend the
   pair, re-approve, then continue. Completing a phase is not permission to
   invent the next unwritten one.

Follow-up vs greenfield:

- **Same topic** (debug, leftover phase, bug found in that plan's live
  run): amend that number. Add a PLAN phase or an amendment in the MADR. Do
  not silently rewrite historical rationale.
- **Greenfield**: next unused `NNNN`, new MADR, new PLAN, same slug. No
  mutation until that PLAN is approved.

Bootstrap exception: authoring `docs/decisions/NNNN-MADR-*`,
`docs/decisions/NNNN-PLAN-*`, this file, and the per-agent pointers
(`.claude/rules/`, `.grok/rules/`, `.opencode/rules.md`) does not require a
*prior* pair. Putting source, tests, CI, or product config in that same commit
is a violation.

Commits and pushes on a protected branch follow `sysadmin-git-branch-gates`:
per-turn authorization, or a session grant from the owner's own message in this
conversation, within its words. Each tag needs the owner's word in that turn.
Each push that triggers a release or deployment needs the owner's word in that
turn; no session grant covers either. A push to an unprotected branch still
needs the owner's word in that turn.

## Records

```text
docs/decisions/NNNN-MADR-short-slug.md
docs/decisions/NNNN-PLAN-short-slug.md
docs/reports/NNNN-REPORT-short-slug.md
docs/reports/NNNN-GATES-short-slug.md
```

- `NNNN` is a zero-padded 4-digit number, one sequence across
  `docs/decisions/` and `docs/reports/`. A MADR and its PLAN share the same
  number and the same slug.
- **Next number** is the highest `NNNN` among all four kinds anywhere under
  `docs/`, plus one: `python3 -B scripts/check_records.py --next` prints it.
  Never reuse a number, never renumber an existing record, never leave a gap
  deliberately.
- Records moved here from `mcplib` were renumbered once, by
  `docs/decisions/0002-MADR-migrate-llmprovider-from-mcplib.md`; that record
  maps every old number to its new one.
- Cite records by full filename, never by number alone. Cite another
  repository's record by repository and filename; a relative link cannot reach
  it.
- `docs/README.md` indexes every record. Update it in the same change.
- `make records-check` checks these rules: names and directories, statuses
  by kind, MADR/PLAN pairs, and the index's rows, statuses and count
  (`docs/decisions/0025-MADR-records-consistency-check.md`).

## Pre-add checks

Before staging Go files, run:

```bash
make pre-add-check                 # every tracked Go file
make pre-add-check FILES="a.go b.go"
```

It runs `scripts/go-precheck.sh`: `gofmt` on the files;
`golangci-lint run -c .golangci.yml --build-tags live_gateways ./...` for the
host and again with `GOOS=windows`, the same commands as `make lint` and CI,
which also lint the live-tagged tests and the `_windows.go` files; `go vet`
and `go test` on the packages the files belong to, a deleted file's
included; and `govulncheck ./...` at CI's pinned version, through `go run`,
as `make vuln` runs it (`GO_PRECHECK_SKIP_VULN=1` skips it offline). `golint` is
not used: its checks are `revive`'s `exported`, `package-comments` and
`var-naming` rules in `.golangci.yml`. A file that fails is not committed.

A file of the nested module `authcontract` is checked in that module, since
the root's `./...` stops at its `go.mod` (0073-MADR D8):
`go -C authcontract vet ./...`, `go -C authcontract test -race ./...`,
`golangci-lint run -c ../.golangci.yml ./...` from its directory, for the
host, and `go -C authcontract mod tidy -diff`; `gofmt` runs on every given
file. With no `FILES`, every module is checked. When every given file is the
nested module's, the root's lint, vet, test, tidy and govulncheck do not
run. `make vuln` runs the module's govulncheck, and `make contract-check`
holds its coverage.

The machine-wide agent gate runs the same script before every agent
`git commit` that stages Go files, and denies the commit when it fails. There
is no `git add` hook on every host; do not rely on one.

`make lint` and `make vuln` must be clean before a release-shaped change.
CI also runs `make parity-check dep-check coverage-check api-check
contract-check generate-check records-check tables-check fixtures-check
changelog-check docs-check markdownlint links-check disclosure-check
gate-selftest`; run
them before asking for a push. A push or pull request that changes only
Markdown runs `.github/workflows/docs.yml` instead, which runs the gates
that read Markdown: `make parity-check records-check tables-check
changelog-check markdownlint links-check disclosure-check gate-selftest`;
a tag always runs CI in full
(`docs/decisions/0052-MADR-skip-full-ci-for-docs-only-pushes.md`).
`changelog-check` fails an edit to a released section of a changelog, or
to a released tag's compare link: a new entry goes under `[Unreleased]`
(`docs/decisions/0094-MADR-refuse-an-edit-to-a-released-changelog-section.md`).
`markdownlint` lints every Markdown file but the records, at the one pin
the `Makefile` sets (`MARKDOWNLINT`); `links-check` checks every relative
link; `disclosure-check` fails on a real home path, macOS, Linux or
Windows, in any file, and reads nothing of the host
(`docs/decisions/0063-MADR-align-docs-ci-and-disclosure-gates.md`). The
self-test's workflow contract fails when a Markdown-only change would skip
a gate that reads Markdown: a new gate goes in `MARKDOWN_GATES` or
`CODE_GATES` in `scripts/test_gates.py`. A coverage floor is changed only in
`scripts/coverage-floors.txt`, by a record.

## Tools

`scripts/` holds the gates CI runs. `tools/` holds the maintainer tools
([`tools/README.md`](tools/README.md); 0035-MADR), which CI does not run:

- `python3 -B tools/gate.py` runs every local check on a scratch clone of
  the working tree, once the load average is below the CPU count. Run it
  before staging a phase. `--markdown` runs only what a change to Markdown
  alone needs: CI's docs gates, the identifier scan, the record lint and
  the changed records' claims; it waits for the load too, and refuses any
  other change (0067-MADR D4, A2).
- `tools/plant.py SPEC.json` proves a new check fails on a planted breach,
  on a scratch clone, never in the tree.
- `tools/redgreen.py SPEC.json --expect fail|pass [--rev REV]` runs named
  tests on a clone and requires each to fail, or each to pass: a new test
  seen red at the code before its fix, a record's tests seen green with
  none missing (0067-MADR D1).
- `tools/leakfind.py PACKAGE` names the tests behind a leak the
  `localonly` guard reports, which names hosts only; `--ssh ALIAS --dir
  DIR` runs it in a dev host's checkout (0067-MADR D2).
- `tools/denyscan.py --changed` and `tools/linkcheck.py` are the
  identifier scan and the link check. The link check and the home-path
  rule are CI's `scripts/check_links.py` and `scripts/check_disclosure.py`,
  which they import (0063-MADR R2).
- `tools/apidiff.py OLD [NEW]`, `tools/liveskips.py`,
  `tools/consumer.py` and `tools/offline.py` serve a release's record.
- `tools/cachecensus.py [--any-url]` reports the tests that write the
  process's catalog caches, on a scratch clone: a loopback URL by default,
  and with `--any-url` any URL, by the whole key, with each key two tests
  share (0058-MADR D5, D7).
- `tools/releasewindow.py` runs the changelog self-tests on three scratch
  clones, one per release state (the date step untagged, tagged, and a tag
  made before it), with their plants; run it after a change to
  `scripts/check_changelog.py` or its cases (0094-MADR RS17).
- `tools/grokprobe.py` is the owner's Grok quota probe: it reads a stored
  Grok session, sends one request, and writes only redacted fields to
  `tmp/grokprobe-0100/` (0100-MADR D9). The owner runs it, never an agent.
- `tools/records.py add RECORD...` and `status RECORD STATUS` change a
  record's status and its index row together, and `open` lists the
  records still open (0067-MADR D3); `tools/recordlint.py
  --changed` reports the markdownlint findings an edit adds to a record;
  `tools/claims.py --plants SPEC.json` proves a record's claims fail when
  planted false (0047-MADR).
- `tools/edit.py SPEC.json` makes exact replacements, appends and new
  files, with any text read from a file beside the spec.
- `go run ./llmprovider/internal/cmd/sdkaudit` reports the API's measures,
  and `-check` the violations of R50–R52 (0048-MADR D8). It is the one
  maintainer tool in Go, not Python, because it parses Go with `go/ast`, which
  a regular expression cannot match; as a package of the module it meets the
  module's rules (its R2 row, its tests, R47's 80 %).

Write every script, loops and waits included, in Python, not shell. A
script worth running twice belongs in `tools/`, with a test in
`tools/test_tools.py`; `make tools-test` runs them.

A test that lists or probes models through the catalog gives its calls a
cache of their own, so that no other test, and no second run of itself,
reads what it leaves: `testCache(t)` in `Options.ProviderOptions` in the
wizard, and each provider package's `build`, which adds it. Only a step
that tests the process's cache on purpose uses it, under a credential
unique to the run (0058-MADR D1, D6). `tools/gate.py`'s `test-repeat` and
`tools/cachecensus.py --any-url` find a test that does not.

No test sends a request off the machine: a test serves its own replies,
and one that needs a models.dev document parses one and hands it in with
`catalog.WithMetadata`, as the `extractDoc` helper of `llmprovider`,
`llmprovider/providers`, `claude`, `kilo`, `opencode` and
`internal/wiretest`, and the `servedDoc` helper of `catalog`,
`llmprovider/providers`, `grok`, `huggingface`, `opencode` and `together`,
do (`gemini`, `openai`, `ollama` and `chatcompat` have neither); the SDK
fetches none (0093-MADR D12). In `catalog`, `wizard` and the `claude`,
`gemini`, `grok`, `openai` and `chatcompat` packages, a `TestMain` runs the
tests behind `internal/localonly`'s guard, which fails the run, naming each host,
when one is sent; a package whose tests list models opts in the same way.
The live tests, built with `live_gateways`, are outside it
(0065-MADR-tests-reach-no-outside-host.md).

## Live tests

Live tests call real services and are opt-in:

```bash
go test -tags live_gateways ./llmprovider/... -run Live
```

`./llmprovider/...` includes the live tests in `auth` and `catalog`. A
provider's live tests run when its key variable is set (`ProviderEnvVars()`),
and skip without it. These suites are switched on by their own variable:
`LLMPROVIDER_LIVE_CHATGPT`, `LLMPROVIDER_LIVE_BROWSER_LOGIN` (the ChatGPT and
Grok browser logins), `LLMPROVIDER_LIVE_DEVICE_LOGIN` (the Grok, Kilo and
OpenAI device logins), `LLMPROVIDER_LIVE_CHATGPT_PLAN` (the ChatGPT plan sign-in),
`LLMPROVIDER_LIVE_GROK_CLI`, `LLMPROVIDER_LIVE_TOGETHER` (with
`TOGETHER_API_KEY`), and `LLMPROVIDER_LIVE_GEMINI_429` (with
`LLMPROVIDER_LIVE_GEMINI_429_MODEL` and `LLMPROVIDER_LIVE_GEMINI_429_BURST`; it
exhausts a Gemini rate limit on purpose). `LLMPROVIDER_LIVE_0102` switches on
`TestLive_DiscoverEndpoints_0102`, which asks a local Ollama through
`chatcompat.Discover` at `LLMPROVIDER_LIVE_0102_ENDPOINT` (default
`127.0.0.1:11434`); nothing is generated or billed. A record's own measurement test is
switched on by `LLMPROVIDER_LIVE_<NNNN>`, with suffixes for its options, as
that record says; 0081's earlier-grant probe, `TestLive_EarlierGrant_0081`,
is the owner's to run and never an agent's, signs in twice at one provider
(`LLMPROVIDER_LIVE_0081_PROVIDER`: `chatgpt`, `plan`, `grok` or `kilo`), and
prints step lines, a verdict and, after it, one revocation line per grant it
obtained (a status, an error's kind, an allow-listed OAuth code and a request
count per step; a status and a kind per revocation; never a token, a code, a
URL or an id). Only `plan`'s grants are revoked automatically, after the
verdict; `chatgpt`'s and `grok`'s are left on purpose (the owner's rulings: the
run makes no revocation request for them, and their lines read `by_hand`), Kilo
has no revocation, and the plan lists what is left and where to remove it by
hand.
Its four commands, which
carry `-timeout 15m` and write that output to a file under `tmp/` (git-ignored)
while Kilo's user code goes to the terminal alone, and what each verdict
decides, are in
`docs/decisions/0081-PLAN-a-cancelled-sign-in-saves-nothing.md`, Phase 1b,
as amended on 2026-11-18 and 2026-11-19 (the amendment's "The commands" replaces
the numbered steps' commands, which are not to be run).
0087's Windows probe, `TestLive_RawEnterBytes_0087`, is switched on by
`LLMPROVIDER_LIVE_0087`: `pty` is an agent's run, on pseudo consoles the test
makes, through `run-on-host --need windows`; `console` is the owner's, in a
classic console window and then a Windows Terminal tab, with no
redirection. It reads no key and reaches no network, and writes only
allowlisted lines (mode, console kind, case, result word, line-ending bytes)
to `tmp/live-0087/`; the commands are in
`docs/decisions/0087-PLAN-late-line-feed-after-a-hidden-entry.md`, Phase 1.
0088's window measurement, `TestLive_ClaudeWindowRefusal_0088`, is switched on
by `LLMPROVIDER_LIVE_0088`, with `LLMPROVIDER_LIVE_0088_MODEL` naming a Claude
model before 4.5 and `ANTHROPIC_API_KEY` in the environment: one request of
about 184,000 input tokens with `max_tokens` 32,000, its status, error type
and message, redacted, written to
`llmprovider/providers/claude/testdata/window-0088/refusal.json`; it is run
once, and a second run needs the owner's word
(`docs/decisions/0088-PLAN-default-output-limit-from-model-facts.md`, its
first and sixth amendments).
0089's Kilo measurement, `TestLive_OmittedLimit_0089`, is switched on by
`LLMPROVIDER_LIVE_0089`, with `LLMPROVIDER_LIVE_0089_MODELS` naming the Kilo
models (default `anthropic/claude-haiku-4.5`) and `KILO_API_KEY` in the
environment: one streamed request per model that asks for more output than the
model's stated limit and sends no limit, each with a 20-minute deadline, so
`-timeout` must be 20 minutes per model plus 10 (`30m` for the default model;
the test fails at once, with that text, when go test's deadline is shorter);
it writes only
an allowlisted line (model, status, finish reason, token counts, stated limit,
verdict) to `tmp/live-0089/results.txt`, and only a `length` finish decides
(`docs/decisions/0089-PLAN-model-output-limit-discovery.md`, "OQ1 (1)'s
measurement").
The login tests need a person to sign in. Each keeps its
checks after the sign-in in a function in `llmprovider/live_checks_test.go`,
which an offline twin in `llmprovider/live_twins_test.go` runs against a fake.
A planted break of one of those checks runs on its twin (0046-MADR D3). CI only
vets the live-tagged files (`go vet -tags live_gateways ./...`); it never runs
them. `scripts/check_tables.py` checks that every variable a live test reads is
named here, or is a record's.

A test that runs its own binary again as a child tells the child so by a
variable of its own, never one for a person to set: `SDK_TEST_0081_STORE`
and `SDK_TEST_0081_SIGNAL` (`wizard/save_at_end_0081_test.go`),
`WIZARD_TEST_PTY_CHILD_0087` and `WIZARD_TEST_PTY_DIR_0087`
(`wizard/late_lf_0087_windows_test.go`, Windows only),
`LLMPROVIDER_TEST_PROXY_CHILD` (`llmprovider/providers/proxy_test.go`),
`LLMPROVIDER_TEST_CLAUDE_KEY_HELPER`
(`llmprovider/providers/claude/reauth_test.go`), `OWNERPERM_TEST_CHILD_0103`
(`llmprovider/ownerperm/child_test.go`) and `AUTH_TEST_CHILD_0103`
(`llmprovider/auth/child_0103_test.go`). Each child part runs only
when its parent launched it, which the parent proves by a marker file it
writes in its own temporary directory, so a value left set in a shell is
ignored and the test runs as the parent (0090-MADR T13).
`scripts/check_tables.py` checks that every string literal of the form
`*_TEST_*` in a test file is named, as a whole word, here or by a record
whose number the variable's name carries. A name written only inside a Go
comment is not such a literal, so it need not be named here, and one named
here that only a comment holds is reported (0099-MADR F16).

## Recorded fixtures

A fixture recorded from a live service is redacted before it is committed:
an account, user or organization id becomes its prefix and `REDACTED`
(`user-REDACTED`), and so does an Anthropic workspace id
(`wrkspc_REDACTED`); a UUID that is not a public object's becomes the nil
UUID, and an e-mail address `user@example.com`. `make fixtures-check`
(`scripts/check_fixtures.py`, 0047-MADR D1; the workspace id, 0064-MADR),
which CI runs, finds any that is not; it prints a fingerprint, never the
value. A hit that a review admits, such as a public model's id, goes in
`scripts/fixtures-baseline.txt` by `scripts/check_fixtures.py --write-baseline`,
with the review named in its header.

## Identifiers

Nothing committed carries a hostname, account name, org-internal path, or a
real-machine absolute path. Use placeholders (`<user>`, `/home/<user>/...`).

- When recording an identifier scan in a record or a commit, describe what was
  scanned for ("the local account name", "the hostname domain"); never quote
  it.
- Pushes to GitHub pass through a global pre-push disclosure guard. Before
  asking the owner to push, run the guard itself over the outgoing commits:

  ```bash
  echo "refs/heads/main $(git rev-parse HEAD) refs/heads/main $(git rev-parse origin/main)" |
    python3 ~/.global-git-hooks/github-disclosure.py pre-push origin "$(git remote get-url origin)"
  ```

- Never bypass it with `--no-verify`.
- CI's `make disclosure-check` fails on a real home path in any file. The
  account name, the host name and the guard's private deny list are
  checked only on the host, by `tools/denyscan.py` and the guard; CI holds
  none of them (0063-MADR R3).

## Commits

`git commit --no-edit`. Never pass `-m` / `--message` / `-F`. The global
`prepare-commit-msg` hook writes the message from the staged diff. This
repository sets a local `user.name` / `user.email`; do not override it.
