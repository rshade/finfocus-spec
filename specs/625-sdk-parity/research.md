# Design decisions

HTTP middleware can read duplicate headers but cannot see RPC errors. Connect v2 server interceptors
receive the error before serialization and can log the procedure for every service. Generating a
missing ID there keeps non-RPC requests cheap. Use protobuf clones to isolate nested timestamps.
