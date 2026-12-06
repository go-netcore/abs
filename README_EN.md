# Abstract Definitions of Basic Components for GO-NETCORE Framework

[![GoDoc](https://godoc.org/github.com/go-netcore?status.svg)](https://godoc.org/github.com/go-netcore/abs)
[![MIT License](https://img.shields.io/github/license/go-netcore/abs?color=%230b0&style=flat-square)](https://github.com/go-netcore/abs/blob/main/LICENSE.txt)
[![Release](https://img.shields.io/github/release/go-netcore/abs.svg?style=flat-square)](https://github.com/go-netcore/abs/releases)

<div align="left">

English | [中文](README_CN.md)

</div>

This package provides abstract definitions of basic components for the GO-NETCORE framework implemented in Go. It offers a standard specification for base components to avoid circular dependencies and provide space and possibilities for external extensions. The structure is as follows:

```text
abs/
  ├── configuration/           # Abstract definition of application configuration components
  ├── hosting/                 # Abstract definition of host components
  ├── http/                    # Abstract definition of HTTP-related components
  │     ├── cookie/               # Abstract definition and default implementation of HTTP cookies
  │     ├── features/             # Abstract definition of data structures for HTTP communication characteristics
  │     ├── form/                 # Abstract definition of HTTP form data
  │     ├── header/               # Abstract definition and default implementation of HTTP headers according to RFC 2616 and RFC 822.3
  │     ├── lex/                  # Constants and validation related to HTTP headers
  │     ├── methods/              # Constants and validation related to HTTP request methods
  │     ├── session/              # Abstract definition of HTTP sessions
  │     └── status/               # Constants for HTTP status codes
  ├── routing/                 # Abstract definition of routing components
  ├── security/                # Provides basic credentials related to security
  │     ├── authentication/       # Abstract definition of authentication
  │     ├── authorization/        # Abstract definition of authorization
  │     └── claimTypes/           # Default names for security claims, constants
  ├── server/                  # Abstract definition of HTTP servers
  └── websockets/              # Abstract definition of WebSocket components
```

### Documentation
* [API Reference](https://pkg.go.dev/github.com/go-netcore/abs#pkg-overview)
* [Guide](http://doc.go-netcore.net/en/abs)

### Subpackage Navigation
* [configuration](configuration/README.md)
* [hosting](hosting/README.md)
* [http](http/README.md)
* [routing](routing/README.md)
* [security](security/README.md)
* [server](server/README.md)
* [websockets](websockets/README.md)