// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package features

import "crypto/tls"
import "github.com/go-netcore/core"

// IHttpsConnectionFeature is TLS information of HTTPS connection.
type IHttpsConnectionFeature interface {
	// ClientCertificates get or set certificate of HTTPS connection.
	ClientCertificates() core.Property[[]tls.Certificate]
}
