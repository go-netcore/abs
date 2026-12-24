// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package features

import "github.com/go-netcore/core/IO"

// IHttp2ConnectionFeature represents the HTTP/2 connection negotiation state for
// one accepted connection.
//
// The feature is connection-scoped, not request-scoped, and must not be shared
// between concurrent connections.
type IHttp2ConnectionFeature interface {
	// NegotiatedProtocol returns the protocol negotiated for the connection, such
	// as "h2" for TLS ALPN or "h2c" for cleartext prior knowledge.
	NegotiatedProtocol() string
	// Stream returns the underlying connection stream.
	Stream() IO.Stream
}
