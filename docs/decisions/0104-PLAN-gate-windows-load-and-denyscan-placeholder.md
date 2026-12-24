---
status: "complete"
date: 2026-12-24
associated-madr: "0104-MADR-gate-windows-load-and-denyscan-placeholder.md"
---
# Implement: Let tools/gate.py run on Windows and teach denyscan the placeholder home form

Associated MADR: [0104-MADR-gate-windows-load-and-denyscan-placeholder.md](0104-MADR-gate-windows-load-and-denyscan-placeholder.md)

## Grounding Reference

The MADR above. Its cited lines are re-read at HEAD as step 1 before anything is built.

## Prerequisites

* The owner accepts the MADR, rules its open rows, and approves this plan.
* The owner says `proceed` or `do phase 1`.

## Goal

Land the decided rows of the MADR's state table, each with a test seen failing first. Open rows wait for the owner's ruling.

## Scope

Only the tool and its tests named in the MADR, and this repository's records index. Nothing else changes.

## Implementation Steps

1. Re-ground the cited lines at HEAD.
2. Tests first, red.
3. Fix.
4. Run the gate tests on the Windows laptop host via run-on-host (L1 is the Windows case).
5. Plant each fix.

Exit criterion: no blocker, every decided row tested, plants caught.

## Verification

* Tool tests exit 0 on this Mac and on Windows.
* `make records-check` exits 0.

## Rollback

One commit per phase after the pre-add checks; revert the commit to roll back. No release or tag is involved.

## Completion Criteria

No blocker, every decided row tested, every plant caught, the repository's own gates exit 0, and each open row ruled and built or struck.

## Execution record

Pass 1, 2026-12-24 (owner: "Accept and build all 7 (Recommended)"; the MADR is accepted, no row open).

* Step 1, re-ground: `tools/gate.py` called `os.getloadavg()` at the two print sites; `tools/denyscan.py` matched `HOME_PATHS` per line with no placeholder test; `tools/_common.py` `wait_load` defaulted to `os.getloadavg()`. All as the MADR cites.
* Step 2, red: tests `TestNoLoadAverage.test_l1_*`, `test_l2_*` and `TestDenyScan.test_l3_*`, `test_l4_*` added to `tools/test_tools.py`. Before the fix, `python3 -B -m unittest test_tools` reported 2 ERROR (L1, L2) and 1 FAIL (L3); L4 passes before and after because it guards the real-path hit.
* Step 3, fix: `_common.load_average()` returns the load or None on `AttributeError`/`OSError`; `wait_load` returns True at once on None; `gate.py` prints "load average unavailable" and goes on; `denyscan.home_path_in` ignores a match whose previous character is `>`. After: 144 tests OK on this Mac.
* Step 4, Windows: `run-on-host --host <windows laptop> -- python tools/test_tools.py TestNoLoadAverage TestDenyScan TestWaitLoad` exit 0, 11 tests OK. `python tools/gate.py --markdown` there printed "gate: load average unavailable on this host; not waiting for the load to fall" and went on to the clone (exit 1 only because the change touches non-Markdown files, "nothing run"); the unfixed tool raises AttributeError on that line. One earlier attempt exited 75 on a dropped ssh before the command started; it was repeated once.
* Step 5, plants on a scratch copy of `tools/`: catching `AttributeError` only (L2) failed `test_l2_*`; catching `OSError` only (L1) failed `test_l1_*`; removing the `>` test (L3) failed `test_l3_*`; making `home_path_in` always False (L4) failed `test_a_named_home_path_is_a_hit` and the Windows-path test. The plant script is a scratch file, not committed.
* Not done: `check_disclosure.py` shares the home-path pattern and was not changed; the MADR scopes the fix to denyscan.
