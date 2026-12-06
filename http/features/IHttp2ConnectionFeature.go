// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package features

import "github.com/go-netcore/core/IO"

// IHttp2ConnectionFeature represents one HTTP/2 connection negotiation candidate.
//
// The feature is created once per accepted connection.  It is not a request
// scoped object and must not be used to share TLS ClientHello data between
// concurrent connections.
type IHttp2ConnectionFeature interface {
	// ClientHello returns the TLS ClientHello associated with this connection.
	// It can be nil for cleartext HTTP/2 connections.
	NegotiatedProtocol() string
	// Stream returns the underlying connection stream.
	Stream() IO.Stream
	// NegotiatedProtocol returns the final protocol selected by TLS ALPN, or
	// "h2c" when the connection was recognized as cleartext HTTP/2.
	// NegotiatedProtocol() string
}
