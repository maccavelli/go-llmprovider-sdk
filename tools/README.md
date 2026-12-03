# Maintainer tools

The tools a maintainer, or an agent, runs while working in this repository,
as [0035-MADR](../docs/decisions/0035-MADR-maintainer-tools-in-python.md)
decides. The gates CI runs are in [`scripts/`](../scripts/); these are not run
by CI.

Each tool is Python 3 on the standard library. Each finds the repository root
from its own file, so it runs from any working directory. None names a host,
an account or a machine path. Anything outside the repository is an argument.

Exit codes, for every tool: **0** clean, **1** a finding, **2** a tool error.

| Tool | What it does | Usage |
| :--- | :--- | :--- |
| `gate.py` | the local gate: 30 checks on a scratch clone of the working tree, staged there, started once the load average is below the CPU count; `--markdown` runs only what a Markdown-only change needs: CI's docs workflow's gates (`MARKDOWN_GATES` in `scripts/test_gates.py`), the identifier scan, and, in the tree, `recordlint.py --changed` and `claims.py` on the changed records that hold an evidence index, none being clean; it waits for the load too, since `gate-selftest` runs Go tests, and refuses a change to any other file (0067-MADR D4, A2) | `tools/gate.py [--src DIR] [--out DIR] [--max-load N] [--timeout S]` or `tools/gate.py --markdown` |
| `grokprobe.py` | the owner's Grok quota probe: one streamed request on a stored Grok session, from gobble's `auth.json` or an SDK token store, refused before sending when the session is not Grok's, has under five minutes left, or holds a malformed token. It writes only the status, the rate-limit headers' values (every other header by name), the event types, and the error objects by an allowlist, where a member outside it keeps its name and loses its value. It follows no redirect and never refreshes the session (0100-MADR D9, amendment 9). The owner runs it, never an agent | `tools/grokprobe.py --gobble-auth PATH` or `--sdk-store DIR`, `[--model M] [--out FILE]` |
| `plant.py` | runs plants from a JSON spec on a scratch clone; fails if any plant is not caught; a plant's text may be read from a file (`old_file`, `new_file`) | `tools/plant.py SPEC.json` |
| `redgreen.py` | named tests, each red or each green, on a clone: at a revision, with test files copied from the working tree and functions dropped so the package builds, or the working tree itself; a name with no `--- FAIL` or `--- PASS` line, or in a package that does not build, is a finding, since `go test -run` passes a name that matches nothing (0067-MADR D1) | `tools/redgreen.py SPEC.json --expect fail\|pass [--rev REV] [--out DIR]` |
| `leakfind.py` | the tests behind a leak `internal/localonly`'s guard reports, which names hosts, never tests: the package run whole, then in chunks, then each test of a leaking chunk alone, then, when only the chunk leaks, each test left out in turn to name the set the leak needs; each set run up to `--runs` times. On a scratch clone, or with `--ssh ALIAS --dir DIR` in a checkout on a dev host, for a leak one platform shows; it never copies there (0067-MADR D2) | `tools/leakfind.py [--chunk N] [--runs N] [--ssh ALIAS --dir DIR] PACKAGE` |
| `linkcheck.py` | every relative link in every Markdown file resolves, by CI's `scripts/check_links.py` | `tools/linkcheck.py [--detail FILE]` |
| `denyscan.py` | no file names this machine's account, its host, or a real home path, macOS, Linux or Windows, by CI's `scripts/check_disclosure.py` rule; it prints the kind of hit, never the identifier | `tools/denyscan.py FILE...` or `--changed` |
| `apidiff.py` | every exported API change between two refs, or a ref and the tree, at `scripts/check_api.py`'s pin | `tools/apidiff.py OLD [NEW]` |
| `edit.py` | exact replacements, appends and new files from a JSON spec, each asserted, all applied or none; any text may be read from a file beside the spec (`old_file`, `new_file`, `append_file`, `create_file`) | `tools/edit.py SPEC.json` |
| `records.py` | a record's status and date, and its row in `docs/README.md`, changed together; `add` indexes a record and updates the count; `scripts/check_records.py`'s checks run after; `open` lists the records still open, a MADR `proposed`, a PLAN `proposed` or `in-progress`, and writes nothing (0067-MADR D3) | `tools/records.py add RECORD...`, `status RECORD STATUS [--date YYYY-MM-DD]` or `open` |
| `recordlint.py` | the markdownlint findings an edit adds to a record: each rule counted at `HEAD` and in the tree, on copies, with the records' own conventions (MD004 `consistent`, MD010 `code_blocks: false`) | `tools/recordlint.py RECORD...` or `--changed` |
| `liveskips.py` | sorts a `go test -v` run into passes, skips with their reasons, and failures | `tools/liveskips.py RUN.txt` |
| `consumer.py` | after a tag: a consumer of every public package built for six platforms, and optionally a dependent repository moved to the version | `tools/consumer.py VERSION [--dependent PATH]` |
| `claims.py` | each row of a record's evidence index holds its text, on its line, at the revision the record's `<!-- claims: … -->` marker names; `--changed` passes over a changed record with no marker, which keeps no evidence index, while a record named on the command line is always checked, and so is every changed record when `--rev` is given (0095-MADR FU20); finds other repositories beside this one; `--json` for agents, `--fixes` writes an `edit.py` spec for rows found on another line; `--plants SPEC.json` runs plants of false claims on a copy of a record, each of which must fail. Run by hand before a record is staged, not by the gate | `tools/claims.py RECORD...` or `--changed`, `[--repo NAME=DIR] [--rev NAME=REV] [--json] [--fixes SPEC.json]`, or `--plants SPEC.json` |
| `goldendiff.py` | each G-wire golden under `llmprovider/providers/*/testdata/wire/` differs from a revision only in a request body's output-limit field, its 8192 removed or changed to another number (0088-MADR ST100), and with `--stream` in the stream form a plain `Generate` takes when the SDK chose its limit or left it out (ST88: `stream`, `stream_options`, `Accept`, a `:streamGenerateContent?alt=sse` path); a new golden only an `explicit-8192.json`, carrying 8192 or none, and plain unless its route always streams; with `--ranked-listings`, a change to the `result` of exactly the five listing goldens 0093-MADR D12 (e) regenerated (MH58); it prints each finding's path and values, and changes nothing | `tools/goldendiff.py --rev REV [--stream] [--ranked-listings] [--repo DIR] [--root DIR]` |
| `catalogcheck.py` | at a refresh: records a snapshot with `internal/cmd/catalogs -snapshot`, ranked with the models.dev document `--doc` names (required: the SDK fetches none, 0093-MADR D13), or checks one given with `--dir`, and reports how many of each open catalog's six changed under each profile, against the newest committed snapshot (`TestCatalogCheck0041_Sixes`, run with `LLMPROVIDER_SNAPSHOT_DIR`); the agreement tests it also ran went with the rules they compared (0062-MADR D8). It reports and never edits (0041-MADR D7); a finding is for a person to review, not a gate | `tools/catalogcheck.py --doc FILE [--dir DIR \| --out DIR] [--baseline DIR]` |
| `cachecensus.py` | the tests that leave a loopback URL in the process's listing, Ollama show or probe cache, where a later test whose `httptest` server gets the same port would read it: four places instrumented (no metadata fetch since 0093-MADR D13) on a scratch clone, each anchor asserted once in the tree first, the packages run with `go test -v -p 1 -parallel 1`, and each write given to its package and top-level test (0058-MADR D5). `--any-url` reports a write at any URL, a listing by its whole key (the credential's fingerprint, never the credential), and each key two tests share (its amendment of 2026-10-24, D7). It reports; CI does not run it | `tools/cachecensus.py [--src DIR] [--out DIR] [--json] [--any-url] [PACKAGE...]` |
| `offline.py` | after a tag: a program reads a `ModelInfo` from a metadata document it hands in with `catalog.WithMetadata`, with no request, built for six platforms; two built-in plants must each fail it; a `VERSION` before `v1.33.0` exits 2, naming the revision whose copy checks it (0093-MADR D13) | `tools/offline.py VERSION [--metadata FILE] [--provider ID] [--model ID]` |
| `releasewindow.py` | the changelog self-tests in each release state, not only the tree's: three scratch clones, each first tagging any section the tree has dated but not tagged; `window` with the next release's date step committed and untagged, and the nested module's too; `tagged` with it tagged at its date; `early` with the next tag made before its date step. In each it runs the changelog cases and `make changelog-check`, then each plant of its `PLANTS` the state must catch, through `plant.py --root`; a FAIL line names each failing state and check, a plant whose anchor does not match is labelled apart, and each output is kept. The next version is the newest release plus one minor, dated today (UTC); a newest tag ahead of its section is date-stepped at its tag's date first. Each clone is removed when its state ends, unless `--keep`. About 7 minutes; CI does not run it (0094-MADR RS17, RS33 to RS35) | `tools/releasewindow.py [--src DIR] [--out DIR] [--states window,tagged,early] [--no-plants] [--keep]` |

Two rules govern the rows `claims.py` checks (the owner's rulings of
2026-11-14):

- **Pins stand at a release.** A row is evidence for a decision at the commit
  it was made on, and stays pinned there. A release re-pins nothing; a row
  that fails at `HEAD` and holds at its pin is as it should be, as at
  `v1.30.0`.
- **A row is added when a decision record asserts a fact about code.** Edits
  to the README, `docs/architecture.md` and the changelog add no rows: the
  docs checks cover them.

`_common.py` holds what they share:

- the repository root;
- a runner that never uses a shell;
- the load wait;
- the scratch clone.

## The gate's checks

In order:

1. `pre-add-check`.
2. `go vet` for darwin, linux and windows, with and without
   `live_gateways`.
3. `go test -race -cover`, then `go test -shuffle=on`.
4. `go mod tidy -diff`, `lint`, `parity-check`, `dep-check`,
   `coverage-check`, `api-check`, `contract-check` (the nested module
   `authcontract`, 0073-MADR D7), `generate-check`, `records-check`,
   `tables-check`, `fixtures-check`, `changelog-check`, `docs-check` and
   `gate-selftest`.
5. `make markdownlint`, on every Markdown file but the records, with the
   local `markdownlint-cli2` for CI's `npx` at the same pin.
6. `TestWireGoldens` three times.
7. `links-check` and `disclosure-check`, CI's targets (0063-MADR R1-R3),
   then the identifier scan of the changed files.
8. `tools-test`.

Each check's output is in `--out`, with the exit codes in `summary.out`.

## Plant specs

```json
{"packages": ["./llmprovider/catalog/"], "run": "_0033$",
 "plants": [{"name": "the decoder drops limit.output", "file": "llmprovider/catalog/model_metadata.go",
             "old": "…", "new": "…"}]}
```

`"command"` replaces the default `go test -count=1 -run RUN PACKAGES`, so a
spec can plant in `tools/` and run `make tools-test`'s command.

## Red and green specs

```json
{"tests": {"./wizard/": ["TestBaseURL_QueryNotShown_0066"]},
 "files": ["wizard/notices_0066_test.go"],
 "drop": ["TestSomethingNewer"]}
```

`redgreen.py --expect fail --rev REV` clones at `REV`, copies `"files"` from
the working tree, drops each function in `"drop"` with its comment, and
requires each named test to print `--- FAIL`. `--expect pass` without
`--rev` runs the working tree, and requires `--- PASS`. `"files"` and
`"drop"` need `--rev`.

## Tests

`make tools-test` runs [`test_tools.py`](test_tools.py). Each tool there fails
on a planted input and passes a clean one, in temporary directories. Run it
after changing a tool. The gate runs it too. To run it without `make`, run
`python3 -B -m unittest test_tools` from `tools/`, or
`python3 -B -m unittest discover -s tools -p test_tools.py` from the
repository root: the tests import the tools as top-level modules.

## The one tool in Go

`llmprovider/internal/cmd/sdkaudit` is a maintainer tool written in Go, not
Python, as 0048-MADR D8 decides: it parses the module with `go/ast`, which no
regular expression matches. It lives beside `internal/cmd/catalogs`, as a
package of the module, so the module's checks hold it: its rows in the
package tables, its tests, and R47's 80 % coverage.

```bash
go run ./llmprovider/internal/cmd/sdkaudit            # the measures, as JSON
go run ./llmprovider/internal/cmd/sdkaudit -check     # R50–R52's violations
```

With `-check` it exits 1 on a violation. `-rules` picks the rules, and
`-codedoc` the packages whose comment must hold a code block.
