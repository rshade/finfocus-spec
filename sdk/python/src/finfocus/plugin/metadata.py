"""Call metadata. Values are never included in error messages or log records."""

import logging
import re
import secrets
from types import MappingProxyType

TRACE = "x-finfocus-trace-id"
PREFIX = "x-finfocus-credential-"


def new_trace_id() -> str:
    return secrets.token_hex(16)


def _trace(value):
    if not re.fullmatch("[0-9a-fA-F]{32}", value) or not int(value, 16):
        raise ValueError("invalid trace ID")
    return value


def call_metadata(credentials=None, trace_id=None):
    result = {}
    total = 0
    for name, value in (credentials or {}).items():
        if not re.fullmatch("[a-zA-Z][A-Za-z0-9_-]{0,63}", name):
            raise ValueError("invalid credential name")
        if name.lower().endswith("-bin"):
            raise ValueError("credential names ending in -bin are reserved for binary metadata")
        key = PREFIX + name.lower()
        if key in result or not re.fullmatch("[ -~]{1,4096}", value):
            raise ValueError("invalid or duplicate credential")
        total += len(value)
        if total > 16384 or len(result) >= 16:
            raise ValueError("credential limits exceeded")
        result[key] = value
    if trace_id is not None:
        result[TRACE] = _trace(trace_id)
    return tuple(result.items())


def credentials(context):
    values = {}
    for key, value in context.invocation_metadata():
        if key.startswith(PREFIX):
            name = key[len(PREFIX) :]
            if name in values:
                raise ValueError("duplicate credential")
            values[name] = value
    call_metadata(values)
    return MappingProxyType(values)


def trace_id(context):
    for key, value in context.invocation_metadata():
        if key == TRACE:
            try:
                return _trace(value)
            except ValueError:
                break
    return None


def logger(context, name="finfocus"):
    return logging.LoggerAdapter(logging.getLogger(name), {"trace_id": trace_id(context)})


def merged_metadata(defaults, credentials, trace_id):
    combined = dict(defaults)
    combined.update(call_metadata(credentials, trace_id))
    entries = {k[len(PREFIX) :]: v for k, v in combined.items() if k.startswith(PREFIX)}
    return call_metadata(entries, combined.get(TRACE))
