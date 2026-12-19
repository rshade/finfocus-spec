"""The package ships py.typed, so every public callable needs a complete signature."""

import dataclasses
import importlib
import inspect

MODULES = (
    "finfocus.plugin",
    "finfocus.plugin.builders",
    "finfocus.plugin.cli",
    "finfocus.plugin.client",
    "finfocus.plugin.domain",
    "finfocus.plugin.fallback",
    "finfocus.plugin.metadata",
    "finfocus.plugin.observability",
    "finfocus.plugin.server",
    "finfocus.plugin.services",
    "finfocus.plugin.testing",
    "finfocus.plugin.validation",
    "finfocus.plugin.web",
    "finfocus.ratecard",
)


def _public(name):
    return not name.startswith("_") or (name.startswith("__") and name.endswith("__"))


def _own(obj):
    return getattr(obj, "__module__", "").startswith(("finfocus.plugin", "finfocus.ratecard"))


def _generated(owner, member):
    """Type checkers know the methods that dataclass writes, which carry no annotations."""
    return dataclasses.is_dataclass(owner) and (
        inspect.unwrap(member).__code__.co_filename == "<string>"
    )


def _callables():
    for module_name in MODULES:
        module = importlib.import_module(module_name)
        for name, obj in vars(module).items():
            if name.startswith("_") or not _own(obj):
                continue
            if inspect.isfunction(obj):
                yield f"{obj.__module__}.{obj.__qualname__}", obj
            elif inspect.isclass(obj):
                for owner in obj.__mro__:
                    if not _own(owner):
                        continue
                    for attr, member in vars(owner).items():
                        member = getattr(member, "__func__", member)
                        if (
                            _public(attr)
                            and inspect.isfunction(member)
                            and _own(member)
                            and not _generated(owner, member)
                        ):
                            yield f"{member.__module__}.{member.__qualname__}", member


def _missing(fn):
    signature = inspect.signature(fn)
    gaps = [
        p.name
        for i, p in enumerate(signature.parameters.values())
        if p.annotation is inspect.Parameter.empty and not (i == 0 and p.name in ("self", "cls"))
    ]
    if signature.return_annotation is inspect.Signature.empty:
        gaps.append("return")
    return gaps


def test_public_api_is_fully_annotated():
    gaps = {name: missing for name, fn in _callables() if (missing := _missing(fn))}
    assert not gaps, "\n".join(
        f"{name}: {', '.join(missing)}" for name, missing in sorted(gaps.items())
    )


def test_walk_reaches_inherited_and_wrapped_callables():
    names = {name for name, _ in _callables()}
    assert {
        "finfocus.plugin.cli.run",
        "finfocus.plugin.client._Client.call",
        "finfocus.plugin.client.AsyncClient.iterate",
        "finfocus.plugin.server.running",
        "finfocus.plugin.testing.MockPlugin.fail",
        "finfocus.plugin.observability.Metrics.listen",
        "finfocus.ratecard.Card.lookup",
        "finfocus.ratecard.parse",
    } <= names
