// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package websockets

import "github.com/go-netcore/core/threading"

// IWebSocketSupervisor defined the methods and behaviors
// for upgrading HTTP connection.
type IWebSocketSupervisor interface {
	IsWebSocketRequest() bool
	Protocols() []string
	Options() Options
	// AcceptWebSocketAsync asynchronously accepts HTTP
	// connection upgrade to websocket.
	AcceptWebSocketAsync() threading.TaskAny[IWebSocket]
}
