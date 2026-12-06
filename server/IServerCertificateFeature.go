// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package server

import "crypto/tls"
import "github.com/go-netcore/core"

// IServerCertificateFeature is the feature data interface of the certificate
// used by the server.
type IServerCertificateFeature interface {
	CertFile() core.Property[string]
	KeyFile() core.Property[string]
	Protocols() core.Property[[]string]
	GetTlsConfig(handler func(info *tls.ClientHelloInfo) (*tls.Config, error)) (*tls.Config, error)
}
