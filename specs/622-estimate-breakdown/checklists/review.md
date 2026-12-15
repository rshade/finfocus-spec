# Requirements Checklist: Estimate Cost Component Breakdown

**Purpose**: Review whether spec.md states the breakdown contract completely enough to implement
**Created**: 2026-12-14
**Feature**: [spec.md](../spec.md)

**Note**: This checklist is a requirements-quality review. A checked item means the
requirement text is clear. It does not by itself mean the code is done.

## Contract

- [x] CHK001 The optional map, including what an empty map means, is stated in FR-002
- [x] CHK002 The name, amount, size, and sum rules name the monthly total they use
- [x] CHK003 The spec says the map is not a second charge and is not checked against other prices
- [x] CHK004 Dry-run behavior is specified for the projected response and excluded for the estimate
- [x] CHK005 The spec says a plugin that omits the map still passes conformance

## Parity and boundaries

- [x] CHK006 Both checkers that read an estimate are named as applying the same rule
- [x] CHK007 Copying the caller's map is required, without telling the SDK to price components
- [x] CHK008 Go and TypeScript exposure is required without choosing a generator flag
- [x] CHK009 Out-of-scope pricing math is stated as a requirement, not only as an assumption
- [x] CHK010 Edge cases cover a zero total, a zero component, and a negative monthly total

## Notes

- Checked against spec.md, the assessment decision, and CONTEXT.md on 2026-12-14.
- No requirement gap needed a spec edit after this pass.
