import datetime

from finfocus.v1 import costsource_pb2 as _costsource_pb2
from google.protobuf import struct_pb2 as _struct_pb2
from google.protobuf import timestamp_pb2 as _timestamp_pb2
from finfocus.v1 import options_pb2 as _options_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf.internal import enum_type_wrapper as _enum_type_wrapper
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class ParseAction(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    PARSE_ACTION_UNSPECIFIED: _ClassVar[ParseAction]
    PARSE_ACTION_CREATE: _ClassVar[ParseAction]
    PARSE_ACTION_UPDATE: _ClassVar[ParseAction]
    PARSE_ACTION_DELETE: _ClassVar[ParseAction]
    PARSE_ACTION_REPLACE: _ClassVar[ParseAction]
    PARSE_ACTION_NO_CHANGE: _ClassVar[ParseAction]

class ParseWarningSeverity(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    PARSE_WARNING_SEVERITY_UNSPECIFIED: _ClassVar[ParseWarningSeverity]
    PARSE_WARNING_SEVERITY_INFO: _ClassVar[ParseWarningSeverity]
    PARSE_WARNING_SEVERITY_WARNING: _ClassVar[ParseWarningSeverity]
PARSE_ACTION_UNSPECIFIED: ParseAction
PARSE_ACTION_CREATE: ParseAction
PARSE_ACTION_UPDATE: ParseAction
PARSE_ACTION_DELETE: ParseAction
PARSE_ACTION_REPLACE: ParseAction
PARSE_ACTION_NO_CHANGE: ParseAction
PARSE_WARNING_SEVERITY_UNSPECIFIED: ParseWarningSeverity
PARSE_WARNING_SEVERITY_INFO: ParseWarningSeverity
PARSE_WARNING_SEVERITY_WARNING: ParseWarningSeverity

class ParseRequest(_message.Message):
    __slots__ = ("format", "files", "root_path", "options")
    FORMAT_FIELD_NUMBER: _ClassVar[int]
    FILES_FIELD_NUMBER: _ClassVar[int]
    ROOT_PATH_FIELD_NUMBER: _ClassVar[int]
    OPTIONS_FIELD_NUMBER: _ClassVar[int]
    format: str
    files: ParseFileSet
    root_path: str
    options: _struct_pb2.Struct
    def __init__(self, format: _Optional[str] = ..., files: _Optional[_Union[ParseFileSet, _Mapping]] = ..., root_path: _Optional[str] = ..., options: _Optional[_Union[_struct_pb2.Struct, _Mapping]] = ...) -> None: ...

class ParseFileSet(_message.Message):
    __slots__ = ("files",)
    FILES_FIELD_NUMBER: _ClassVar[int]
    files: _containers.RepeatedCompositeFieldContainer[ParseFile]
    def __init__(self, files: _Optional[_Iterable[_Union[ParseFile, _Mapping]]] = ...) -> None: ...

class ParseFile(_message.Message):
    __slots__ = ("path", "content")
    PATH_FIELD_NUMBER: _ClassVar[int]
    CONTENT_FIELD_NUMBER: _ClassVar[int]
    path: str
    content: bytes
    def __init__(self, path: _Optional[str] = ..., content: _Optional[bytes] = ...) -> None: ...

class ParseResponse(_message.Message):
    __slots__ = ("resources", "warnings", "expires_at")
    RESOURCES_FIELD_NUMBER: _ClassVar[int]
    WARNINGS_FIELD_NUMBER: _ClassVar[int]
    EXPIRES_AT_FIELD_NUMBER: _ClassVar[int]
    resources: _containers.RepeatedCompositeFieldContainer[ParsedResource]
    warnings: _containers.RepeatedCompositeFieldContainer[ParseWarning]
    expires_at: _timestamp_pb2.Timestamp
    def __init__(self, resources: _Optional[_Iterable[_Union[ParsedResource, _Mapping]]] = ..., warnings: _Optional[_Iterable[_Union[ParseWarning, _Mapping]]] = ..., expires_at: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ...) -> None: ...

class ParsedResource(_message.Message):
    __slots__ = ("resource", "source_id", "unknown_properties", "action")
    RESOURCE_FIELD_NUMBER: _ClassVar[int]
    SOURCE_ID_FIELD_NUMBER: _ClassVar[int]
    UNKNOWN_PROPERTIES_FIELD_NUMBER: _ClassVar[int]
    ACTION_FIELD_NUMBER: _ClassVar[int]
    resource: _costsource_pb2.ResourceDescriptor
    source_id: str
    unknown_properties: _containers.RepeatedScalarFieldContainer[str]
    action: ParseAction
    def __init__(self, resource: _Optional[_Union[_costsource_pb2.ResourceDescriptor, _Mapping]] = ..., source_id: _Optional[str] = ..., unknown_properties: _Optional[_Iterable[str]] = ..., action: _Optional[_Union[ParseAction, str]] = ...) -> None: ...

class ParseWarning(_message.Message):
    __slots__ = ("severity", "code", "message", "source_id")
    SEVERITY_FIELD_NUMBER: _ClassVar[int]
    CODE_FIELD_NUMBER: _ClassVar[int]
    MESSAGE_FIELD_NUMBER: _ClassVar[int]
    SOURCE_ID_FIELD_NUMBER: _ClassVar[int]
    severity: ParseWarningSeverity
    code: str
    message: str
    source_id: str
    def __init__(self, severity: _Optional[_Union[ParseWarningSeverity, str]] = ..., code: _Optional[str] = ..., message: _Optional[str] = ..., source_id: _Optional[str] = ...) -> None: ...
