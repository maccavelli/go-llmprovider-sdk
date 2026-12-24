---
status: "accepted"
date: 2026-12-24
decision-makers: owner
---
# Let tools/gate.py run on Windows and teach denyscan the placeholder home form

## Context and Problem Statement

Two tool defects. (1) `tools/gate.py` calls `os.getloadavg()` (lines 170 and 174), which does not exist on Windows; the follow-up was filed under the coordinator but the code is here. (2) `tools/denyscan.py` reports a path made of the `<TMP>` placeholder followed by a home segment and a name as a machine home path (line 79), although its docstring says a placeholder home path such as `/home/<user>/` is not a hit; it fires whenever a record carrying that placeholder is edited. The follow-up was listed under go-shared; denyscan is this repository's tool.

## Decision Drivers

* A silent wrong answer in a gate or tool is worse than a loud one.
* Each fix is small and needs a test seen failing first.
* Fleet records name no host, account or real path.

## Considered Options

* Fix both in one small phase (recommended)
* Fix gate.py only
* Leave as listed

## Decision Outcome

Chosen option: "Fix both in one small phase", because fix both; they are independent and each is a few lines.

Accepted 2026-12-24 by the owner's ruling "Accept and build all 7 (Recommended)"; no row is open.

### State table

| Row | Case | State | Outcome | Test |
| :--- | :--- | :--- | :--- | :--- |
| L1 | `os.getloadavg` missing (Windows) | decided | the load wait is skipped with a one-line note; the run proceeds | test: monkeypatched module without `getloadavg` |
| L2 | `os.getloadavg` raises `OSError` | decided | same as L1 | test: stub that raises |
| L3 | a `<TMP>` placeholder, then a home segment, a name and a tail | decided | not a hit: a `<...>/home/` prefix is a placeholder | test: line with that text is clean |
| L4 | a path under `/home/` with a real user name | decided | still a hit | test: real home path still flagged |

## Consequences

* Good, because each decided row has one test that fails on the unfixed tool.
* Bad, because an open row waits for the owner and its fix is not built until then.
