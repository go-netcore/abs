// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package http

import "crypto/tls"
import "github.com/go-netcore/core"

// IHttpConnection represents the information of HTTP connection
type IHttpConnection interface {
	// ConnectionId returns a property that gets or sets the unique identifier of
	// the connection.
	ConnectionId() core.Property[string]
	// RemoteIpAddress returns a property that gets or sets the remote client IP
	// address.
	RemoteIpAddress() core.Property[string]
	// RemotePort returns a property that gets or sets the remote client port.
	RemotePort() core.Property[int]
	// LocalAddress returns a property that gets or sets the local server address.
	LocalAddress() core.Property[string]
	// LocalPort returns a property that gets or sets the local server port.
	LocalPort() core.Property[int]
	// ClientCertificates returns a property that gets or sets the TLS client
	// certificates presented on the connection.
	ClientCertificates() core.Property[[]tls.Certificate]
}
