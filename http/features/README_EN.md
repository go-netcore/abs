# HTTP Feature Data Abstractions

<div align="left">

[中文](README.md) | English

</div>

`features` defines contracts for request-scoped HTTP feature data and feature collections. Server, HTTP/2, session, routing, and authentication components can share request-specific objects without expanding the core context interface.

## Contents

- `IFeatureCollection` stores features by `core.Type` and supports revisions, concurrent access, and snapshot cloning.
- `FeatureCollection` is the default read/write-locked implementation.
- `FeatureReferences[T]` provides cached access, single-flight creation, and revision invalidation.
- `Fetch`, `Get`, and `Set` provide generic helpers.
- Feature interfaces cover requests, responses, connections, authentication, upgrades, WebSockets, HTTP/2, logging, and static files.
- `IHttpsConnectionFeature` exposes a connection-level TLS handshake snapshot through `ConnectionState()` and the peer's client certificate chain through `ClientCertificates()`.

Features normally belong to one request. Implementations must not write to a collection after the request ends or share mutable feature instances between requests.

[API Reference](https://pkg.go.dev/github.com/go-netcore/abs/http/features)
