# Data Model: REST gateway coverage and call headers

No protobuf messages are added. These are the TypeScript values a host holds for one call.

## Credential set

Named secrets for a single call.

| Field | Rule |
| --- | --- |
| Name | Starts with a letter. Then letters, digits, `_`, or `-`. ASCII case is ignored. Stored lowercase. Length after lowercasing is 1 to 64. |
| Value | Non-empty. Every byte is 0x20 through 0x7E. Length 1 to 4096. |
| Count | 1 to 16 entries. An empty set cannot be built. |
| Total | Sum of value lengths is at most 16384. |
| Duplicates | Two names that canonicalize to the same lowercase name are invalid on create and malformed on read. |

String and JSON forms are `per-request credentials (none)` or `per-request credentials (N redacted)`.

Lookup by name ignores ASCII case. An unusable lookup name returns no value.

## Trace id

| Field | Rule |
| --- | --- |
| Empty | Valid. No header is written. |
| Present | 32 lowercase hexadecimal characters, and not 32 zeros. |
| Read | The first value is considered. An unusable value is omitted. Extra values are ignored. |

The trace id is not an entry in the credential set.

## Call context

| Field | Meaning |
| --- | --- |
| credentials | The set for this call, or absent. |
| traceId | The id to send, or absent. |

The context is visible only inside the function passed to `withCallHeaders`. It does not survive that function.

## Header read result

| Field | Meaning |
| --- | --- |
| credentials | Present only when a usable set was read. |
| traceId | Present only when the first trace value was usable and non-empty. |
| malformedCredentials | True when a credential header was present and the set could not be used. The values are not returned. |

No credential header leaves `malformedCredentials` false and `credentials` unset.

## Gateway route

| Field | Meaning |
| --- | --- |
| Service | One of the twelve finfocus.v1 service names. |
| Method | The protobuf method name in PascalCase. The client method is the camelCase local name. |
| Client | Required for the cost source. Optional for every other service. |

A route with no client, or a method the service does not declare, does not run.

## Forwarding flag

Boolean on the gateway. Absent or any value other than true means off. When on, the incoming Node header map is read
before dispatch. The upstream transport still has to install the call-header interceptor or the context stays in
process.

## State transitions

1. **Create**: a record becomes a credential set, or the build fails closed (empty versus invalid).
2. **Read**: header pairs become a read result. Failure becomes `malformedCredentials` and drops the values.
3. **Apply**: a context is copied onto outgoing headers. Existing header names are left unchanged. An unusable trace id
   is skipped.
4. **Forward**: a valid read result becomes the context for dispatch. A malformed credential set becomes HTTP 400 and
   does not dispatch.
