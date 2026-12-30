# Copyright 2026 The FinFocus Authors
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

"""Checks for charges split into shares. They mirror sdk/go/testing/split_charge.go.

Use them in tests. Don't discard an answer that fails: its costs still count.
"""

from __future__ import annotations

import math
import re
from collections.abc import Iterable

from google.protobuf.timestamp_pb2 import Timestamp

from finfocus.plugin.validation import ValidationError
from finfocus.v1 import costsource_pb2 as pb

__all__ = ["SplitChargeError", "validate_complete_split_charges", "validate_split_charges"]

_DAY = 86400
# The tolerance the project uses for allocated costs: relative, with an absolute floor.
_RELATIVE_TOLERANCE = 1e-6
_ABSOLUTE_TOLERANCE = 1e-9

# Only Unicode white space, as Go's strings.TrimSpace defines it. str.strip also removes
# four control characters.
_BLANK = re.compile(r"[\t-\r \u0085\u00a0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000]*")


class SplitChargeError(ValidationError):
    """A broken split.

    kind is "invalid" (a malformed share), "mismatch" (shares describe their charge
    differently), "exceeded" (shares total more than the charge), or "incomplete" (a complete
    set totals less).
    """

    def __init__(self, field: str, reason: str, kind: str) -> None:
        self.kind = kind
        super().__init__(field, reason)


class _Shares:
    """The running total of one charge's shares."""

    def __init__(self, charge: pb.SplitCharge) -> None:
        # A copy, because an iterable may reuse and change one message.
        self.charge = pb.SplitCharge()
        self.charge.CopyFrom(charge)
        self.currency = ""
        self.total = 0.0
        self.tolerance = max(charge.charge_cost * _RELATIVE_TOLERANCE, _ABSOLUTE_TOLERANCE)


def validate_split_charges(results: Iterable[pb.ActualCostResult]) -> None:
    """Check the results that carry a split_charge against the plugin rules on SplitCharge.

    Each share is well formed, the shares of one charge describe it the same way, and they
    total no more than the charge. Other results are ignored. Pass the results of one answer,
    or of all its pages together. Shares that total less than the charge pass, because a
    request may cover only some of its days or resources.
    """
    _checked_shares(results)


def validate_complete_split_charges(results: Iterable[pb.ActualCostResult]) -> None:
    """Apply validate_split_charges and also fail when a charge's shares total less than it.

    Pass every share of each charge, joined across pages, windows, and resources.
    """
    for shares in _checked_shares(results):
        cost = shares.charge.charge_cost
        if shares.total < cost - shares.tolerance:
            raise SplitChargeError(
                "split_charge",
                f'charge "{shares.charge.charge_id}" is {cost} and its shares total '
                f"{shares.total}, {cost - shares.total} less",
                "incomplete",
            )


def _checked_shares(results: Iterable[pb.ActualCostResult]) -> list[_Shares]:
    charges: dict[str, _Shares] = {}
    for i, row in enumerate(results):
        if row.HasField("split_charge"):
            _add(charges, row, f"results[{i}].split_charge")
    for shares in charges.values():
        cost = shares.charge.charge_cost
        # Subtract, because cost plus the tolerance can overflow and hide an infinite total.
        if shares.total - cost > shares.tolerance:
            raise SplitChargeError(
                "split_charge",
                f'charge "{shares.charge.charge_id}" is {cost} and its shares total {shares.total}',
                "exceeded",
            )
    return list(charges.values())


def _add(charges: dict[str, _Shares], row: pb.ActualCostResult, field: str) -> None:
    charge = row.split_charge
    problem = _field_problem(charge) or _share_problem(row)
    if problem:
        raise SplitChargeError(field, f'charge "{charge.charge_id}": {problem}', "invalid")
    shares = charges.setdefault(charge.charge_id, _Shares(charge))
    currency = row.focus_record.billing_currency
    difference = _difference(shares, charge, currency)
    if difference:
        raise SplitChargeError(
            field,
            f'charge "{charge.charge_id}" has a different {difference} than an earlier share',
            "mismatch",
        )
    shares.currency = shares.currency or currency
    shares.total += row.cost


def _field_problem(charge: pb.SplitCharge) -> str:
    if _BLANK.fullmatch(charge.charge_id):
        return "charge_id is required"
    if _BLANK.fullmatch(charge.method):
        return "method is required"
    if not (math.isfinite(charge.charge_cost) and charge.charge_cost > 0):
        return "charge_cost must be finite and greater than zero"
    for name in ("charge_start", "charge_end"):
        if not charge.HasField(name) or not _valid(getattr(charge, name)):
            return f"{name} must be a valid timestamp"
    if _instant(charge.charge_start) >= _instant(charge.charge_end):
        return "charge_start must be before charge_end"
    return ""


def _share_problem(row: pb.ActualCostResult) -> str:
    start, end = _instant(row.split_charge.charge_start), _instant(row.split_charge.charge_end)
    if row.cost_not_reported:
        return "a share must report a cost"
    if not (math.isfinite(row.cost) and row.cost >= 0):
        return "the share's cost must be finite and not negative"
    if not row.HasField("timestamp") or not _valid(row.timestamp):
        return "the share needs a valid timestamp"
    day = row.timestamp.seconds // _DAY * _DAY
    if (day, 0) >= end or (day + _DAY, 0) <= start:
        return "the share is dated on a day outside the charge's period"
    if not _stated_period_inside(row, start, end):
        return "the share's stated charge period is not inside the charge's period"
    return ""


def _stated_period_inside(
    row: pb.ActualCostResult, lo: tuple[int, int], hi: tuple[int, int]
) -> bool:
    """Either end may be unset: a start alone must be before hi, an end alone after lo."""
    focus = row.focus_record
    has_start, has_end = focus.HasField("charge_period_start"), focus.HasField("charge_period_end")
    start, end = _instant(focus.charge_period_start), _instant(focus.charge_period_end)
    if has_start and not (_valid(focus.charge_period_start) and lo <= start < hi):
        return False
    if not has_end:
        return True
    if not _valid(focus.charge_period_end) or end > hi:
        return False
    return end >= start if has_start else end > lo


def _difference(shares: _Shares, charge: pb.SplitCharge, currency: str) -> str:
    """Name the first field that differs from earlier shares."""
    for name in ("charge_cost", "charge_start", "charge_end", "method"):
        if getattr(charge, name) != getattr(shares.charge, name):
            return name
    if currency and shares.currency and currency != shares.currency:
        return "billing currency"
    return ""


def _valid(ts: Timestamp) -> bool:
    return -62135596800 <= ts.seconds <= 253402300799 and 0 <= ts.nanos < 10**9


def _instant(ts: Timestamp) -> tuple[int, int]:
    return ts.seconds, ts.nanos
