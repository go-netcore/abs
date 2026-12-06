// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

// Package http provides core abstractions for HTTP processing.
//
// The package defines interfaces of HTTP components, and constants
// compliant with RFC 2616 specifications.
//
// Structures:
//
//  http/                        # abstract definitions of the processing pipeline
//    ├── cookie/                # cookie carried by HTTP messages
//    ├── features/              # feature data used for HTTP processing pipeline
//    ├── form/                  # form data for HTTP message
//    ├── header/                # abstract and constants of HTTP header(RFC 2616, RFC822.3.)
//    ├── lex/                   # constants for valid characters
//    ├── methods/               # constants for HTTP methods
//    ├── session/               # abstraction of HTTP session
//    └── status/                # define constants for HTTP status
//
// # Application Builder
//
// The IApplicationBuilder interface is an abstraction of the
// builder for HTTP processing pipeline.
//
// # Context
//
// The IHttpContext encapsulates all HTTP information about an
// individual HTTP request and provides operations. Constrains
// the basic form of HTTP message processing.
//
// # Middleware
//
// The IMiddleware constrains the basic form of the middleware for
// HTTP processing pipeline.
//
// # Request handler
//
// The RequestHandler is the entry point for executing pipeline
// processing flow, implemented in the form of delegation, and
// constructed by IApplicationBuilder.
//
//
// # Application
//
// The IHttpApplication is an abstraction integration specification
// for HTTP application, it's a generic interface designed for
// extension.
//
// # Core Object
//
// IApplicationBuilder,
// IHttpApplication
// IHttpContext,
// IHttpRequest,
// IHttpResponse,
// RequestHandler
// IMiddleware
package http
// @ Create by 18lii 2022-2-19
// The code in this package has been continuously modified
// between 2022-2-19 and 2025-8-8 to meet the design
// requirements.
