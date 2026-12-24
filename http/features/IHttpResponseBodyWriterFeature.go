// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package features

// IHttpResponseBodyWriterFeature is underlying writer for response.
type IHttpResponseBodyWriterFeature interface {
	// Write writes p to the underlying response stream.
	Write(p []byte) (int, error)
	// Flush flushes buffered response data to the underlying stream.
	Flush() error
	// Close completes writing and releases resources associated with the writer.
	Close() error
}
