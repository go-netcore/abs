// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package features

import "crypto/tls"

// IHttp2HelloFeature for handshake of HTTP2 'Hello'.
type IHttp2HelloFeature interface {
	Get() *tls.ClientHelloInfo
}
