// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package features

import (
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/IO"
)

// IHttpConnectionFeature is HTTP connection information feature data interface.
type IHttpConnectionFeature interface {
	// ConnectionId returns a property that gets or sets the unique connection
	// identifier.
	ConnectionId() core.Property[string]
	// RemoteAddress returns a property that gets or sets the remote endpoint
	// address.
	RemoteAddress() core.Property[string]
	// RemotePort returns a property that gets or sets the remote endpoint port.
	RemotePort() core.Property[int]
	// LocalAddress returns a property that gets or sets the local endpoint
	// address.
	LocalAddress() core.Property[string]
	// LocalPort returns a property that gets or sets the local endpoint port.
	LocalPort() core.Property[int]
	// Stream return the underlying stream of current HTTP connection.
	Stream() IO.Stream
}
