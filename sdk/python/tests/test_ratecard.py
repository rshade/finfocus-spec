import json
import pickle
import subprocess
import sys
from datetime import date, datetime, timedelta, timezone
from decimal import Decimal
from fractions import Fraction
from pathlib import Path

import pytest
import yaml

from finfocus import ratecard

ROOT = Path(__file__).resolve().parents[3]
CASES = json.loads((ROOT / "sdk/go/ratecard/testdata/cases.json").read_text("utf-8"))["cases"]

SAMPLE = """version: 1
kind: catalog
name: sample
currency: USD
review_due: 2027-06-30
rates:
  - { sku: gpu-b, plan: reserved, unit: gpu-hour, rate: 999999999999.999999999999999999, region: "n" }
  - { sku: gpu-a, plan: reserved, unit: gpu-hour, rate: 0.10, effective_until: 2027-07-01 }
  - { sku: gpu-a, plan: reserved, unit: gpu-hour, rate: 0.30, effective_from: 2027-07-01 }
"""
UNITS = [ratecard.UNIT_GPU_HOUR]
KEY = {"sku": "gpu-a", "plan": "reserved", "unit": "gpu-hour"}


def sample():
    return ratecard.parse(SAMPLE, units=UNITS)


@pytest.fixture(params=["SafeLoader", "CSafeLoader"])
def loader(request, monkeypatch):
    """PyYAML uses libyaml only where it is available, so both scanners must follow the contract."""
    if not hasattr(yaml, request.param):
        pytest.skip("PyYAML has no libyaml here")
    monkeypatch.setattr(ratecard, "_LOADER", getattr(yaml, request.param))


@pytest.mark.usefixtures("loader")
@pytest.mark.parametrize("case", CASES, ids=[case["name"] for case in CASES])
def test_shared_cases(case):
    data = case["card"].encode()
    data += b"#" * (case.get("pad_to_bytes", 0) - len(data))
    if "error" in case:
        with pytest.raises(ratecard.CardError) as caught:
            ratecard.parse(data, **case["vocabulary"])
        assert caught.value.path == case["error"]["path"], caught.value
        if "lines" in case["error"]:
            assert list(caught.value.lines) == case["error"]["lines"], caught.value
        assert caught.value.reason
        return
    card = ratecard.parse(data, **case["vocabulary"])
    for want in case["lookups"]:
        query = {name: want[name] for name in ("sku", "plan", "unit", "region")}
        query["on"] = date.fromisoformat(want["on"])
        if "error" in want:
            errors = {
                "no_rate": ratecard.NoRateError,
                "region_required": ratecard.RegionRequiredError,
            }
            with pytest.raises(errors[want["error"]]):
                card.lookup(**query)
            continue
        line = card.lookup(**query)
        assert (format(line.rate, "f"), line.number) == (want["rate"], want["line"]), want
    for want in case.get("stale", []):
        assert card.is_stale(date.fromisoformat(want["on"])) is want["stale"]


def test_card_fields():
    card = sample()
    assert (card.name, card.currency, card.review_due) == ("sample", "USD", date(2027, 6, 30))
    assert [line.number for line in card.lines] == [7, 8, 9]
    assert [line.region for line in card.lines] == ["n", None, None]
    assert card.lines[1].effective_from is None
    assert card.lines[1].effective_until == date(2027, 7, 1)
    with pytest.raises(AttributeError):
        card.currency = "EUR"
    with pytest.raises(AttributeError):
        card.lines[0].rate = Decimal(0)


def test_rate_is_exact():
    rate = sample().lines[0].rate
    assert isinstance(rate, Decimal)
    assert Fraction(rate) == Fraction(10**30 - 1, 10**18)


def test_times_use_the_utc_day():
    card = sample()
    east, west = timezone(timedelta(hours=10)), timezone(timedelta(hours=-10))
    still_june = datetime(2027, 7, 1, 9, 59, tzinfo=east)
    already_july = datetime(2027, 6, 30, 14, 0, tzinfo=west)
    assert card.lookup(**KEY, on=still_june).rate == Decimal("0.10")
    assert card.lookup(**KEY, on=already_july).rate == Decimal("0.30")
    assert not card.is_stale(still_june)
    assert card.is_stale(already_july)


def test_a_time_without_a_zone_is_refused():
    for method in (lambda on: sample().lookup(**KEY, on=on), sample().is_stale):
        with pytest.raises(ValueError, match="time zone"):
            method(datetime(2027, 6, 30, 23, 0))
        with pytest.raises(TypeError, match="date"):
            method("2027-06-30")


def test_text_is_not_a_date():
    with pytest.raises(TypeError, match="date"):
        sample().lookup(sku="gpu-b", plan="reserved", unit="gpu-hour", region="n", on="2027-01-01")


def test_plugin_mistakes_are_not_card_errors():
    with pytest.raises(ValueError, match="units") as caught:
        ratecard.parse(SAMPLE, units=[])
    assert not isinstance(caught.value, ratecard.CardError)
    for name in ("units", "plans", "skus", "regions"):
        with pytest.raises(TypeError, match=name):
            ratecard.parse(SAMPLE, **{"units": UNITS, name: "gpu-hour"})
    for name in KEY:
        with pytest.raises(ValueError, match=name):
            sample().lookup(**{**KEY, name: ""}, on=date(2027, 1, 1))
    for name in (*KEY, "region"):
        with pytest.raises(TypeError, match=name):
            sample().lookup(**{**KEY, name: 5}, on=date(2027, 1, 1))


def test_errors_say_what_to_fix():
    with pytest.raises(ratecard.CardError) as card_error:
        ratecard.parse(SAMPLE, units=["instance-hour"])
    assert str(card_error.value) == (
        'rate card: rates[0].unit (line 7): the plugin does not know "gpu-hour"; '
        "it knows instance-hour"
    )
    with pytest.raises(ratecard.NoRateError) as no_rate:
        sample().lookup(sku="gpu-z", plan="spot", unit="gpu-hour", region="w", on=date(2027, 1, 1))
    assert isinstance(no_rate.value, ratecard.RateLookupError)
    for value in ("gpu-z", "spot", "gpu-hour", "w", "2027-01-01"):
        assert value in str(no_rate.value)
    for error in (card_error.value, no_rate.value):
        copy = pickle.loads(pickle.dumps(error))
        assert (type(copy), str(copy)) == (type(error), str(error))


@pytest.mark.usefixtures("loader")
def test_invalid_yaml_says_where_to_look():
    with pytest.raises(ratecard.CardError, match="not valid YAML near line 2: ") as caught:
        ratecard.parse("version: 1\n\tkind: catalog\n", units=UNITS)
    assert caught.value.lines == ()


@pytest.mark.usefixtures("loader")
@pytest.mark.parametrize("name", ["x" * 900, "a\nrate card: name (line 3): fake"])
def test_unusual_field_names_stay_on_one_short_line(name):
    with pytest.raises(ratecard.CardError) as caught:
        ratecard.parse(f"? {json.dumps(name)}\n: 1\nversion: 1\nkind: catalog\n", units=UNITS)
    assert caught.value.path == name
    assert "\n" not in str(caught.value)
    assert len(str(caught.value)) < 200


@pytest.mark.usefixtures("loader")
@pytest.mark.parametrize("escape", [r"\ud83d\ude00", r"\ud800", r"\UFFFFFFFF", r"\U00110000"])
def test_escapes_that_are_not_characters_are_refused(escape):
    with pytest.raises(ratecard.CardError):
        ratecard.parse(SAMPLE.replace("sku: gpu-b", f'sku: "{escape}"'), units=UNITS)


def test_text_that_is_not_utf8_is_refused():
    for data in (b"name: \xff\n", SAMPLE.encode("utf-16"), SAMPLE.replace("sample", "\ud800")):
        with pytest.raises(ratecard.CardError, match="UTF-8"):
            ratecard.parse(data, units=UNITS)


@pytest.mark.usefixtures("loader")
def test_deep_nesting_is_refused_quickly():
    with pytest.raises(ratecard.CardError, match="nest"):
        ratecard.parse("a: " + "[" * 20_000 + "]" * 20_000, units=UNITS)


def test_deep_nesting_names_its_line(monkeypatch):
    monkeypatch.setattr(ratecard, "_LOADER", yaml.SafeLoader)
    with pytest.raises(ratecard.CardError, match="too deeply") as caught:
        ratecard.parse("version: 1\na: " + "[" * 2_000 + "]" * 2_000, units=UNITS)
    assert caught.value.lines == (2,)


@pytest.mark.parametrize("line_end", ["\n", "\r\n", "\r"])
def test_hidden_character_names_its_line(line_end):
    card = SAMPLE.replace("name: sample", "name: sam\u2028ple").replace("\n", line_end)
    with pytest.raises(ratecard.CardError, match="hidden character") as caught:
        ratecard.parse("\ufeff" + card, units=UNITS)
    assert caught.value.lines == (3,)


def test_card_that_is_only_an_alias():
    with pytest.raises(ratecard.CardError, match="alias"):
        ratecard.parse("*a", units=UNITS)


def test_readme_example_runs():
    readme = (ROOT / "sdk/python/README.md").read_text("utf-8")
    section = readme.split("## Read a rate card\n")[1]
    example = section.split("```python\n")[1].split("```")[0]
    output = subprocess.run(
        [sys.executable, "-c", example], check=True, capture_output=True, text=True
    ).stdout
    assert output == "803.00 USD a month from example-contract, stale: False\n"


def test_standard_units_match_the_schema():
    schema = json.loads((ROOT / "schemas/rate_card.schema.json").read_text("utf-8"))
    unit = schema["$defs"]["rate_line"]["properties"]["unit"]
    assert list(ratecard.STANDARD_UNITS) == unit["examples"]


def test_example_cards_load():
    paths = sorted((ROOT / "examples/rate-cards").glob("*.yaml"))
    assert len(paths) == 2
    for path in paths:
        card = ratecard.parse(path.read_bytes(), units=ratecard.STANDARD_UNITS)
        assert {format(line.rate, "f") for line in card.lines} == {"1.00"}


def test_import_does_not_load_grpc():
    code = "import sys, finfocus.ratecard; sys.exit('grpc' in sys.modules)"
    subprocess.run([sys.executable, "-c", code], check=True)
