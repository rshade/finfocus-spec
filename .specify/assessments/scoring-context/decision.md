# Decision: Scoring context and history discovery

- **Slug**: scoring-context
- **Decided**: 2026-12-14
- **Verdict**: go
- **Artifacts reviewed**: intake.md | research.md | problem.md | concept.md

## Scorecard

| Criterion | Rating | Justification |
|-----------|--------|---------------|
| Problem validity | strong | Scoring cannot see policy, sustainability has no category, scorers cannot suggest a cache age, and history cannot be discovered |
| Evidence strength | adequate | The messages, the import cycle, the carbon non-inference note, and the ungated history check are in the tree. No production volume data |
| Value vs. inaction | adequate | Hosts keep a second policy call, a mislabeled category, a guessed cache age, and a history probe. The contract change removes those gaps |
| Feasibility / appetite | strong | Option A adds fields and one enum value. It does not move a message or weaken buf |
| Strategic fit | strong | Context and metadata only. Scoring math stays in scorer plugins, which matches the constitution and `CONTEXT.md` |
| Risk posture | strong | Unset policy and an unset hint keep today's behavior. History stays opt-in so stub embedders are not newly advertised |

## Verdict & Rationale

Go. The four gaps are in the current contract, and option A closes them without a buf `FILE` exception. Evidence is the
code and the prior specs, which is enough to specify. The recommended concept is option A.

## If go — Handoff to `/speckit-specify`

- **Problem**: Scoring and capability discovery do not carry policy results, a sustainability category, a scorer cache
  hint, or a history capability.
- **Chosen approach**: Option A. Typed `Any` limited to `PolicyEvaluation`, category 6, `Duration` `valid_for`,
  capability 25 declared and not inferred.
- **In scope / out of scope**: In scope are the four contract additions, Go and TypeScript helpers, mock, history
  certification, and the docs that describe them. Out of scope are scoring math, moving `PolicyEvaluation`, inferring
  history, and edits to `CLAUDE.md`, `AGENTS.md`, and `GEMINI.md`.
- **Success metrics**: See problem.md. A wrong attachment type is refused. An advertised history capability that returns
  `Unimplemented` fails certification.
- **Carried-forward open questions**: None. The issue text and the carbon precedent settle the cycle and the inference
  question. Clarification is not required.
