# WebSocket Abstractions

<div align="left">

[中文](README.md) | English

</div>

`websockets` defines contracts for WebSocket handshakes, connections, message transfer, close state, and options. It also provides RFC 6455 close-status constants.

## Core Contracts

- `IWebSocketSupervisor` detects WebSocket requests and performs the upgrade.
- `IWebSocket` sends, receives, and closes messages and exposes connection state.
- `Options` configures handshake, idle, keep-alive, read/write buffers, compression, and retries.
- `WebSocketMessageType`, `WebSocketState`, and `WebSocketCloseStatus` are protocol enums.
- `ValidCloseCodes` contains valid close-status codes.

Handshake and frame processing are implemented by the higher-level `websockets` module.

[API Reference](https://pkg.go.dev/github.com/go-netcore/abs/websockets)
