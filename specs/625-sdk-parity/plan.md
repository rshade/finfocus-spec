# Implementation plan

Use Go 1.27.1 and Connect v2. Extract the first HTTP trace value before credential handling.
Reuse native gRPC fallback and error stamping in a server interceptor. Forward IDs through the
shared client call context. Promote the Go and TypeScript merge rules to protobuf helpers.

## Constitution check

Existing messages suffice. No new capability, provider logic or pricing calculation is needed.
Write tests first, benchmark absent headers, replay both languages and update SDK guides.
