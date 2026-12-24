// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package http

import (
	"github.com/go-netcore/abs/http/cookie"
	"github.com/go-netcore/abs/http/header"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/threading"
)

// IHttpResponse encapsulates specific information about
// an individual HTTP response.
type IHttpResponse interface {
	// StatusCode get or set HTTP status code.
	StatusCode() core.Property[int]
	// Headers returns the response header collection.
	Headers() header.IHeader
	// WriteBody writes to the response body. Before the response starts, data is
	// buffered in memory; after it starts, data is written directly to the
	// underlying stream. Direct writes are subject to connection backpressure
	// and return errors immediately.
	WriteBody(p []byte) (int, error)
	// BodyWriter is read-only attribute， original response byte stream，
	// the returned IBodyWriter instance only provides 3 methods:
	// IBodyWriter.Write IBodyWriter.Flush，IBodyWriter.Close
	// after calling this method, it will be directly operate on the underlying buffer,
	// StartAsync / CompleteAsync / WriteAsync method are invalid;
	//
	// If there is no keep-alive requirement, th IBodyWriter.Close method should be used
	// to close the connection after the response processing is completed;
	//
	// user need write full response message, including but not limited to:
	//
	// 1. status line
	//
	// 2. headers
	//
	// 3. body
	//
	// !!!WARNING!!!: If there is no special need or unfamiliarity with HTTP messages,
	// please do not make it difficult for yourself. Using the operation encapsulated
	// in the current instance is a good choice ^-^
	BodyWriter() IBodyWriter
	// ContentLength is attribute, get or set response body length, optional,
	// If not set, the value of this property will be automatically set based on the context
	ContentLength() core.Property[int64]
	// ContentType is attribute, get or set response content type;
	// automatic recognition is currently not supported, and future versions may add this feature.
	ContentType() core.Property[string]
	// Cookies returns the response cookie collection.
	Cookies() cookie.IResponseCookies
	// StartAsync start response, after calling this method, changes to StatusCode
	// and Headers will be invalid.
	StartAsync(cancellationToken *threading.CancellationToken) threading.Task
	// Redirect sets the response status code to 301 when permanent is true or
	// 302 otherwise, and sets the Location header to location.
	Redirect(location string, permanent bool)
	// WriteAsync will write the specified string into the response,
	// and after calling this method, there is no need to call StartAsync
	// or CompleteAsync again.
	WriteAsync(content, contentType, encoding string, cancellationToken *threading.CancellationToken) threading.Task
	// CompleteAsync Complete current HTTP request.
	CompleteAsync() threading.Task
	// HasStarted is read-only attribute, indicates whether response writing has started.
	HasStarted() bool
	// Request returns the request associated with the response.
	Request() IHttpRequest
	// OnStarting is response start event, This event is executed before
	// the response is actually completed after calling StartAsync()
	OnStarting(func(any) threading.Task, any)
	// OnCompleted is response complete event, This event is executed before
	// the response is actually completed after calling CompleteAsync()
	OnCompleted(callback func(any) threading.Task, state any)
}
