# Contract: Proto

`proto/finfocus/v1/costsource.proto`

```protobuf
import "finfocus/v1/registry.proto";

message GetPluginInfoResponse {
  // fields 1-7 unchanged

  // supported_resources lists, per cloud, the resource types this plugin prices.
  // It is a pre-filter hint for hosts; Supports stays the authority.
  //
  // Keys are clouds, as in ResourceDescriptor.provider ("aws", "azure", "gcp",
  // "kubernetes", "custom"). When providers is non-empty and has no "*", every
  // key must also be in providers.
  //
  // A host may skip this plugin for a resource only when this map has a key for
  // the resource's provider and no resource_types entry matches its
  // resource_type. Otherwise the host calls Supports, whose answer is final. An
  // empty map, or a missing key for a cloud, means no hint for that cloud.
  //
  // Each resource_types entry is matched against ResourceDescriptor.resource_type
  // exactly as the host sends it, so list every form Supports accepts (for
  // example "ec2" and "aws:ec2/instance:Instance"). "*" matches any run of
  // characters, including "/" and ":"; "?" matches one character; there are no
  // classes or escapes. Entries are 1-256 characters from [A-Za-z0-9_:/*?-],
  // starting with a letter, "*", or "?"; 1-1024 unique entries per key.
  // billing_modes and regions must be empty here; they are reserved.
  //
  // Do not list a type that Supports declines in every region and for every SKU.
  // The list is not copied into metadata.
  map<string, ProviderResources> supported_resources = 8;
}
```

Compatibility: additive field; `buf breaking` against `main` passes. Old hosts ignore it; old
plugins send an empty map, which means no hint.
