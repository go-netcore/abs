// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package http2

// ClientPreface 是 HTTP/2 客户端连接前言。它固定先于所有二进制帧发送，
// h2c prior knowledge 和 TLS ALPN h2 两种连接都使用同一段字节。
const ClientPreface = "PRI * HTTP/2.0\r\n\r\nSM\r\n\r\n"

// IsClientPreface 判断 buffer 是否以完整的 HTTP/2 客户端前言开头。
func IsClientPreface(buffer []byte) bool {
	return len(buffer) >= len(ClientPreface) &&
		string(buffer[:len(ClientPreface)]) == ClientPreface
}
