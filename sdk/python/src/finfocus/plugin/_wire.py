"""Request decoding that keeps evidence the stock protobuf decoder discards."""

from __future__ import annotations

from collections.abc import Callable

from google.protobuf.descriptor import Descriptor
from google.protobuf.message import Message
from google.protobuf.message_factory import GetMessageClass

_CONFLICT_CHECKED = {"finfocus.v1.ParseRequest": "input"}


def _varint(data, pos):
    result = shift = 0
    while pos < len(data) and shift < 64:
        byte = data[pos]
        pos += 1
        result |= (byte & 0x7F) << shift
        if not byte & 0x80:
            return result, pos
        shift += 7
    return None, pos


def _top_level_fields(data):
    """Yield top-level length-delimited field numbers; stop at anything malformed."""
    pos = 0
    while pos < len(data):
        tag, pos = _varint(data, pos)
        if tag is None:
            return
        number, kind = tag >> 3, tag & 7
        if kind == 0:
            value, pos = _varint(data, pos)
            if value is None:
                return
        elif kind in (1, 5):
            pos += 8 if kind == 1 else 4
        elif kind == 2:
            size, pos = _varint(data, pos)
            if size is None:
                return
            pos += size
            if pos <= len(data):
                yield number
        else:
            return


def deserializer(message_type: Descriptor) -> Callable[[bytes], Message]:
    """FromString, except that a request carrying two members of a guarded oneof loses both.

    Binary oneof decoding keeps only the last member. Like Go's parse codec, clearing the
    oneof lets validation reject the request as having no input.
    """
    cls = GetMessageClass(message_type)
    oneof_name = _CONFLICT_CHECKED.get(message_type.full_name)
    if oneof_name is None:
        return cls.FromString
    members = frozenset(field.number for field in message_type.oneofs_by_name[oneof_name].fields)

    def decode(data: bytes) -> Message:
        message = cls.FromString(data)
        if len(members.intersection(_top_level_fields(data))) > 1:
            message.ClearField(oneof_name)
        return message

    return decode
