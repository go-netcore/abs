// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

// Package http defines the core contracts of the HTTP processing pipeline.
//
// IApplicationBuilder builds middleware pipelines from RequestHandler
// delegates. IMiddleware provides the object-middleware form. IHttpContext
// groups the request, response, connection, session, request services,
// features, user identity, and request-scoped items.
//
// IHttpRequest and IHttpResponse model HTTP messages. IHttpContextFactory
// creates contexts, and IHttpApplication represents an executable HTTP
// application consumed by a server implementation.
//
// IHttpContext.ToStd returns standard-library request and response adapters for
// interoperability with components that accept *http.Request and
// http.ResponseWriter. IHttpStandardResponse forwards writes and headers to the
// framework response and exposes Loaded and CommitHeaders so callers can manage
// completion and hijacked connections without implicit lifecycle changes.
//
// Cookie, header, form, session, feature, method, token, and status helpers are
// available in subpackages. Concrete implementations are responsible for
// parsing, connection management, concurrency safety, and resource disposal.
//
// # Core Objects
//
//	IApplicationBuilder
//	RequestHandler
//	IMiddleware
//	IMiddlewareFactory
//	IHttpContext
//	IHttpStandardResponse
//	IHttpRequest
//	IHttpResponse
//	IHttpConnection
//	IHttpContextFactory
//	IHttpApplication
//	IBodyReader
//	IBodyWriter
package http
