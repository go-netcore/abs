// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package features

import (
	"net/url"
	"time"
)

import (
	"github.com/go-netcore/abs/http/header"
	"github.com/go-netcore/abs/http/methods"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/IO"
)

// IHttpRequestFeature is feature data of HTTP request.
type IHttpRequestFeature interface {
	// Url returns a property that gets or sets the parsed request URL.
	Url() core.Property[*url.URL]
	// Method returns a property that gets or sets the HTTP request method.
	Method() core.Property[methods.HttpMethod]
	// Scheme returns a property that gets or sets the request scheme, such as
	// "http" or "https".
	Scheme() core.Property[string]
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
	// ProtoMajor returns a property that gets or sets the HTTP major protocol
	// version.
	ProtoMajor() core.Property[int]
	// ProtoMinor returns a property that gets or sets the HTTP minor protocol
	// version.
	ProtoMinor() core.Property[int]
	// Headers returns a property that gets or sets the request header collection.
	Headers() core.Property[header.IHeader]
	// Stream returns a property that gets or sets the underlying connection
	// stream.
	Stream() core.Property[IO.Stream]
	// Body returns a property that gets or sets the request body stream.
	Body() core.Property[IO.Stream]
	// Timestamp returns a property that gets or sets the time at which the
	// request was received.
	Timestamp() core.Property[time.Time]
	// Chunked returns a property that gets or sets whether the request body uses
	// chunked transfer encoding.
	Chunked() core.Property[bool]
}
