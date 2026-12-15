# Problem Definition: Manifest spec version can disagree with the running plugin

- **Slug**: manifest-spec-version
- **Created**: 2026-12-14
- **Inputs used**: intake.md | research.md

## Problem Statement

A plugin can publish one spec version in its manifest and report another once it is running. Nothing
in the certification a plugin author already runs tells them those two statements disagree. A host
or registry that trusts the manifest before it starts the plugin then plans against the wrong spec.

## Affected Users & Stakeholders

- **Users**: plugin authors — they can ship the disagreement without a failing test.
- **Users**: host and registry operators — they read the manifest first and can select or reject a
  plugin for a spec version the binary does not implement.
- **Stakeholders**: spec maintainers — the suite is the place plugin authors already look for this
  kind of agreement (the install-name checks are the precedent).

## Goals

- A plugin author who supplies the manifest spec version can see a failed certification when the
  running plugin reports a different one.
- Authors who do not supply it see the same certification results they see today.
- A plugin test can compare a loaded manifest with the spec version that binary was built with,
  without standing up the suite.

## Non-Goals

- Checking spec versions written in prose docs.
- Changing how manifests or `GetPluginInfo` spell the version.
- Rejecting a manifest that is merely older or newer than some host range. This is agreement
  between the two statements, not a compatibility window.
- Requiring every existing plugin run to pass the new check.

## Success Metrics

- Suites that do not opt in report the same check count as before (baseline: the count
  `RunConformance` reports today).
- An opted-in suite fails when the two versions differ, and the failure names both versions
  (baseline: no such failure exists).
- An opted-in suite passes when the versions are the two accepted spellings of one release
  (baseline: those spellings are not treated as one version anywhere in the suite).

## Cost of Inaction

Hosts keep trusting a manifest the binary may contradict. The disagreement stays invisible until a
host mis-routes a plugin. The issue records no such incident in published manifests; the cost is
the next one, not a current outage.

## Open Questions

- [NEEDS CLARIFICATION: resolved in concept — compare the version identity, ignoring one leading
  `v`, rather than the raw string.]
- [NEEDS CLARIFICATION: resolved in concept — Unimplemented plugin info passes, matching the name
  checks, because there is no runtime version to compare.]
- [NEEDS CLARIFICATION: resolved in concept — the helper compares the loaded manifest with the
  compiled SDK version, which is what `GetPluginInfo` reports unless the plugin overrides it.]
