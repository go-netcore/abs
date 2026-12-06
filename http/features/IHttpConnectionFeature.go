// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package features

import (
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/IO"
)

// IHttpConnectionFeature is HTTP connection information feature data interface.
type IHttpConnectionFeature interface {
	ConnectionId() core.Property[string]
	RemoteAddress() core.Property[string]
	RemotePort() core.Property[int]
	LocalAddress() core.Property[string]
	LocalPort() core.Property[int]
	// Stream return the underlying stream of current HTTP connection.
	Stream() IO.Stream
}
