# Research: Conformance Gaps

## Decision: Strict probes for three capabilities

**Decision**: Extend `checkUnsupportedCapability` for dry run, dismiss, and historical carbon.
Send the sample resource on dry run and a non-empty disposable id on dismiss. Send a one-month
UTC window on carbon.

**Rationale**: `pluginsdk.Server` returns Unimplemented for those three when the provider is
missing, and it returns InvalidArgument for a dry run with no resource and for history with an
empty id. The probe must not trip those argument checks.

**Alternatives considered**: Probe every optional RPC. Rejected because batch cost and type
resolution succeed without the capability.

## Decision: Lenient batch cost and type resolution

**Decision**: Always call the RPC. Validate a success either way. Unimplemented passes only when
the capability is not advertised, and fails when it is.

**Rationale**: `Server.BatchCost` falls back to per-resource results. `Server.ResolveResourceTypes`
returns an empty success (FR-006 in the resolve work). A strict probe would fail
`pluginsdk.RunStandardConformance` for every plugin that does not implement the optional
interface.

**Alternatives considered**: Change pluginsdk to return Unimplemented. Rejected. Out of scope,
and it would break hosts that rely on the fallback.

## Decision: History stays ungated

**Decision**: Unimplemented always passes. NotFound for the disposable id passes. A successful
response is checked for nil events and valid timestamps only. Do not invent a capability.

**Rationale**: #738 is the history capability. Advertising recommendations does not mean the
plugin stores history. The server returns Unimplemented after it rejects an empty id.

**Alternatives considered**: Gate history on `PLUGIN_CAPABILITY_RECOMMENDATIONS`. Rejected.
Plugins that serve recommendations and not history would fail.

## Decision: Dismiss probe ids

**Decision**: History keeps the fixed id `conformance-disposable`. The Connect history calls append
a transport suffix. Each dismiss probe calls `crypto/rand.Text` once and uses that string for the
request and the echo comparison. The Standard check, the undeclared probe, and each of the gRPC
and Connect transport calls gets its own id.

**Rationale**: A fixed dismiss id can equal a recommendation the plugin already serves, and the
probe then dismisses that recommendation. A high-entropy id makes that collision negligible. The
suite still does not show that other recommendations are unchanged, because a plugin may record
the probe id. Run these probes on an isolated test plugin. NotFound remains the published answer
for an unknown id.

**Alternatives considered**: Read GetRecommendations and pick an id that was not returned.
Rejected. That reads live ids and still misses an id the plugin would accept but did not list.

## Decision: Local Connect status conversion

**Decision**: A testing-package helper converts a gRPC status to `connect.NewError` with the
same code and message. `rpcCode` reads `status.FromError` and then `connect.CodeOf`.

**Rationale**: connect-go reports a non-Connect error as Unknown. pluginsdk already converts,
and testing cannot import it. The usage inverted-window scenario fails if the conversion is
missing.

**Alternatives considered**: Import pluginsdk. Rejected. Import cycle.

## Decision: Connect pass is not a suite check

**Decision**: `RunConnectTransportConformance` is a separate function. Suite checks receive only
`*TestHarness`.

**Rationale**: The harness does not expose the implementation, so a suite check cannot mount a
second server.

## Decision: Narrow carbon validator

**Decision**: Require id, provider, an explicit finite nonnegative value, unit `gCO2e`, a
resolved method and scope, and a start before end. Do not require the SDK's one-month calendar
boundary, source, account, region, service, model version, or retrieved-at.

**Rationale**: The full rule lives in pluginsdk. Copying it would drift, and the import is
forbidden. The request is still a valid one-month window so plugins that validate requests can
answer.

## Decision: Clarify was not required

The issue boundary and the server code settle gating, history, dismiss probe ids, httptest, and
the import rule. No stakeholder question remained.
