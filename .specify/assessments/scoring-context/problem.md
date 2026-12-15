# Problem: Scoring context and history discovery

- **Slug**: scoring-context
- **Created**: 2026-12-14

## Who is affected

Hosts that score recommendations, plugins that classify recommendations, and scorers that cache. Plugin authors who
already implement `GetRecommendationHistory` cannot advertise it.

## What hurts

- A host that already evaluated policy cannot give that result to a scorer on the recommendation. The scorer either
  ignores policy or calls the policy source again.
- Carbon, energy, and water recommendations have no category of their own. They share cost, performance, security,
  reliability, or anomaly, which mislabels the reason to act. Impact metrics already carry the quantities.
- A scorer cannot say how long its numbers stay usable. Hosts use a maximum age they chose, including when the scorer
  knows the answer is stale immediately or stable for a known period.
- History is an RPC with no capability. Certification accepts `Unimplemented` from every plugin. A host cannot skip
  plugins that do not serve history, and a plugin that claims history in prose can still fail the call.

## Goals

- Pass the existing policy evaluation into scoring without a second policy call and without moving that message.
- Let a recommendation say its primary outcome is sustainability.
- Let a scorer suggest a cache lifetime, including none, or stay silent.
- Let `GetPluginInfo` advertise recommendation history, and make certification follow that advertisement.

## Non-goals

- Scoring math, policy languages, sustainability calculations, and a new recommendation action.
- Inferring history from the generated unimplemented server.
- Changing the score cache key's existing parts, or caching `valid_for` as if it changed the score.
- Summing policy outcomes or sustainability metrics into money.

## Success metrics

- A well-formed policy attachment is accepted on a score request. A different message type is refused before scoring.
- Sustainability is a defined category that existing recommendation checks accept.
- An unset cache hint leaves today's host age in place. Zero means do not reuse. A negative hint is refused.
- A plugin that advertises history and returns `Unimplemented` fails certification. A plugin that does not advertise it
  still passes with `Unimplemented`.
