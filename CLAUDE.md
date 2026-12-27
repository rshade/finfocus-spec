# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

**finfocus-spec** holds the canonical protocol and schemas for FinFocus plugins: gRPC service definitions, JSON
schemas for pricing data, and the Go, TypeScript, and Python SDKs. The binding project rules are in
`.specify/memory/constitution.md`. Project board: <https://github.com/users/rshade/projects/3>

## Commands

```bash
npm install             # npm tools: markdownlint, ajv, commitlint
make generate           # Go, TypeScript, and Python bindings from the protos
make test               # all Go tests
make lint-go            # golangci-lint and buf lint
make lint               # Go, buf, markdown, and YAML; can run longer than 5 minutes
make lint-markdown-fix  # fix markdown findings
make validate-npm       # JSON schemas and example files
make validate           # test, lint, and validate-npm
make clean-all          # deletes the generated Go code and bin/; run make generate afterwards

go test -run TestName ./sdk/go/pluginsdk/       # one test
go test -v -run TestConformance ./sdk/go/testing/
go test -bench=. -benchmem ./sdk/go/testing/
npm --prefix sdk/typescript run build && npm --prefix sdk/typescript test
```

- Tool versions are pinned in `mise.toml` (Go, Node, buf, golangci-lint). Node and npm must satisfy `engines` in
  `package.json`. yamllint is installed separately (`pip install yamllint`).
- A Go bump in `go.mod`, even a patch, can break golangci-lint with `could not load export data`. Raise the
  `golangci-lint` and `go` pins in `mise.toml` in the same PR. Renovate does not manage that file.
- `make lint-go` can run a stray `golangci-lint` from the mise Go install's `bin/` instead of the pin. If local
  findings differ from CI, compare `mise which golangci-lint` and its `version` with `mise.toml`.
- `go test -run` passes when nothing matches. Look for "no tests to run" before trusting a filtered run.

## Before You Commit

1. Run `golangci-lint run ./...` (or `make lint`) and `make test`. Fix every finding.
2. After a proto change, run `make generate` and commit the generated code; CI checks that it is current.
3. After a dependency change, run `npm install` and `go mod tidy` and include the lock files.

## Architecture

### Proto Definitions (`proto/finfocus/v1/`)

- `costsource.proto`: `CostSourceService`, the core plugin contract (Name, Supports, GetActualCost,
  GetProjectedCost, GetPricingSpec, EstimateCost, recommendations, budgets, GetPluginInfo, DryRun,
  BatchCost, ResolveResourceTypes, GetCarbonEmissions)
- Optional services, each registered by `Serve` only when the plugin implements its provider interface:
  `UsageSourceService` (usage.proto), `AllocatorService` (allocation.proto), `SupplementalDatasetService`
  (supplemental.proto), `RecommendationScorerService` (scoring.proto), `PolicySourceService`
  (policy_source.proto), `CostEventSourceService` (cost_event.proto),
  `OwnershipSourceService` (ownership.proto), `UnitMetricSourceService` (unit_metric.proto),
  `ScopedCostSourceService` (scoped_cost.proto), and the ITAM sources
  (`SupportLifecycleSourceService`, `VulnerabilitySourceService`, `LicenseEntitlementSourceService`)
- Also: `PluginRegistryService` (registry.proto), `ObservabilityService`, `CostParseService`; FOCUS
  record messages live in `focus.proto`
- List them all: `grep -hE '^service |^  rpc ' proto/finfocus/v1/*.proto`

### Packages

```text
sdk/go/proto/finfocus/v1  # Generated protobuf + connect code (package pbc; do not edit)
sdk/go/pluginsdk          # Plugin SDK: Serve/Run, builders, validators, client, manifest I/O
sdk/go/testing            # Conformance suites, harnesses, mocks, shared validation rules
sdk/go/pricing            # PricingSpec domain types, schema validation, growth helpers
sdk/go/registry           # Plugin registry enums and manifest name tables
sdk/go/ratecard           # Rate card parser and exact lookup; testdata/cases.json is the cross-language contract
sdk/go/currency           # ISO 4217 validation and formatting
sdk/go/jsonld             # JSON-LD 1.1 serialization of FOCUS data
sdk/go/internal           # descriptorlimits, grpcconv, refalloc (reference allocator), semver, testutil, utilization
sdk/python                # Python plugin SDK (finfocus.plugin); bindings in src/finfocus/v1, Go rules bridge
```

`sdk/go/testing` cannot import `pluginsdk` (import cycle): shared rules live in `testing` and `pluginsdk`
delegates to them.

`sdk/typescript/` holds the npm workspaces: `client`, `middleware` (REST gateway, `servePlugin`), and
`framework-plugins`.

### Schemas and Examples

- `schemas/pricing_spec.schema.json` validates PricingSpec documents. The `schemas` Go package embeds
  that file for `sdk/go/pricing/validate.go`, so a schema change needs one edit.
- `make validate-examples` takes no per-file argument. It checks `examples/specs` against the schema and budget-named
  request files against `budget_spec`; `examples/recommendations` and `examples/budgets` get a syntax check only.
- Every `examples/requests` file must decode strictly as its proto message:
  `go test ./sdk/go/pluginsdk/ -run 'TestRequestExamplesDecode|TestDryRunExamplesDecode'`.

## Conventions

- Enum validation uses package-level slices and 0 allocs/op; the template is in `sdk/go/registry/CLAUDE.md`.
- Changes are proto-first and additive. Embed the generated `Unimplemented*Server` types for forward compatibility.
- Use in-memory `bufconn` harnesses for tests, not the network. Subtests that share a `TestHarness` must not call
  `t.Parallel()`: the deferred `Stop()` can close the connection first.
- Import the SDK's `testing` package under an alias: `plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"`.
- Name Go identifiers with `ID`, not `Id` (`commitmentID`).
- Verify CodeRabbit comments against the current files first; they may describe commits that later pushes fixed.

## Proto Tooling Gotchas

- `buf.gen.yaml` pins `buf.build/connectrpc/go:v2.0.2` (connect-go v2, breaking from v1). An unpinned plugin
  may drift to another major and rewrite every `*.connect.go` file, failing generate, lint, and the benchmark
  checkout. Bump it together with `connectrpc.com/connect/v2` in go.mod and review any generator rewrite.
- `buf breaking --against '.git#branch=main'` can fail to read the git object in a worktree. Instead extract
  main and compare: `git archive origin/main proto buf.yaml | tar -x -C <dir>`, then `buf breaking --against <dir>`.
  `buf.yaml` checks `finfocus/v1/focus.proto`; its `breaking.ignore` lists only the old pulumicost paths.
- `make generate` runs `mise which buf` and falls back to `bin/buf` only when mise has none, so `bin/buf` is
  usually absent (a fresh worktree never has it). Run buf the same way: `$(mise which buf)`, else `bin/buf`.
- Hold a future proto field number with a comment, not `reserved`: undoing a `reserved` statement needs a
  `buf breaking` exception.

## Versioning and Changelog

- Proto changes follow semantic versioning: MAJOR for breaking changes, MINOR for additions, PATCH for fixes.
- **release-please** writes `CHANGELOG.md`, version numbers, and release dates from conventional commits. Never edit
  them by hand. Configuration is in `release-please-config.json`.
- `npm run lint:changelog` is broken: the installed `keep-a-changelog` CLI no longer accepts `lint`. CI does not run it.
- Do NOT repeat a conventional-commit header (or start any line with `<type>:` / `<type>(<scope>):`) in a PR
  body, and do NOT pass full `PR_MESSAGE.md` to `gh pr create --body-file`. GitHub squash-merges concatenate PR
  title + PR body, causing `release-please` to emit duplicate `CHANGELOG.md` entries for the same commit.
  Strip lines 1–2 (`tail -n +3 PR_MESSAGE.md`) when passing the body to `gh pr create`.

## Commit Message Validation

This project uses **Lefthook** with **commitlint** to enforce Conventional Commits.

```bash
make install-lefthook    # Install git hooks
make commitlint          # Validate last commit
make validate-commit     # Validate PR_MESSAGE.md or last commit
```

Configuration: `lefthook.yml`, `commitlint.config.js`

- **Feature branches only**: Never commit or push directly to `main`. Create a feature branch before editing
  (`git checkout -b <NNN>-<topic>`); if currently on `main` when presenting commit commands, include
  `git checkout -b <branch>` first.
- **PR creation from `PR_MESSAGE.md`**: Pass line 1 as `--title` and lines 3+ as `--body-file -` so the
  conventional header is not duplicated in the squash-merge commit:

```bash
tail -n +3 PR_MESSAGE.md | gh pr create --base main --head "$BRANCH" \
  --title "$(head -n 1 PR_MESSAGE.md)" --body-file -
```

## Spec Kit

Feature specs under `specs/` are driven by GitHub Spec Kit, pinned in `mise.toml` as
`pipx:specify-cli`. Since 1.0 it installs Claude **skills** (`.claude/skills/speckit-*`,
invoked as `/speckit-plan` etc.), not the old `.claude/commands/speckit.*.md` slash commands.

```bash
mise exec pipx:specify-cli -- specify check   # binary is `specify`, not the tool ID
# Refresh templates/scripts/skills after bumping the pin (keeps constitution.md):
mise exec pipx:specify-cli -- specify init --here --force --non-interactive --integration claude --script sh
```

- `init` overwrites but never deletes; remove superseded files by hand and review `git diff`
- Extensions (`specify extension add <id>`) live in `.specify/extensions/` and add skills such as
  `/speckit-bug-assess` → `/speckit-bug-fix` → `/speckit-bug-test` (reports in `.specify/bugs/<slug>/`)
  and the pre-spec idea gate `/speckit-assess-intake` → `-research` → `-define` → `-shape` → `-decide`
  (`.specify/assessments/<slug>/`; a "go" hands off to `/speckit-specify`)
- Vendored spec-kit markdown (`.claude/skills/speckit-*`, `.specify/templates/`, `.specify/extensions/`)
  is excluded in both `.markdownlintignore` and `.markdownlint-cli2.jsonc`; extend both when adding more
- CI jobs pass explicit `install_args` to `jdx/mise-action` so specify-cli is never installed in CI;
  keep that list in sync when adding tools CI actually needs
- `.specify/scripts/bash/update-agent-context.sh` mangles wrapped bullets in CLAUDE.md, AGENTS.md, and GEMINI.md.
  Leave it unrun and edit those files by hand.

## Where Detailed Notes Live

Keep this file short. Put a new feature's notes in the matching file below, and check that a rule's `paths` cover the
files you touched. Add a note here only when it applies to the whole repository.

Path-scoped rules load when Claude reads or edits a matching file (a shell edit such as `sed -i` does not load them):

- `.claude/rules/cost-responses.md` - cost breakdown, price options, region prices, provenance, resource descriptors
- `.claude/rules/recommendations.md` - spot fields, anomalies, impact metrics, history
- `.claude/rules/scoring.md` - recommendation scorer: limits, sessions, omitted fields
- `.claude/rules/focus.md` - FOCUS 1.3 to 1.5 columns, contract commitments, billing periods, invoices
- `.claude/rules/optional-services.md` - usage, allocator, supplemental datasets, SKU prices, policy, ownership
- `.claude/rules/itam.md` - support lifecycle, licenses, vulnerabilities, and benchmark method
- `.claude/rules/plugin-info.md` - capabilities, settings, supported resources, manifests, method options
- `.claude/rules/serving.md` - `Serve`, `Run`, handler errors, log levels, client status
- `.claude/rules/conformance.md` - harnesses, sample resource, black-box and CLI runners

Nested CLAUDE.md files load when Claude works in their directory:

- `sdk/go/` (environment variables, FallbackHint), and under it `testing/`, `pricing/`, `registry/`, `currency/`,
  `ratecard/`
- `sdk/python/`, `sdk/typescript/`
- `schemas/`, `examples/`, `examples/specs/`, `.claude/agents/`
