// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package http

import "github.com/go-netcore/core/threading"

// IBodyReader provides read operations for HTTP request body.
type IBodyReader interface {
	// Read data from stream.
	Read(p []byte) (int, error)
	// ReadAsync read all data asynchronously, disregard the length of parameter 'p'.
	ReadAsync(p *[]byte, cancellationToken *threading.CancellationToken) threading.TaskAny[error]
	// ReadToEnd read all data from stream.
	ReadToEnd() ([]byte, error)
	// Seekable indicates whether the current stream instance allows resetting the read position.
	Seekable() bool
	// Seek reset the read position of the current stream instance to allow reading again.
	Seek()
}
