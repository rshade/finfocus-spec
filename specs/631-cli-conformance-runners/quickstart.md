# Quickstart: Programmatic Conformance Runners for CLI Hosts

**Feature**: `631-cli-conformance-runners`

## Prerequisites

- Go 1.27.1 (per `go.mod`)
- Run commands from the repository root

## Validation Commands

1. **Run all conformance tests in `sdk/go/testing`**:

   ```bash
   go test -v ./sdk/go/testing/...
   ```

   Expected: All existing `*testing.T` conformance tests pass, plus new tests covering:
   - Each of the 11 `*WithConnContext` runners returning `(*ConformanceResult, nil)` on a passing mock plugin and
     recording failed `TestResult` entries on a failing plugin.
   - `ErrNilConnection` returned when `conn == nil` for every runner.
   - Context cancellation respected cleanly.
   - `TestResult.Name` populated for every check in `runWithHarness` (and distinct for checks sharing the same
     `Method`, e.g., `GetActualCost`).
   - `RunCostParseBlackBoxConformanceWithConnContext` executing `metadata_valid`, `format_rejected`, `input_mode_xor`,
     and `unsupported_input_mode` without fixtures.

2. **Verify no regressions across the full Go test suite**:

   ```bash
   make test
   ```

3. **Run Go linter**:

   ```bash
   golangci-lint run ./sdk/go/testing/...
   ```

4. **Check contract documentation**:
   - See [conformance-runners.md](contracts/conformance-runners.md) for exported function signatures and behavior.
   - See [data-model.md](data-model.md) for `TestResult.Name` and optional-service category identifiers.
