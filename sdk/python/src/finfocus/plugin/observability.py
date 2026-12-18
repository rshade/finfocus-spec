"""Opt-in Prometheus metrics and structured logging without request bodies."""

import json
import logging
import os
import threading
from contextlib import contextmanager
from time import monotonic

import grpc

from .metadata import trace_id


class _JSON(logging.Formatter):
    def format(self, record):
        return json.dumps(
            {
                "time": self.formatTime(record),
                "level": record.levelname,
                "message": record.getMessage(),
                "trace_id": getattr(record, "trace_id", None),
            }
        )


_installed = []
_installing = threading.Lock()


def configure_logging():
    """Replace the handler an earlier call installed. Handlers added by others are kept."""
    log = logging.getLogger("finfocus")
    level = (
        os.getenv("FINFOCUS_LOG_LEVEL")
        or os.getenv("PULUMICOST_LOG_LEVEL")
        or os.getenv("LOG_LEVEL")
        or "INFO"
    ).upper()
    log.setLevel({"TRACE": "DEBUG", "FATAL": "CRITICAL"}.get(level, level))
    path = os.getenv("FINFOCUS_LOG_FILE") or os.getenv("PULUMICOST_LOG_FILE")
    handler = logging.FileHandler(path, encoding="utf8") if path else logging.StreamHandler()
    if (os.getenv("FINFOCUS_LOG_FORMAT") or os.getenv("PULUMICOST_LOG_FORMAT") or "json") == "json":
        handler.setFormatter(_JSON())
    with _installing:
        for previous in _installed:
            log.removeHandler(previous)
            previous.close()
        _installed[:] = [handler]
        log.addHandler(handler)
    log.propagate = False
    return log


class Metrics:
    def __init__(self):
        from prometheus_client import CollectorRegistry, Counter, Histogram

        self.registry = CollectorRegistry()
        self.calls = Counter(
            "finfocus_plugin_requests", "RPC count", ["method", "code"], registry=self.registry
        )
        self.seconds = Histogram(
            "finfocus_plugin_duration_seconds", "RPC time", ["method"], registry=self.registry
        )

    @contextmanager
    def listen(self, port=0):
        from prometheus_client import start_http_server

        server, thread = start_http_server(port, addr="127.0.0.1", registry=self.registry)
        try:
            yield server.server_port
        finally:
            server.shutdown()
            server.server_close()
            thread.join()


def instrument(fn, method, metrics):
    def call(request, context):
        started = monotonic()
        code = grpc.StatusCode.OK
        try:
            result = fn(request, context)
            code = context.code() or code
            return result
        except Exception:
            code = context.code() or grpc.StatusCode.INTERNAL
            if context.code() is None:
                context.abort(code, "plugin handler failed")
            raise
        finally:
            if metrics is not None:
                metrics.calls.labels(method, code.name).inc()
                metrics.seconds.labels(method).observe(monotonic() - started)
            logging.getLogger("finfocus").debug(
                "RPC %s %s", method, code.name, extra={"trace_id": trace_id(context)}
            )

    return call
