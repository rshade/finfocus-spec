"""The generated service descriptors drive serving, clients and test doubles."""

from importlib import import_module

_MODULES = (
    "allocation",
    "cost_event",
    "costsource",
    "license_entitlement",
    "parse",
    "policy_source",
    "registry",
    "scoring",
    "supplemental",
    "support_lifecycle",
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
