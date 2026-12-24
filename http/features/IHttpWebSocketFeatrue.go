// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package features

import (
	"github.com/go-netcore/abs/websockets"
	"github.com/go-netcore/core/threading"
)

// IHttpWebSocketFeature provides methods to upgrade WebSocket protocol.
type IHttpWebSocketFeature interface {
	// IsWebSocketRequest is used to determine whether the current
	// connection is a websocket connection request.
	IsWebSocketRequest() bool
	// Options get options of websocket.
	Options() websockets.Options
	// AcceptAsync is Asynchronous method, agree to connect, return
	// websocket connection instance, return nil when connection fails.
	AcceptAsync(subProtocol ...string) threading.TaskAny[websockets.IWebSocket]
}
