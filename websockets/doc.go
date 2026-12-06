// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

// Package websockets defines WebSocket protocol contracts.
//
// IWebSocketSupervisor detects and upgrades WebSocket requests. IWebSocket
// sends, receives, and closes messages and reports connection state. Options
// configures handshake, idle, keep-alive, buffer, compression, and retry
// behavior. Message, state, and close-status enums follow RFC 6455.
//
// Handshake and frame processing are implemented by the higher-level
// websockets module.
//
// # Core Objects
//
//	IWebSocket
//	IWebSocketSupervisor
//	IReceiveResult
//	IWebSocketCloseError
//	Options
//	WebSocketMessageType
//	WebSocketState
//	WebSocketCloseStatus
//	ValidCloseCodes
package websockets
