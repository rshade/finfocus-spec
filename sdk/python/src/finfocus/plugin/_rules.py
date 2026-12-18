"""One private rules process per interpreter, with serialized request/response pairs."""

from __future__ import annotations

import atexit
import base64
import json
import os
import subprocess
import threading
from pathlib import Path
from typing import Any

from google.protobuf.message import Message

_BINARY = Path(__file__).with_name("rules.exe" if os.name == "nt" else "rules")
_lock = threading.Lock()
_worker = None


def _stop():
    global _worker
    if _worker is not None:
        with _worker:
            _worker.stdin.close()
        _worker = None


def _child():
    global _worker, _lock
    _worker = None
    _lock = threading.Lock()


if hasattr(os, "register_at_fork"):
    os.register_at_fork(after_in_child=_child)
atexit.register(_stop)


class RuleError(ValueError):
    """A failed Go rule. code and status are the gRPC status it carries, or 0 and b""."""

    def __init__(self, message, code=0, status=b""):
        super().__init__(message)
        self.code = code
        self.status = status


def _encode(value):
    if isinstance(value, bytes):
        return base64.b64encode(value).decode("ascii")
    raise TypeError(type(value).__name__)


def invoke(op: str, message: Message | None = None, **params: Any) -> Any:
    global _worker
    if message is not None:
        params.update(Type=message.DESCRIPTOR.full_name, Data=message.SerializeToString())
    payload = json.dumps(dict(Op=op, **params), default=_encode, allow_nan=False).encode() + b"\n"
    with _lock:
        if _worker is None or _worker.poll() is not None:
            _worker = subprocess.Popen([_BINARY], stdin=subprocess.PIPE, stdout=subprocess.PIPE)
        stdin, stdout = _worker.stdin, _worker.stdout
        assert stdin is not None and stdout is not None
        stdin.write(payload)
        stdin.flush()
        line = stdout.readline()
    if not line:
        raise RuntimeError("FinFocus rule process exited unexpectedly")
    result = json.loads(line)
    if result["Error"]:
        raise RuleError(result["Error"], result["Code"], base64.b64decode(result["Status"] or ""))
    return result["Value"]


def cli(info: Message, args: list[str]) -> int:
    payload = json.dumps({"Op": "cli", "Data": info.SerializeToString()}, default=_encode).encode()
    return subprocess.run([_BINARY, *args], input=payload, check=False).returncode
