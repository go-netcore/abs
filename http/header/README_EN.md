# HTTP Header Abstractions and Defaults

<div align="left">

[中文](README.md) | English

</div>

`header` provides common HTTP header names, a header-access contract, and a concurrency-safe default implementation.

## Contents

- `IHeader` adds, replaces, reads, and removes headers and supports multi-value and property-style access.
- `DefaultHeader` and `NewDefaultHeader` protect header storage with an internal read/write lock.
- Constants cover standard headers, CORS, HTTP/2 pseudo-headers, WebSockets, tracing, and common security headers.
- Helpers validate and normalize headers such as Cookie and Content-Length.

`Store` and `Values` return copies so callers cannot bypass synchronization by mutating the internal map or slices. Whether a header remains mutable after response start is decided by the HTTP implementation.

[API Reference](https://pkg.go.dev/github.com/go-netcore/abs/http/header)
