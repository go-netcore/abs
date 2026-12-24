// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package http

// IBodyWriter provides write operations for HTTP response body.
type IBodyWriter interface {
	// Write data to stream.
	Write(p []byte) (int, error)
	// Flush buffer data to the underlying.
	Flush() error
	// Close stream.
	Close() error
}
