#!/usr/bin/env python3
"""tools-test: each maintainer tool fails on a planted input, and passes a clean one.

Defined by docs/decisions/0035-MADR-maintainer-tools-in-python.md D3, and
written in 0035-PLAN Phase 1. Every case runs in a temporary directory and
never touches the tree. An identifier the identifier scan looks for is built
at run time, so this file holds none.

Usage:
  make tools-test
  python3 -B -m unittest discover -s tools -p 'test_*.py'
"""
from __future__ import annotations

import contextlib
import getpass
import http.server
import io
import json
import os
import re
import shutil
import subprocess
import tempfile
import threading
import time
import unittest
from pathlib import Path
from unittest import mock

import _common
import apidiff
import cachecensus
import catalogcheck
import claims
import consumer
import denyscan
import edit
import gate
import grokprobe
import leakfind
import linkcheck
import liveskips
import offline
import plant
import recordlint
import records
import redgreen
import releasewindow


def git(cwd: Path, *args: str) -> None:
    subprocess.run(["git", *args], cwd=cwd, check=True, capture_output=True)


def temp_repo(test: unittest.TestCase) -> Path:
    """A fresh git repository in a temporary directory, removed after the test."""
    tmp = tempfile.TemporaryDirectory()
    test.addCleanup(tmp.cleanup)
    root = Path(tmp.name)
    git(root, "init", "-q")
    git(root, "config", "user.email", "tools-test@invalid")
    git(root, "config", "user.name", "tools-test")
    return root


def call(main, *argv: str) -> tuple[int, str]:
    """Run a tool's main with argv, returning its exit code and its output."""
    out = io.StringIO()
    with contextlib.redirect_stdout(out), contextlib.redirect_stderr(out):
        rc = main(list(argv))
    return rc, out.getvalue()


class TestRoot(unittest.TestCase):
    def test_root_holds_go_mod(self) -> None:
        self.assertTrue((_common.ROOT / "go.mod").is_file())

    def test_root_does_not_follow_the_working_directory(self) -> None:
        before = os.getcwd()
        self.addCleanup(os.chdir, before)
        with tempfile.TemporaryDirectory() as tmp:
            os.chdir(tmp)
            self.assertEqual(_common.ROOT, Path(_common.__file__).resolve().parent.parent)


class TestWaitLoad(unittest.TestCase):
    def test_waits_until_the_load_falls(self) -> None:
        loads, slept = iter([50.0, 1.0]), []
        ok = _common.wait_load(10, 60, load=lambda: next(loads), sleep=slept.append, clock=lambda: 0.0)
        self.assertTrue(ok)
        self.assertEqual(len(slept), 1)

    def test_gives_up_at_the_timeout(self) -> None:
        ok = _common.wait_load(10, 0, load=lambda: 50.0, sleep=lambda _: None, clock=lambda: 0.0)
        self.assertFalse(ok)


@contextlib.contextmanager
def no_getloadavg(raises: type[BaseException] | None = None):
    """os.getloadavg absent (Windows) or raising raises (0104-MADR L1, L2)."""
    saved = getattr(os, "getloadavg", None)
    if raises is None:
        if saved is not None:
            del os.getloadavg
    else:
        os.getloadavg = mock.Mock(side_effect=raises("no load"))
    try:
        yield
    finally:
        if saved is not None:
            os.getloadavg = saved


class TestNoLoadAverage(unittest.TestCase):
    """0104-MADR L1, L2: a host with no load average skips the wait."""

    def check_skips(self, raises: type[BaseException] | None) -> None:
        with no_getloadavg(raises):
            self.assertTrue(_common.wait_load(0.0, 0, sleep=lambda _: None, clock=lambda: 0.0))
            with tempfile.TemporaryDirectory() as tmp, \
                    mock.patch.object(gate, "scratch_clone", side_effect=OSError("stop here")):
                rc, out = call(gate.main, "--out", str(Path(tmp) / "o"), "--copy", str(Path(tmp) / "c"))
        self.assertEqual(rc, 2, out)
        self.assertIn("load average unavailable", out)
        self.assertNotIn("nothing run", out)

    def test_l1_a_missing_getloadavg_skips_the_wait(self) -> None:
        self.check_skips(None)

    def test_l2_a_raising_getloadavg_skips_the_wait(self) -> None:
        self.check_skips(OSError)


class TestLinkCheck(unittest.TestCase):
    def test_a_missing_target_is_a_finding(self) -> None:
        root = temp_repo(self)
        (root / "a.md").write_text("ok [b](b.md)\nbad [gone](missing.md)\n")
        (root / "b.md").write_text("back [a](a.md#top)\n")
        rc, out = call(linkcheck.main, "--root", str(root))
        self.assertEqual(rc, 1, out)
        self.assertIn("a.md:2: missing.md", out)
        self.assertNotIn("b.md", out.split("G-links:")[0])

    def test_fences_urls_and_anchors_are_not_checked(self) -> None:
        root = temp_repo(self)
        (root / "a.md").write_text("```\n[x](nowhere.md)\n```\n[w](https://example.com) [h](#here) `[c](code.md)`\n")
        rc, out = call(linkcheck.main, "--root", str(root))
        self.assertEqual(rc, 0, out)


class TestDenyScan(unittest.TestCase):
    def scan(self, text: str) -> tuple[int, str]:
        root = temp_repo(self)
        (root / "f.md").write_text(text)
        return call(denyscan.main, "--root", str(root), "f.md")

    def test_the_account_name_is_a_hit_and_is_never_printed(self) -> None:
        name = getpass.getuser()
        if len(name) < 3:
            self.skipTest("an account name under three characters is not scanned for")
        rc, out = self.scan(f"written by {name} today\n")
        self.assertEqual(rc, 1, out)
        self.assertIn("f.md:1: the local account name", out)
        self.assertNotIn(name, out)

    def test_a_placeholder_home_path_is_not_a_hit(self) -> None:
        rc, out = self.scan("see /home/<user>/x and /Users/<user>/y\n")
        self.assertEqual(rc, 0, out)

    def test_l3_a_placeholder_prefix_before_home_is_not_a_hit(self) -> None:
        rc, out = self.scan("run in <TMP>/" + "home/link/gobble and <ROOT>/" + "Users/link/x\n")
        self.assertEqual(rc, 0, out)

    def test_l4_a_real_home_path_after_a_placeholder_still_hits(self) -> None:
        rc, out = self.scan("<TMP>/ok then /home/" + "bob/x\n")
        self.assertEqual(rc, 1, out)
        self.assertIn("f.md:1: a machine home path", out)

    def test_a_named_home_path_is_a_hit(self) -> None:
        path = "/" + "Users" + "/" + "someone" + "/repo"
        rc, out = self.scan(f"clone at {path}\n")
        self.assertEqual(rc, 1, out)
        self.assertIn("f.md:1: a machine home path", out)

    def test_a_windows_home_path_is_a_hit(self) -> None:
        """disclosure-check's Windows form, which this tool imports (0063-MADR R3)."""
        path = "C:" + "\\" + "Users" + "\\" + "someone" + "\\repo"
        rc, out = self.scan(f"clone at {path}\n")
        self.assertEqual(rc, 1, out)
        self.assertIn("f.md:1: a machine home path", out)
        self.assertNotIn("someone", out)

    def test_changed_scans_the_files_git_lists(self) -> None:
        root = temp_repo(self)
        (root / "clean.md").write_text("nothing here\n")
        git(root, "add", "clean.md")
        git(root, "commit", "-q", "-m", "seed")
        (root / "new.md").write_text("clone at /" + "home" + "/someone/repo\n")
        rc, out = call(denyscan.main, "--root", str(root), "--changed")
        self.assertEqual(rc, 1, out)
        self.assertIn("new.md:1: a machine home path", out)
        self.assertIn("in 1 file(s)", out)


class TestEdit(unittest.TestCase):
    def setUp(self) -> None:
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        (self.root / "a.txt").write_text("one two two\n")
        (self.root / "b.txt").write_text("alpha\n")

    def apply(self, spec: list[dict]) -> tuple[int, str]:
        path = self.root / "spec.json"
        path.write_text(json.dumps(spec))
        return call(edit.main, "--root", str(self.root), str(path))

    def test_a_single_match_is_applied(self) -> None:
        rc, out = self.apply([{"file": "a.txt", "old": "one", "new": "1"}, {"file": "b.txt", "old": "alpha", "new": "beta"}])
        self.assertEqual(rc, 0, out)
        self.assertEqual((self.root / "a.txt").read_text(), "1 two two\n")
        self.assertEqual((self.root / "b.txt").read_text(), "beta\n")

    def test_a_double_match_changes_nothing(self) -> None:
        rc, out = self.apply([{"file": "b.txt", "old": "alpha", "new": "beta"}, {"file": "a.txt", "old": "two", "new": "2"}])
        self.assertEqual(rc, 1, out)
        self.assertIn("a.txt: 'two' matches 2 time(s), want 1", out)
        self.assertEqual((self.root / "a.txt").read_text(), "one two two\n")
        self.assertEqual((self.root / "b.txt").read_text(), "alpha\n")

    def test_no_match_changes_nothing(self) -> None:
        rc, out = self.apply([{"file": "a.txt", "old": "three", "new": "3"}])
        self.assertEqual(rc, 1, out)
        self.assertEqual((self.root / "a.txt").read_text(), "one two two\n")

    def test_a_declared_count_is_honoured(self) -> None:
        rc, out = self.apply([{"file": "a.txt", "old": "two", "new": "2", "count": 2}])
        self.assertEqual(rc, 0, out)
        self.assertEqual((self.root / "a.txt").read_text(), "one 2 2\n")

    def test_an_append_adds_at_the_end(self) -> None:
        (self.root / "c.txt").write_text("no final newline")
        rc, out = self.apply([{"file": "a.txt", "append": "three\n"}, {"file": "c.txt", "append": "next\n"}])
        self.assertEqual(rc, 0, out)
        self.assertEqual((self.root / "a.txt").read_text(), "one two two\nthree\n")
        self.assertEqual((self.root / "c.txt").read_text(), "no final newline\nnext\n")

    def test_an_append_follows_an_earlier_replace(self) -> None:
        rc, out = self.apply([{"file": "b.txt", "old": "alpha", "new": "beta"}, {"file": "b.txt", "append": "gamma\n"}])
        self.assertEqual(rc, 0, out)
        self.assertEqual((self.root / "b.txt").read_text(), "beta\ngamma\n")

    def test_a_create_makes_a_new_file(self) -> None:
        rc, out = self.apply([{"file": "new/d.txt", "create": "delta\n"}])
        self.assertEqual(rc, 0, out)
        self.assertEqual((self.root / "new/d.txt").read_text(), "delta\n")

    def test_a_create_of_an_existing_file_changes_nothing(self) -> None:
        rc, out = self.apply([{"file": "b.txt", "old": "alpha", "new": "beta"}, {"file": "a.txt", "create": "x\n"}])
        self.assertEqual(rc, 1, out)
        self.assertIn("a.txt: exists; create wants a new file", out)
        self.assertEqual((self.root / "a.txt").read_text(), "one two two\n")
        self.assertEqual((self.root / "b.txt").read_text(), "alpha\n")

    def test_text_from_files_beside_the_spec(self) -> None:
        (self.root / "old.txt").write_text("two two\n")
        (self.root / "new.txt").write_text("2\n2\n")
        rc, out = self.apply([{"file": "a.txt", "old_file": "old.txt", "new_file": "new.txt"}])
        self.assertEqual(rc, 0, out)
        self.assertEqual((self.root / "a.txt").read_text(), "one 2\n2\n")

    def test_a_missing_text_file_is_a_tool_error(self) -> None:
        rc, out = self.apply([{"file": "a.txt", "old_file": "absent.txt", "new": "x"}])
        self.assertEqual(rc, 2, out)
        self.assertEqual((self.root / "a.txt").read_text(), "one two two\n")

    def test_an_entry_of_two_shapes_is_a_tool_error(self) -> None:
        rc, out = self.apply([{"file": "a.txt", "old": "one", "new": "1", "append": "x"}])
        self.assertEqual(rc, 2, out)
        rc, out = self.apply([{"file": "a.txt", "old": "one", "old_file": "x", "new": "1"}])
        self.assertEqual(rc, 2, out)


INDEX = """# Documentation

## Records

2 records. Cite them by full filename.

| Number | Kind | Record | Status |
| :--- | :--- | :--- | :--- |
| 0001 | MADR | [First](decisions/0001-MADR-first.md) | accepted |
| 0003 | MADR | [Third](decisions/0003-MADR-third.md) | proposed |

## I want to…

| I want to… | Start here |
| :--- | :--- |
| know the first | [0001-MADR](decisions/0001-MADR-first.md) |
"""


class TestRecords(unittest.TestCase):
    def setUp(self) -> None:
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        (self.root / "docs/decisions").mkdir(parents=True)
        (self.root / "docs/reports").mkdir()
        (self.root / "docs/README.md").write_text(INDEX)
        self.write("0001-MADR-first.md", "accepted", "First")
        self.write("0003-MADR-third.md", "proposed", "Third")

    def write(self, name: str, status: str, title: str, extra: str = "") -> Path:
        path = self.root / "docs/decisions" / name
        path.write_text(f"---\nstatus: {status}\ndate: 2026-10-01\n{extra}---\n\n# {title}\n\nBody.\n")
        return path

    def run_records(self, *argv: str) -> tuple[int, str]:
        return call(records.main, "--root", str(self.root), *argv)

    def test_add_places_a_row_by_number_and_recounts(self) -> None:
        self.write("0002-MADR-second.md", "proposed", "Second")
        rc, out = self.run_records("add", "docs/decisions/0002-MADR-second.md")
        self.assertEqual(rc, 0, out)
        text = (self.root / "docs/README.md").read_text()
        rows = [line for line in text.splitlines() if line.startswith("| 000")]
        self.assertEqual([r[:13] for r in rows], ["| 0001 | MADR", "| 0002 | MADR", "| 0003 | MADR"])
        self.assertIn("| 0002 | MADR | [Second](decisions/0002-MADR-second.md) | proposed |", text)
        self.assertIn("3 records. Cite them by full filename.", text)
        self.assertEqual(text.split("## I want to…")[1], INDEX.split("## I want to…")[1])

    def test_add_a_plan_after_its_madr(self) -> None:
        self.write("0003-PLAN-third.md", "proposed", "Implement Third", 'associated-madr: "0003-MADR-third.md"\n')
        rc, out = self.run_records("add", "docs/decisions/0003-PLAN-third.md")
        self.assertEqual(rc, 0, out)
        rows = [l for l in (self.root / "docs/README.md").read_text().splitlines() if l.startswith("| 000")]
        self.assertEqual(rows[-1], "| 0003 | PLAN | [Implement Third](decisions/0003-PLAN-third.md) | proposed |")

    def test_add_of_an_indexed_record_writes_nothing(self) -> None:
        rc, out = self.run_records("add", "docs/decisions/0001-MADR-first.md")
        self.assertEqual(rc, 1, out)
        self.assertIn("already indexed", out)
        self.assertEqual((self.root / "docs/README.md").read_text(), INDEX)

    def test_status_sets_the_front_matter_and_the_row(self) -> None:
        rc, out = self.run_records("status", "docs/decisions/0003-MADR-third.md", "accepted", "--date", "2026-10-19")
        self.assertEqual(rc, 0, out)
        record = (self.root / "docs/decisions/0003-MADR-third.md").read_text()
        self.assertTrue(record.startswith("---\nstatus: accepted\ndate: 2026-10-19\n---\n"), record)
        self.assertIn("| 0003 | MADR | [Third](decisions/0003-MADR-third.md) | accepted |",
                      (self.root / "docs/README.md").read_text())

    def test_a_bad_status_writes_nothing(self) -> None:
        before = (self.root / "docs/decisions/0003-MADR-third.md").read_text()
        rc, out = self.run_records("status", "docs/decisions/0003-MADR-third.md", "complete")
        self.assertEqual(rc, 2, out)
        self.assertEqual((self.root / "docs/decisions/0003-MADR-third.md").read_text(), before)
        self.assertEqual((self.root / "docs/README.md").read_text(), INDEX)

    def test_the_checks_run_after_writing(self) -> None:
        self.write("0002-PLAN-second.md", "proposed", "Implement Second", 'associated-madr: "0002-MADR-second.md"\n')
        rc, out = self.run_records("add", "docs/decisions/0002-PLAN-second.md")
        self.assertEqual(rc, 1, out)
        self.assertIn("no MADR numbered 0002", out)

    def test_open_lists_the_open_records_in_number_order(self) -> None:
        self.write("0001-PLAN-first.md", "complete", "Implement First", 'associated-madr: "0001-MADR-first.md"\n')
        self.write("0003-PLAN-third.md", "in-progress", "Implement Third", 'associated-madr: "0003-MADR-third.md"\n')
        (self.root / "docs/reports/0002-REPORT-second.md").write_text("---\nstatus: observation\n---\n\n# Second\n")
        before = {p: p.read_text() for p in self.root.rglob("*.md")}
        rc, out = self.run_records("open")
        self.assertEqual(rc, 0, out)
        self.assertEqual(out.splitlines(), [
            "proposed     2026-10-01 docs/decisions/0003-MADR-third.md",
            "in-progress  2026-10-01 docs/decisions/0003-PLAN-third.md",
            "records: 2 open",
        ])
        self.assertEqual({p: p.read_text() for p in self.root.rglob("*.md")}, before)

    def test_the_open_statuses_are_check_records(self) -> None:
        self.assertEqual(set(records.OPEN), {"MADR", "PLAN"})
        self.assertLessEqual(set(records.OPEN["MADR"]), set(records.check_records.MADR_STATUSES))
        self.assertLessEqual(set(records.OPEN["PLAN"]), set(records.check_records.PLAN_STATUSES))


RECORD = "docs/decisions/0001-MADR-lint.md"
RECORD_TEXT = "# Lint\n\n* one\n* two\n\nProse.\n"


@unittest.skipUnless(shutil.which("markdownlint-cli2"), "markdownlint-cli2 is not on PATH")
class TestRecordLint(unittest.TestCase):
    """The repository config pins "-" markers; the records' "*" must not count (A2)."""

    def setUp(self) -> None:
        self.root = temp_repo(self)
        (self.root / ".markdownlint-cli2.jsonc").write_text(
            '{\n  // the repository\'s rules\n  "config": {"MD004": {"style": "dash"}, "MD013": false,},\n}\n')
        (self.root / "docs/decisions").mkdir(parents=True)
        (self.root / RECORD).write_text(RECORD_TEXT)
        git(self.root, "add", ".")
        git(self.root, "commit", "-q", "-m", "seed")

    def lint(self, *argv: str) -> tuple[int, str]:
        return call(recordlint.main, "--root", str(self.root), *argv)

    def test_an_added_finding_is_named_with_its_line(self) -> None:
        (self.root / RECORD).write_text(RECORD_TEXT + "\n\n\nMore.\n")
        rc, out = self.lint(RECORD)
        self.assertEqual(rc, 1, out)
        self.assertIn(f"{RECORD}: new findings", out)
        self.assertRegex(out, rf"{RECORD}:\d+ MD012")

    def test_old_findings_alone_pass(self) -> None:
        (self.root / RECORD).write_text(RECORD_TEXT + "\n\n\nOld.\n")
        git(self.root, "commit", "-q", "-am", "an old finding")
        (self.root / RECORD).write_text(RECORD_TEXT + "\n\n\nOld.\n\nNew prose.\n")
        rc, out = self.lint(RECORD)
        self.assertEqual(rc, 0, out)
        self.assertIn("HEAD {'MD012': 2}, tree {'MD012': 2}", out)

    def test_star_markers_and_tabs_in_code_are_the_records_convention(self) -> None:
        (self.root / RECORD).write_text(RECORD_TEXT + "\n* three\n\n```go\nfunc f() {\n\treturn\n}\n```\n")
        rc, out = self.lint(RECORD)
        self.assertEqual(rc, 0, out)

    def test_mixed_markers_are_a_finding(self) -> None:
        (self.root / RECORD).write_text(RECORD_TEXT + "\n- three\n")
        rc, out = self.lint(RECORD)
        self.assertEqual(rc, 1, out)
        self.assertRegex(out, rf"{RECORD}:\d+ MD004")

    def test_a_new_record_is_compared_with_none(self) -> None:
        new = "docs/decisions/0002-MADR-new.md"
        (self.root / new).write_text("# New\n\n\n\nText.\n")
        rc, out = self.lint("--changed")
        self.assertEqual(rc, 1, out)
        self.assertIn(f"{new}: new findings; HEAD {{}}", out)
        self.assertNotIn(f"{RECORD}:", out)


class TestScratchClone(unittest.TestCase):
    def test_the_clone_commits_the_working_tree(self) -> None:
        root = temp_repo(self)
        for name in ("kept.txt", "changed.txt", "deleted.txt"):
            (root / name).write_text(name + "\n")
        git(root, "add", ".")
        git(root, "commit", "-q", "-m", "seed")
        (root / "changed.txt").write_text("changed\n")
        (root / "new.txt").write_text("new\n")
        git(root, "rm", "-q", "deleted.txt")
        with tempfile.TemporaryDirectory() as tmp:
            dest = Path(tmp) / "clone"
            changed = _common.scratch_clone(root, dest)
            tree = subprocess.run(["git", "ls-tree", "-r", "--name-only", "HEAD"], cwd=dest,
                                  capture_output=True, text=True, check=True).stdout.split()
            self.assertEqual(sorted(tree), ["changed.txt", "kept.txt", "new.txt"])
            self.assertEqual((dest / "changed.txt").read_text(), "changed\n")
            self.assertEqual(sorted(changed), ["changed.txt", "new.txt"])


class TestGateChecks(unittest.TestCase):
    def test_the_checks_and_their_order(self) -> None:
        want = ["pre-add-check", "vet-darwin", "vet-darwin-live", "vet-linux", "vet-linux-live", "vet-windows",
                "vet-windows-live", "test-race-cover", "test-shuffle", "test-repeat", "tidy-diff", "lint", "parity-check",
                "dep-check",
                "coverage-check", "api-check", "contract-check", "generate-check", "records-check", "tables-check", "fixtures-check",
                "changelog-check", "docs-check", "gate-selftest", "markdownlint",
                "g-wire-stable", "links-check", "disclosure-check", "deny-scan", "tools-test"]
        self.assertEqual([c.name for c in gate.CHECKS], want)

    def test_the_markdown_checks_are_ci_docs_gates_then_the_scan_lint_and_claims(self) -> None:
        names = [c.name for c in gate.markdown_checks(_common.ROOT)]
        self.assertEqual(names, [*gate.MARKDOWN_GATES, "deny-scan", "recordlint", "claims"])
        self.assertIn("gate-selftest", names)

    def test_markdown_refuses_a_change_that_is_not_markdown(self) -> None:
        root = temp_repo(self)
        for name in ("notes.md", "code.go", "gone.go"):
            (root / name).write_text("x\n")
        git(root, "add", ".")
        git(root, "commit", "-q", "-m", "seed")
        (root / "notes.md").write_text("y\n")
        (root / "code.go").write_text("y\n")
        (root / "gone.go").unlink()
        work = Path(tempfile.mkdtemp())
        self.addCleanup(shutil.rmtree, work, ignore_errors=True)
        with mock.patch.object(gate, "wait_load", return_value=True):
            rc, out = call(gate.main, "--markdown", "--src", str(root), "--copy", str(work / "copy"), "--out",
                           str(work / "out"))
        self.assertEqual(rc, 1, out)
        self.assertIn("gate: code.go is not Markdown", out)
        self.assertIn("gate: gone.go is not Markdown", out)
        self.assertNotIn("notes.md is not", out)
        self.assertIn("gate --markdown: nothing run", out)
        self.assertFalse((work / "out" / "summary.out").exists())

    def test_markdown_claims_take_the_changed_records_with_an_index_and_none_is_clean(self) -> None:
        src = Path(tempfile.mkdtemp())
        self.addCleanup(shutil.rmtree, src, ignore_errors=True)
        (src / "tools").mkdir()
        (src / "tools/claims.py").write_text("import sys\nprint('given', sys.argv[1:])\n")
        (src / "docs/decisions").mkdir(parents=True)
        (src / "docs/reports").mkdir()
        indexed = ["docs/decisions/0001-PLAN-a-slug.md", "docs/reports/0002-REPORT-b.md"]
        for rel in indexed:
            (src / rel).write_text("# A\n\n<!-- claims: self=abc1234 -->\n")
        (src / "docs/decisions/0003-MADR-c.md").write_text("# C\n\nNo index; `<!-- claims: x=y -->` quoted.\n")
        (src / "docs/decisions/notes.md").write_text("<!-- claims: self=abc1234 -->\n")
        none = "claims: no record with an evidence index changed\n"
        check = next(c for c in gate.markdown_checks(src) if c.name == "claims")
        self.assertEqual(check.run(src, ["AGENTS.md", "docs/architecture.md"]), (0, none))
        self.assertEqual(check.run(src, ["docs/decisions/0003-MADR-c.md"]), (0, none))
        rc, out = check.run(src, ["AGENTS.md", indexed[0], "docs/decisions/0003-MADR-c.md", "docs/decisions/notes.md",
                                  indexed[1]])
        self.assertEqual(rc, 0, out)
        self.assertEqual(out.strip(), f"given {indexed!r}")

    def test_markdown_waits_for_the_load(self) -> None:
        root = temp_repo(self)
        (root / "notes.md").write_text("x\n")
        git(root, "add", ".")
        git(root, "commit", "-q", "-m", "seed")
        (root / "notes.md").write_text("y\n")
        work = Path(tempfile.mkdtemp())
        self.addCleanup(shutil.rmtree, work, ignore_errors=True)
        with mock.patch.object(gate, "wait_load", return_value=False) as waited:
            rc, out = call(gate.main, "--markdown", "--src", str(root), "--copy", str(work / "copy"), "--out",
                           str(work / "out"))
        self.assertEqual(rc, 2, out)
        waited.assert_called_once()
        self.assertIn("nothing run", out)
        self.assertFalse((work / "copy").exists())


GO_MOD = "module example.com/plant\n\ngo 1.21\n"
GO_SRC = "package plant\n\n// Add returns the sum of its arguments.\nfunc Add(a, b int) int { return a + b }\n"
GO_TEST = ("package plant\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n"
           "\tif got := Add(1, 2); got != 3 {\n\t\tt.Errorf(\"Add(1, 2) = %d, want 3\", got)\n\t}\n}\n")


class TestPlant(unittest.TestCase):
    def run_spec(self, plants: list[dict]) -> tuple[int, str]:
        root = temp_repo(self)
        (root / "go.mod").write_text(GO_MOD)
        (root / "plant.go").write_text(GO_SRC)
        (root / "plant_test.go").write_text(GO_TEST)
        git(root, "add", ".")
        git(root, "commit", "-q", "-m", "seed")
        spec = root.parent / (root.name + "-spec.json")
        self.addCleanup(spec.unlink, missing_ok=True)
        spec.write_text(json.dumps({"packages": ["./..."], "run": "TestAdd", "plants": plants}))
        return call(plant.main, "--root", str(root), str(spec))

    def test_a_caught_plant_passes_with_its_fail_lines(self) -> None:
        rc, out = self.run_spec([{"name": "subtracts", "file": "plant.go", "old": "a + b", "new": "a - b"}])
        self.assertEqual(rc, 0, out)
        self.assertIn("== subtracts: caught", out)
        self.assertIn("Add(1, 2) = -1, want 3", out)

    def test_an_uncaught_plant_fails_naming_it(self) -> None:
        rc, out = self.run_spec([{"name": "commutes", "file": "plant.go", "old": "a + b", "new": "b + a"}])
        self.assertEqual(rc, 1, out)
        self.assertIn("== commutes: NOT CAUGHT", out)

    def test_a_plant_from_files_is_caught_as_its_inline_twin(self) -> None:
        spec_dir = Path(tempfile.mkdtemp())
        self.addCleanup(shutil.rmtree, spec_dir, ignore_errors=True)
        (spec_dir / "old.txt").write_text("a + b")
        (spec_dir / "new.txt").write_text("a - b")
        rc, out = self.run_spec([{"name": "subtracts", "file": "plant.go", "old_file": str(spec_dir / "old.txt"),
                                  "new_file": str(spec_dir / "new.txt")}])
        self.assertEqual(rc, 0, out)
        self.assertIn("== subtracts: caught", out)
        self.assertIn("Add(1, 2) = -1, want 3", out)

    def test_a_plant_that_does_not_match_is_a_tool_error(self) -> None:
        rc, out = self.run_spec([{"name": "absent", "file": "plant.go", "old": "a * b", "new": "a / b"}])
        self.assertEqual(rc, 2, out)
        self.assertIn("absent", out)


RW_LOG = ("# Changelog\n\n## [Unreleased]\n\n### Added\n\n- Next.\n\n## [v1.1.0] - 2026-01-02\n\n- One.\n\n"
          "## [v1.0.0] - 2026-01-01\n\n- First.\n\n"
          "[Unreleased]: https://example.invalid/compare/v1.1.0...HEAD\n"
          "[v1.1.0]: https://example.invalid/compare/v1.0.0...v1.1.0\n")
RW_NESTED = "# Changelog\n\n## [Unreleased]\n\n## [v0.1.0] - 2026-01-01\n\n- First.\n"
# A fixture's changelog case holding RS3's pick line, releasewindow.RS3_PICK:
# with its carry check it picks "a"; without it, RS35's plant, "b".
RW_PICK_CASES = ("import unittest\n\n\ndef tag_exists(tree, tag):\n    return True\n\n\n"
                 "def carried_at(tree, tag):\n    return tag == \"a\"\n\n\n"
                 "class Match:\n    def __init__(self, tag):\n        self.tag = tag\n\n"
                 "    def group(self, n):\n        return self.tag\n\n\n"
                 "class Case(unittest.TestCase):\n    tree = None\n\n    def test_changelog_pick(self):\n"
                 "        newest = next((m for m in (Match(\"b\"), Match(\"a\"))\n"
                 + releasewindow.RS3_PICK +
                 "        self.assertEqual(newest.tag, \"a\")\n")


class TestReleaseWindow(unittest.TestCase):
    """releasewindow puts each clone in its release state (0094-PLAN D-5)."""

    def seed(self, log: str = RW_LOG, files: dict[str, str] | None = None) -> Path:
        """A small repository whose changelogs are in the SDK's form: v1.0.0 and v1.1.0 tagged
        at their dates, authcontract/v0.1.0 too, and [Unreleased] holding an entry; files are
        added as given."""
        root = temp_repo(self)
        (root / "authcontract").mkdir()
        (root / "authcontract/CHANGELOG.md").write_text(RW_NESTED, encoding="utf-8")
        for rel, text in (files or {}).items():
            (root / rel).parent.mkdir(parents=True, exist_ok=True)
            (root / rel).write_text(text, encoding="utf-8")
        for version, date in (("v1.0.0", "2026-01-01"), ("v1.1.0", "2026-01-02")):
            (root / "CHANGELOG.md").write_text(log if version == "v1.1.0" else "# Changelog\n", encoding="utf-8")
            git(root, "add", ".")
            subprocess.run(["git", "commit", "-q", "-m", version], cwd=root, check=True, capture_output=True,
                           env={**os.environ, "GIT_AUTHOR_DATE": f"{date}T12:00:00+0000",
                                "GIT_COMMITTER_DATE": f"{date}T12:00:00+0000"})
            git(root, "tag", version)
        git(root, "tag", "authcontract/v0.1.0")
        return root

    def clone_in(self, state: str) -> tuple[Path, str]:
        src = self.seed()
        dest = Path(tempfile.mkdtemp())
        self.addCleanup(shutil.rmtree, dest, ignore_errors=True)
        _common.scratch_clone(src, dest / "clone")
        return dest / "clone", releasewindow.make_state(dest / "clone", state, "2099-01-01")

    def file_at(self, clone: Path, rev: str, path: str = "CHANGELOG.md") -> str:
        return subprocess.run(["git", "show", f"{rev}:{path}"], cwd=clone, capture_output=True, text=True,
                              check=True).stdout

    def test_window_holds_both_date_steps_untagged(self) -> None:
        clone, nxt = self.clone_in("window")
        self.assertEqual(nxt, "v1.2.0")
        self.assertFalse(releasewindow.tagged(clone, "v1.2.0"))
        log = (clone / "CHANGELOG.md").read_text(encoding="utf-8")
        self.assertIn("## [Unreleased]\n\n## [v1.2.0] - 2099-01-01\n\n### Added\n\n- Next.", log)
        self.assertIn("[Unreleased]: https://example.invalid/compare/v1.2.0...HEAD\n"
                      "[v1.2.0]: https://example.invalid/compare/v1.1.0...v1.2.0\n", log)
        self.assertIn("## [v0.2.0] - 2099-01-01", (clone / "authcontract/CHANGELOG.md").read_text(encoding="utf-8"))
        self.assertFalse(releasewindow.tagged(clone, "authcontract/v0.2.0"))

    def test_tagged_tags_the_date_step_at_its_date(self) -> None:
        clone, nxt = self.clone_in("tagged")
        self.assertIn(f"## [{nxt}] - 2099-01-01", self.file_at(clone, nxt))
        self.assertEqual(subprocess.run(["git", "log", "-1", "--format=%cs", nxt], cwd=clone, capture_output=True,
                                        text=True, check=True).stdout.strip(), "2099-01-01")

    def test_early_tags_before_the_date_step(self) -> None:
        clone, nxt = self.clone_in("early")
        self.assertNotIn(f"## [{nxt}]", self.file_at(clone, nxt))
        self.assertIn(f"## [{nxt}] - 2099-01-01", (clone / "CHANGELOG.md").read_text(encoding="utf-8"))
        self.assertEqual(subprocess.run(["git", "log", "-1", "--format=%cs", nxt], cwd=clone, capture_output=True,
                                        text=True, check=True).stdout.strip(), "2099-01-01")

    def test_an_untagged_section_is_tagged_first(self) -> None:
        """A tree already in the window: its dated, untagged section is tagged
        at its date before the next state is made."""
        src = self.seed(RW_LOG.replace("## [Unreleased]\n\n### Added\n\n- Next.\n\n",
                                       "## [Unreleased]\n\n## [v1.2.0] - 2026-01-03\n\n- Two.\n\n"))
        dest = Path(tempfile.mkdtemp())
        self.addCleanup(shutil.rmtree, dest, ignore_errors=True)
        _common.scratch_clone(src, dest / "clone")
        nxt = releasewindow.make_state(dest / "clone", "window", "2099-01-01")
        self.assertEqual(nxt, "v1.3.0")
        self.assertTrue(releasewindow.tagged(dest / "clone", "v1.2.0"))
        self.assertEqual(self.date_of(dest / "clone", "v1.2.0"), "2026-01-03")

    def date_of(self, clone: Path, rev: str) -> str:
        return subprocess.run(["git", "log", "-1", "--format=%cs", rev], cwd=clone, capture_output=True, text=True,
                              check=True).stdout.strip()

    def test_a_tag_ahead_of_its_section_is_date_stepped(self) -> None:
        """A tree in the early state, in both namespaces: v1.2.0 and
        authcontract/v0.2.0 tagged at a commit whose files carry no section
        for them. Each state date-steps them at their tags' date first."""
        for state in releasewindow.STATES:
            with self.subTest(state=state):
                src = self.seed()
                (src / "early.txt").write_text("tagged before its date step\n", encoding="utf-8")
                git(src, "add", ".")
                subprocess.run(["git", "commit", "-q", "-m", "early"], cwd=src, check=True, capture_output=True,
                               env={**os.environ, "GIT_AUTHOR_DATE": "2026-01-05T12:00:00+0000",
                                    "GIT_COMMITTER_DATE": "2026-01-05T12:00:00+0000"})
                git(src, "tag", "v1.2.0")
                git(src, "tag", "authcontract/v0.2.0")
                dest = Path(tempfile.mkdtemp())
                self.addCleanup(shutil.rmtree, dest, ignore_errors=True)
                _common.scratch_clone(src, dest / "clone")
                nxt = releasewindow.make_state(dest / "clone", state, "2099-01-01")
                self.assertEqual(nxt, "v1.3.0")
                log = (dest / "clone/CHANGELOG.md").read_text(encoding="utf-8")
                self.assertIn("## [v1.2.0] - 2026-01-05\n\n### Added\n\n- Next.", log)
                nested = (dest / "clone/authcontract/CHANGELOG.md").read_text(encoding="utf-8")
                self.assertIn("## [v0.2.0] - 2026-01-05", nested)
                if state == "window":
                    self.assertIn("## [v0.3.0] - 2099-01-01", nested)

    def test_a_source_that_is_not_a_repository_is_a_tool_error(self) -> None:
        src, out = Path(tempfile.mkdtemp()), Path(tempfile.mkdtemp())
        for path in (src, out):
            self.addCleanup(shutil.rmtree, path, ignore_errors=True)
        rc, text = call(releasewindow.main, "--src", str(src), "--out", str(out), "--states", "window")
        self.assertEqual(rc, 2, text)
        self.assertIn("FAIL releasewindow: window: cannot make the scratch clone of ", text)
        self.assertNotIn("Traceback", text)

    def test_clones_are_removed_unless_kept(self) -> None:
        """Each state's clone goes when the state finishes, after a tool error
        too; --keep keeps it."""
        src = self.seed()
        for keep in (False, True):
            with self.subTest(keep=keep):
                out = Path(tempfile.mkdtemp())
                self.addCleanup(shutil.rmtree, out, ignore_errors=True)
                argv = ["--src", str(src), "--out", str(out), "--states", "early", "--no-plants"]
                rc, text = call(lambda a: releasewindow.main(a, today=lambda: "2099-01-01"),
                                *argv, *(["--keep"] if keep else []))
                self.assertEqual(rc, 1, text)
                self.assertEqual((out / "early").exists(), keep, text)
        broken = self.seed("# Changelog\n\n## [Unreleased]\n")
        out = Path(tempfile.mkdtemp())
        self.addCleanup(shutil.rmtree, out, ignore_errors=True)
        rc, text = call(releasewindow.main, "--src", str(broken), "--out", str(out), "--states", "window")
        self.assertEqual(rc, 2, text)
        self.assertFalse((out / "window").exists(), "the clone was left after a tool error")

    def plant_fixture(self, cases: str) -> Path:
        """A seed whose scripts/test_gates.py holds cases and whose Makefile has a
        changelog-check target that passes."""
        return self.seed(files={"scripts/test_gates.py": cases, "Makefile": "changelog-check:\n\t@true\n"})

    def run_early(self, src: Path) -> tuple[int, str]:
        out = Path(tempfile.mkdtemp())
        self.addCleanup(shutil.rmtree, out, ignore_errors=True)
        return call(lambda a: releasewindow.main(a, today=lambda: "2099-01-01"), "--src", str(src), "--out",
                    str(out), "--states", "early")

    def refs(self, repo: Path) -> str:
        return subprocess.run(["git", "for-each-ref", "--format=%(refname) %(objectname)"], cwd=repo,
                              capture_output=True, text=True, check=True).stdout

    def test_the_plant_path_runs_and_leaves_the_source_alone(self) -> None:
        """RS35's plant on a fixture whose case it breaks: caught; the source's
        refs and working tree are as they were."""
        src = self.plant_fixture(RW_PICK_CASES)
        refs = self.refs(src)
        rc, text = self.run_early(src)
        self.assertEqual(rc, 0, text)
        self.assertIn("ok   early changelog cases", text)
        self.assertIn("ok   early plant: RS3's case without its carry check (RS35)", text)
        self.assertEqual(self.refs(src), refs, "main() changed the source's refs")
        self.assertEqual(subprocess.run(["git", "status", "--porcelain"], cwd=src, capture_output=True, text=True,
                                        check=True).stdout, "")

    def test_a_plant_whose_anchor_does_not_match_is_labelled(self) -> None:
        """plant.py's exit 2, an anchor that does not match, is not reported as
        "not caught", and its output is kept."""
        src = self.plant_fixture("import unittest\n\n\nclass Case(unittest.TestCase):\n"
                                 "    def test_changelog_none(self):\n        pass\n")
        rc, text = self.run_early(src)
        self.assertEqual(rc, 1, text)
        self.assertIn("FAIL early plant: RS3's case without its carry check (RS35): exit 2 (its anchor did not "
                      "match, or plant.py's tool error); output in ", text)
        kept = re.search(r"output in (\S+early-plant-\d+\.out)", text)
        self.assertIsNotNone(kept, text)
        self.assertIn("matches 0 time(s)", Path(kept.group(1)).read_text(encoding="utf-8"))

    def test_a_tree_whose_cases_fail_prints_fail_lines(self) -> None:
        """The planted input: a tree with no changelog cases and no make target
        fails both checks, each with a FAIL line naming its state."""
        src = self.seed()
        out = Path(tempfile.mkdtemp())
        self.addCleanup(shutil.rmtree, out, ignore_errors=True)
        rc, text = call(lambda argv: releasewindow.main(argv, today=lambda: "2099-01-01"), "--src", str(src),
                        "--out", str(out), "--states", "early", "--no-plants")
        self.assertEqual(rc, 1, text)
        self.assertIn("FAIL early changelog cases: exit ", text)
        self.assertIn("FAIL early make changelog-check: exit ", text)
        self.assertIn("2 failure(s)", text)

    def test_no_dated_section_is_a_tool_error(self) -> None:
        src = self.seed("# Changelog\n\n## [Unreleased]\n")
        out = Path(tempfile.mkdtemp())
        self.addCleanup(shutil.rmtree, out, ignore_errors=True)
        rc, text = call(releasewindow.main, "--src", str(src), "--out", str(out), "--states", "window")
        self.assertEqual(rc, 2, text)
        self.assertIn("no dated release section", text)

    def test_an_unknown_state_is_a_tool_error(self) -> None:
        rc, text = call(releasewindow.main, "--states", "open")
        self.assertEqual(rc, 2, text)
        self.assertIn("releasewindow: --states takes window, tagged, early", text)


RG_MOD = "module example.com/rg\n\ngo 1.21\n"
RG_BUGGY = "package rg\n\n// Add returns the sum of its arguments.\nfunc Add(a, b int) int { return a - b }\n"
RG_FIXED = ("package rg\n\n// Add returns the sum of its arguments.\nfunc Add(a, b int) int { return a + b }\n\n"
            "// Sub returns a less b.\nfunc Sub(a, b int) int { return a - b }\n")
RG_ZERO_TEST = ("package rg\n\nimport \"testing\"\n\nfunc TestZero(t *testing.T) {\n"
                "\tif Add(0, 0) != 0 {\n\t\tt.Error(\"Add(0, 0) != 0\")\n\t}\n}\n")
RG_FIX_TEST = ("package rg\n\nimport \"testing\"\n\n// TestAddSums is red before the fix.\n"
               "func TestAddSums(t *testing.T) {\n\tif got := Add(1, 2); got != 3 {\n"
               "\t\tt.Errorf(\"Add(1, 2) = %d, want 3\", got)\n\t}\n}\n\n"
               "// TestSub needs Sub, which the first commit lacks.\n// A second comment line.\n"
               "func TestSub(t *testing.T) {\n\tif Sub(3, 1) != 2 {\n\t\tt.Error(\"Sub(3, 1) != 2\")\n\t}\n}\n")


@unittest.skipUnless(shutil.which("go"), "go is not on PATH")
class TestRedGreen(unittest.TestCase):
    """0067-MADR D1: a module whose first commit has a bug that its second fixes, with the fix's tests."""

    def setUp(self) -> None:
        self.root = temp_repo(self)
        (self.root / "go.mod").write_text(RG_MOD)
        (self.root / "rg.go").write_text(RG_BUGGY)
        (self.root / "zero_test.go").write_text(RG_ZERO_TEST)
        git(self.root, "add", ".")
        git(self.root, "commit", "-q", "-m", "buggy")
        self.first = subprocess.run(["git", "rev-parse", "HEAD"], cwd=self.root, capture_output=True, text=True,
                                    check=True).stdout.strip()
        (self.root / "rg.go").write_text(RG_FIXED)
        (self.root / "fix_test.go").write_text(RG_FIX_TEST)
        git(self.root, "add", ".")
        git(self.root, "commit", "-q", "-m", "fixed")
        self.out = Path(tempfile.mkdtemp())
        self.addCleanup(shutil.rmtree, self.out, ignore_errors=True)

    def run_spec(self, spec: dict, *args: str) -> tuple[int, str]:
        path = self.out / "spec.json"
        path.write_text(json.dumps(spec))
        return call(redgreen.main, "--root", str(self.root), "--out", str(self.out), str(path), *args)

    def test_green_on_the_tree(self) -> None:
        rc, out = self.run_spec({"tests": {".": ["TestZero", "TestAddSums", "TestSub"]}}, "--expect", "pass")
        self.assertEqual(rc, 0, out)
        self.assertIn("redgreen: 3 of 3 pass as expected", out)
        self.assertIn("--- PASS: TestSub", (self.out / "root.out").read_text())

    def test_each_package_output_has_a_visible_name(self) -> None:
        self.assertEqual(redgreen.output_name("./llmprovider/providers/chatcompat/"),
                         "llmprovider_providers_chatcompat.out")
        self.assertEqual(redgreen.output_name("./wizard/"), "wizard.out")
        self.assertEqual(redgreen.output_name("."), "root.out")

    def test_red_at_the_first_commit_with_a_drop(self) -> None:
        rc, out = self.run_spec({"tests": {".": ["TestAddSums"]}, "files": ["fix_test.go"], "drop": ["TestSub"]},
                                "--expect", "fail", "--rev", self.first)
        self.assertEqual(rc, 0, out)
        self.assertIn("ok  fail TestAddSums", out)

    def test_green_expected_where_red_is_a_finding(self) -> None:
        rc, out = self.run_spec({"tests": {".": ["TestAddSums"]}, "files": ["fix_test.go"], "drop": ["TestSub"]},
                                "--expect", "pass", "--rev", self.first)
        self.assertEqual(rc, 1, out)
        self.assertIn("BAD fail TestAddSums", out)

    def test_red_expected_where_green_is_a_finding(self) -> None:
        rc, out = self.run_spec({"tests": {".": ["TestZero", "TestAddSums"]}}, "--expect", "fail")
        self.assertEqual(rc, 1, out)
        self.assertIn("BAD pass TestZero", out)

    def test_a_package_that_does_not_build_is_not_red(self) -> None:
        rc, out = self.run_spec({"tests": {".": ["TestAddSums"]}, "files": ["fix_test.go"]},
                                "--expect", "fail", "--rev", self.first)
        self.assertEqual(rc, 1, out)
        self.assertIn("did not build", out)
        self.assertIn("BAD missing (did not build) TestAddSums", out)

    def test_a_mistyped_name_is_missing(self) -> None:
        rc, out = self.run_spec({"tests": {".": ["TestZero", "TestAddSum"]}}, "--expect", "pass")
        self.assertEqual(rc, 1, out)
        self.assertIn("BAD missing TestAddSum", out)
        self.assertIn("ok  pass TestZero", out)

    def test_a_drop_that_matches_nothing_is_a_tool_error(self) -> None:
        rc, out = self.run_spec({"tests": {".": ["TestAddSums"]}, "files": ["fix_test.go"], "drop": ["TestNope"]},
                                "--expect", "fail", "--rev", self.first)
        self.assertEqual(rc, 2, out)
        self.assertIn("drop TestNope: 0 function(s) removed", out)

    def test_files_without_rev_is_a_tool_error(self) -> None:
        rc, out = self.run_spec({"tests": {".": ["TestZero"]}, "files": ["fix_test.go"]}, "--expect", "pass")
        self.assertEqual(rc, 2, out)
        self.assertIn('"files" and "drop" need --rev', out)

    def test_the_tree_is_not_written(self) -> None:
        before = (self.root / "fix_test.go").read_text()
        self.run_spec({"tests": {".": ["TestAddSums"]}, "files": ["fix_test.go"], "drop": ["TestSub"]},
                      "--expect", "fail", "--rev", self.first)
        self.assertEqual((self.root / "fix_test.go").read_text(), before)
        status = subprocess.run(["git", "status", "--porcelain"], cwd=self.root, capture_output=True, text=True,
                                check=True).stdout
        self.assertEqual(status, "")

    def test_a_drop_takes_the_comment_lines_above_it(self) -> None:
        text, n = redgreen.drop_func(RG_FIX_TEST, "TestSub")
        self.assertEqual(n, 1)
        self.assertNotIn("TestSub", text)
        self.assertNotIn("A second comment line", text)
        self.assertIn("// TestAddSums is red before the fix.", text)

    def test_a_subtest_line_does_not_count_for_its_parent(self) -> None:
        self.assertEqual(redgreen.results("    --- PASS: TestA/sub (0.00s)\n", ["TestA"]), {"TestA": "missing"})
        run = "=== RUN   TestA\n    --- PASS: TestA/sub (0.00s)\n--- FAIL: TestA (0.00s)\n"
        self.assertEqual(redgreen.results(run, ["TestA"]), {"TestA": "fail"})


LF_MOD = "module example.com/leak\n\ngo 1.21\n"
LF_GUARD = ("// Package localonly stands in for the real guard: Main prints its report when a test called Reach.\n"
            "package localonly\n\nimport (\n\t\"fmt\"\n\t\"os\"\n\t\"strings\"\n\t\"sync\"\n)\n\n"
            "var (\n\tmu    sync.Mutex\n\thosts []string\n)\n\n"
            "// Reach records a request to host.\nfunc Reach(host string) {\n\tmu.Lock()\n\thosts = append(hosts, host)\n"
            "\tmu.Unlock()\n}\n\n"
            "// Main runs m, and prints the real guard's report when a host was reached.\n"
            "func Main(m interface{ Run() int }) int {\n\tcode := m.Run()\n\tif len(hosts) > 0 {\n"
            "\t\tfmt.Fprintln(os.Stderr, \"localonly: the tests sent requests off the machine, to \"+"
            "strings.Join(hosts, \", \")+\"; a stand-in\")\n\t\treturn 1\n\t}\n\treturn code\n}\n")
LF_LEAKY = ("package leaky\n\nimport (\n\t\"os\"\n\t\"testing\"\n\n\t\"example.com/leak/internal/localonly\"\n)\n\n"
            "func TestMain(m *testing.M) { os.Exit(localonly.Main(m)) }\n\nvar a, b bool\n\n"
            "func TestClean1(t *testing.T) {}\n\n"
            "func TestAlone(t *testing.T) { localonly.Reach(\"alone.test:443 (1)\") }\n\n"
            "func TestClean2(t *testing.T) {}\n\n"
            "func TestPairA(t *testing.T) {\n\ta = true\n\tif b {\n\t\tlocalonly.Reach(\"pair.test:443 (1)\")\n\t}\n}\n\n"
            "func TestPairB(t *testing.T) {\n\tb = true\n\tif a {\n\t\tlocalonly.Reach(\"pair.test:443 (1)\")\n\t}\n}\n\n"
            "func TestClean3(t *testing.T) {}\n")
LF_CLEAN = ("package clean\n\nimport (\n\t\"os\"\n\t\"testing\"\n\n\t\"example.com/leak/internal/localonly\"\n)\n\n"
            "func TestMain(m *testing.M) { os.Exit(localonly.Main(m)) }\n\nfunc TestFine(t *testing.T) {}\n")
LF_NOGUARD = "package noguard\n\nimport \"testing\"\n\nfunc TestFine(t *testing.T) {}\n"
LF_SPLIT = ("package split\n\nimport (\n\t\"os\"\n\t\"testing\"\n\n\t\"example.com/leak/internal/localonly\"\n)\n\n"
            "func TestMain(m *testing.M) { os.Exit(localonly.Main(m)) }\n\nvar first bool\n\n"
            "func TestFirst(t *testing.T) { first = true }\n\n"
            "func TestSecond(t *testing.T) {\n\tif first {\n\t\tlocalonly.Reach(\"split.test:443 (1)\")\n\t}\n}\n")


@unittest.skipUnless(shutil.which("go"), "go is not on PATH")
class TestLeakFind(unittest.TestCase):
    """0067-MADR D2: a module with a stand-in guard, a test that leaks alone, and two that leak only together."""

    def setUp(self) -> None:
        self.root = temp_repo(self)
        files = {"go.mod": LF_MOD, "internal/localonly/localonly.go": LF_GUARD, "leaky/leaky_test.go": LF_LEAKY,
                 "clean/clean_test.go": LF_CLEAN, "noguard/noguard_test.go": LF_NOGUARD,
                 "split/split_test.go": LF_SPLIT}
        for rel, text in files.items():
            (self.root / rel).parent.mkdir(parents=True, exist_ok=True)
            (self.root / rel).write_text(text)
        git(self.root, "add", ".")
        git(self.root, "commit", "-q", "-m", "seed")

    def find(self, *argv: str) -> tuple[int, str]:
        return call(leakfind.main, "--root", str(self.root), "--runs", "1", *argv)

    def test_a_lone_leak_and_a_pair_are_named(self) -> None:
        rc, out = self.find("--chunk", "3", "./leaky/")
        self.assertEqual(rc, 1, out)
        self.assertIn("leakfind: 6 tests in ./leaky/", out)
        self.assertIn("LEAK TestAlone, alone: alone.test:443 (1)", out)
        self.assertIn("LEAK TestPairA, TestPairB, together: pair.test:443 (1)", out)
        self.assertNotIn("TestClean3,", out)
        self.assertIn("leakfind: 2 leak(s) found", out)

    def test_a_leak_across_chunks_is_not_clean(self) -> None:
        rc, out = self.find("--chunk", "1", "./split/")
        self.assertEqual(rc, 1, out)
        self.assertIn("whole package: leaks to split.test:443 (1)", out)
        self.assertIn("chunk 1 (1 tests): clean", out)
        self.assertIn("chunk 2 (1 tests): clean", out)
        self.assertIn("leaks whole but no chunk of 1 does; run with a larger --chunk", out)

    def test_a_package_with_no_leak_is_clean(self) -> None:
        rc, out = self.find("./clean/")
        self.assertEqual(rc, 0, out)
        self.assertIn("leakfind: no leak", out)

    def test_a_package_without_the_guard_is_a_tool_error(self) -> None:
        rc, out = self.find("./noguard/")
        self.assertEqual(rc, 2, out)
        self.assertIn("calls localonly.Main", out)

    def test_ssh_needs_dir_and_a_plain_alias(self) -> None:
        with mock.patch.object(leakfind, "run", side_effect=AssertionError("a refused --ssh ran a command")):
            for argv in (["--ssh", "devhost.test"], ["--ssh=-oProxyCommand=x", "--dir", "d"]):
                rc, out = self.find(*argv, "./clean/")
                self.assertEqual(rc, 2, out)
                self.assertIn("--ssh takes a host alias and needs --dir", out)

    def test_the_tree_is_not_written(self) -> None:
        self.find("--chunk", "3", "./leaky/")
        status = subprocess.run(["git", "status", "--porcelain"], cwd=self.root, capture_output=True, text=True,
                                check=True).stdout
        self.assertEqual(status, "")


class TestLeakFindParts(unittest.TestCase):
    def test_the_report_is_the_guards(self) -> None:
        source = (_common.ROOT / "internal/localonly/localonly.go").read_text(encoding="utf-8")
        self.assertIn('"' + leakfind.REPORT + '"', source)

    def test_the_remote_command_quotes_the_directory(self) -> None:
        cmd = leakfind.ssh_command("devhost.test", "work dir/sdk", ["go", "test", "-run", "^(TestA|TestB)$", "./x/"])
        self.assertEqual(cmd[:6], ["ssh", "-o", "BatchMode=yes", "-o", "ConnectTimeout=5", "devhost.test"])
        self.assertEqual(cmd[6], "cd 'work dir/sdk' && go test -run '^(TestA|TestB)$' ./x/")

    def test_only_test_names_leave_the_listing(self) -> None:
        listing = "TestA\nExampleB\nFuzzC\nBenchmarkD\nTestE; rm -rf x\nok  \texample.com/leak\t0.1s\n"
        self.assertEqual(leakfind.names_from_list(listing), ["TestA", "ExampleB", "FuzzC"])

    def test_a_runner_sees_every_set_through_the_pattern(self) -> None:
        seen: list[list[str]] = []

        def go(args: list[str]) -> str:
            seen.append(args)
            return "TestA\nTestB\n" if "-list" in args else ""
        out = io.StringIO()
        with contextlib.redirect_stdout(out):
            rc = leakfind.search(leakfind.Finder(go, "./x/", 1), 25)
        self.assertEqual(rc, 0, out.getvalue())
        self.assertIn("leakfind: no leak", out.getvalue())
        self.assertEqual(seen[1], ["go", "test", "-count=1", "-run", "^(TestA|TestB)$", "./x/"])


class TestApidiffArgs(unittest.TestCase):
    def test_the_pin_is_read_from_check_api(self) -> None:
        source = (_common.ROOT / "scripts" / "check_api.py").read_text()
        self.assertIn(f'APIDIFF = "{apidiff.pinned()}"', source)
        self.assertNotIn("golang.org/x/exp/cmd/apidiff@", (_common.ROOT / "tools" / "apidiff.py").read_text())

    def test_the_subtrees_are_read_from_check_api(self) -> None:
        """One run per subtree, never one for the module: the pattern
        `<module>/...` also matches the nested module authcontract
        (0074-PLAN Phase 4)."""
        self.assertEqual(apidiff.subtrees(), ["llmprovider", "wizard"])

    def test_merge_joins_the_reports_by_section(self) -> None:
        first = "Incompatible changes:\n- ./llmprovider.A: removed\nCompatible changes:\n- ./llmprovider.B: added\n"
        second = "Compatible changes:\n- ./wizard.C: added\n"
        third = "Incompatible changes:\n- ./wizard.D: removed\n"
        self.assertEqual(
            apidiff.merge([first, second, third]),
            "Incompatible changes:\n- ./llmprovider.A: removed\n- ./wizard.D: removed\n"
            "Compatible changes:\n- ./llmprovider.B: added\n- ./wizard.C: added\n")
        self.assertEqual(apidiff.merge(["", ""]), "")


LIVE_RUN = """=== RUN   TestLive_A
    live_a_test.go:10: answered
--- PASS: TestLive_A (0.10s)
=== RUN   TestLive_B
    live_b_test.go:20: set LLMPROVIDER_LIVE_X to run it
--- SKIP: TestLive_B (0.00s)
=== RUN   TestLive_C
=== RUN   TestLive_C/zen
    live_c_test.go:30: gateway transient: HTTP 402
=== RUN   TestLive_C/go
--- PASS: TestLive_C (0.50s)
    --- SKIP: TestLive_C/zen (0.10s)
    --- PASS: TestLive_C/go (0.40s)
ok  \texample.com/m\t1.0s
"""


class TestLiveSkips(unittest.TestCase):
    def classify(self, text: str) -> tuple[int, str]:
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "run.txt"
            path.write_text(text)
            return call(liveskips.main, str(path))

    def test_counts_and_reasons(self) -> None:
        rc, out = self.classify(LIVE_RUN)
        self.assertEqual(rc, 0, out)
        self.assertIn("top level: 2 passed, 1 skipped, 0 failed", out)
        self.assertIn("subtests: 1 passed, 1 skipped, 0 failed", out)
        self.assertIn("SKIP TestLive_B: set LLMPROVIDER_LIVE_X to run it", out)
        self.assertIn("SKIP TestLive_C/zen: gateway transient: HTTP 402", out)

    def test_a_failure_exits_one(self) -> None:
        failed = LIVE_RUN.replace("--- PASS: TestLive_A", "--- FAIL: TestLive_A")
        rc, out = self.classify(failed)
        self.assertEqual(rc, 1, out)
        self.assertIn("top level: 1 passed, 1 skipped, 1 failed", out)
        self.assertIn("FAIL TestLive_A: answered", out)


class TestConsumerSource(unittest.TestCase):
    def test_imports_every_public_package(self) -> None:
        listed = _common.run(["go", "list", "./..."], check=True).stdout.split()
        public = [p for p in listed if "/internal" not in p]
        source = consumer.main_source(consumer.public_packages())
        for pkg in public:
            self.assertIn(f'_ "{pkg}"', source)
        self.assertNotIn("/internal", source)

    def test_builds_against_the_tree_with_no_network(self) -> None:
        with tempfile.TemporaryDirectory() as tmp, mock.patch.dict(os.environ, {"GOPROXY": "off", "GOFLAGS": "-mod=mod"}):
            rc, out = call(consumer.main, "--replace", "--platforms", "host", "--out", tmp)
        self.assertEqual(rc, 0, out)
        self.assertIn("go build", out)
        self.assertIn("consumer: every step passed", out)


class TestOffline(unittest.TestCase):
    """0035-MADR D5: a ModelInfo read with no request, and the plants that prove it."""

    NO_NETWORK = {"GOPROXY": "off", "GOFLAGS": "-mod=mod"}

    def run_offline(self, plants: dict[str, tuple[str, str]] | None = None) -> tuple[int, str]:
        with tempfile.TemporaryDirectory() as tmp, mock.patch.dict(os.environ, self.NO_NETWORK):
            out = io.StringIO()
            with contextlib.redirect_stdout(out), contextlib.redirect_stderr(out):
                rc = offline.main(["--replace", "--platforms", "host", "--out", tmp], plants=plants)
        return rc, out.getvalue()

    def test_each_plant_matches_the_program_once(self) -> None:
        for name, (old, _) in offline.PLANTS.items():
            self.assertEqual(offline.PROGRAM.count(old), 1, name)

    def test_passes_against_the_tree_with_no_network(self) -> None:
        rc, out = self.run_offline()
        self.assertEqual(rc, 0, out)
        self.assertIn("requests=0", out)
        for name in offline.PLANTS:
            self.assertIn(f"caught: {name}", out)
        self.assertIn("offline: every step passed", out)

    def test_a_harmless_plant_is_not_caught(self) -> None:
        rc, out = self.run_offline({"a comment": ("// Command offline", "// Command  offline")})
        self.assertEqual(rc, 1, out)
        self.assertIn("NOT CAUGHT: a comment", out)

    def test_an_unmatched_plant_is_a_tool_error(self) -> None:
        rc, out = self.run_offline({"absent": ("no such text", "")})
        self.assertEqual(rc, 2, out)
        self.assertIn('"absent"', out)
        self.assertNotIn("go get", out)
        self.assertNotIn("go mod", out)


class TestCacheCensus(unittest.TestCase):
    """0058-MADR D5: the tests that leave a loopback URL in the process's caches."""

    MODULE = "example.com/m"
    LOG = [
        "CENSUS metadata http://127.0.0.1:1/api.json",
        "=== RUN   TestA",
        "CENSUS listing http://127.0.0.1:2",
        "=== RUN   TestA/sub",
        "CENSUS probes http://127.0.0.1:2",
        "--- PASS: TestA (0.00s)",
        "=== RUN   TestB",
        "=== PAUSE TestB",
        "=== RUN   TestC",
        "=== CONT  TestB",
        "CENSUS metadata http://127.0.0.1:3/api.json",
        "ok  \texample.com/m/one\t0.1s",
        "CENSUS listed http://127.0.0.1:4",
        "=== RUN   TestD",
        "--- FAIL: TestD (0.00s)",
        "FAIL\texample.com/m/two\t0.1s",
    ]

    def test_each_anchor_matches_the_tree_once(self) -> None:
        self.assertEqual(cachecensus.check_anchors(_common.ROOT, cachecensus.INSTRUMENTS), [])

    def test_lines_go_to_their_package_and_top_level_test(self) -> None:
        self.assertEqual(cachecensus.attribute(self.LOG, self.MODULE), {
            "one": {"?": ["metadata"], "TestA": ["listing", "probes"], "TestB": ["metadata"]},
            "two": {"?": ["listed"]},
        })

    def test_an_anchor_found_twice_is_named(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            (Path(tmp) / "a.go").write_text("x()\nx()\ny()\n", encoding="utf-8")
            bad = cachecensus.check_anchors(Path(tmp), [("a.go", "x()\n", ""), ("a.go", "y()\n", "")])
        self.assertEqual(bad, ["a.go: anchor found 2 times: 'x()'"])

    def test_a_missing_anchor_is_a_tool_error_before_any_clone(self) -> None:
        missing = [("llmprovider/catalog/cache.go", "no such anchor\n", "")]
        with tempfile.TemporaryDirectory() as tmp:
            out = io.StringIO()
            with contextlib.redirect_stdout(out), contextlib.redirect_stderr(out):
                rc = cachecensus.main(["--out", tmp], instruments=missing)
            self.assertEqual(rc, 2, out.getvalue())
            self.assertIn("llmprovider/catalog/cache.go: anchor found 0 times", out.getvalue())
            self.assertFalse((Path(tmp) / "clone").exists())

    # 0058-MADR's amendment of 2026-10-24, D7: --any-url.
    SHARED_LOG = [
        "=== RUN   TestA",
        "CENSUS listing claude|https://api.anthropic.com||fp1",
        "CENSUS listed claude|https://api.anthropic.com||fp1",
        "=== RUN   TestB",
        "CENSUS listing claude|https://api.anthropic.com||fp1",
        "CENSUS listing claude|https://api.anthropic.com||fp2",
        "ok  \texample.com/m/one\t0.1s",
        "=== RUN   TestC",
        "CENSUS listing claude|https://api.anthropic.com||fp1",
        "ok  \texample.com/m/two\t0.1s",
    ]

    def test_any_url_uses_the_same_anchors(self) -> None:
        self.assertEqual([(r, o) for r, o, _ in cachecensus.ANY_URL_INSTRUMENTS],
                         [(r, o) for r, o, _ in cachecensus.INSTRUMENTS])
        self.assertEqual(cachecensus.check_anchors(_common.ROOT, cachecensus.ANY_URL_INSTRUMENTS), [])

    def test_any_url_reports_each_listing_by_its_whole_key(self) -> None:
        whole = [n for _, _, n in cachecensus.ANY_URL_INSTRUMENTS if "censusKey(key)" in n]
        self.assertEqual(len(whole), 3, "the listing, the listed set and the show")
        self.assertFalse(any("key.baseURL" in n for _, _, n in cachecensus.ANY_URL_INSTRUMENTS))
        self.assertIn("k.credential", cachecensus.ANY_URL_HELPERS["llmprovider/catalog/zz_cachecensus.go"])

    def test_any_url_has_no_loopback_filter(self) -> None:
        for rel, text in cachecensus.ANY_URL_HELPERS.items():
            self.assertNotIn("127.0.0.1", text, rel)
        for rel, text in cachecensus.HELPERS.items():
            self.assertIn("127.0.0.1", text, rel)

    def test_a_key_two_tests_wrote_is_reported(self) -> None:
        self.assertEqual(cachecensus.shared_keys(self.SHARED_LOG, self.MODULE), {
            "one": {"listing claude|https://api.anthropic.com||fp1": ["TestA", "TestB"]},
        })


class TestClaims(unittest.TestCase):
    """0040-PLAN Phase 0: each evidence row holds its text, on its line, at its revision."""

    SOURCE = "package demo\n\nfunc Alpha() {}\n\nfunc Beta() string { return \"a|b\" }\n"

    def setUp(self) -> None:
        self.repo = temp_repo(self)
        (self.repo / "demo.go").write_text(self.SOURCE, encoding="utf-8")
        git(self.repo, "add", "demo.go")
        git(self.repo, "commit", "-q", "-m", "one")
        self.rev = subprocess.run(["git", "rev-parse", "--short", "HEAD"], cwd=self.repo, check=True,
                                  capture_output=True, text=True).stdout.strip()
        # A later commit moves Alpha; the claims stay pinned to the first.
        (self.repo / "demo.go").write_text("package demo\n\n\n\n" + self.SOURCE[len("package demo\n\n"):], encoding="utf-8")
        git(self.repo, "commit", "-q", "-am", "two")

    def record(self, rows: list[str], marker: str | None = None) -> Path:
        marker = f"<!-- claims: self={self.rev} -->" if marker is None else marker
        body = "# R\n\n" + marker + "\n\n| Id | Claim | Where | Matched |\n| :--- | :--- | :--- | :--- |\n"
        path = self.repo / "record.md"
        path.write_text(body + "".join(r + "\n" for r in rows), encoding="utf-8")
        return path

    def claims(self, *argv: str) -> tuple[int, str]:
        return call(claims.main, *argv, "--repo", f"self={self.repo}")

    def test_passing_rows(self) -> None:
        rec = self.record(["| E1 | alpha | `demo.go:3` | `func Alpha() {}` |",
                           "| P2 | an escaped pipe | `demo.go:5` | `return \"a\\|b\"` |"])
        rc, out = self.claims(str(rec))
        self.assertEqual(rc, 0, out)
        self.assertIn("2 of 2 pass", out)

    def test_pinned_revision_not_head(self) -> None:
        # At HEAD Alpha is on line 5; the record's revision has it on line 3.
        rc, out = self.claims(str(self.record(["| E1 | alpha | `demo.go:3` | `func Alpha() {}` |"])))
        self.assertEqual(rc, 0, out)

    def test_wrong_line_reports_where_found_and_writes_a_fix(self) -> None:
        rec = self.record(["| E1 | alpha | `demo.go:4` | `func Alpha() {}` |"])
        spec = self.repo / "fix.json"
        rc, out = self.claims(str(rec), "--fixes", str(spec))
        self.assertEqual(rc, 1, out)
        self.assertIn("FAIL E1 demo.go:4", out)
        self.assertIn("text found at [3]", out)
        fixes = json.loads(spec.read_text(encoding="utf-8"))
        self.assertEqual(len(fixes), 1)
        self.assertIn("`demo.go:3`", fixes[0]["new"])
        self.assertEqual(rec.read_text(encoding="utf-8").count(fixes[0]["old"]), 1)

    def test_missing_file(self) -> None:
        rc, out = self.claims(str(self.record(["| E1 | gone | `nope.go:1` | `x` |"])))
        self.assertEqual(rc, 1, out)
        self.assertIn("FAIL E1 nope.go:1", out)

    def test_revision_that_lacks_the_file(self) -> None:
        rec = self.record(["| E1 | alpha | `demo.go:3` | `func Alpha() {}` |"], marker="<!-- claims: self=0000000 -->")
        rc, out = self.claims(str(rec))
        self.assertEqual(rc, 1, out)
        self.assertIn("FAIL E1", out)

    def test_no_rows_is_a_finding(self) -> None:
        rc, out = self.claims(str(self.record([])))
        self.assertEqual(rc, 1, out)
        self.assertIn("no evidence rows", out)

    def test_no_revision_names_the_fix(self) -> None:
        rc, out = self.claims(str(self.record(["| E1 | alpha | `demo.go:3` | `func Alpha() {}` |"], marker="")))
        self.assertEqual(rc, 1, out)
        self.assertIn("--rev self=REV", out)

    def test_changed_record_with_no_marker_is_passed_over(self) -> None:
        """0095-MADR FU20: under --changed, a changed record with no claims
        marker keeps no evidence index, whatever its tables look like, and is
        not a finding; the same record named on the command line is still
        checked, so a forgotten marker is found."""
        rec = self.record(["| E1 | a findings table | `demo.go:3` | `not code` |"], marker="")
        with mock.patch.object(claims, "changed_records", return_value=[rec]):
            rc, out = self.claims("--changed")
            self.assertEqual(rc, 0, out)
            self.assertIn("no evidence index", out)
            rc, out = self.claims(str(rec), "--changed")
        self.assertEqual(rc, 1, out)
        self.assertIn("--rev self=REV", out)

    def test_changed_record_with_no_marker_is_checked_under_rev(self) -> None:
        """0095-MADR FU20: --rev names the revisions a marker would, so under
        --changed --rev a changed record with no marker is checked, not
        passed over (claims.py's `not revs`)."""
        rec = self.record(["| E1 | a findings table | `demo.go:3` | `not code` |"], marker="")
        with mock.patch.object(claims, "changed_records", return_value=[rec]):
            rc, out = self.claims("--changed", "--rev", f"self={self.rev}")
        self.assertEqual(rc, 1, out)
        self.assertNotIn("no evidence index", out)
        self.assertIn("FAIL E1 demo.go:3", out)

    def plants(self, plants: list[dict]) -> tuple[int, str]:
        self.record(["| E1 | alpha | `demo.go:3` | `func Alpha() {}` |",
                     "| E2 | beta | `demo.go:5` | `func Beta() string` |"])
        spec = self.repo / "plants.json"
        spec.write_text(json.dumps({"record": "record.md", "plants": plants}), encoding="utf-8")
        return self.claims("--plants", str(spec))

    def test_plants_a_moved_line_is_caught(self) -> None:
        rc, out = self.plants([{"name": "E1 off by one", "old": "`demo.go:3`", "new": "`demo.go:4`"},
                               {"name": "the marker's revision", "old": f"self={self.rev}", "new": "self=0000000"}])
        self.assertEqual(rc, 0, out)
        self.assertIn("== E1 off by one: caught (FAIL E1 demo.go:4", out)
        self.assertIn("all 2 plant(s) caught", out)
        self.assertIn("`demo.go:3`", (self.repo / "record.md").read_text(encoding="utf-8"),
                      "the record itself was changed")

    def test_plants_a_harmless_plant_is_a_finding(self) -> None:
        rc, out = self.plants([{"name": "the claim's words", "old": "| alpha |", "new": "| ALPHA |"}])
        self.assertEqual(rc, 1, out)
        self.assertIn("== the claim's words: NOT CAUGHT", out)

    def test_plants_an_old_matching_twice_is_a_tool_error(self) -> None:
        rc, out = self.plants([{"name": "ambiguous", "old": "demo.go", "new": "x.go"}])
        self.assertEqual(rc, 2, out)
        self.assertIn("ambiguous", out)

    def test_plants_from_files(self) -> None:
        (self.repo / "old.txt").write_text("`demo.go:5`", encoding="utf-8")
        (self.repo / "new.txt").write_text("`demo.go:6`", encoding="utf-8")
        rc, out = self.plants([{"name": "E2 moved", "old_file": "old.txt", "new_file": "new.txt"}])
        self.assertEqual(rc, 0, out)
        self.assertIn("== E2 moved: caught", out)

    def test_plants_on_a_failing_record_are_refused(self) -> None:
        self.record(["| E1 | alpha | `demo.go:4` | `func Alpha() {}` |"])
        spec = self.repo / "plants.json"
        spec.write_text(json.dumps({"record": "record.md", "plants": [
            {"name": "would look caught", "old": "| alpha |", "new": "| ALPHA |"}]}), encoding="utf-8")
        rc, out = self.claims("--plants", str(spec))
        self.assertEqual(rc, 1, out)
        self.assertIn("does not pass unplanted", out)
        self.assertNotIn("would look caught", out)

    def test_other_repository_by_search_and_missing(self) -> None:
        base = self.repo.parent / f"claims-search-{self.rev}"
        base.mkdir()
        self.addCleanup(shutil.rmtree, base, True)
        other = base / "other-repo"
        other.mkdir()
        git(other, "init", "-q")
        git(other, "config", "user.email", "tools-test@invalid")
        git(other, "config", "user.name", "tools-test")
        (other / "x.txt").write_text("first\nsecond\n", encoding="utf-8")
        git(other, "add", "x.txt")
        git(other, "commit", "-q", "-m", "x")
        orev = subprocess.run(["git", "rev-parse", "--short", "HEAD"], cwd=other, check=True,
                              capture_output=True, text=True).stdout.strip()
        rec = self.record(["| E1 | other | `other-repo:x.txt:2` | `second` |"],
                          marker=f"<!-- claims: self={self.rev} other-repo={orev} -->")
        rc, out = self.claims(str(rec), "--search", str(base))
        self.assertEqual(rc, 0, out)
        rc, out = self.claims(str(rec), "--search", str(self.repo))
        self.assertEqual(rc, 1, out)
        self.assertIn("--repo other-repo=DIR", out)

    def test_json_output(self) -> None:
        rec = self.record(["| E1 | alpha | `demo.go:3` | `func Alpha() {}` |",
                           "| E2 | wrong | `demo.go:1` | `func Alpha() {}` |"])
        rc, out = self.claims(str(rec), "--json")
        self.assertEqual(rc, 1, out)
        data = json.loads(out)
        self.assertFalse(data["ok"])
        rows = {r["id"]: r for r in data["records"][0]["rows"]}
        self.assertEqual(rows["E1"]["status"], "pass")
        self.assertEqual(rows["E2"]["found"], [3])

    def test_double_backtick_cell(self) -> None:
        (self.repo / "tick.go").write_text("x := `raw`\n", encoding="utf-8")
        git(self.repo, "add", "tick.go")
        git(self.repo, "commit", "-q", "-m", "tick")
        rev = subprocess.run(["git", "rev-parse", "--short", "HEAD"], cwd=self.repo, check=True,
                             capture_output=True, text=True).stdout.strip()
        rec = self.record(["| E1 | tick | `tick.go:1` | `` x := `raw` `` |"], marker=f"<!-- claims: self={rev} -->")
        rc, out = self.claims(str(rec))
        self.assertEqual(rc, 0, out)

    def test_marker_quoted_in_prose_is_not_the_marker(self) -> None:
        marker = f"Write `<!-- claims: NAME=REV ... -->` to name them.\n\n<!-- claims: self={self.rev} -->"
        rc, out = self.claims(str(self.record(["| E1 | alpha | `demo.go:3` | `func Alpha() {}` |"], marker=marker)))
        self.assertEqual(rc, 0, out)

    def test_bad_arguments_are_a_tool_error(self) -> None:
        rc, _ = call(claims.main)
        self.assertEqual(rc, 2)
        rc, _ = call(claims.main, "x.md", "--repo", "noequals")
        self.assertEqual(rc, 2)


class TestCatalogCheck(unittest.TestCase):
    """0041-PLAN Phase 7: a changed six is reported; a clean snapshot is not; no rule is (0062-MADR D8)."""

    @classmethod
    def setUpClass(cls) -> None:
        cls.tmp = Path(tempfile.mkdtemp())
        base = catalogcheck.latest_snapshot()
        assert base is not None
        cls.clean = cls.tmp / "clean"
        shutil.copytree(base, cls.clean)
        # The snapshot's own document, which --doc requires (0093-MADR D13).
        cls.doc = cls.clean / "metadata.json"
        cls.planted = cls.tmp / "planted"
        shutil.copytree(base, cls.planted)
        # A changed six: a model of Kilo's utility six leaves the listing.
        kilo = cls.planted / "kilo.json"
        listing = json.loads(kilo.read_text(encoding="utf-8"))
        listing["data"] = [m for m in listing["data"] if m["id"] != "deepseek/deepseek-v4.1-flash"]
        kilo.write_text(json.dumps(listing), encoding="utf-8")

    @classmethod
    def tearDownClass(cls) -> None:
        shutil.rmtree(cls.tmp, ignore_errors=True)

    def test_a_clean_snapshot_reports_nothing(self) -> None:
        rc, out = call(catalogcheck.main, "--doc", str(self.doc), "--dir", str(self.clean))
        self.assertEqual(rc, 0, out)
        self.assertIn(": 0 changed", out)
        self.assertNotIn("rules:", out)

    def test_a_planted_snapshot_reports_both(self) -> None:
        rc, out = call(catalogcheck.main, "--doc", str(self.doc), "--dir", str(self.planted))
        self.assertEqual(rc, 1, out)
        self.assertNotIn("rules:", out)
        self.assertRegex(out, r"kilo utility: \d of 6 changed: .*-deepseek/deepseek-v4\.1-flash")

    def test_a_dir_without_a_snapshot_is_a_tool_error(self) -> None:
        rc, out = call(catalogcheck.main, "--doc", str(self.doc), "--dir", str(self.tmp))
        self.assertEqual(rc, 2, out)

    def test_an_existing_out_is_a_tool_error(self) -> None:
        rc, out = call(catalogcheck.main, "--doc", str(self.doc), "--out", str(self.clean))
        self.assertEqual(rc, 2, out)
        self.assertIn("the catalogs command failed", out)


class TestGoldenDiff(unittest.TestCase):
    """0088-MADR ST100 and ST88: a golden may change only in its output limit, and with --stream to the stream form."""

    WIRE = "llmprovider/providers/p/testdata/wire/c"

    def setUp(self) -> None:
        import goldendiff  # pylint: disable=import-outside-toplevel

        self.main = goldendiff.main
        self.root = temp_repo(self)
        self.goldens = {
            "text.json": {"requests": [{"method": "POST", "path": "/v1/messages", "header": {"X-Key": "k"},
                                        "body": {"model": "m", "max_tokens": 8192}}], "result": "hello"},
            "google.json": {"requests": [{"method": "POST", "path": "/v1beta/models/m:generateContent",
                                          "header": {"X-Key": "k"},
                                          "body": {"generationConfig": {"maxOutputTokens": 8192}}}],
                            "result": "hello"},
        }
        for name, doc in self.goldens.items():
            self.write(name, doc)
        git(self.root, "add", "-A")
        git(self.root, "commit", "-q", "-m", "goldens")

    def write(self, name: str, doc: dict) -> None:
        path = self.root / self.WIRE / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(json.dumps(doc, indent=2), encoding="utf-8")

    def run_tool(self, *extra: str) -> tuple[int, str]:
        return call(self.main, "--repo", str(self.root), "--rev", "HEAD", *extra)

    def streamed(self) -> None:
        """Both goldens in ST88's stream form, their 8192 removed."""
        text = json.loads(json.dumps(self.goldens["text.json"]))
        req = text["requests"][0]
        del req["body"]["max_tokens"]
        req["body"]["stream"] = True
        req["header"]["Accept"] = "text/event-stream"
        self.write("text.json", text)
        google = json.loads(json.dumps(self.goldens["google.json"]))
        req = google["requests"][0]
        req["path"] = "/v1beta/models/m:streamGenerateContent"
        req["query"] = {"alt": ["sse"]}
        req["header"]["Accept"] = "text/event-stream"
        self.write("google.json", google)

    def test_unchanged_and_a_limit_change_are_clean(self) -> None:
        rc, out = self.run_tool()
        self.assertEqual(rc, 0, out)
        doc = json.loads(json.dumps(self.goldens["text.json"]))
        doc["requests"][0]["body"]["max_tokens"] = 128000
        self.write("text.json", doc)
        rc, out = self.run_tool()
        self.assertEqual(rc, 0, out)
        self.assertIn("p: changed 1, unchanged 1, new 0", out)

    def test_an_unrelated_change_is_a_finding(self) -> None:
        doc = json.loads(json.dumps(self.goldens["text.json"]))
        del doc["requests"][0]["body"]["max_tokens"]
        doc["requests"][0]["body"]["model"] = "planted"
        self.write("text.json", doc)
        rc, out = self.run_tool("--stream")
        self.assertEqual(rc, 1, out)
        self.assertIn("text.json: requests/0/body/model: 'm' -> 'planted'", out)
        self.assertNotIn("max_tokens", out.split("FINDING", 1)[1])

    def test_the_stream_form_needs_the_flag(self) -> None:
        self.streamed()
        rc, out = self.run_tool("--stream")
        self.assertEqual(rc, 0, out)
        rc, out = self.run_tool()
        self.assertEqual(rc, 1, out)
        self.assertIn("requests/0/body/stream: <absent> -> True", out)

    def test_a_change_that_is_not_the_stream_form_is_a_finding(self) -> None:
        planted = {
            "a stream that is not true": ("body", "stream", "true"),
            "stream_options asking for no usage": ("body", "stream_options", {"include_usage": False}),
            "another Accept": ("header", "Accept", "application/json"),
        }
        for name, (part, key, value) in planted.items():
            with self.subTest(name):
                self.streamed()
                doc = json.loads((self.root / self.WIRE / "text.json").read_text(encoding="utf-8"))
                doc["requests"][0][part][key] = value
                self.write("text.json", doc)
                rc, out = self.run_tool("--stream")
                self.assertEqual(rc, 1, out)
                self.assertIn(f"requests/0/{part}/{key}", out)
        self.streamed()
        doc = json.loads((self.root / self.WIRE / "google.json").read_text(encoding="utf-8"))
        doc["requests"][0]["path"] = "/v1beta/models/m:countTokens"
        self.write("google.json", doc)
        rc, out = self.run_tool("--stream")
        self.assertEqual(rc, 1, out)
        self.assertIn("requests/0/path", out)

    def test_a_new_golden_is_an_explicit_one_kept_plain(self) -> None:
        self.write("explicit-8192.json", self.goldens["text.json"])
        rc, out = self.run_tool("--stream")
        self.assertEqual(rc, 0, out)
        doc = json.loads(json.dumps(self.goldens["text.json"]))
        doc["requests"][0]["body"]["stream"] = True
        self.write("explicit-8192.json", doc)
        rc, out = self.run_tool("--stream")
        self.assertEqual(rc, 1, out)
        self.assertIn("is in the stream form", out)
        self.write("explicit-8192.json", self.goldens["text.json"])
        self.write("other.json", self.goldens["text.json"])
        rc, out = self.run_tool("--stream")
        self.assertEqual(rc, 1, out)
        self.assertIn("other.json: new, and not an explicit-8192.json golden", out)

    def test_a_route_that_always_streams_keeps_its_stream_form(self) -> None:
        sse = {"requests": [{"method": "POST", "path": "/backend/responses", "header": {},
                             "body": {"model": "m", "stream": True}}], "result": "hello"}
        path = self.root / "llmprovider/providers/p/testdata/wire/sse"
        path.mkdir(parents=True)
        (path / "text.json").write_text(json.dumps(sse), encoding="utf-8")
        git(self.root, "add", "-A")
        git(self.root, "commit", "-q", "-m", "an always-streaming route")
        (path / "explicit-8192.json").write_text(json.dumps(sse), encoding="utf-8")
        rc, out = self.run_tool("--stream")
        self.assertEqual(rc, 0, out)

    def test_a_missing_golden_and_a_bad_rev(self) -> None:
        (self.root / self.WIRE / "google.json").unlink()
        rc, out = self.run_tool()
        self.assertEqual(rc, 1, out)
        self.assertIn("google.json: in HEAD, missing", out)
        rc, out = call(self.main, "--repo", str(self.root), "--rev", "no-such-rev")
        self.assertEqual(rc, 2, out)


    LISTINGS = [
        "llmprovider/providers/claude/testdata/wire/claude/listing.json",
        "llmprovider/providers/opencode/testdata/wire/opencode-zen-responses/listing.json",
        "llmprovider/providers/opencode/testdata/wire/opencode-zen-messages/listing.json",
        "llmprovider/providers/opencode/testdata/wire/opencode-zen-google/listing.json",
        "llmprovider/providers/opencode/testdata/wire/opencode-zen-chat/listing.json",
    ]
    SIXTH = "llmprovider/providers/opencode/testdata/wire/opencode-go-chat/listing.json"

    def test_ranked_listings_0093(self) -> None:
        """MH58 (D12 (e)): --ranked-listings accepts a change to the result of exactly the five listing goldens;
        a sixth listing golden changing, or a request of one of the five, is a finding; without the flag the five
        are findings too."""
        import goldendiff  # pylint: disable=import-outside-toplevel

        root = temp_repo(self)
        golden = {"requests": [{"method": "GET", "path": "/v1/models", "header": {}}], "result": ["a", "b"]}
        for rel in [*self.LISTINGS, self.SIXTH]:
            path = root / rel
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text(json.dumps(golden, indent=2), encoding="utf-8")
        git(root, "add", "-A")
        git(root, "commit", "-q", "-m", "goldens")

        def write(rel: str, doc: dict) -> None:
            (root / rel).write_text(json.dumps(doc, indent=2), encoding="utf-8")

        def tool(*extra: str) -> tuple[int, str]:
            try:
                return call(goldendiff.main, "--repo", str(root), "--rev", "HEAD", *extra)
            except SystemExit as refused:  # argparse refusing a flag
                return int(refused.code or 0), f"exit {refused.code}"

        ranked = {**golden, "result": ["b", "a"]}
        for rel in self.LISTINGS:
            write(rel, ranked)
        rc, out = tool("--ranked-listings")
        self.assertEqual(rc, 0, out)
        rc, out = tool()
        self.assertEqual(rc, 1, out)
        self.assertIn("claude/listing.json: result/0", out)
        write(self.SIXTH, ranked)
        rc, out = tool("--ranked-listings")
        self.assertEqual(rc, 1, out)
        self.assertIn("opencode-go-chat/listing.json: result/0", out)
        write(self.SIXTH, golden)
        moved = json.loads(json.dumps(ranked))
        moved["requests"][0]["path"] = "/v2/models"
        write(self.LISTINGS[0], moved)
        rc, out = tool("--ranked-listings")
        self.assertEqual(rc, 1, out)
        self.assertIn("claude/listing.json: requests/0/path", out)


class Test0093(unittest.TestCase):
    """0093-MADR: the tools after the SDK stops fetching model metadata (MH34 to MH37, MH56)."""

    def test_no_limitsnapshot_0093(self) -> None:
        """MH34 (D7): the extract's generator, its tests and its README row are gone."""
        self.assertFalse((_common.ROOT / "tools/limitsnapshot.py").exists(), "tools/limitsnapshot.py exists")
        readme = (_common.ROOT / "tools/README.md").read_text(encoding="utf-8")
        self.assertNotIn("limitsnapshot.py", readme)
        here = Path(__file__).read_text(encoding="utf-8")
        self.assertNotIn("import " + "limitsnapshot", here)

    def test_offline_hands_document_0093(self) -> None:
        """MH35 (D13): the program hands the document in with WithMetadata and turns nothing off; its plants are
        "no document handed in" and "a listing asked for", each matching the program once."""
        self.assertIn("catalog.WithMetadata(meta)", offline.PROGRAM)
        self.assertNotIn("WithoutModelMetadata", offline.PROGRAM)
        self.assertNotIn("WithModelLayer", offline.PROGRAM)
        self.assertEqual(sorted(offline.PLANTS), ["a listing asked for", "no document handed in"])
        for name, (old, _) in offline.PLANTS.items():
            self.assertEqual(offline.PROGRAM.count(old), 1, name)

    def test_cachecensus_no_metadata_0093(self) -> None:
        """MH36 (D13): no instrument reports a metadata fetch; the listing, the listed set, the show and the
        probes are kept."""
        kinds = set()
        for rel, _, new in cachecensus.INSTRUMENTS:
            self.assertNotIn("metadata", new, rel)
            kinds.update(re.findall(r'census\("(\w+)"', new))
        self.assertNotIn("model_metadata.go", " ".join(rel for rel, _, _ in cachecensus.INSTRUMENTS))
        self.assertTrue({"listing", "listed"} <= kinds, kinds)
        helpers = " ".join(cachecensus.HELPERS.values())
        self.assertIn("probes", helpers)
        self.assertIn("show", " ".join(new for _, _, new in cachecensus.INSTRUMENTS) + helpers)

    def test_catalogcheck_requires_doc_0093(self) -> None:
        """MH37 (D13): with no --doc the tool is a usage error, exit 2, naming --doc."""
        base = catalogcheck.latest_snapshot()
        self.assertIsNotNone(base)
        rc, out = call(catalogcheck.main, "--dir", str(base))
        self.assertEqual(rc, 2, out)
        self.assertIn("--doc", out)

    def test_offline_refuses_before_v1_33_0(self) -> None:
        """MH56 (D13): a VERSION before v1.33.0 exits 2, naming the revision whose copy of the tool checks it,
        and builds nothing."""
        with tempfile.TemporaryDirectory() as tmp, mock.patch.dict(os.environ, TestOffline.NO_NETWORK):
            rc, out = call(offline.main, "v1.32.0", "--platforms", "host", "--out", tmp)
            self.assertEqual(rc, 2, out)
            self.assertIn("b2917f0", out)
            self.assertEqual(list(Path(tmp).iterdir()), [], "something was written")


class _ProbeServer:
    """A loopback server answering grokprobe's request with a set reply, counting requests and keeping their
    Authorization headers. A reply may echo the bearer token, as a careless server's error could."""

    def __init__(self, test: unittest.TestCase) -> None:
        self.status, self.body, self.content_type = 200, b"", "application/json"
        self.headers = {"Retry-After": "7", "X-Ratelimit-Remaining-Requests": "0", "X-Request-Id": "req-secret-0100"}
        self.auth: list[str] = []
        self.paths: list[str] = []
        outer = self

        class Handler(http.server.BaseHTTPRequestHandler):
            def answer(self) -> None:
                self.rfile.read(int(self.headers.get("Content-Length", "0")))
                token = self.headers.get("Authorization", "").removeprefix("Bearer ")
                outer.auth.append(self.headers.get("Authorization", ""))
                outer.paths.append(self.path)
                body = outer.body.replace(b"{TOKEN}", token.encode())
                self.send_response(outer.status)
                self.send_header("Content-Type", outer.content_type)
                for name, value in outer.headers.items():
                    self.send_header(name, value)
                self.end_headers()
                self.wfile.write(body)

            def do_POST(self) -> None:  # noqa: N802 (http.server's name)
                self.answer()

            def do_GET(self) -> None:  # noqa: N802 (a followed redirect would arrive as a GET)
                self.answer()

            def log_message(self, *args) -> None:
                pass

        self.server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), Handler)
        threading.Thread(target=self.server.serve_forever, daemon=True).start()
        test.addCleanup(self.server.server_close)
        test.addCleanup(self.server.shutdown)
        self.base = f"http://127.0.0.1:{self.server.server_address[1]}/v1"


class TestGrokProbe(unittest.TestCase):
    """0100-MADR D9, GQ5 to GQ8: the Grok probe redacts what it writes, records the status, the event types and
    the error objects, refuses a stale or foreign session before it sends anything, and reads both stores."""

    # No digit, so only the token rule, not the key-like run rule, removes it.
    TOKEN = "grok-session-access-token-abcdefghij"

    def setUp(self) -> None:
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.tmp = Path(tmp.name)
        self.out = self.tmp / "result.json"

    def sdk_store(self, expiry_seconds: float = 3600, kind: str = "grok") -> Path:
        # A directory of its own per call, so that one case's store never
        # replaces another's.
        store = Path(tempfile.mkdtemp(dir=self.tmp))
        at = time.gmtime(time.time() + expiry_seconds)
        expiry = time.strftime("%Y-%m-%dT%H:%M:%S", at) + ".123456789Z"
        (store / "grok.json").write_text(json.dumps({"provider": "grok", "access": self.TOKEN, "expiry": expiry,
                                                     "kind": kind}), encoding="utf-8")
        return store

    def gobble_auth(self, expires_ms: float | None = None) -> Path:
        path = self.tmp / "auth.json"
        if expires_ms is None:
            expires_ms = (time.time() + 3600) * 1000
        path.write_text(json.dumps({"grok": {"type": "oauth", "access": self.TOKEN, "expires": int(expires_ms),
                                             "kind": "grok"}}), encoding="utf-8")
        return path

    def run_probe(self, server: _ProbeServer, *source: str) -> tuple[int, str]:
        return call(grokprobe.main, *source, "--base-url", server.base, "--out", str(self.out))

    def test_redaction(self) -> None:
        token = "tok-Abcdefgh0123456789Zyxw"
        planted = {"error": {
            "code": "subscription_sharing_usage_limit_exceeded",
            "message": f"key {token[:12]} {token[12:]} for someone@corp.example, "
                       "request 3f2b8c1e-1d2a-4b3c-8d9e-0a1b2c3d4e5f, key xai-AbCdEf0123456789XyZ0123",
            "account_id": "acct-planted-0100", "user_id": "user-planted", "team_id": "team-planted",
            "detail": "a32characteridabcdef0123456789ab", "account_ids": ["acct-list-0100"],
            "user": {"name": "Jane Roe", "handle": "jroe-planted"}, "valid_until": "2026-12-03T00:00:00Z",
            "resets_at": 1764720000}}
        redacted = grokprobe.redact(planted, token)
        text = json.dumps(redacted)
        for secret in [token, "someone@corp.example", "3f2b8c1e-1d2a-4b3c-8d9e-0a1b2c3d4e5f",
                       "xai-AbCdEf0123456789XyZ0123", "acct-planted-0100", "user-planted", "team-planted",
                       "a32characteridabcdef0123456789ab", "acct-list-0100", "Jane Roe", "jroe-planted"]:
            self.assertNotIn(secret, text)
        for i in range(len(token) - 5):
            self.assertNotIn(token[i:i + 6], text, "a piece of the token survived")
        err = redacted["error"]
        self.assertEqual(err["code"], "subscription_sharing_usage_limit_exceeded", "the error code was redacted")
        self.assertEqual(err["valid_until"], "2026-12-03T00:00:00Z", "a reset time was redacted")
        self.assertEqual(err["resets_at"], 1764720000)
        self.assertEqual(err["account_ids"], ["REDACTED"])
        self.assertEqual(err["user"], {"name": "REDACTED", "handle": "REDACTED"})
        self.assertIn(grokprobe.NIL_UUID, text)
        self.assertIn("user@example.com", text)

    def test_end_to_end(self) -> None:
        server = _ProbeServer(self)
        cases = [
            (402, "application/json", b'{"code":"Payment required","error":"token {TOKEN} has no credits"}', [],
             "Payment required"),
            (200, "text/event-stream", b'event: response.created\ndata: {"type":"response.created"}\n\n'
                                       b'event: error\ndata: {"type":"error","error":{"code":"quota_spent",'
                                       b'"message":"spent for {TOKEN}"}}\n\n',
             ["response.created", "error"], "quota_spent"),
            (200, "text/event-stream", b'data: {"type":"response.failed","response":{"error":{"code":"usage_limit",'
                                       b'"message":"limit"}}}\n\n', ["response.failed"], "usage_limit"),
            # A stream that opens with a comment, and an error object with no type, named by its event line.
            (200, "text/event-stream", b': keep-alive\n\nevent: error\ndata: {"error":{"code":"typeless_quota",'
                                       b'"message":"spent"}}\n\n', ["error"], "typeless_quota"),
        ]
        for status, content_type, body, events, code in cases:
            with self.subTest(status=status, events=events):
                server.status, server.content_type, server.body = status, content_type, body
                rc, out = self.run_probe(server, "--sdk-store", str(self.sdk_store()))
                self.assertEqual(rc, 0, out)
                self.assertEqual(out.strip(), f"{self.out}: HTTP {status}")
                result = json.loads(self.out.read_text(encoding="utf-8"))
                self.assertEqual(sorted(result), ["errors", "events", "headers", "other_headers", "status"])
                self.assertEqual(result["status"], status)
                self.assertEqual(result["events"], events)
                self.assertEqual(result["headers"], {"retry-after": "7", "x-ratelimit-remaining-requests": "0"})
                self.assertIn("x-request-id", result["other_headers"])
                written = self.out.read_text(encoding="utf-8")
                self.assertIn(code, written)
                self.assertNotIn(self.TOKEN, written)
                self.assertNotIn("req-secret-0100", written)
        self.assertEqual(server.auth, ["Bearer " + self.TOKEN] * len(cases))

    def test_reset_headers(self) -> None:
        """An HTTP-date Retry-After and a duration or a time in x-ratelimit-* are kept; anything else is a name."""
        server = _ProbeServer(self)
        server.status, server.body = 429, b'{"code":"rate","error":"slow"}'
        server.headers = {"Retry-After": "Wed, 02 Dec 2026 20:00:00 GMT", "X-Ratelimit-Reset-Requests": "6m0s",
                          "X-Ratelimit-Reset-Tokens": "2026-12-02T20:00:00Z", "X-Ratelimit-Team": "team-planted"}
        rc, out = self.run_probe(server, "--sdk-store", str(self.sdk_store()))
        self.assertEqual(rc, 0, out)
        result = json.loads(self.out.read_text(encoding="utf-8"))
        self.assertEqual(result["headers"], {"retry-after": "Wed, 02 Dec 2026 20:00:00 GMT",
                                             "x-ratelimit-reset-requests": "6m0s",
                                             "x-ratelimit-reset-tokens": "2026-12-02T20:00:00Z"})
        self.assertIn("x-ratelimit-team", result["other_headers"])
        self.assertNotIn("team-planted", self.out.read_text(encoding="utf-8"))

    def test_no_redirect(self) -> None:
        """A redirect is recorded, not followed: the token is sent once, to one URL."""
        server = _ProbeServer(self)
        server.status, server.body = 302, b""
        server.headers = {"Location": server.base + "/elsewhere"}
        rc, out = self.run_probe(server, "--sdk-store", str(self.sdk_store()))
        self.assertEqual(rc, 0, out)
        self.assertEqual(json.loads(self.out.read_text(encoding="utf-8"))["status"], 302)
        self.assertEqual(server.paths, ["/v1/responses"])

    def test_refuses_stale_session(self) -> None:
        server = _ProbeServer(self)
        no_grok = self.tmp / "other.json"
        no_grok.write_text(json.dumps({"openai": {"type": "oauth", "access": self.TOKEN}}), encoding="utf-8")
        bad_token = Path(tempfile.mkdtemp(dir=self.tmp))
        (bad_token / "grok.json").write_text(json.dumps({"provider": "grok", "kind": "grok", "access": "tok\nen",
                                                         "expiry": "2099-01-01T00:00:00Z"}), encoding="utf-8")
        cases = {
            "under five minutes": (["--sdk-store", str(self.sdk_store(expiry_seconds=60))], "under five minutes"),
            "another kind": (["--sdk-store", str(self.sdk_store(kind="chatgpt"))], "not a Grok session"),
            "no file": (["--gobble-auth", str(self.tmp / "missing.json")], "does not exist"),
            "no grok entry": (["--gobble-auth", str(no_grok)], "no Grok OAuth login"),
            "a token with a line break": (["--sdk-store", str(bad_token)], "no well-formed access token"),
        }
        for name, (source, cause) in cases.items():
            with self.subTest(name=name):
                rc, out = self.run_probe(server, *source)
                self.assertEqual(rc, 2, out)
                self.assertIn(cause, out)
                self.assertNotIn(self.TOKEN, out)
        self.assertEqual(server.auth, [], "a refused session sent a request")
        self.assertFalse(self.out.exists(), "a refused session wrote a result")

    def test_sources(self) -> None:
        server = _ProbeServer(self)
        server.body = b'{"code":"x","error":"y"}'
        for source in (["--gobble-auth", str(self.gobble_auth())], ["--sdk-store", str(self.sdk_store())]):
            with self.subTest(source=source[0]):
                rc, out = self.run_probe(server, *source)
                self.assertEqual(rc, 0, out)
        self.assertEqual(server.auth, ["Bearer " + self.TOKEN] * 2)


if __name__ == "__main__":
    unittest.main()
