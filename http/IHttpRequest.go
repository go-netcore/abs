// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package http

import (
	"io"
	"net/url"
	"time"
)
import (
	"github.com/go-netcore/abs/http/cookie"
	"github.com/go-netcore/abs/http/form"
	"github.com/go-netcore/abs/http/header"
	"github.com/go-netcore/abs/http/methods"
	"github.com/go-netcore/core"
)

// IHttpRequest encapsulates specific information
// about an individual HTTP request
type IHttpRequest interface {
	Url() core.Property[*url.URL]
	Method() core.Property[methods.HttpMethod]
	Scheme() core.Property[string]
	IsHttps() core.Property[bool]
	Host() core.Property[string]
	PathBase() core.Property[string]
	Path() core.Property[string]
	Query() core.Property[map[string][]string]
	QueryString() string
	Protocol() core.Property[string]
	Headers() header.IHeader
	Cookies() cookie.IRequestCookies
	ContentLength() core.Property[int64]
	ContentType() core.Property[[]string]
	Body() core.Property[IBodyReader]
	// BodyReader is read only attribute, unprocessed raw data stream
	// of HTTP request body, this instance is used for custom processing
	// of request body data;
	//
	// Unless there is a special need, please try to use the Body attribute as much as possible.
	BodyReader() io.ReadCloser
	HasFormContentType() bool
	Form() core.Property[form.IFormValues]
	UserAgent() core.Property[[]string]
	Timestamp() time.Time
	// IsUpgradeRequest read only attribute， indicates whether
	// the current request is an HTTP protocol upgrade request.
	IsUpgradeRequest() bool
	// EnableBodyBuffing allowed repeatedly reading the request body.
	EnableBodyBuffing()
}
