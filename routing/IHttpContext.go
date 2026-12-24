// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package routing

import "github.com/go-netcore/abs/http"

// IHttpContext is an extension interface for http.IHttpContext
// with routing features.
type IHttpContext interface {
	http.IHttpContext
	// GetEndPoint get the endpoint in current context.
	GetEndPoint() IEndpoint
	// SetEndPoint set the endpoint in current context.
	SetEndPoint(endpoint IEndpoint)
}
