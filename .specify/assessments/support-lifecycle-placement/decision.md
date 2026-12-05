# Decision: Where Support-Lifecycle Data Lives in the Spec

- **Slug**: support-lifecycle-placement
- **Decided**: 2026-12-04
- **Verdict**: go (Option C, both)
- **Artifacts reviewed**: intake.md, research.md, problem.md, concept.md

## Scorecard

| Criterion | Rating | Justification |
|-----------|--------|---------------|
| Problem validity | strong | Two plugins already price by phase and by license model, but cannot report either in typed form (aws-public PR 520 and 521, azure-public `aks.go` and `cost.go`). |
| Evidence strength | adequate | The in-repo and plugin evidence is high and cited. The external date and vulnerability sources are unconfirmed (flexera#42, #43, #46 have no verdict; endoflife.date was not fetched). That affects what plugins fill, not the contracts. |
| Value vs. inaction | strong | The epic's downstream issues stay blocked, and inaction pushes plugins toward forbidden `metadata` stand-ins. |
| Feasibility / appetite | adequate | Large: several new optional services in one minor version. Each follows an established pattern (usage, supplemental, scorer), and constitution XIII keeps both SDKs in step. |
| Strategic fit | strong | The spec stores values and never calculates them (III). It follows established patterns (X), keeps backward compatibility (VI), and adds cross-provider examples (II). Core gets no provider logic. |
| Risk posture | adequate | The main risks are product-name matching, conflicting phases, and the overload of `PriceOption.model`. Each has an answer in `concept.md`: hints plus a source-side mapping, plugin-wins, and two optional doubles. |

## Verdict & Rationale

**Go on Option C.** The repository owner chose the design area by area on 2026-12-04. The spec
comes before the plugins, so a field is not held back because no plugin fills it yet. The design
table in `concept.md` is the verdict. In short:

1. **Support lifecycle** is a typed advisory record on both cost responses, dates included, with a
   Go helper (and TypeScript parity) and structure-only validation.
2. **A lifecycle-source service** fills what a pricing plugin leaves empty. The request carries the
   descriptor plus hints, coverage is advertised through `supported_resources`, and the pricing
   plugin wins a conflict.
3. **License model, other-license price, and entitlements**: an enum and two optional doubles on
   both cost responses, a typed `target_license_model` on `Recommendation`, and
   `GetLicenseEntitlements` on `SupplementalDatasetService`.
4. **A vulnerability-source service** reports counts by CVSS band, and the scorer reads the
   support lifecycle and the vulnerability summary.
5. **Rejected**: `metadata` keys (Option D), and a design with no service or no response fields
   (Options A and B alone).

## If needs-clarification

Not applicable.

## If go — Handoff to `/speckit-specify`

The handoff goes to **#692**, together with #693 and #694. Their plans require one design spec
covering all three. This assessment does not run `/speckit-specify`: the spike's deliverable is
the decision.

- **Problem**: plugins price by support phase and license model but cannot report either in typed
  form, so hosts cannot warn before a price change, show the license choice, or rank an upgrade.
- **Chosen approach**: Option C, the design table in `concept.md`.
- **In scope / out of scope**: as in `concept.md`.
- **Success metrics**: as in `problem.md`.
- **Carried-forward open questions for the spec**:
  - Exact field tags and capability values (three new ones, from 21), checked against `origin/main`.
  - Names of the helper functions, the two new services, and the new entitlements RPC.
  - How windows tell the two AWS extended tiers apart when dates are missing.
  - Length caps for `product`, `version`, `license_product`, and `license_edition`.
  - The manifest and registry schema enums gain the three capability names, and the stale
    `EstimateCostResponse` comment about field 9 is updated.
  - AWS, Azure, GCP, and Kubernetes examples (constitution II).
- **Handoff to core** (not specified here): core computes savings from the two plugin-supplied
  prices, joins entitlements through the hints, and shows the position.
