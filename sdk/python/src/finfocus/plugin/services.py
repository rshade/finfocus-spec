"""The generated service descriptors drive serving, clients and test doubles."""

from importlib import import_module
from typing import NamedTuple

from google.protobuf.descriptor_pb2 import MethodOptions

from finfocus.v1 import options_pb2

_MODULES = (
    "allocation",
    "cost_event",
    "costsource",
    "license_entitlement",
    "ownership",
    "parse",
    "policy_source",
    "registry",
    "scoring",
    "supplemental",
    "support_lifecycle",
    "unit_metric",
    "scoped_cost",
    "usage",
    "vulnerability",
)
SERVICES = {}
STUBS = {}
for module in _MODULES:
    messages = import_module(f"finfocus.v1.{module}_pb2")
    bindings = import_module(f"finfocus.v1.{module}_pb2_grpc")
    for name, service in messages.DESCRIPTOR.services_by_name.items():
        SERVICES[name] = service
        STUBS[name] = getattr(bindings, name + "Stub")

METHODS = {method.name: method for service in SERVICES.values() for method in service.methods}


class Page(NamedTuple):
    token: str
    """Request field carrying the continuation token; the response carries next_<token>."""
    items: str
    """The one repeated message field of the response that holds a page."""


def _page(method):
    token = next(
        (t for t in ("page_token", "cursor") if t in method.input_type.fields_by_name), None
    )
    if token is None:
        return None
    items = [
        field.name
        for field in method.output_type.fields
        if field.is_repeated
        and field.message_type is not None
        and not field.message_type.GetOptions().map_entry
    ]
    if "next_" + token not in method.output_type.fields_by_name or len(items) != 1:
        raise TypeError(f"{method.full_name} takes {token} but has no unambiguous page")
    return Page(token, items[0])


PAGES = {name: page for name, method in METHODS.items() if (page := _page(method))}


# Both tables come from the method options in the protos: an RPC gated by a capability names it with
# (finfocus.v1.capability), and every RPC that changes state leaves idempotency_level unset.
def _capability(method):
    options = method.GetOptions()
    return (
        options.Extensions[options_pb2.capability]
        if options.HasExtension(options_pb2.capability)
        else None
    )


CAPABILITIES = {name: cap for name, method in METHODS.items() if (cap := _capability(method))}
"""The capability each RPC advertises when a plugin serves it."""
WRITES = frozenset(
    name
    for name, method in METHODS.items()
    if method.GetOptions().idempotency_level != MethodOptions.IDEMPOTENT
)
"""RPCs that change state, so clients never retry them."""
