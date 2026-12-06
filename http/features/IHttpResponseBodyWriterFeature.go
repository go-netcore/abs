// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package features

// IHttpResponseBodyWriterFeature is underlying writer for response.
type IHttpResponseBodyWriterFeature interface {
	Write(p []byte) (int, error)
	Flush() error
	Close() error
}
