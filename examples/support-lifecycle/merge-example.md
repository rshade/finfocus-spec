# Merging a source answer into a plugin lifecycle

A pricing plugin prices two `EXTENDED` windows for a resource and reports no dates. A lifecycle source
answers with the dates of the same two windows and an `END_OF_LIFE` window the plugin does not list.
The host merges them with the rule in `docs/support-lifecycle.md`.

Plugin answer (phases and prices, no dates):

```json
{
  "product": "engine",
  "current_phase": "SUPPORT_PHASE_EXTENDED",
  "phases": [
    {"phase": "SUPPORT_PHASE_EXTENDED", "monthly_cost": 20},
    {"phase": "SUPPORT_PHASE_EXTENDED", "monthly_cost": 30}
  ]
}
```

Source answer (dates, no phase, no prices):

```json
{
  "product": "engine",
  "phases": [
    {"phase": "SUPPORT_PHASE_EXTENDED", "start": "2026-01-01T00:00:00Z", "end": "2027-01-01T00:00:00Z"},
    {"phase": "SUPPORT_PHASE_EXTENDED", "start": "2027-01-01T00:00:00Z", "end": "2028-01-01T00:00:00Z"},
    {"phase": "SUPPORT_PHASE_END_OF_LIFE", "start": "2028-01-01T00:00:00Z"}
  ]
}
```

The host pairs the two `EXTENDED` windows by occurrence. Each plugin window keeps its phase and cost and
takes the dates it lacks. The `END_OF_LIFE` window has no plugin match, so it is appended with no cost.

Merged lifecycle:

```json
{
  "product": "engine",
  "current_phase": "SUPPORT_PHASE_EXTENDED",
  "phases": [
    {"phase": "SUPPORT_PHASE_EXTENDED", "start": "2026-01-01T00:00:00Z", "end": "2027-01-01T00:00:00Z", "monthly_cost": 20},
    {"phase": "SUPPORT_PHASE_EXTENDED", "start": "2027-01-01T00:00:00Z", "end": "2028-01-01T00:00:00Z", "monthly_cost": 30},
    {"phase": "SUPPORT_PHASE_END_OF_LIFE", "start": "2028-01-01T00:00:00Z"}
  ]
}
```

At `2027-06-01` the dates imply `EXTENDED`, which matches the reported phase, so no flag is shown. At
`2028-06-01` they imply `END_OF_LIFE`, which is later, so the host shows the past support end flag. The
plugin's phase and prices are unchanged.
