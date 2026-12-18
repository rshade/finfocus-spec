"""Unary Connect JSON, REST and binary gRPC-Web on the standard service paths."""

import json
import struct
from http import HTTPStatus
from http.client import HTTPConnection, HTTPSConnection, IncompleteRead
from urllib.parse import quote, unquote, urlsplit

import grpc
from google.protobuf.json_format import MessageToJson, ParseDict, ParseError
from google.protobuf.message import DecodeError
from google.protobuf.message_factory import GetMessageClass

from .client import Client
from .metadata import PREFIX, TRACE, call_metadata, merged_metadata
from .services import METHODS

_PATHS = {f"/{m.containing_service.full_name}/{m.name}": m for m in METHODS.values()}
_WEB = "application/grpc-web+proto"
_JSON = "application/json"
_LIMIT = 16 * 1024 * 1024
_STATUS = {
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
    while data:
        if len(data) < 5:
            raise ValueError("truncated frame")
        kind, size = struct.unpack_from(">BI", data)
        if kind not in (0, 128) or size > len(data) - 5:
            raise ValueError("invalid frame")
        yield kind, data[5 : 5 + size]
        data = data[5 + size :]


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
    def __init__(self, code, details):
        super().__init__(details)
        self._code = code
        self._details = details

    def code(self):
        return self._code

    def details(self):
        return self._details


class RESTGateway:
    """WSGI application forwarding only known RPCs to a configured gRPC client."""

    def __init__(self, client: Client, *, forward_call_headers=False):
        self.client = client
        self.forward = forward_call_headers

    def dispatch(self, path, body, *, content_type=_JSON, headers=()):
        method = _PATHS.get(path.split("?")[0])
        if method is None:
            return 404, _JSON, b'{"code":"not_found"}'
        if content_type not in (_JSON, _WEB, "application/grpc-web", "application/proto"):
            return 415, _JSON, b'{"code":"invalid_argument"}'
        web = content_type.startswith("application/grpc-web")
        try:
            options = {}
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
            json.dumps({"code": code.name.lower(), "message": details}).encode(),
        )

    def __call__(self, env, start_response):
        try:
            length = int(env.get("CONTENT_LENGTH") or 0)
        except ValueError:
            length = -1
        if env["REQUEST_METHOD"] != "POST":
            status, ctype, payload = 405, _JSON, b"{}"
        elif not 0 <= length <= _LIMIT:
            status, ctype, payload = 413, _JSON, b"{}"
        else:
            headers = (
                (key[5:].replace("_", "-"), value)
                for key, value in env.items()
                if key.startswith("HTTP_")
            )
            status, ctype, payload = self.dispatch(
                env["PATH_INFO"],
                env["wsgi.input"].read(length),
                content_type=env.get("CONTENT_TYPE", _JSON).split(";")[0],
                headers=headers,
            )
        start_response(
            f"{status} {HTTPStatus(status).phrase}",
            [("Content-Type", ctype), ("Content-Length", str(len(payload)))],
        )
        return [payload]


class WebClient(Client):
    """Blocking Connect JSON or binary gRPC-Web client with the same typed methods."""

    def __init__(self, url, *, protocol="connect", timeout=30, credentials=None, trace_id=None):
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

    def call(self, method, request=None, *, timeout=None, credentials=None, trace_id=None):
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
            self.url.hostname, self.url.port, timeout=self.timeout if timeout is None else timeout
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
    frames = list(_frames(data))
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
