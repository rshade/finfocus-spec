# Decision: REST gateway coverage and call headers

- **Slug**: rest-gateway
- **Decided**: 2026-12-14
- **Verdict**: go
- **Artifacts reviewed**: intake.md, research.md, problem.md, concept.md

## Scorecard

| Criterion | Rating | Justification |
| --- | --- | --- |
| Problem validity | strong | JSON hosts cannot reach eight services the client already wraps, and TypeScript cannot send the published call headers. |
| Evidence strength | strong | The gap is in the current gateway, the client exports, and the Go header specs. |
| Value vs. inaction | strong | Doing nothing leaves the ROADMAP item open and invites a second header dialect. |
| Feasibility / appetite | strong | Option A reuses the optional-client pattern and the existing Go rules. Appetite is small. |
| Strategic fit | strong | Principle XIII wants the TypeScript surface to follow the protocol the Go SDK already implements. No proto change is required. |
| Risk posture | strong | Forwarding defaults off, errors omit secrets and trace ids, and existing constructors stay valid. |

## Verdict & Rationale

Go. The problem is observed in the repository, the evidence is the code and the
existing header specs, and Option A fits the appetite. No score is unknown.
Clarification is not required: specs 055 and 056 already fix the header rules,
and research resolves the two intake questions.

## If needs-clarification

- Not applicable.

## If go — Handoff to `/speckit-specify`

- **Problem**: JSON hosts cannot call eight services, and TypeScript cannot apply the published credential and trace
  headers.
- **Chosen approach**: Option A, optional clients plus opt-in header forwarding.
- **In scope / out of scope**: Register the eight clients, add header helpers, test and document them. Do not change
  proto, Go, CORS, or the forwarding default.
- **Success metrics**: Configured routes answer; omitted routes do not; a valid set is sent; a malformed set is refused
  without quoting the secret.
- **Carried-forward open questions**: None.
