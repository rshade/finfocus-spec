"""Read a rate card, a price list that a user writes, and look up one exact rate in it.

``parse`` checks the card strictly: a mistake it can detect stops the load with the field and
line to fix. ``Card.lookup`` matches exactly and returns one rate or raises an error. It never
falls back to another line and never reports a missing rate as zero.

This module does no price arithmetic. The plugin multiplies quantities and converts units,
including hours to months. See docs/rate-card.md for the format and for what a plugin must do.
"""

from __future__ import annotations

import json
import re
from collections.abc import Collection, Iterable, Sequence
from dataclasses import dataclass, field
from datetime import date, datetime, timezone
from decimal import Decimal
from itertools import pairwise

import yaml

from ._currencies import CURRENCIES

__all__ = [
    "KIND",
    "MAX_CARD_BYTES",
    "STANDARD_UNITS",
    "UNIT_GB_MONTH",
    "UNIT_GIB",
    "UNIT_GIB_HOUR",
    "UNIT_GIB_MONTH",
    "UNIT_GPU_HOUR",
    "UNIT_INSTANCE_HOUR",
    "UNIT_IP_HOUR",
    "UNIT_IP_MONTH",
    "UNIT_THOUSAND_REQUESTS",
    "UNIT_VCPU_HOUR",
    "VERSION",
    "Card",
    "CardError",
    "Line",
    "NoRateError",
    "RateLookupError",
    "RegionRequiredError",
    "parse",
]

VERSION = 1
KIND = "catalog"
MAX_CARD_BYTES = 1 << 20

# GB is 10^9 bytes and GiB is 2^30 bytes.
UNIT_INSTANCE_HOUR = "instance-hour"
UNIT_GPU_HOUR = "gpu-hour"
UNIT_VCPU_HOUR = "vcpu-hour"
UNIT_GIB_HOUR = "gib-hour"
UNIT_GIB_MONTH = "gib-month"
UNIT_GB_MONTH = "gb-month"
UNIT_GIB = "gib"
UNIT_IP_HOUR = "ip-hour"
UNIT_IP_MONTH = "ip-month"
UNIT_THOUSAND_REQUESTS = "thousand-requests"
STANDARD_UNITS = (
    UNIT_INSTANCE_HOUR,
    UNIT_GPU_HOUR,
    UNIT_VCPU_HOUR,
    UNIT_GIB_HOUR,
    UNIT_GIB_MONTH,
    UNIT_GB_MONTH,
    UNIT_GIB,
    UNIT_IP_HOUR,
    UNIT_IP_MONTH,
    UNIT_THOUSAND_REQUESTS,
)

# libyaml is about ten times faster. PyYAML has it on every platform with a wheel.
_LOADER = getattr(yaml, "CSafeLoader", yaml.SafeLoader)

_HEADER = ("version", "kind", "name", "currency", "review_due", "rates")
_REQUIRED = ("sku", "plan", "unit", "rate")
_OPTIONAL = ("region", "effective_from", "effective_until")
_RATE = re.compile(r"(0|[1-9][0-9]{0,11})(\.[0-9]{1,18})?")
_DATE = re.compile(r"[0-9]{4}-[0-9]{2}-[0-9]{2}")
_CONTROL = re.compile("[\x00-\x1f\x7f-\x9f]")
_SURROGATE = re.compile("[\ud800-\udfff]")
# Most editors don't show these. YAML libraries read the first three as line breaks, which can
# change quoted text and shift every later line number, and disagree on the byte order mark.
_HIDDEN = re.compile("[\x85\u2028\u2029\ufeff]")
_LINE_END = re.compile("\r\n|\r|\n")
# Some YAML library reads each of these as a boolean or null.
_NEEDS_QUOTES = frozenset(("y", "n", "yes", "no", "on", "off", "true", "false", "null"))
_MAX_SHOWN = 60
# A valid card nests three levels. PyYAML's Python scanner slows down sharply on very deep nesting,
# and libyaml has a limit of its own near this one.
_MAX_DEPTH = 1000


class CardError(ValueError):
    """A mistake in a card.

    ``path`` names the field, such as ``rates[2].unit``, and is empty when the mistake is not in
    one field. ``lines`` holds the line to fix, or both lines when two conflict. It is empty when
    the line is unknown.
    """

    def __init__(self, path: str, lines: Sequence[int], reason: str) -> None:
        super().__init__(path, tuple(lines), reason)
        self.path = path
        self.lines = tuple(lines)
        self.reason = reason

    def __str__(self) -> str:
        text = "rate card"
        if self.path:
            plain = len(self.path) <= _MAX_SHOWN and self.path.isprintable()
            text += ": " + (self.path if plain else _shown(self.path))
        if self.lines:
            label = "lines" if len(self.lines) > 1 else "line"
            text += f" ({label} {' and '.join(map(str, self.lines))})"
        return f"{text}: {self.reason}"


class RateLookupError(LookupError):
    """A lookup that the card cannot answer. The plugin must report no price."""

    _cause = "no answer"

    def __init__(self, sku: str, plan: str, unit: str, region: str | None, on: date) -> None:
        super().__init__(sku, plan, unit, region, on)
        self.sku = sku
        self.plan = plan
        self.unit = unit
        self.region = region
        self.on = on

    def __str__(self) -> str:
        return (
            f"rate card: {self._cause} for SKU {_quote(self.sku)}, plan {_quote(self.plan)}, "
            f"unit {_quote(self.unit)}, region {_quote(self.region or '')} on {self.on}"
        )


class NoRateError(RateLookupError):
    """No line in the card covers the lookup."""

    _cause = "no rate"


class RegionRequiredError(RateLookupError):
    """The rates depend on the region, and the lookup gives none."""

    _cause = "region required"


@dataclass(frozen=True)
class Line:
    """One rate line of a card.

    ``rate`` holds every digit in the card. ``effective_from`` is the first day it applies, and
    ``effective_until`` is the first day it no longer applies. ``number`` is where the line starts.
    """

    sku: str
    plan: str
    unit: str
    rate: Decimal
    region: str | None
    effective_from: date | None
    effective_until: date | None
    number: int


class Card:
    """A rate card that passed every check in ``parse``. It cannot change. Use ``parse`` to make one."""

    __slots__ = ("_currency", "_index", "_lines", "_name", "_review_due")

    def __init__(self, name: str, currency: str, review_due: date, lines: Iterable[Line]) -> None:
        self._name = name
        self._currency = currency
        self._review_due = review_due
        self._lines = tuple(lines)
        self._index = _index(self._lines)

    @property
    def name(self) -> str:
        """The card's name, for explanations shown to the user."""
        return self._name

    @property
    def currency(self) -> str:
        """The ISO 4217 code that applies to every rate."""
        return self._currency

    @property
    def review_due(self) -> date:
        """The day the rates should be reviewed by."""
        return self._review_due

    @property
    def lines(self) -> tuple[Line, ...]:
        """The rate lines in card order."""
        return self._lines

    def is_stale(self, on: date) -> bool:
        """Report whether the card is past its review date. Its rates still apply.

        ``on`` is a date, or a datetime with a time zone, which is converted to its UTC day.
        """
        return _utc_day(on) > self._review_due

    def lookup(
        self, *, sku: str, plan: str, unit: str, on: date, region: str | None = None
    ) -> Line:
        """Return the one line that covers a SKU, plan, unit and region on a day.

        Leave ``region`` out when the plugin does not know it. ``on`` is a date, or a datetime with
        a time zone, which is converted to its UTC day. Check that a protobuf timestamp is set
        before you convert it: an unset one becomes 1970-01-01, which an open-ended line covers.

        Raises NoRateError or RegionRequiredError when the card has no answer, and ValueError when
        the lookup has no SKU, plan or unit.
        """
        region = region or ""
        for label, value in (("sku", sku), ("plan", plan), ("unit", unit), ("region", region)):
            if not isinstance(value, str):
                raise TypeError(f"{label} must be text, not {type(value).__name__}")
            if not value and label != "region":
                raise ValueError(f"a rate lookup needs a {label}")
        day = _utc_day(on)
        group = self._index.get((sku, plan, unit), ())
        regional = bool(group) and group[0].region is not None
        if regional and not region:
            raise RegionRequiredError(sku, plan, unit, region, day)
        for line in group:
            if (not regional or line.region == region) and _in_force(line, day):
                return line
        raise NoRateError(sku, plan, unit, region, day)


def parse(
    card: str | bytes,
    *,
    units: Collection[str],
    plans: Collection[str] = (),
    skus: Collection[str] = (),
    regions: Collection[str] = (),
) -> Card:
    """Read a card and check it against the format and the names the plugin knows.

    ``units`` is required. An empty ``plans``, ``skus`` or ``regions`` allows any value, for
    plugins whose users invent those names. Raises CardError for the first mistake in the card.
    """
    known = {"units": units, "plans": plans, "skus": skus, "regions": regions}
    for label, names in known.items():
        if isinstance(names, (str, bytes)):
            raise TypeError(f"{label} must be a collection of names, not one string")
    if not units:
        raise ValueError("a plugin must list the units it supports")

    root = _compose(card)
    if root.kind != "mapping":
        raise CardError("", [root.line], "the card is not a mapping of fields")
    _check_header(root)
    fields = _fields(root, "", _HEADER, ())
    return Card(
        fields["name"].text(),
        fields["currency"].currency(),
        fields["review_due"].date(),
        _lines(fields["rates"], known),
    )


@dataclass
class _Node:
    """A YAML value as written. A mapping's items are its keys and values in turn."""

    kind: str
    line: int
    value: str = ""
    style: str | None = None
    items: list[_Node] = field(default_factory=list)


@dataclass(frozen=True)
class _Field:
    """A key of a mapping and its value. ``line`` is the key's line, which errors report."""

    path: str
    line: int
    node: _Node

    def error(self, reason: str) -> CardError:
        return CardError(self.path, [self.line], reason)

    def scalar(self, expected: str) -> tuple[str, bool]:
        """Return the value's text and whether it is quoted."""
        if self.node.kind != "scalar":
            raise self.error(f"expected {expected}, got a list or mapping")
        if self.node.style in ("|", ">"):
            raise self.error(f"expected {expected} on one line, got a YAML block (| or >)")
        return self.node.value, self.node.style in ("'", '"')

    def rate(self) -> Decimal:
        expected = "an unquoted decimal such as 0.04"
        text, quoted = self.scalar(expected)
        if quoted or not _RATE.fullmatch(text):
            raise self.error(
                f"expected {expected}, with at most 12 digits before the point and 18 after it, "
                f"got {_shown(text, quoted)}"
            )
        return Decimal(text)

    def date(self) -> date:
        expected = "a date such as 2027-06-30"
        text, quoted = self.scalar(expected)
        try:
            if _DATE.fullmatch(text):
                return date(*map(int, text.split("-")))
        except ValueError:
            pass
        raise self.error(f"expected {expected}, got {_shown(text, quoted)}")

    def text(self) -> str:
        text, quoted = self.scalar("text")
        if not text:
            raise self.error("expected text, got nothing")
        if text.strip() != text:
            raise self.error(f"text cannot start or end with a space: {_shown(text, True)}")
        if _CONTROL.search(text):
            raise self.error(f"text cannot contain control characters: {_shown(text, True)}")
        if _SURROGATE.search(text):
            raise self.error("write the character itself, not a \\ud escape")
        if not quoted and _needs_quotes(text):
            raise self.error(f"put quotes around {_shown(text)} to use it as text")
        return text

    def currency(self) -> str:
        code = self.text()
        if code not in CURRENCIES:
            raise self.error(f"expected an ISO 4217 code such as USD, got {_shown(code)}")
        return code

    def name(self, names: Collection[str], *, show: bool = False) -> str:
        """Return a text value that must be in the plugin's list, unless the list is empty."""
        text = self.text()
        if names and text not in names:
            hint = f"; it knows {', '.join(names)}" if show else ""
            raise self.error(f"the plugin does not know {_shown(text)}{hint}")
        return text


def _compose(card: str | bytes) -> _Node:
    """Return the card's top-level value.

    Events keep the text as written, and building the tree in a loop means that deep nesting
    cannot exhaust the stack.
    """
    try:
        data = card.encode() if isinstance(card, str) else card
        if len(data) > MAX_CARD_BYTES:
            raise CardError("", [], f"the card is larger than {MAX_CARD_BYTES} bytes")
        text = data.decode().removeprefix("\ufeff")
    except UnicodeError as error:
        raise CardError("", [], "the card is not UTF-8 text") from error
    if hidden := _HIDDEN.search(text):
        raise CardError(
            "",
            [len(_LINE_END.findall(text, 0, hidden.start())) + 1],
            "the card contains a hidden character (U+0085, U+2028, U+2029 or U+FEFF); delete it",
        )
    documents = _Node("list", 0)
    stack = [documents]
    refused: CardError | None = None
    try:
        for event in yaml.parse(text, Loader=_LOADER):
            if isinstance(event, (yaml.SequenceEndEvent, yaml.MappingEndEvent)):
                stack.pop()
            if not isinstance(event, yaml.NodeEvent):
                continue
            line = event.start_mark.line + 1 if event.start_mark else 0
            refused = refused or _refuse_feature(event, line)
            if isinstance(event, yaml.ScalarEvent):
                stack[-1].items.append(_Node("scalar", line, event.value, event.style))
            elif isinstance(event, yaml.CollectionStartEvent):
                kind = "mapping" if isinstance(event, yaml.MappingStartEvent) else "list"
                node = _Node(kind, line)
                stack[-1].items.append(node)
                stack.append(node)
                if len(stack) > _MAX_DEPTH:
                    raise CardError("", [line], "the card nests values too deeply")
    except CardError:
        raise
    # PyYAML lets ValueError and OverflowError escape for some numeric escapes.
    except (yaml.YAMLError, ValueError, OverflowError) as error:
        raise _invalid_yaml(error) from error
    if refused:
        raise refused
    if not documents.items:
        raise CardError("", [], "the card is empty")
    if len(documents.items) > 1:
        raise CardError("", [], "the card has more than one YAML document")
    return documents.items[0]


def _refuse_feature(event: yaml.NodeEvent, line: int) -> CardError | None:
    """Refuse the YAML that lets a value come from elsewhere in the card or change its type."""
    if event.anchor is not None:
        feature = "an anchor (&) or alias (*)"
    elif getattr(event, "tag", None) is not None:
        feature = "a tag (!)"
    else:
        return None
    return CardError("", [line], f"a card cannot use {feature}; write the value out")


def _invalid_yaml(error: Exception) -> CardError:
    """Give the library's line only as a hint, because it can be the line after the mistake."""
    mark = getattr(error, "problem_mark", None)
    near = f" near line {mark.line + 1}" if mark is not None else ""
    problem = getattr(error, "problem", None) or getattr(error, "reason", None) or error
    return CardError("", [], f"the card is not valid YAML{near}: {problem}")


def _check_header(root: _Node) -> None:
    """Check the version and kind first, so that a card in another format gets an error that says so."""
    for key, value in zip(root.items[::2], root.items[1::2]):
        found = _Field(key.value, key.line, value)
        if key.value == "version":
            text, quoted = found.scalar(f"version {VERSION}")
            if quoted or text != str(VERSION):
                raise found.error(
                    f"this parser reads version {VERSION}, got {_shown(text, quoted)}"
                )
        elif key.value == "kind" and (kind := found.text()) != KIND:
            raise found.error(f"this parser reads {KIND} cards, got {_shown(kind)}")


def _fields(
    node: _Node, path: str, required: Sequence[str], optional: Sequence[str]
) -> dict[str, _Field]:
    """Return a mapping's fields by name. Refuse unknown, repeated and missing fields."""
    prefix = path + "." if path else ""
    fields: dict[str, _Field] = {}
    for key, value in zip(node.items[::2], node.items[1::2]):
        found = _Field(prefix + key.value, key.line, value)
        if key.value not in required and key.value not in optional:
            raise found.error("unknown field")
        if key.value in fields:
            raise found.error(f"repeated field; it is also on line {fields[key.value].line}")
        fields[key.value] = found
    for name in required:
        if name not in fields:
            raise CardError(prefix + name, [node.line], "missing field")
    return fields


def _lines(rates: _Field, known: dict[str, Collection[str]]) -> list[Line]:
    if rates.node.kind != "list" or not rates.node.items:
        raise rates.error("expected a list with at least one rate line")
    return [
        _line(node, f"rates[{position}]", known) for position, node in enumerate(rates.node.items)
    ]


def _line(node: _Node, path: str, known: dict[str, Collection[str]]) -> Line:
    if node.kind != "mapping":
        raise CardError(path, [node.line], "expected a rate line with sku, plan, unit and rate")
    fields = _fields(node, path, _REQUIRED, _OPTIONAL)
    sku = fields["sku"].name(known["skus"])
    plan = fields["plan"].name(known["plans"], show=True)
    unit = fields["unit"].name(known["units"], show=True)
    rate = fields["rate"].rate()
    region = fields["region"].name(known["regions"]) if "region" in fields else None
    start = fields["effective_from"].date() if "effective_from" in fields else None
    end = fields["effective_until"].date() if "effective_until" in fields else None
    if end is not None and end <= (start or date.min):
        raise fields["effective_until"].error("effective_until must be after effective_from")
    return Line(sku, plan, unit, rate, region, start, end, node.line)


def _index(lines: Sequence[Line]) -> dict[tuple[str, str, str], tuple[Line, ...]]:
    """Group the lines by SKU, plan and unit. Refuse a card in which two could answer one lookup.

    That is, where only some lines of a group name a region, or two lines of one region are in
    force on the same day.
    """
    groups: dict[tuple[str, str, str], list[int]] = {}
    for position, line in enumerate(lines):
        group = groups.setdefault((line.sku, line.plan, line.unit), [])
        if group and (lines[group[0]].region is None) != (line.region is None):
            raise _conflict(
                lines,
                group[0],
                position,
                ".region",
                "lines for one SKU, plan and unit must all name a region, or none of them",
            )
        group.append(position)
    for group in groups.values():
        _refuse_overlap(lines, group)
    return {key: tuple(lines[position] for position in group) for key, group in groups.items()}


def _refuse_overlap(lines: Sequence[Line], group: list[int]) -> None:
    """Sort the group by region and start date. If any two lines overlap, two neighbors do."""

    def order(position: int) -> tuple[str, date]:
        return lines[position].region or "", lines[position].effective_from or date.min

    group.sort(key=order)
    for previous, following in pairwise(group):
        region, start = order(following)
        if order(previous)[0] == region and _in_force(lines[previous], start):
            raise _conflict(
                lines,
                min(previous, following),
                max(previous, following),
                "",
                "two rates for the same SKU, plan, unit and region apply on the same day",
            )


def _conflict(
    lines: Sequence[Line], earlier: int, later: int, suffix: str, reason: str
) -> CardError:
    """Report the later of two lines, given by position, and name the earlier one."""
    return CardError(
        f"rates[{later}]{suffix}",
        [lines[earlier].number, lines[later].number],
        f"conflicts with rates[{earlier}]: {reason}",
    )


def _in_force(line: Line, day: date) -> bool:
    return (line.effective_from is None or day >= line.effective_from) and (
        line.effective_until is None or day < line.effective_until
    )


def _utc_day(on: date) -> date:
    if not isinstance(on, date):
        raise TypeError(f"on must be a date or datetime, not {type(on).__name__}")
    if not isinstance(on, datetime):
        return on
    if on.utcoffset() is None:
        raise ValueError("on has no time zone, so its UTC day is unknown; pass a date or add one")
    return on.astimezone(timezone.utc).date()


def _needs_quotes(text: str) -> bool:
    """Report whether some YAML library could read unquoted text as another type."""
    return not (text[0].isascii() and text[0].isalpha()) or text.lower() in _NEEDS_QUOTES


def _shown(text: str, quoted: bool = False) -> str:
    """Format a value for an error message. Shorten it, so that it cannot flood the message."""
    if not text and not quoted:
        return "nothing"
    if len(text) > _MAX_SHOWN:
        text = text[:_MAX_SHOWN] + "..."
    return ("the text " if quoted else "") + _quote(text)


def _quote(text: str) -> str:
    return json.dumps(text, ensure_ascii=not text.isprintable())
