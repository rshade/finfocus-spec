# Requirements Quality Checklist: REST gateway coverage and call headers

**Purpose**: Review the requirements for testability, bounds, and secret handling
**Created**: 2026-12-14
**Feature**: [spec.md](../spec.md)

**Note**: This custom checklist is a reviewer-owned requirements-quality artifact.
**Review Ownership**: Mark an item `[x]` only when the requirements-quality criterion is satisfied.
**Marker Semantics**: `[x]` means the criterion has been reviewed and satisfied. It does not by itself record that code
is complete.

## Coverage

- [x] CHK001 Each of the eight services is named with the method a host posts to
- [x] CHK002 FR-003 distinguishes an omitted client from an unknown method
- [x] CHK003 FR-001 keeps the cost source client required and every other client optional

## Header contract

- [x] CHK004 FR-004 states the prefix, the trace header, the four size limits, the name grammar, and the value byte
  range
- [x] CHK005 FR-005 separates an empty set, a missing header, and a malformed set
- [x] CHK006 Refusal text is forbidden from containing a name, a value, or a rejected trace id
- [x] CHK007 A repeated credential value and a prefix-only header are called out as malformed

## Forwarding safety

- [x] CHK008 FR-007 states that forwarding defaults to off
- [x] CHK009 FR-008 states the HTTP status, the error code, and that upstream is not called
- [x] CHK010 An unusable trace id is dropped without failing the call
- [x] CHK011 The spec states that a header already set on the call is left unchanged

## Bounds

- [x] CHK012 Assumptions record that proto, Go behavior, CORS, and browser transports are out of scope
- [x] CHK013 Success criteria can be checked without reading a module layout
- [x] CHK014 No [NEEDS CLARIFICATION] marker remains, and the spec says why clarify was skipped

## Notes

- Reviewed against spec.md on 2026-12-14. All items passed.
- `/speckit-implement` does not need to edit these markers.
