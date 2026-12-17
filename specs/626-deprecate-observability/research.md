# Endpoint verification

The Connect path in sdk/go/pluginsdk/sdk.go mounts grpchealth with a static service list.
Web.EnableHealthEndpoint controls the HTTP probe. Metrics use a separate listener.
The deprecated RPCs have no automatic registration in Serve.
