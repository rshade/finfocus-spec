from finfocus.v1 import costsource_pb2 as _costsource_pb2
from finfocus.v1 import options_pb2 as _options_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class GetSupportLifecyclesRequest(_message.Message):
    __slots__ = ("items",)
    ITEMS_FIELD_NUMBER: _ClassVar[int]
    items: _containers.RepeatedCompositeFieldContainer[_costsource_pb2.ProductLookup]
    def __init__(self, items: _Optional[_Iterable[_Union[_costsource_pb2.ProductLookup, _Mapping]]] = ...) -> None: ...

class SupportLifecycleResult(_message.Message):
    __slots__ = ("lifecycle", "error")
    LIFECYCLE_FIELD_NUMBER: _ClassVar[int]
    ERROR_FIELD_NUMBER: _ClassVar[int]
    lifecycle: _costsource_pb2.SupportLifecycle
    error: _costsource_pb2.ResourceError
    def __init__(self, lifecycle: _Optional[_Union[_costsource_pb2.SupportLifecycle, _Mapping]] = ..., error: _Optional[_Union[_costsource_pb2.ResourceError, _Mapping]] = ...) -> None: ...

class GetSupportLifecyclesResponse(_message.Message):
    __slots__ = ("results",)
    RESULTS_FIELD_NUMBER: _ClassVar[int]
    results: _containers.RepeatedCompositeFieldContainer[SupportLifecycleResult]
    def __init__(self, results: _Optional[_Iterable[_Union[SupportLifecycleResult, _Mapping]]] = ...) -> None: ...
