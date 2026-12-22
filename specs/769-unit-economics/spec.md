# Unit cost and software carbon intensity

Closes #766.

Hosts need the unit costs and software carbon intensity already computed by an upstream provider.

## US1 Provider and host contract

FR1 Rows without either measure remain valid. Every supplied measure must be finite and
nonnegative, with a nonblank functional unit and description. An explicit zero is valid.

FR2 Each unit cost must use the billing currency of its scoped actual. SCI must report
gCO2e per functional unit. Reject missing records or inconsistent units on every row.

FR3 Go and TypeScript builders retain supplied values. Mock responses copy the nested
messages and the scoped conformance runner validates them over the wire.

## Success criteria

A host can call a conforming mock through both transports. Old plugins still work.
The SDK preserves source values. No further clarification was required after assessment.
