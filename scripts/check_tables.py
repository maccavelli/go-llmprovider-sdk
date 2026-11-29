#!/usr/bin/env python3
"""tables-check: the docs' import tables and live variables match the code.

Defined by docs/decisions/0046-MADR-v1-15-0-follow-ups.md D4 and A1; written
in 0046-PLAN Phase 1. It fails when:

  * a row of docs/architecture.md's package table names, in "Depends on",
    other packages than the package imports;
  * a package imports a package its row of R2, in
    docs/guides/api-standards.md, does not allow;
  * a package has no row in one of the two tables;
  * a live test (llmprovider/**/live_*_test.go) reads an LLMPROVIDER_LIVE_
    variable that AGENTS.md does not name, unless it is LLMPROVIDER_LIVE_<NNNN>
    with any suffix and a record numbered NNNN names it as a whole word;
  * AGENTS.md names a live variable that no live test reads;
  * a test file (*_test.go, as `git ls-files` lists it, untracked ones not
    ignored included) holds a string literal of the form *_TEST_*, such as
    "SDK_TEST_0081_STORE", the variable a test hands its own binary re-run as
    a child, that AGENTS.md does not name as a whole word, unless its name
    carries a record's number (_NNNN_ or a final _NNNN) and a record numbered
    NNNN names it as a whole word (0090-MADR T13). The literal, not
    os.Getenv, is read, since the tests read these through constants; an
    interpreted ("...") or a raw (`...`) literal (0095-MADR FU19). Go
    comments are blanked first, so a name a test file holds only inside a
    comment is not held, and need not be named (0099-MADR F16);
  * AGENTS.md names a *_TEST_* variable that no test file holds as such a
    literal, as after its test is gone (0095-MADR FU18), or as when it is
    written only in a comment (0099-MADR F16).

The imports are `go list`'s, for the host and for GOOS=windows, merged; only
the module's own packages and golang.org/x/ are compared. The packages of a
nested module (a directory below the root with its own go.mod, such as
authcontract, 0073-MADR D1) are listed too, by `go -C <dir> list`, so that a
row may name one, as wizard's names authcontract (0074-PLAN Phase 4); the
nested module itself has no row in either table, and its packages need none.
A table cell's
names are its backticked tokens: a name is the package it equals, or the one
it ends in after a slash. "the above" (R2) is every package of the rows
above; "internal packages" every package with internal/ in its path; "the
provider packages" llmprovider/providers/<id>; "the standard library" adds
nothing. R2's rows for llmprovider/providers/<id> and
llmprovider/internal/wire/<format> cover the packages under them, except a
package with a row of its own.

Usage:
  scripts/check_tables.py

Exit codes: 0 clean, 1 a check failed, 2 tool error.
"""
from __future__ import annotations

import os
import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
MODULE = "github.com/maccavelli/go-llmprovider-sdk"
ARCHITECTURE = "docs/architecture.md"
STANDARDS = "docs/guides/api-standards.md"
AGENTS = "AGENTS.md"
TICK = re.compile(r"`([^`]+)`")
LIVE_VAR = re.compile(r"LLMPROVIDER_LIVE_[A-Z0-9_]*[A-Z0-9]")
SWITCH = re.compile(r"^LLMPROVIDER_LIVE_(\d{4})")
TEST_VAR = re.compile(r'(["`])([A-Z0-9_]*_TEST_[A-Z0-9_]*[A-Z0-9])\1')
# A *_TEST_* name as AGENTS.md writes it in prose: a whole word.
NAMED_TEST_VAR = re.compile(r"(?<![A-Za-z0-9_])([A-Z0-9_]*_TEST_[A-Z0-9_]*[A-Z0-9])(?![A-Za-z0-9_])")
TEST_VAR_NUMBER = re.compile(r"(?:^|_)(\d{4})(?:_|$)")
PATTERNS = {
    "llmprovider/providers/<id>": re.compile(r"^llmprovider/providers/[^/]+$"),
    "llmprovider/internal/wire/<format>": re.compile(r"^llmprovider/internal/wire/[^/]+$"),
}


class ToolError(Exception):
    """A failure to read the code or a table, not a drift."""


def nested_modules() -> list[str]:
    """The directories below the root that hold a go.mod of their own."""
    return sorted(path.parent.name for path in ROOT.glob("*/go.mod"))


def imports() -> tuple[dict[str, set[str]], set[str]]:
    """Each package of the module, by path relative to it ("." for the root),
    with the module's packages and golang.org/x/ modules it imports, and the
    set of those paths that belong to a nested module."""
    out: dict[str, set[str]] = {}
    nested: set[str] = set()
    runs = [(".", [])] + [(d, ["-C", d]) for d in nested_modules()]
    for directory, flags in runs:
        for goos in ("", "windows"):
            env = dict(os.environ, GOOS=goos) if goos else None
            proc = subprocess.run(["go", *flags, "list", "-f", "{{.ImportPath}}|{{join .Imports \",\"}}", "./..."],
                                  cwd=ROOT, env=env, capture_output=True, text=True, check=False)
            if proc.returncode != 0:
                raise ToolError(f"GOOS={goos or 'host'} go list in {directory} failed:\n{proc.stderr}")
            for line in proc.stdout.splitlines():
                path, _, deps = line.partition("|")
                name = path.removeprefix(MODULE).lstrip("/") or "."
                got = out.setdefault(name, set())
                if directory != ".":
                    nested.add(name)
                for dep in filter(None, deps.split(",")):
                    if dep.startswith(MODULE + "/"):
                        got.add(dep.removeprefix(MODULE + "/"))
                    elif dep.startswith("golang.org/x/"):
                        got.add(dep)
    return out, nested


def table(path: str, header: str) -> list[tuple[str, str]]:
    """The first and last cells of each row of the table whose header row,
    without spaces, is header."""
    lines = (ROOT / path).read_text(encoding="utf-8").splitlines()
    starts = [i for i, line in enumerate(lines) if line.replace(" ", "").startswith(header)]
    if len(starts) != 1:
        raise ToolError(f"{path}: {len(starts)} tables headed {header!r}, want 1")
    rows = []
    for line in lines[starts[0] + 2:]:
        if not line.strip().startswith("|"):
            break
        cells = [c.strip() for c in line.strip().strip("|").split("|")]
        rows.append((cells[0], cells[-1]))
    return rows


def resolve(name: str, packages: set[str]) -> set[str] | None:
    """The package name names, or None when it names none or several."""
    if name in packages or name.startswith("golang.org/x/"):
        return {name}
    hits = {p for p in packages if p.endswith("/" + name)}
    return hits if len(hits) == 1 else None


def names(cell: str, packages: set[str], above: set[str]) -> tuple[set[str], list[str]]:
    """The packages a cell names, and the tokens that name none."""
    got: set[str] = set()
    unresolved = []
    for token in TICK.findall(cell):
        hit = resolve(token, packages)
        if hit is None:
            unresolved.append(token)
        else:
            got |= hit
    if "the above" in cell:
        got |= above
    if "internal packages" in cell:
        got |= {p for p in packages if p.startswith("internal/") or "/internal/" in p}
    if "the provider packages" in cell:
        got |= {p for p in packages if PATTERNS["llmprovider/providers/<id>"].match(p)}
    return got, unresolved


def check_architecture(pkgs: dict[str, set[str]], nested: set[str]) -> list[str]:
    problems = []
    packages = set(pkgs)
    seen = set()
    for pkg_cell, deps_cell in table(ARCHITECTURE, "|Package|Holds|Dependson|"):
        tokens = TICK.findall(pkg_cell)
        pkg = tokens[0] if tokens else pkg_cell
        if pkg not in pkgs:
            problems.append(f"{ARCHITECTURE}: {pkg}: no such package")
            continue
        seen.add(pkg)
        listed, unresolved = names(deps_cell, packages, set())
        missing, stale = sorted(pkgs[pkg] - listed), sorted(listed - pkgs[pkg])
        if missing:
            problems.append(f"{ARCHITECTURE}: {pkg}: imports {', '.join(missing)}, which its row does not name")
        if stale:
            problems.append(f"{ARCHITECTURE}: {pkg}: names {', '.join(stale)}, which it does not import")
        if unresolved:
            problems.append(f"{ARCHITECTURE}: {pkg}: names no one package: {', '.join(unresolved)}")
    problems += [f"{ARCHITECTURE}: {p}: no row" for p in sorted(packages - seen - nested)]
    return problems


def check_standards(pkgs: dict[str, set[str]], nested: set[str]) -> list[str]:
    problems = []
    packages = set(pkgs)
    rows = []
    for pkg_cell, allow_cell in table(STANDARDS, "|Package|Holds|Mayimport|"):
        tokens = TICK.findall(pkg_cell)
        rows.append((tokens[0] if tokens else pkg_cell, allow_cell))
    own = {name for name, _ in rows if name in packages}
    above: set[str] = set()
    seen: set[str] = set()
    for name, allow_cell in rows:
        if name in PATTERNS:
            targets = {p for p in packages if PATTERNS[name].match(p) and p not in own}
        elif name in packages:
            targets = {name}
        else:
            problems.append(f"{STANDARDS}: {name}: no such package")
            continue
        allowed, unresolved = names(allow_cell, packages, above)
        if unresolved:
            problems.append(f"{STANDARDS}: {name}: names no one package: {', '.join(unresolved)}")
        for pkg in sorted(targets):
            extra = sorted(pkgs[pkg] - allowed - {pkg})
            if extra:
                problems.append(f"{STANDARDS}: {pkg}: imports {', '.join(extra)}, which its row does not allow")
        seen |= targets
        above |= targets
    problems += [f"{STANDARDS}: {p}: no row" for p in sorted(packages - seen - nested)]
    return problems


def check_live_variables() -> list[str]:
    read: set[str] = set()
    for path in sorted((ROOT / "llmprovider").glob("**/live_*_test.go")):
        read |= set(LIVE_VAR.findall(path.read_text(encoding="utf-8")))
    named = set(LIVE_VAR.findall((ROOT / AGENTS).read_text(encoding="utf-8")))
    records = sorted((ROOT / "docs/decisions").glob("*.md")) + sorted((ROOT / "docs/reports").glob("*.md"))
    problems = []
    for var in sorted(read - named):
        m = SWITCH.match(var)
        if m:
            word = re.compile(r"(?<![A-Za-z0-9_])" + re.escape(var) + r"(?![A-Za-z0-9_])")
            if any(word.search(r.read_text(encoding="utf-8")) for r in records if r.name.startswith(m.group(1) + "-")):
                continue
        problems.append(f"{AGENTS}: {var}: a live test reads it, and {AGENTS} does not name it")
    problems += [f"{AGENTS}: {var}: named, and no live test reads it" for var in sorted(named - read)]
    return problems


def whole_word(name: str) -> re.Pattern[str]:
    """name as a whole word: no letter, digit or underscore on either side."""
    return re.compile(r"(?<![A-Za-z0-9_])" + re.escape(name) + r"(?![A-Za-z0-9_])")


def go_test_files() -> list[Path]:
    """Every *_test.go file git would commit: tracked, and untracked not ignored."""
    proc = subprocess.run(["git", "ls-files", "-co", "--exclude-standard", "-z", "--", "*_test.go"],
                          cwd=ROOT, capture_output=True, check=False)
    if proc.returncode != 0:
        raise ToolError(f"git ls-files failed:\n{proc.stderr.decode(errors='replace')}")
    return sorted(ROOT / rel for rel in set(filter(None, proc.stdout.decode().split("\0"))) if (ROOT / rel).is_file())


def without_comments(src: str) -> str:
    """src, Go source, with each // and /* */ comment blanked: a line comment
    up to its line feed, a general comment to a space. Interpreted, raw and
    rune literals are kept whole, so a // or /* inside one opens no comment
    (0099-MADR F16)."""
    out: list[str] = []
    i, n = 0, len(src)
    while i < n:
        if src.startswith("//", i):
            end = src.find("\n", i)
            i = n if end < 0 else end
        elif src.startswith("/*", i):
            end = src.find("*/", i + 2)
            out.append(" ")
            i = n if end < 0 else end + 2
        elif src[i] in "\"'":
            quote, j = src[i], i + 1
            while j < n and src[j] not in (quote, "\n"):
                j += 2 if src[j] == "\\" else 1
            out.append(src[i:j + 1])
            i = j + 1
        elif src[i] == "`":
            end = src.find("`", i + 1)
            end = n - 1 if end < 0 else end
            out.append(src[i:end + 1])
            i = end + 1
        else:
            out.append(src[i])
            i += 1
    return "".join(out)


def check_test_variables() -> list[str]:
    """Each *_TEST_* string literal in a test file is named by AGENTS.md, or
    by a record of the number its name carries (0090-MADR T13); and each
    *_TEST_* name AGENTS.md gives is held by a test file (0095-MADR FU18).
    A name inside a comment is not a literal, so it is not held (0099-MADR
    F16)."""
    held: dict[str, set[str]] = {}
    for path in go_test_files():
        for m in TEST_VAR.finditer(without_comments(path.read_text(encoding="utf-8"))):
            held.setdefault(m.group(2), set()).add(path.relative_to(ROOT).as_posix())
    agents = (ROOT / AGENTS).read_text(encoding="utf-8")
    records = sorted((ROOT / "docs/decisions").glob("*.md")) + sorted((ROOT / "docs/reports").glob("*.md"))
    problems = []
    for var in sorted(held):
        word = whole_word(var)
        if word.search(agents):
            continue
        numbers = set(TEST_VAR_NUMBER.findall(var))
        if any(word.search(r.read_text(encoding="utf-8")) for r in records if r.name[:4] in numbers):
            continue
        problems.append(f"{AGENTS}: {var}: {', '.join(sorted(held[var]))} holds it, and neither {AGENTS} nor a "
                        "record of its number names it")
    named = set(NAMED_TEST_VAR.findall(agents))
    problems += [f"{AGENTS}: {var}: named, and no test file holds it" for var in sorted(named - set(held))]
    return problems


def main() -> int:
    try:
        pkgs, nested = imports()
        problems = (check_architecture(pkgs, nested) + check_standards(pkgs, nested) + check_live_variables()
                    + check_test_variables())
    except (ToolError, OSError) as err:
        print(f"check-tables: {err}", file=sys.stderr)
        return 2
    for p in problems:
        print(f"check-tables: {p}")
    print(f"check-tables: {len(pkgs)} packages, {len(problems)} problem(s)")
    return 1 if problems else 0


if __name__ == "__main__":
    sys.exit(main())
