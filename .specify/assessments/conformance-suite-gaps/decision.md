# Decision: Close conformance suite gaps

- **Slug**: conformance-suite-gaps
- **Decided**: 2026-12-14
- **Verdict**: go
- **Artifacts reviewed**: intake.md | research.md | problem.md | concept.md

## Scorecard

| Criterion | Rating | Justification |
|-----------|--------|---------------|
| Problem validity | strong | The six RPCs and the usage runner are absent from the suite in this worktree. Connect status loss is already handled in pluginsdk and untested from the harness. |
| Evidence strength | strong | Server fallbacks, the capability probe, the skipped-check pin, and the import boundary are cited from this worktree. No external survey was required. |
| Value vs. inaction | adequate | The gap is a missing check, not an outage. Certification is the point at which the host learns it. |
| Feasibility / appetite | strong | Option A reuses the harness and the Connect test server. No proto change. Appetite is small. |
| Strategic fit | strong | Constitution Principle V is the test harness. The boundary check on the issue is OK. |
| Risk posture | adequate | The strict probe is limited to the three RPCs the server actually declines. Batch and resolve stay lenient so the SDK fallback keeps passing. |

## Verdict & Rationale

**Go on Option A.** The missing checks are real, the evidence is in this tree, and the smallest
design that matches the server avoids failing a correct plugin. History stays ungated so this
work does not invent the capability #738 will add.

## If needs-clarification

Not applicable.

## If go — Handoff to `/speckit-specify`

- **Problem**: Standard certification never calls usage, six CostSource operations, or Connect.
- **Chosen approach**: Standard checks for the six operations, a usage runner on gRPC and
  Connect, and a Connect status comparison. Disposable ids. No proto change.
- **In scope / out of scope**: The checks, the two runners, tests, and the conformance and
  usage docs. Out: proto, pluginsdk behavior, TypeScript, a history capability, agent docs.
- **Success metrics**: As in `problem.md`. The mock plugin and the declared-capability suite
  still pass, with two Advanced skips.
- **Carried-forward open questions**: None that block specification.
