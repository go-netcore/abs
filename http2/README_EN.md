# HTTP/2 Abstractions

<div align="left">

[中文](README.md) | English

</div>

`http2` defines contracts for the HTTP/2 client preface, connection and stream state, and protocol options.

## Contents

- `ClientPreface`: the HTTP/2 client connection preface.
- `IsClientPreface`: checks whether a byte slice starts with a valid client preface.
- `IHttp2`: the HTTP/2 connection contract.
- `StreamState`: stream state values.
- `Options`: concurrent-stream, frame-size, header-size, window, timeout, and H2C settings.

Frame encoding, connection reuse, stream scheduling, and error handling are implemented by the higher-level `http2` module.

[API Reference](https://pkg.go.dev/github.com/go-netcore/abs/http2)
