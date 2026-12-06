// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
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
	Url() core.Property[*url.URL]
	Method() core.Property[methods.HttpMethod]
	Scheme() core.Property[string]
	Host() core.Property[string]
	PathBase() core.Property[string]
	Path() core.Property[string]
	Query() core.Property[map[string][]string]
	QueryString() string
	Protocol() core.Property[string]
	ProtoMajor() core.Property[int]
	ProtoMinor() core.Property[int]
	Headers() core.Property[header.IHeader]
	Stream() core.Property[IO.Stream]
	Body() core.Property[IO.Stream]
	Timestamp() core.Property[time.Time]
	Chunked() core.Property[bool]
}
