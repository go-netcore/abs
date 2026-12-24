// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package http2

// ClientPreface is the fixed HTTP/2 client connection preface. It is sent
// before all binary frames for both h2c prior knowledge and TLS ALPN h2
// connections.
const ClientPreface = "PRI * HTTP/2.0\r\n\r\nSM\r\n\r\n"

// IsClientPreface reports whether buffer starts with the complete HTTP/2 client
// connection preface.
func IsClientPreface(buffer []byte) bool {
	return len(buffer) >= len(ClientPreface) &&
		string(buffer[:len(ClientPreface)]) == ClientPreface
}
