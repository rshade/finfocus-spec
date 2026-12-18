"""Unary Connect JSON, REST and binary gRPC-Web on the standard service paths."""

from __future__ import annotations

import json
import struct
from collections.abc import Callable, Iterable, Mapping
from http import HTTPStatus
from http.client import HTTPConnection, HTTPSConnection, IncompleteRead
from itertools import islice
from typing import Any, cast
from urllib.parse import quote, unquote, urlsplit

import grpc
from google.protobuf.json_format import MessageToJson, ParseDict, ParseError
from google.protobuf.message import DecodeError, Message
from google.protobuf.message_factory import GetMessageClass

from .client import Client
from .metadata import PREFIX, TRACE, call_metadata, merged_metadata
from .services import METHODS

_PATHS = {f"/{m.containing_service.full_name}/{m.name}": m for m in METHODS.values()}
_WEB = "application/grpc-web+proto"
_JSON = "application/json"
_LIMIT = 16 * 1024 * 1024
_STATUS = {
    1: 499,
    3: 400,
    4: 504,
    5: 404,
    6: 409,
    7: 403,
    8: 429,
    9: 400,
    10: 409,
    11: 400,
    12: 501,
    13: 500,
    14: 503,
    16: 401,
}


def _frame(payload, kind=0):
    return struct.pack(">BI", kind, len(payload)) + payload


def _frames(data):
    offset = 0
    while offset < len(data):
        if len(data) - offset < 5:
            raise ValueError("truncated frame")
        kind, size = struct.unpack_from(">BI", data, offset)
        offset += 5
        if kind not in (0, 128) or size > len(data) - offset:
            raise ValueError("invalid frame")
        yield kind, data[offset : offset + size]
        offset += size


def _code_name(code):
    return "canceled" if code is grpc.StatusCode.CANCELLED else code.name.lower()


def _status_line(status):
    phrase = "Client Closed Request" if status == 499 else HTTPStatus(status).phrase
    return f"{status} {phrase}"


def _trailer(code=0, message=""):
    return _frame(f"grpc-status: {code}\r\ngrpc-message: {quote(message)}\r\n".encode(), 128)


def _parse_json(data, message):
    """Parse a JSON object into message; protobuf's parser alone accepts an empty array."""
    value = json.loads(data)
    if not isinstance(value, dict):
        raise ParseError("expected a JSON object")
    return ParseDict(value, message)


def _check_status(fields):
    """Raise WebError for a non-OK grpc-status from a trailer frame or trailers-only headers."""
    try:
        status = int(fields.get("grpc-status", "2").strip())
    except ValueError:
        status = 2
    if status:
        code = next((c for c in grpc.StatusCode if c.value[0] == status), grpc.StatusCode.UNKNOWN)
        raise WebError(code, unquote(fields.get("grpc-message", "").strip()))


class WebError(grpc.RpcError):
    def __init__(self, code: grpc.StatusCode, details: str) -> None:
        super().__init__(details)
        self._code = code
        self._details = details

    def code(self) -> grpc.StatusCode:
        return self._code

    def details(self) -> str:
        return self._details


class RESTGateway:
    """WSGI application forwarding only known RPCs to a configured gRPC client."""

    def __init__(self, client: Client, *, forward_call_headers: bool = False) -> None:
        self.client = client
        self.forward = forward_call_headers

    def dispatch(
        self,
        path: str,
        body: bytes,
        *,
        content_type: str = _JSON,
        headers: Iterable[tuple[str, str]] = (),
    ) -> tuple[int, str, bytes]:
        method = _PATHS.get(path.split("?")[0])
        if method is None:
            return 404, _JSON, b'{"code":"not_found"}'
        if content_type not in (_JSON, _WEB, "application/grpc-web", "application/proto"):
            return 415, _JSON, b'{"code":"invalid_argument"}'
        web = content_type.startswith("application/grpc-web")
        try:
            options: dict[str, Any] = {}
            if self.forward:
                credentials = {}
                for key, value in headers:
                    key = key.lower()
                    if key.startswith(PREFIX):
                        name = key[len(PREFIX) :]
                        if name in credentials:
                            raise ValueError("duplicate credential")
                        credentials[name] = value
                    if key == TRACE:
                        options.setdefault("trace_id", value)
                options["credentials"] = credentials
            cls = GetMessageClass(method.input_type)
            if web:
                [(kind, body)] = _frames(body)
                if kind != 0:
                    raise ValueError("expected message")
            req = (
                _parse_json(body or "{}", cls()) if content_type == _JSON else cls.FromString(body)
            )
            result = self.client.call(method.name, req, **options)
            if web:
                return 200, _WEB, _frame(result.SerializeToString()) + _trailer()
            if content_type == "application/proto":
                return 200, content_type, result.SerializeToString()
            return 200, _JSON, MessageToJson(result, indent=None).encode()
        except (ValueError, DecodeError, ParseError):
            code, details = grpc.StatusCode.INVALID_ARGUMENT, "invalid request"
        except grpc.RpcError as error:
            code, details = error.code(), error.details() or ""
        number = code.value[0]
        if web:
            return 200, _WEB, _trailer(number, details)
        return (
            _STATUS.get(number, 500),
            _JSON,
            json.dumps({"code": _code_name(code), "message": details}).encode(),
        )

    def __call__(self, env: Mapping[str, Any], start_response: Callable[..., Any]) -> list[bytes]:
        if env["REQUEST_METHOD"] != "POST":
            body, status = None, 405
        else:
            body, status = _read_body(env)
        if body is None:
            ctype, payload = _JSON, b"{}"
        else:
            headers = (
                (key[5:].replace("_", "-"), value)
                for key, value in env.items()
                if key.startswith("HTTP_")
            )
            status, ctype, payload = self.dispatch(
                env["PATH_INFO"],
                body,
                content_type=env.get("CONTENT_TYPE", _JSON).split(";")[0],
                headers=headers,
            )
        start_response(
            _status_line(status),
            [("Content-Type", ctype), ("Content-Length", str(len(payload)))],
        )
        return [payload]


def _read_body(env):
    """Return the request body and None, or None and the HTTP status rejecting the request."""
    stream = env["wsgi.input"]
    if env.get("CONTENT_LENGTH"):
        try:
            length = int(env["CONTENT_LENGTH"])
        except ValueError:
            length = -1
        if not 0 <= length <= _LIMIT:
            return None, 413
        return stream.read(length), None
    if not env.get("wsgi.input_terminated"):
        return None, 411
    chunks, size = [], 0
    while size <= _LIMIT:
        chunk = stream.read(_LIMIT + 1 - size)
        if not chunk:
            break
        chunks.append(chunk)
        size += len(chunk)
    if size > _LIMIT:
        return None, 413
    return b"".join(chunks), None


class WebClient(Client):
    """Blocking Connect JSON or binary gRPC-Web client with the same typed methods."""

    def __init__(
        self,
        url: str,
        *,
        protocol: str = "connect",
        timeout: float = 30,
        credentials: Mapping[str, str] | None = None,
        trace_id: str | None = None,
    ) -> None:
        self.url = urlsplit(url)
        if (
            self.url.scheme not in ("http", "https")
            or not self.url.hostname
            or self.url.username is not None
        ):
            raise ValueError("expected HTTP(S) base URL")
        if protocol not in ("connect", "grpc-web"):
            raise ValueError("expected connect or grpc-web")
        self.web = protocol == "grpc-web"
        self.timeout = timeout
        self._metadata = call_metadata(credentials, trace_id)
        self._own = False

    def call(
        self,
        method: str,
        request: Message | None = None,
        *,
        timeout: float | None = None,
        credentials: Mapping[str, str] | None = None,
        trace_id: str | None = None,
    ) -> Any:
        desc = METHODS[method]
        cls = GetMessageClass(desc.input_type)
        if request is None:
            request = cls()
        if not isinstance(request, cls):
            raise TypeError(f"{method} expects {cls.__name__}")
        headers = dict(merged_metadata(self._metadata, credentials, trace_id))
        if any(value.strip() != value for value in headers.values()):
            raise ValueError("HTTP would trim a credential")
        if any(key.startswith(PREFIX) and "_" in key for key in headers):
            raise ValueError("HTTP gateways turn underscores in credential names into hyphens")
        if self.web:
            headers.update({"Content-Type": _WEB, "X-Grpc-Web": "1"})
            body = _frame(request.SerializeToString())
        else:
            headers.update({"Content-Type": _JSON, "Connect-Protocol-Version": "1"})
            body = MessageToJson(request, indent=None).encode()
        path = self.url.path.rstrip("/") + f"/{desc.containing_service.full_name}/{method}"
        factory = HTTPSConnection if self.url.scheme == "https" else HTTPConnection
        conn = factory(
            cast(str, self.url.hostname),
            self.url.port,
            timeout=self.timeout if timeout is None else timeout,
        )
        try:
            conn.request("POST", path, body, headers)
            reply = conn.getresponse()
            try:
                data = reply.read(_LIMIT + 1)
            except IncompleteRead as error:
                raise WebError(grpc.StatusCode.INTERNAL, "incomplete response") from error
            if len(data) > _LIMIT:
                raise WebError(grpc.StatusCode.RESOURCE_EXHAUSTED, "response too large")
            if reply.length:
                raise WebError(grpc.StatusCode.INTERNAL, "incomplete response")
            if reply.status != 200:
                raise _http_error(reply, data)
            try:
                return _unary_result(reply, data, GetMessageClass(desc.output_type), self.web)
            except (DecodeError, ParseError, ValueError) as error:
                raise WebError(grpc.StatusCode.INTERNAL, "malformed response") from error
        finally:
            conn.close()


def _http_error(reply, data):
    try:
        failure = json.loads(data)
    except ValueError:
        failure = None
    if not isinstance(failure, dict):
        failure = {}
    name, message = failure.get("code"), failure.get("message")
    if name == "canceled":
        name = "cancelled"
    code = grpc.StatusCode.__members__.get(
        name.upper() if isinstance(name, str) else "", grpc.StatusCode.UNKNOWN
    )
    if code is grpc.StatusCode.OK:
        code = grpc.StatusCode.UNKNOWN
    return WebError(code, message if isinstance(message, str) else reply.reason)


def _unary_result(reply, data, result, web):
    if not web:
        return _parse_json(data, result())
    if not data and reply.getheader("grpc-status") is not None:
        _check_status({key.lower(): value for key, value in reply.getheaders()})
        raise WebError(grpc.StatusCode.INTERNAL, "invalid unary response")
    frames = list(islice(_frames(data), 3))
    if len(frames) > 2:
        raise WebError(grpc.StatusCode.INTERNAL, "invalid unary response")
    if not frames or frames[-1][0] != 128:
        raise WebError(grpc.StatusCode.UNKNOWN, "missing trailers")
    _check_status(
        {
            key.strip().lower(): value
            for key, value in (
                line.split(":", 1) for line in frames.pop()[1].decode().splitlines() if ":" in line
            )
        }
    )
    if len(frames) != 1 or frames[0][0] != 0:
        raise WebError(grpc.StatusCode.INTERNAL, "invalid unary response")
    return result.FromString(frames[0][1])
