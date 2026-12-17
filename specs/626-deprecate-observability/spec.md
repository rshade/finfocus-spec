# Retire the legacy observability interface

## User stories

1. P1. Plugin authors see deprecation notices on ObservabilityService and all three methods.
   FR-001 preserves every v1 request, response and RPC path while exposing four deprecated options.
2. P1. Operators can migrate health checks and telemetry independently. FR-002 requires working
   endpoint guidance, including which endpoints need explicit configuration.
3. P2. Maintainers can reconcile the contract inventory and plan v2.0 removals. FR-003 requires
   accurate service counts, scoped FOCUS coverage and a checklist naming the three legacy fields.

## Acceptance

Regeneration is repeatable, Buf reports no breaking change, and both SDKs build.
The documentation lists 12 services in aggregate, 37 RPCs overall and all 15 core methods by name.
FOCUS 1.5 covers Cost & Usage. Preview SKU Price remains deferred.
Issue 758 and the current descriptors settle the scope. No clarification required.
