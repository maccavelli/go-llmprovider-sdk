#!/usr/bin/env python3
"""grokprobe: one minimal streamed request on a stored Grok session, redacted.

Written for docs/decisions/0100-MADR-nested-stream-errors-and-session-aware-openai-listing.md
D9, the owner's ruling "I provide a probe script; you run it when quota is
out", as amendment 9 makes its redaction an allowlist. xAI documents no quota
or subscription error shape, so the owner runs this once a Grok subscription's
quota is spent, and its result is the capture the record's GQ2 to GQ4 wait
for. An agent never runs it.

It reads the stored Grok session the way the SDK's sessions are stored, from
gobble's auth.json (its "grok" entry of type "oauth": access, expires in
milliseconds, kind) or from an SDK FileTokenStore directory (grok.json:
access, expiry in RFC 3339, kind, provider). It refuses, before it sends
anything, a session of another kind, one with under five minutes left, and
an access token outside the token alphabet. It never refreshes or saves a
session, and it follows no redirect: a 3xx is recorded, and the token is
sent to one URL, once.

It sends one request, POST {base}/responses, streamed, with store false, 16
output tokens and a one-word prompt. It writes one JSON file holding:

  * the HTTP status;
  * the rate-limit headers: retry-after (seconds or an HTTP date) and
    x-ratelimit-* (a number, a duration such as 6m0s, or an RFC 3339 time),
    with their values; any other header by its name alone;
  * the stream's event types, in order;
  * each error object: an error reply's body, a stream error event (by its
    type, its "event:" line, or an "error" member), or response.failed's
    response.error.

An error object is written by an allowlist: a member whose name is type,
code, message, param, error or status, or names a reset, retry, limit,
window, quota, remaining, plan, tier or time, keeps its value; any other
member keeps its name, with its value REDACTED. A kept value is a number, a
boolean, or text scrubbed of the session's token (every run holding any 8
characters of it), UUIDs (to the nil UUID), e-mail addresses (to
user@example.com), and runs of 20 or more token characters holding a letter
and a digit. It prints the result file's path and the status, nothing else.

Usage:
  tools/grokprobe.py --gobble-auth PATH [--model M] [--out FILE]
  tools/grokprobe.py --sdk-store DIR [--model M] [--out FILE]

Exit codes: 0 the request was sent and the result written (whatever its
status), 2 the session was refused or the request could not be sent.
"""

from __future__ import annotations

import argparse
import email.utils
import json
import re
import sys
import time
import urllib.error
import urllib.request
from dataclasses import dataclass
from datetime import datetime
from pathlib import Path

DEFAULT_BASE = "https://api.x.ai/v1"
DEFAULT_MODEL = "grok-4.6"
DEFAULT_OUT = Path("tmp/grokprobe-0100/result.json")
MIN_SECONDS_LEFT = 300
BODY_LIMIT = 1 << 20

KEPT_NAMES = {"type", "code", "message", "param", "error", "status"}
KEPT_PART = re.compile(r"reset|retry|limit|window|quota|remaining|plan|tier|until|after|_at$|^at$|time",
                       re.IGNORECASE)
TOKEN_ALPHABET = re.compile(r"[A-Za-z0-9._~+/=\-]+")
TOKEN_RUN = re.compile(r"[A-Za-z0-9_.~+/=\-]+")
UUID = re.compile(r"[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}")
EMAIL = re.compile(r"[\w.+-]+@[\w-]+(\.[\w-]+)+")
DURATION = re.compile(r"[0-9]+(\.[0-9]+)?|([0-9]+(\.[0-9]+)?(ms|s|m|h))+")
RFC3339 = re.compile(r"\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]\d{2}:\d{2})")
NIL_UUID = "00000000-0000-0000-0000-000000000000"
REDACTED = "REDACTED"


class ProbeError(Exception):
    """A refusal or a failure to send: exit code 2. Its text names the cause, never a value."""


@dataclass
class Session:
    """A stored Grok session's access token and expiry, in seconds since the epoch."""

    access: str
    expiry: float


def _read_json(path: Path) -> object:
    try:
        return json.loads(path.read_text(encoding="utf-8"))
    except FileNotFoundError as e:
        raise ProbeError("the session file does not exist") from e
    except (OSError, ValueError) as e:
        raise ProbeError("the session file could not be read as JSON") from e


def _rfc3339(text: str) -> float:
    """Seconds since the epoch of an RFC 3339 time as Go writes it, nanoseconds included."""
    trimmed = re.sub(r"(\.\d{6})\d+", r"\1", text.strip()).replace("Z", "+00:00")
    return datetime.fromisoformat(trimmed).timestamp()


def load_session(gobble_auth: Path | None, sdk_store: Path | None) -> Session:
    """The stored Grok session, refused unless it is Grok's, has five minutes left and a well-formed token."""
    if gobble_auth is not None:
        data = _read_json(gobble_auth)
        entry = data.get("grok") if isinstance(data, dict) else None
        if not isinstance(entry, dict) or entry.get("type") != "oauth":
            raise ProbeError("gobble's auth.json holds no Grok OAuth login")
        kind = entry.get("kind") or "grok"
        access = entry.get("access")
        expires = entry.get("expires")
        expiry = expires / 1000 if isinstance(expires, (int, float)) else 0.0
    else:
        assert sdk_store is not None
        data = _read_json(sdk_store / "grok.json")
        if not isinstance(data, dict):
            raise ProbeError("grok.json is not an object")
        kind = data.get("kind") or ("grok" if data.get("provider") == "grok" else "")
        access = data.get("access")
        raw_expiry = data.get("expiry")
        try:
            expiry = _rfc3339(raw_expiry) if isinstance(raw_expiry, str) else 0.0
        except ValueError:
            expiry = 0.0
    if kind != "grok":
        raise ProbeError("the stored session is not a Grok session")
    if not isinstance(access, str) or not TOKEN_ALPHABET.fullmatch(access):
        raise ProbeError("the stored Grok session holds no well-formed access token")
    if expiry - time.time() < MIN_SECONDS_LEFT:
        raise ProbeError("the Grok session has under five minutes left or no expiry: use Grok in gobble once, "
                         "so that it refreshes the session, then run this again")
    return Session(access=access, expiry=expiry)


def _scrub(text: str, token: str) -> str:
    """text without the token, UUIDs, e-mail addresses and key-like runs."""
    pieces = {token[i:i + 8] for i in range(len(token) - 7)} if len(token) >= 8 else {token}
    text = UUID.sub(NIL_UUID, text)
    text = EMAIL.sub("user@example.com", text)

    def run(m: re.Match[str]) -> str:
        word = m.group(0)
        if word == NIL_UUID:
            return word
        if any(p and p in word for p in pieces):
            return REDACTED
        if len(word) >= 20 and re.search(r"[A-Za-z]", word) and re.search(r"[0-9]", word):
            return REDACTED
        return word

    return TOKEN_RUN.sub(run, text)


def _kept(name: str) -> bool:
    return name.lower() in KEPT_NAMES or bool(KEPT_PART.search(name))


def redact(value: object, token: str, kept: bool = False) -> object:
    """value by the allowlist: a member whose name is kept keeps its value, scrubbed; any other keeps its name
    and loses its value. Lists and objects keep their shape at any depth."""
    if isinstance(value, dict):
        return {_scrub(k, token): redact(v, token, _kept(k)) for k, v in value.items()}
    if isinstance(value, list):
        return [redact(v, token, kept) for v in value]
    if value is None:
        return None
    if not kept:
        return REDACTED
    if isinstance(value, str):
        return _scrub(value, token)
    return value


def _header_value_kept(name: str, value: str) -> bool:
    if name == "retry-after":
        if DURATION.fullmatch(value):
            return True
        try:
            return email.utils.parsedate_to_datetime(value) is not None
        except (TypeError, ValueError):
            return False
    return bool(DURATION.fullmatch(value) or RFC3339.fullmatch(value))


def _headers(headers) -> tuple[dict[str, str], list[str]]:
    """The rate-limit headers with their values, and every other header's name."""
    kept, others = {}, []
    for name, value in (headers.items() if headers is not None else []):
        lower, value = name.lower(), value.strip()
        if (lower == "retry-after" or lower.startswith("x-ratelimit-")) and _header_value_kept(lower, value):
            kept[lower] = value
        else:
            others.append(lower)
    return kept, sorted(set(others))


def _is_stream(content_type: str, raw: bytes) -> bool:
    if "text/event-stream" in content_type.lower():
        return True
    return any(line.startswith((b"data:", b"event:", b":", b"id:", b"retry:")) for line in raw.lstrip().splitlines()[:1])


def _read_events(raw: bytes) -> tuple[list[str], list[object]]:
    """A stream's event types, in order, and its error objects."""
    events: list[str] = []
    errors: list[object] = []
    name = ""
    for line in raw.decode("utf-8", errors="replace").splitlines():
        if line.startswith("event:"):
            name = line[len("event:"):].strip()
            continue
        if not line.startswith("data:"):
            if not line.strip():
                name = ""
            continue
        try:
            event = json.loads(line[len("data:"):].strip())
        except ValueError:
            events.append("undecodable")
            continue
        if not isinstance(event, dict):
            continue
        kind = event.get("type") if isinstance(event.get("type"), str) else name or "untyped"
        events.append(kind)
        if kind == "response.failed":
            response = event.get("response")
            errors.append(response.get("error") if isinstance(response, dict) else None)
        elif kind == "error" or "error" in event:
            errors.append(event)
    return events, errors


class _NoRedirect(urllib.request.HTTPRedirectHandler):
    """Follows no redirect, so the token is sent to one URL once; urllib then raises the 3xx as an HTTPError."""

    def redirect_request(self, req, fp, code, msg, headers, newurl):  # noqa: D102 (urllib's hook)
        return None


def probe(session: Session, base: str, model: str, timeout: float) -> dict[str, object]:
    """Send the one request, and return its result, redacted."""
    body = json.dumps({"model": model, "input": "Reply with one word.", "stream": True, "store": False,
                       "max_output_tokens": 16}).encode()
    req = urllib.request.Request(base.rstrip("/") + "/responses", data=body, method="POST", headers={
        "Authorization": "Bearer " + session.access, "Content-Type": "application/json",
        "Accept": "text/event-stream", "User-Agent": "grokprobe-0100"})
    opener = urllib.request.build_opener(_NoRedirect)
    try:
        with opener.open(req, timeout=timeout) as resp:
            status, headers, raw = resp.status, resp.headers, resp.read(BODY_LIMIT)
    except urllib.error.HTTPError as e:
        with e:
            status, headers, raw = e.code, e.headers, e.read(BODY_LIMIT)
    except (urllib.error.URLError, OSError) as e:
        raise ProbeError(f"the request was not answered ({type(e).__name__})") from e
    kept, others = _headers(headers)
    result: dict[str, object] = {"status": status, "headers": kept, "other_headers": others, "events": [],
                                 "errors": []}
    content_type = headers.get("Content-Type", "") if headers is not None else ""
    if _is_stream(content_type, raw):
        events, errors = _read_events(raw)
        result["events"] = events
        result["errors"] = [redact(e, session.access) for e in errors]
    elif raw.strip():
        try:
            result["errors"] = [redact(json.loads(raw), session.access)]
        except ValueError:
            result["errors"] = [{"undecodable_body_bytes": len(raw)}]
    return result


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    source = parser.add_mutually_exclusive_group(required=True)
    source.add_argument("--gobble-auth", type=Path, help="gobble's auth.json")
    source.add_argument("--sdk-store", type=Path, help="an SDK FileTokenStore directory holding grok.json")
    parser.add_argument("--model", default=DEFAULT_MODEL, help=f"the model (default {DEFAULT_MODEL})")
    parser.add_argument("--base-url", default=DEFAULT_BASE, help="xAI's API base; tests give a loopback one")
    parser.add_argument("--out", type=Path, default=DEFAULT_OUT, help=f"the result file (default {DEFAULT_OUT})")
    parser.add_argument("--timeout", type=float, default=60.0, help="seconds to wait for the reply")
    args = parser.parse_args(argv)
    try:
        session = load_session(args.gobble_auth, args.sdk_store)
        result = probe(session, args.base_url, args.model, args.timeout)
    except ProbeError as e:
        print(f"grokprobe: {e}", file=sys.stderr)
        return 2
    except Exception as e:  # noqa: BLE001 (its text could hold the token: only its type is printed)
        print(f"grokprobe: the probe failed ({type(e).__name__})", file=sys.stderr)
        return 2
    args.out.parent.mkdir(parents=True, exist_ok=True)
    args.out.write_text(json.dumps(result, indent=1, sort_keys=True) + "\n", encoding="utf-8")
    print(f"{args.out}: HTTP {result['status']}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
