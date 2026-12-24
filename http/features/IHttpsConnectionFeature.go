// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package features

import "crypto/tls"
import "github.com/go-netcore/core"

// IHttpsConnectionFeature exposes TLS information for an HTTPS connection.
type IHttpsConnectionFeature interface {
	// ClientCertificates gets or sets the client certificate chain presented by
	// the peer. Setting a chain replaces the peer certificate view stored in
	// ConnectionState and clears certificate verification chains.
	ClientCertificates() core.Property[[]tls.Certificate]
	// ConnectionState returns a detached snapshot of the completed TLS
	// handshake, including version, cipher suite, ALPN, SNI, and peer
	// certificates when available.
	ConnectionState() tls.ConnectionState
}
