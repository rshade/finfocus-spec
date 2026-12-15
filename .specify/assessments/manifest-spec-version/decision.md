# Decision: Manifest spec version agrees with plugin info

- **Slug**: manifest-spec-version
- **Decided**: 2026-12-14
- **Verdict**: go
- **Artifacts reviewed**: intake.md | research.md | problem.md | concept.md

## Scorecard

| Criterion | Rating | Justification |
|-----------|--------|---------------|
| Problem validity | adequate | The disagreement is possible in the current SDK: the manifest and `GetPluginInfo` are validated separately and never compared. No published manifest/binary mismatch was cited beyond the issue's own survey. |
| Evidence strength | adequate | The in-repo gap, the two spellings, and the `WithExpectedName` pattern are cited from this worktree. The "no incident yet" claim is the issue text and was not re-checked against other repositories. |
| Value vs. inaction | adequate | Inaction keeps a silent disagreement. The check is small, opt-in, and aimed at the next stale manifest rather than a current outage. |
| Feasibility / appetite | strong | Option A fits the existing opt-in conformance pattern and needs no proto change. Appetite is small. |
| Strategic fit | strong | Test-first certification for plugin authors, no wire change, backward compatible when the option is absent. |
| Risk posture | strong | The main risk (exact string compare fails every correct plugin) is called out and avoided by ignoring one leading `v`. Opt-in keeps existing counts stable. |

## Verdict & Rationale

**Go on Option A.** The problem is real in the SDK even though no published mismatch was confirmed
here. The recommended check is the smallest change that tells a plugin author the manifest and the
running plugin disagree, without moving certification results for everyone else. Evidence is
adequate on the in-repo facts that the design depends on.

## If needs-clarification

Not applicable. The three intake unknowns are settled in `concept.md`: version identity with one
leading `v` ignored, Unimplemented plugin info passes, and the helper compares a loaded manifest
with the compiled SDK version.

## If go — Handoff to `/speckit-specify`

- **Problem**: A manifest spec version and the version the running plugin reports can disagree, and
  certification does not say so.
- **Chosen approach**: Opt-in Basic check plus a helper for a loaded manifest. One leading `v` is
  ignored. No plugin info means no comparison.
- **In scope / out of scope**: The check, the helper, tests (match, mismatch, not configured,
  PluginInfoProvider), and the conformance doc. Out: docs drift, version ranges, proto or schema
  edits, rewriting examples.
- **Success metrics**: Unconfigured runs keep their check count. A difference fails and names both
  versions. The two accepted spellings of one release pass.
- **Carried-forward open questions**: None that block specification.
