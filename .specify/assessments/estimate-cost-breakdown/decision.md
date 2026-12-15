# Decision: Estimate cost component breakdown

- **Slug**: estimate-cost-breakdown
- **Decided**: 2026-12-14
- **Verdict**: go
- **Artifacts reviewed**: intake.md | research.md | problem.md | concept.md

## Scorecard

| Criterion | Rating | Justification |
|-----------|--------|---------------|
| Problem validity | strong | Projected cost already has the split; estimates do not. |
| Evidence strength | strong | The shipped projected field, its spec, and the held estimate comment agree. |
| Value vs. inaction | adequate | Small, but it removes a real gap the roadmap already accepted. |
| Feasibility / appetite | strong | One optional map and the existing rule. Appetite is small. |
| Strategic fit | strong | Carries upstream numbers. The sum check does not price anything. |
| Risk posture | strong | Empty means unchanged. Dry-run stays on the projected response. |

## Verdict & Rationale

Go. The problem is the missing split on the pre-deployment estimate. Evidence is
the field that already shipped on projected cost and the comment that reserved the
same idea on the estimate. Option A fits the appetite: one map, one rule, no new
pricing math. The risks that would change today's projected behavior are called
out and kept out of scope.

## If go — Handoff to `/speckit-specify`

- **Problem**: Pre-deployment estimates cannot name component costs.
- **Chosen approach**: Optional component map on the estimate, checked by the same
  rule as the projected map, against the estimate's monthly total.
- **In scope / out of scope**: In scope: the map, both estimate checkers, Go and
  TypeScript parity, docs. Out of scope: pricing math, a required map, estimate
  dry-run, projected dry-run changes.
- **Success metrics**: Hosts can read supplied components. A mismatch is rejected.
  An empty map stays valid. Projected dry-run rejection still fires.
- **Carried-forward open questions**: None.
