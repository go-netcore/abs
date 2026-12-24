// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package features

import "github.com/go-netcore/abs/http/cookie"

// IHttpRequestCookiesFeature is cookie feature data for HTTP request.
type IHttpRequestCookiesFeature interface {
	// Cookies represents cookie data of request for HTTP request.
	Cookies() cookie.IRequestCookies
}
