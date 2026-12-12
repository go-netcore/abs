# Abstract Components for GO-NETCORE

[![Go Reference](https://pkg.go.dev/badge/github.com/go-netcore/abs.svg)](https://pkg.go.dev/github.com/go-netcore/abs)
[![Go 1.21+](https://img.shields.io/badge/Go-1.21%2B-00ADD8?logo=go&style=flat-square)](https://go.dev/dl/)
[![Apache-2.0 License](https://img.shields.io/badge/license-Apache--2.0-blue.svg?style=flat-square)](LICENSE)
[![Latest Tag](https://img.shields.io/github/v/tag/go-netcore/abs.svg?style=flat-square)](https://github.com/go-netcore/abs/tags)

<div align="left">

[中文](README.md) | English

</div>

`abs` defines the interfaces, value types, and a small set of reusable defaults shared by GO-NETCORE components. Configuration, HTTP, routing, security, server, and other implementation modules live in separate modules and implement these contracts. `abs` does not contain an application host, HTTP server, or dependency injection container.

This layer prevents circular dependencies between base components and allows applications to replace framework defaults with external implementations.

## Requirements

- Go 1.21 or later.
- `github.com/go-netcore/core v1.0.4` or a compatible version.
- `abs` centers on contracts and includes a small set of reusable defaults; it does not include an application host, HTTP server, or dependency injection container.

## Installation

```bash
go get github.com/go-netcore/abs@latest
```

## Package Layout

```text
abs/
├── configuration/           # Configuration sources, providers, and trees
├── hosting/                 # Hosts, lifetime events, and hosted services
├── http/                    # HTTP pipeline, request, response, and connection contracts
│   ├── cookie/              # Cookie parsing and writing
│   ├── features/            # Request-scoped features and feature collections
│   ├── form/                # Query string and form values
│   ├── header/              # HTTP header names and a default implementation
│   ├── lex/                 # HTTP token validation
│   ├── methods/             # HTTP method constants and helpers
│   ├── session/             # HTTP session contracts
│   └── status/              # HTTP status codes and descriptions
├── http2/                   # HTTP/2 client preface, connection, and stream contracts
├── routing/                 # Endpoints, endpoint sources, and routing contexts
├── security/                # Claims, identities, and principals
│   ├── authentication/      # Authentication contracts
│   ├── authorization/       # Authorization contracts
│   └── claimTypes/          # Standard claim type names
├── server/                  # HTTP server and server options contracts
└── websockets/              # WebSocket handshake, connection, and options contracts
```

## Usage

Application and implementation modules accept framework objects through interfaces rather than depending on a concrete server or container:

```go
package middleware

import (
	abshttp "github.com/go-netcore/abs/http"
	"github.com/go-netcore/abs/http/status"
	"github.com/go-netcore/core/threading"
)

func OK(ctx abshttp.IHttpContext) threading.Task {
	ctx.Response().StatusCode().Set(status.OK)
	return ctx.Response().WriteAsync("ok", "text/plain; charset=utf-8", "utf-8", nil)
}
```

HTTP feature contracts also expose connection-level TLS state: `IHttpsConnectionFeature.ConnectionState()` returns a handshake snapshot, and `ClientCertificates()` represents the peer's client certificate chain. Implementations must satisfy the concurrency and lifetime rules of their contracts. `abs` does not implicitly guarantee data-race safety, connection reuse, or resource disposal for a concrete implementation.

## Documentation

- [API Reference](https://pkg.go.dev/github.com/go-netcore/abs)
- [Guides](https://doc.go-netcore.net/en/abs)
- [Source Repository](https://github.com/go-netcore/abs)

## Subpackage Navigation

- [configuration](configuration/README_EN.md)
- [hosting](hosting/README_EN.md)
- [http](http/README_EN.md)
- [http2](http2/README_EN.md)
- [routing](routing/README_EN.md)
- [security](security/README_EN.md)
- [server](server/README_EN.md)
- [websockets](websockets/README_EN.md)

## License

This project is licensed under the [Apache License 2.0](LICENSE).
