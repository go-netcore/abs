// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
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
	// Url returns a property that gets or sets the parsed request URL.
	Url() core.Property[*url.URL]
	// Method returns a property that gets or sets the HTTP request method.
	Method() core.Property[methods.HttpMethod]
	// Scheme returns a property that gets or sets the request scheme, such as
	// "http" or "https".
	Scheme() core.Property[string]
	// IsHttps returns a property that gets or sets whether the request uses
	// HTTPS.
	IsHttps() core.Property[bool]
	// Host returns a property that gets or sets the requested host, including
	// the optional port.
	Host() core.Property[string]
	// PathBase returns a property that gets or sets the base path removed from
	// the request path.
	PathBase() core.Property[string]
	// Path returns a property that gets or sets the request path.
	Path() core.Property[string]
	// Query returns a property that gets or sets the parsed query string values.
	Query() core.Property[map[string][]string]
	// QueryString returns the raw query string without the leading question mark.
	QueryString() string
	// Protocol returns a property that gets or sets the HTTP protocol version,
	// such as "HTTP/1.1".
	Protocol() core.Property[string]
	// Headers returns the request header collection.
	Headers() header.IHeader
	// Cookies returns the request cookie collection.
	Cookies() cookie.IRequestCookies
	// ContentLength returns a property that gets or sets the declared request
	// body length in bytes.
	ContentLength() core.Property[int64]
	// ContentType returns a property that gets or sets the parsed values of the
	// Content-Type header.
	ContentType() core.Property[[]string]
	// Body returns a property that gets or sets the request body reader.
	Body() core.Property[IBodyReader]
	// BodyReader is read only attribute, unprocessed raw data stream
	// of HTTP request body, this instance is used for custom processing
	// of request body data;
	//
	// Unless there is a special need, please try to use the Body attribute as much as possible.
	BodyReader() io.ReadCloser
	// HasFormContentType reports whether the request content type is supported
	// for form processing.
	HasFormContentType() bool
	// Form returns a property that gets or sets the parsed form values.
	Form() core.Property[form.IFormValues]
	// UserAgent returns a property that gets or sets the parsed values of the
	// User-Agent header.
	UserAgent() core.Property[[]string]
	// Timestamp returns the time at which the request was received.
	Timestamp() time.Time
	// IsUpgradeRequest read only attribute， indicates whether
	// the current request is an HTTP protocol upgrade request.
	IsUpgradeRequest() bool
	// EnableBodyBuffing allowed repeatedly reading the request body.
	EnableBodyBuffing()
}
