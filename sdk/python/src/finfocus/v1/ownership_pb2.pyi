from finfocus.v1 import costsource_pb2 as _costsource_pb2
from finfocus.v1 import options_pb2 as _options_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class ResolveOwnershipRequest(_message.Message):
    __slots__ = ("resources",)
    RESOURCES_FIELD_NUMBER: _ClassVar[int]
    resources: _containers.RepeatedCompositeFieldContainer[_costsource_pb2.ResourceDescriptor]
    def __init__(self, resources: _Optional[_Iterable[_Union[_costsource_pb2.ResourceDescriptor, _Mapping]]] = ...) -> None: ...

class OwnershipRecord(_message.Message):
    __slots__ = ("lineage", "virtual_tags", "source")
    class VirtualTagsEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    LINEAGE_FIELD_NUMBER: _ClassVar[int]
    VIRTUAL_TAGS_FIELD_NUMBER: _ClassVar[int]
    SOURCE_FIELD_NUMBER: _ClassVar[int]
    lineage: _costsource_pb2.LineageNode
    virtual_tags: _containers.ScalarMap[str, str]
    source: str
    def __init__(self, lineage: _Optional[_Union[_costsource_pb2.LineageNode, _Mapping]] = ..., virtual_tags: _Optional[_Mapping[str, str]] = ..., source: _Optional[str] = ...) -> None: ...

class OwnershipResult(_message.Message):
    __slots__ = ("record", "error")
    RECORD_FIELD_NUMBER: _ClassVar[int]
    ERROR_FIELD_NUMBER: _ClassVar[int]
    record: OwnershipRecord
    error: _costsource_pb2.ResourceError
    def __init__(self, record: _Optional[_Union[OwnershipRecord, _Mapping]] = ..., error: _Optional[_Union[_costsource_pb2.ResourceError, _Mapping]] = ...) -> None: ...

class ResolveOwnershipResponse(_message.Message):
    __slots__ = ("results",)
    RESULTS_FIELD_NUMBER: _ClassVar[int]
    results: _containers.RepeatedCompositeFieldContainer[OwnershipResult]
    def __init__(self, results: _Optional[_Iterable[_Union[OwnershipResult, _Mapping]]] = ...) -> None: ...
