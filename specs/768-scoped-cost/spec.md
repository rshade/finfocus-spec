# Scoped costs and forecasts

Closes #724.

Hosts need account, service, region and workspace costs without fabricating a resource type.

## US1 Provider and host contract

FR1 A plugin accepts an open provider vocabulary, at least one nonblank scope dimension
and a nonempty half-open window. Invalid requests return InvalidArgument.

FR2 Echo scope and window exactly. Rows echo that scope and report FOCUS billed cost,
billing currency and provenance. Reject unrelated rows, invalid currencies, negative
or nonfinite amounts. An empty result indicates no data.

FR3 A plugin may supply a forecast alone or with actuals. Its start must lie in the
window. Report the method and currency, a point and optional enclosing bounds.
Never infer an amount, split overlapping charges or calculate a prediction.

## Success criteria

A host can call a conforming mock through both transports. Old plugins still work.
The SDK preserves source values. No further clarification was required after assessment.
