# Contract: FOCUS 1.5 Cost and Usage Columns

## Proto (`proto/finfocus/v1/focus.proto`, message `FocusCostRecord`)

```protobuf
// FOCUS 1.5 Additions (Field Numbers 69-72, 73-80 held)
string allocated_service_name = 69;
string principal_id = 70;
string credential_id = 71;
string requester_details = 72; // JSON array; personal data, never printed or logged by default
```

The held-range comment changes from "69-80" to "73-80" and stays a comment.

## Go SDK

### `pluginsdk` (new exported identifiers)

| Identifier | Kind | Meaning |
| --- | --- | --- |
| `(*FocusRecordBuilder).WithAllocatedServiceName(name string)` | method | sets field 69 |
| `(*FocusRecordBuilder).WithPrincipalID(id string)` | method | sets field 70 |
| `(*FocusRecordBuilder).WithCredentialID(id string)` | method | sets field 71 |
| `(*FocusRecordBuilder).WithRequesterDetails(detailsJSON string)` | method | sets field 72 |
| `ErrAllocatedServiceNameWithoutMethod` | error | V1 |
| `ErrRequesterDetailsMissing` | error | V2 |
| `ErrInvalidRequesterDetails` | error | V3 to V10 |
| `IsValidPricingCurrency(code string) bool` | func | delegates to `plugintesting.IsValidPricingCurrency` |

Setters do not validate; `Build` and `ValidateFocusRecord` do. Errors are `*ValidationError` with
`FieldName` `allocated_service_name` or `requester_details`, an empty `Value`, and `errors.Is` matching
the sentinel.

### `plugintesting` (`sdk/go/testing`)

| Identifier | Kind | Meaning |
| --- | --- | --- |
| `IsValidPricingCurrency(code string) bool` | func | FOCUS 1.5 national-or-consumption rule; 0 allocs/op |

`ValidateContractCommitment` (strict path) gains the 1.5 duration rule and the pricing currency rule.
`ValidateContractCommitmentBase` is unchanged.

### `jsonld`

| Identifier | Kind | Meaning |
| --- | --- | --- |
| `SerializerOptions.IncludeRawRequesterDetails` | field | false by default |
| `WithRawRequesterDetails(include bool) SerializerOption` | func | opt-in to raw export |
| `AllocatedServiceName`, `PrincipalID`, `CredentialID`, `RequesterDetails` | const | `focus:` vocabulary terms |

Document keys: `allocatedServiceName`, `principalId`, `credentialId`, and either
`requesterDetailsHash` (default) or `requesterDetails` (opt-in).

### Dry run

`FocusFieldNames()` gains `allocated_service_name`, `principal_id`, `credential_id`,
`requester_details`, in field-number order.

## TypeScript SDK (`@rshade/finfocus-client`, `FocusRecordBuilder`)

| Method | Check |
| --- | --- |
| `withAllocatedServiceName(name: string)` | non-empty |
| `withPrincipalId(id: string)` | non-empty |
| `withCredentialId(id: string)` | non-empty |
| `withRequesterDetails(detailsJson: string)` | parses to a JSON array |

## Behavior changes

| Path | Before | After |
| --- | --- | --- |
| Cost record `pricing_currency = "Credits"` | rejected | accepted |
| Cost record `pricing_currency = "usd"` | rejected | rejected |
| Strict commitment `pricing_currency = "Credits"` | rejected | accepted |
| Strict commitment duration `12 Months`, `1 Quarter`, `7 Days` | accepted | rejected |
| Base commitment, any duration | accepted | accepted |
| `billing_currency = "Credits"` | rejected | rejected |
