"""Shared code for the maintainer tools in tools/.

Defined by docs/decisions/0035-MADR-maintainer-tools-in-python.md D1 and D2.
The repository root is found from this file, never from the working directory
or a path under the home directory.
"""
from __future__ import annotations

import os
import shutil
import subprocess
import sys
import tempfile
import time
from collections.abc import Callable, Mapping, Sequence
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent

# The CI gates in scripts/ that a tool reuses rather than copies (0063-MADR
# R2), importable after this module. Appended, so no tool is shadowed.
if str(ROOT / "scripts") not in sys.path:
    sys.path.append(str(ROOT / "scripts"))


def has_text(entry: Mapping[str, object], field: str) -> bool:
    """Whether entry gives field, inline or as field_file."""
    return field in entry or f"{field}_file" in entry


def text_field(entry: Mapping[str, object], field: str, base: Path) -> str:
    """entry's field: its text, or the text of the file field_file names,
    relative to base (0047-MADR D2). Neither, or both, is a ValueError."""
    inline, named = field in entry, f"{field}_file" in entry
    if inline == named:
        raise ValueError(f"give one of {field!r} and {field + '_file'!r}")
    if inline:
        return str(entry[field])
    path = Path(str(entry[f"{field}_file"]))
    return (path if path.is_absolute() else base / path).read_text(encoding="utf-8")


def out_dir(name: str) -> Path:
    """A directory for a tool's output, under the system's temporary directory."""
    path = Path(tempfile.gettempdir()) / "go-llmprovider-sdk-tools" / name
    path.mkdir(parents=True, exist_ok=True)
    return path


def run(args: Sequence[str], cwd: Path = ROOT, env: Mapping[str, str] | None = None,
        check: bool = False) -> subprocess.CompletedProcess[str]:
    """Run args, never through a shell, with its output captured as text."""
    full_env = None if env is None else {**os.environ, **env}
    return subprocess.run(list(args), cwd=cwd, env=full_env, capture_output=True, text=True, check=check)


def load_limit() -> float:
    """The load average below which a heavy check may start: the CPU count."""
    return float(os.cpu_count() or 1)


def load_average() -> float | None:
    """The one-minute load average, or None where the host has none (Windows)."""
    try:
        return os.getloadavg()[0]
    except (AttributeError, OSError):
        return None


def wait_load(limit: float, timeout: float, *, load: Callable[[], float | None] = load_average,
              sleep: Callable[[float], None] = time.sleep, clock: Callable[[], float] = time.monotonic,
              interval: float = 15.0) -> bool:
    """Wait until the one-minute load average is below limit.

    It reports False if timeout seconds pass first, and True at once where
    the host has no load average (0104-MADR L1, L2). The load-sensitive
    tests in 0034-PLAN Phase 4e, amended, are why heavy checks wait.
    """
    deadline = clock() + timeout
    while (now := load()) is not None and now >= limit:
        if clock() >= deadline:
            return False
        sleep(interval)
    return True


def scratch_clone(src: Path, dest: Path) -> list[str]:
    """Copy src's working tree into a fresh shared clone at dest, staged and committed there.

    It returns the paths the commit changes, deletions excluded. Untracked files
    that are not ignored are included, and a staged or unstaged deletion is
    removed. src's own index is never touched. The commit is made with
    `git commit-tree`, so no hook runs.
    """
    if dest.exists():
        shutil.rmtree(dest)
    run(["git", "clone", "--quiet", "--shared", str(src), str(dest)], cwd=src, check=True)
    listed = subprocess.run(["git", "ls-files", "-co", "--exclude-standard", "-z"], cwd=src,
                            capture_output=True, check=True).stdout.decode()
    for rel in filter(None, listed.split("\0")):
        source = src / rel
        if source.is_file():
            (dest / rel).parent.mkdir(parents=True, exist_ok=True)
            shutil.copy2(source, dest / rel)
        elif not source.exists():
            (dest / rel).unlink(missing_ok=True)
    for rel in run(["git", "diff", "--name-only", "--diff-filter=D", "HEAD"], cwd=src, check=True).stdout.split():
        (dest / rel).unlink(missing_ok=True)
    run(["git", "add", "-A"], cwd=dest, check=True)
    changed = run(["git", "diff", "--cached", "--name-only", "--diff-filter=d"], cwd=dest, check=True).stdout.split()
    tree = run(["git", "write-tree"], cwd=dest, check=True).stdout.strip()
    ident = {"GIT_AUTHOR_NAME": "tools", "GIT_AUTHOR_EMAIL": "tools@invalid",
             "GIT_COMMITTER_NAME": "tools", "GIT_COMMITTER_EMAIL": "tools@invalid"}
    commit = run(["git", "commit-tree", tree, "-p", "HEAD", "-m", "scratch working tree"], cwd=dest, env=ident,
                 check=True).stdout.strip()
    run(["git", "update-ref", "HEAD", commit], cwd=dest, check=True)
    return sorted(changed)
