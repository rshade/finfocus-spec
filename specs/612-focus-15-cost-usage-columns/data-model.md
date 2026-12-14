# Data Model: FOCUS 1.5 Cost and Usage Columns and Gap Decisions

## FocusCostRecord: new fields

| Field | No. | Type | FOCUS column | Feature level | 1.5 operating-model condition |
| --- | --- | --- | --- | --- | --- |
| `allocated_service_name` | 69 | string | AllocatedServiceName | Conditional | Includes Split Cost Allocation |
| `principal_id` | 70 | string | PrincipalId | Conditional | Includes Requester Attribution |
| `credential_id` | 71 | string | CredentialId | Conditional | Includes Requester Attribution |
| `requester_details` | 72 | string (JSON array) | RequesterDetails | Conditional | Includes Requester Attribution |

Empty string means null for all four. Numbers 73 to 80 stay held by comment.

## Validation rules (cost record)

Rules run only when at least one of the four fields is non-empty.

| ID | Rule | Error field | Sentinel |
| --- | --- | --- | --- |
| V1 | `allocated_service_name` set requires `allocated_method_id` set | `allocated_service_name` | `ErrAllocatedServiceNameWithoutMethod` |
| V2 | `principal_id` or `credential_id` set requires `requester_details` set | `requester_details` | `ErrRequesterDetailsMissing` |
| V3 | `requester_details`, when set, is valid UTF-8 and a JSON array with at least one entry | `requester_details` | `ErrInvalidRequesterDetails` |
| V4 | Each entry is an object with exactly `key` (string) and `value`, each named once | `requester_details` | `ErrInvalidRequesterDetails` |
| V5 | `key` is `Principal`, `Credential`, or matches `^x_[A-Z][a-zA-Z0-9]*$` | `requester_details` | `ErrInvalidRequesterDetails` |
| V6 | Keys are unique | `requester_details` | `ErrInvalidRequesterDetails` |
| V7 | No `Principal` key when `principal_id` is empty; no `Credential` key when `credential_id` is empty | `requester_details` | `ErrInvalidRequesterDetails` |
| V8 | `value` is an object with at least one property, and no property name repeats | `requester_details` | `ErrInvalidRequesterDetails` |
| V9 | `Type`, `Name`, `Email` are strings when present | `requester_details` | `ErrInvalidRequesterDetails` |
| V10 | Any other value property matches `^x_[A-Z][a-zA-Z0-9]*$` and is not null | `requester_details` | `ErrInvalidRequesterDetails` |

Not enforced (documented only): the 1.5 rule that `allocated_service_name` is required whenever
`allocated_method_id` is set; that IDs never hold secrets; that custom entries describe a requester
level that is neither the principal nor the credential.

Error reasons name the entry index (0-based) and the rule. They never contain input text. A malformed
value yields one error for `requester_details`: the first failing rule, in the order V3 to V10.

## Pricing currency rule

`IsValidPricingCurrency(code)`:

| Input | Result |
| --- | --- |
| `""` | false (callers treat empty as unset before calling, as today) |
| valid ISO 4217 code (`USD`) | true |
| three bytes whose ASCII upper case is a valid ISO 4217 code (`usd`, `Usd`) | false |
| anything else non-empty (`Credits`, `ZZZ`) | true |

Callers: cost record `pricing_currency` (when non-empty), strict-path contract commitment
`pricing_currency` (when non-empty). `billing_currency` keeps ISO 4217 only.

## Strict duration rule (contract commitment)

`validDurationType` (strict path only): `[positive integer without leading zero] [unit]`, unit in
Minute(s), Hour(s), Day(s), Week(s), Month(s), Year(s). Rejected when the number is a multiple of:

| Unit | Divisor | Rejected examples | Accepted examples |
| --- | --- | --- | --- |
| Minute(s) | 60 | 60, 120 Minutes | 90 Minutes |
| Hour(s) | 24 | 24, 48 Hours | 36 Hours |
| Day(s) | 7 | 7, 14 Days | 10, 30 Days |
| Week(s) | none | none | 1, 2, 52 Weeks |
| Month(s) | 12 | 12, 24 Months | 3, 13, 18 Months |
| Year(s) | none | none | 1, 3 Years |

Quarter and Quarters are rejected. The base path does not check the duration (unchanged).

## JSON-LD export of the new columns

| Option | `allocatedServiceName`, `principalId`, `credentialId` | Requester details key and value |
| --- | --- | --- |
| default | plain strings when non-empty | `requesterDetailsHash`: `"sha256:" + 64 lowercase hex` |
| `WithRawRequesterDetails(true)` | plain strings when non-empty | `requesterDetails`: raw text |

Empty requester details write neither key (with `OmitEmptyFields`, the default) or an empty
`requesterDetails` string (without it), matching how other empty string columns behave.
