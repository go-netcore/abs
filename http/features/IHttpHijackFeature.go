// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package features

import (
	"bufio"
	"net"
)

// IHttpHijackFeature used to take over the connection.
type IHttpHijackFeature interface {
	// Abort closes the underlying connection immediately.
	Abort()
	// Hijack detaches the underlying connection and returns its connection and
	// buffered reader/writer for protocol takeover.
	Hijack() (net.Conn, *bufio.ReadWriter, error)
}
