// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package features

import (
	"github.com/go-netcore/abs/http/header"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/IO"
)

// IHttpResponseFeature is feature data of response.
type IHttpResponseFeature interface {
	// StatusCode get or set status code of response.
	StatusCode() core.Property[int]
	// Headers return headers of response.
	Headers() header.IHeader
	// Body get or set body writer of response.
	Body() core.Property[IO.Stream]
	// RequestFeature is feature data of current HTTP request.
	RequestFeature() IHttpRequestFeature
}
