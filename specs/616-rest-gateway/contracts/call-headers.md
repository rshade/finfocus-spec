# Contract: TypeScript call headers

Matches `specs/056-per-request-credentials/contracts/wire-headers.md` and `ValidateTraceID`. The trace header is not
part of the credential set.

## Names

| Header | Form |
| --- | --- |
| Credential | `x-finfocus-credential-` plus the lowercase name |
| Trace | `x-finfocus-trace-id` |

Header matching on read is case-insensitive, so both `x-finfocus-credential-token` and `X-Finfocus-Credential-Token` are
the same entry. The value is the credential string. It is not base64, JSON, or percent-encoded.

## Limits

16 entries, name up to 64 characters, value up to 4096 characters, 16384 value characters in total. A name starts with a
letter and then uses letters, digits, `_`, and `-`. A value is non-empty and each byte is 0x20 through 0x7E.

## Create

| Input | Result |
| --- | --- |
| One or more valid entries | A credential set. Names are stored lowercase. |
| No entries | Error text `per-request credentials require at least one value`. |
| Any other violation, including a duplicate canonical name | Error text `per-request credentials are not valid`. |

The message never includes a name or a value.

## Read

| Input | Result |
| --- | --- |
| No credential header | No credentials. Not an error. |
| A usable set | The set, plus a valid trace id when the first trace value is usable. |
| A repeated value, an empty name, or a set that fails the create rules | `malformedCredentials`, no values. Text when the gateway reports it: `per-request credentials are malformed`. |
| Unusable or empty trace id | Trace id omitted. The credential result is unchanged. |

The first trace value is the only one read. Unrelated headers, including `authorization`, are ignored.

## Trace write

| Input | Result |
| --- | --- |
| Empty string | No header. |
| 32 lowercase hex characters, not all zeros | Header `x-finfocus-trace-id`. |
| Anything else | Error text `trace ID must be 32 lowercase hexadecimal characters and not all zeros`. The id is not included. |

## Send

The Node transport adds the active context after any interceptor the caller supplied. A header that is already set is
left as-is. No active context adds nothing. The interceptor does not log.

## Example

A set with `token` = `test-secret-value` and trace id `abcdef1234567890abcdef1234567890` is:

```text
x-finfocus-credential-token: test-secret-value
x-finfocus-trace-id: abcdef1234567890abcdef1234567890
```

Logs, errors, and `JSON.stringify` of the set still must not contain `test-secret-value`.
