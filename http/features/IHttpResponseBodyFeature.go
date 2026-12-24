// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package features

import "github.com/go-netcore/core/threading"

// IHttpResponseBodyFeature is feature data of HTTP response, defined
// the basic functions required for HTTP response.
type IHttpResponseBodyFeature interface {
	// WriteBody writes to the response body. Data written before the response
	// starts is buffered; after the response starts, data is written directly to
	// the underlying stream.
	WriteBody(p []byte) (int, error)
	// HasStarted indicates whether the response headers has been locked.
	HasStarted() bool
	// StartAsync will lock headers of response, and update the response
	// status to 'started'.
	StartAsync(cancellationToken *threading.CancellationToken) threading.Task
	// Deprecated: SendFileAsync temporarily unavailable
	SendFileAsync(path string, offset, count int64, cancellationToken *threading.CancellationToken) threading.Task
	// CompleteAsync writes the user's response data to the underlying,
	// update the response status to 'completed'.
	CompleteAsync() threading.Task
	// TakeWriter get underlying writer of response.
	TakeWriter() IHttpResponseBodyWriterFeature
}
