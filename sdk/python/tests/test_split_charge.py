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

import json
from pathlib import Path

import pytest
from google.protobuf.json_format import ParseDict

from finfocus.plugin import validation as v
from finfocus.plugin.split_charge import (
    SplitChargeError,
    validate_complete_split_charges,
    validate_split_charges,
)
from finfocus.v1 import costsource_pb2 as pb

REPO = Path(__file__).resolve().parents[3]
CASES = json.loads((REPO / "sdk/go/testing/testdata/split_charge_cases.json").read_text())["cases"]
CHECKS = {"split": validate_split_charges, "complete": validate_complete_split_charges}


def _results(case):
    return [ParseDict(row, pb.ActualCostResult()) for row in case["results"]]


@pytest.mark.parametrize("case", CASES, ids=lambda case: case["name"])
def test_shared_cases(case):
    check, results = CHECKS[case["check"]], _results(case)
    if "wantError" not in case:
        check(results)
        return
    with pytest.raises(SplitChargeError) as exc:
        check(results)
    assert exc.value.kind == case["wantError"]


def test_error_names_the_charge_and_both_amounts():
    case = next(c for c in CASES if c["name"] == "shares total more than the charge")
    with pytest.raises(v.ValidationError) as exc:
        validate_split_charges(_results(case))
    for text in ('"support-1"', "100", "110"):
        assert text in exc.value.reason


def test_answer_validation_accepts_a_bad_split():
    case = next(c for c in CASES if c["name"] == "shares total more than the charge")
    answer = pb.GetActualCostResponse(results=_results(case))
    v.validate_actual_response(answer)
    v.validate_actual_pages([answer])


def test_a_reused_message_cannot_hide_a_mismatch():
    row = _results(next(c for c in CASES if c["name"] == "one share equals the whole charge"))[0]

    def shares():
        yield row
        row.split_charge.method = "by-usage"
        yield row

    with pytest.raises(SplitChargeError) as exc:
        validate_split_charges(shares())
    assert exc.value.kind == "mismatch"
