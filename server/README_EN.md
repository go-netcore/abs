# HTTP Server Abstractions

<div align="left">

[中文](README.md) | English

</div>

`server` defines contracts for HTTP servers, server options, listening addresses, certificates, and server errors. Network listening, protocol parsing, and connection management are implemented by the higher-level server module.

## Core Contracts

- `IServer` starts and stops an HTTP application and exposes server features.
- `Options` configures request bodies, headers, response buffers, connection limits, keep-alive, and timeouts.
- `IServerAddressesFeature` exposes listening addresses and the hosting-URL preference.
- `IServerCertificateFeature` configures certificates, keys, TLS protocols, and `tls.Config` creation.
- `IServerError` exposes server error codes and messages.

[API Reference](https://pkg.go.dev/github.com/go-netcore/abs/server)
