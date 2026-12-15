# Problem Definition: Certification misses usage, six cost RPCs, and Connect

- **Slug**: conformance-suite-gaps
- **Created**: 2026-12-14
- **Inputs used**: intake.md | research.md

## Problem Statement

A plugin author can pass Standard certification while the suite never calls the usage-source
service, six CostSource operations, or the Connect transport. A handler that drops status codes
on Connect, or that advertises an optional cost capability and does not serve it, is invisible
to the result the author ships.

## Affected Users & Stakeholders

- **Users**: plugin authors who run certification before release. They see a pass that does not
  cover operations their host will call.
- **Stakeholders**: host authors who trust a Standard result when choosing a plugin. A silent
  gap becomes a production failure on an optional RPC or on Connect.

## Goals

- Standard certification calls the six CostSource operations and judges the answer against the
  capability the plugin advertised.
- A usage-source author can run one runner that checks the published request and response rules
  over both transports.
- A cost-source author can see when gRPC and Connect disagree on the status of those operations.
- Certification does not dismiss or rewrite a recommendation the plugin is serving to a host.

## Non-Goals

- No new RPC, field, or capability. Issue #738 remains the place for a history capability.
- No change to pricing, carbon accounting, or recommendation ranking.
- No second full Standard suite over Connect, and no latency gate on DryRun.
- No TypeScript port. The contract is unchanged.

## Success Metrics

- A usage source that answers run-rate and rejects a broken window passes the usage runner on
  both transports. A source that returns an unspecified mode fails the run-rate scenario.
  (baseline: no usage runner)
- Standard certification records a result for each of the six operations. An advertised
  capability that returns Unimplemented fails. An unadvertised strict capability that returns
  Unimplemented passes. (baseline: those operations are absent from the suite)
- The same cost plugin produces the same status code for each of the six operations over gRPC
  and over Connect. (baseline: Connect is not compared)
- Existing Standard runs that passed on the mock plugin and on a plugin that only advertises
  the four pricing capabilities still pass, and still skip exactly two Advanced checks.
  (baseline: those tests pass today)

## Cost of Inaction

Authors keep shipping plugins whose optional RPCs and Connect handlers are untested. The next
host that calls historical carbon, dismiss, or usage over Connect finds the defect after
certification said the plugin was ready.

## Open Questions

- None that block a decision. The research settles the strict and lenient split, the ungated
  history check, disposable ids, and a Connect parity pass.
