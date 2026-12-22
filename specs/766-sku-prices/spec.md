# FOCUS SKU prices

Closes #768.

Hosts need stable, partitioned catalog pages that join to usage by SKU price ID.

## US1 Provider and host contract

FR1 A host requests a price list by optional partition and optional half-open window.
Reject incomplete windows, invalid timestamps, negative sizes and mismatched tokens.
Use default size 50 and cap 1000. Keep stable order and count all matching records.

FR2 Each row includes provider, SKU and price IDs, pricing unit and currency, price type
and exact decimal price. Open effective bounds are allowed. Reject inverted ranges,
malformed JSON objects and records outside the requested window or partition.
Rows are unique by partition, provider, price ID, contract ID, effective start, pricing
currency and price type, as in FOCUS 1.5. Reject a repeated row within or across pages.

FR3 Plugins without the optional provider return Unimplemented. Clients follow opaque
tokens without changing the original request.

## Success criteria

A host can call a conforming mock through both transports. Old plugins still work.
The SDK preserves source values. No further clarification was required after assessment.
