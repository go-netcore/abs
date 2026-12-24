// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package features

// IHttpLoggingFeature defines the logging print method in HTTP communication,
// and its implementation is usually defined in the implementation of HTTP servers.
type IHttpLoggingFeature interface {
	// Request log print method.
	Request(req IHttpRequestFeature)
	// Response log print method.
	Response(req IHttpRequestFeature, res IHttpResponseFeature)
}
