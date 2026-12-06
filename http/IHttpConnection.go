// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package http

import "crypto/tls"
import "github.com/go-netcore/core"

// IHttpConnection represents the information of HTTP connection
type IHttpConnection interface {
	ConnectionId() core.Property[string]
	RemoteIpAddress() core.Property[string]
	RemotePort() core.Property[int]
	LocalAddress() core.Property[string]
	LocalPort()	core.Property[int]
	ClientCertificates() core.Property[[]tls.Certificate]
}
