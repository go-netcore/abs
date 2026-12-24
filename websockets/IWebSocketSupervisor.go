// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package websockets

import "github.com/go-netcore/core/threading"

// IWebSocketSupervisor detects WebSocket upgrade requests and accepts them as
// WebSocket connections.
type IWebSocketSupervisor interface {
	// IsWebSocketRequest reports whether the current HTTP request is a WebSocket
	// upgrade request.
	IsWebSocketRequest() bool
	// Protocols returns the subprotocols requested by the client in the WebSocket
	// upgrade request.
	Protocols() []string
	// Options returns the options configured for the WebSocket upgrade.
	Options() Options
	// AcceptWebSocketAsync asynchronously accepts HTTP
	// connection upgrade to websocket. The subProtocols
	// arguments are the server-supported subprotocols in
	// preference order; the first protocol offered by the
	// client is selected case-sensitively. An empty list
	// leaves server subprotocol selection unconstrained.
	AcceptWebSocketAsync(subProtocols ...string) threading.TaskAny[IWebSocket]
}
