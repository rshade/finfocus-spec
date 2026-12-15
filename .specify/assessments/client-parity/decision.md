# Decision: Go client parity with the TypeScript plugin client

- **Slug**: client-parity
- **Decided**: 2026-12-14
- **Verdict**: go
- **Artifacts reviewed**: intake.md | research.md | problem.md | concept.md

## Scorecard

| Criterion | Rating | Justification |
| --- | --- | --- |
| Problem validity | strong | The missing methods are absent on `pluginsdk.Client` and present on the TypeScript client and in the proto. |
| Evidence strength | strong | The gap, the page-size split, and the token rule are cited from this repo. No claim depends on an unmeasured host. |
| Value vs. inaction | strong | Inaction leaves every new plugin service on a second stack and leaves paged reads unbounded. |
| Feasibility / appetite | strong | Option B is a small client-only change. The connect client is already built in `NewClient`. |
| Strategic fit | strong | Constitution IV keeps this in the SDK. No proto change, so I and VI stay quiet. XIII is satisfied by catching Go up to the existing TypeScript surface. |
| Risk posture | strong | Shared transport, status wrapping, opaque tokens, and the stuck-token stop are named and testable. Registry, observability, and `ActualCostIterator` stay out so the change cannot widen. |

## Verdict & Rationale

**Go.** The problem is a missing client surface, the evidence is the code on both sides of it, and
option B fits a small appetite. Evidence strength is strong, so a go is allowed. Option A piles
every future service onto one type. Option C builds a second connection and misses the boundary.
No score is unknown.

## If needs-clarification

Not applicable. The verdict is go.

## If go — Handoff to `/speckit-specify`

- **Problem**: A configured Go plugin client cannot call four cost-source RPCs, nine other plugin
  services, or the listed page walks.
- **Chosen approach**: Typed service clients that share the one connect client, plus one opaque
  page iterator. Page size 0 becomes 50 only for supplemental and license walks.
- **In scope / out of scope**: The four RPCs, the nine services, and iterators for recommendations,
  carbon, the three supplemental reads, and license entitlements. Registry, observability,
  `ActualCostIterator`, protobuf, and server-side validation stay out.
- **Success metrics**: The 15 RPCs pass on one test server. Nil requests fail before a dial. Walks
  keep the caller's request, forward opaque tokens, and stop on a repeated next token.
- **Carried-forward open questions**: None. `/speckit-clarify` is not required.
