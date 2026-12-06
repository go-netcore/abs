// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

// Package abs defines the shared abstractions of the GO-NETCORE framework.
//
// The module contains interface contracts, value types, and a small number of
// reusable defaults for configuration, hosting, HTTP, routing, security,
// servers, and WebSockets. Concrete components are implemented by independent
// modules that depend on these contracts.
//
// # Requirements
//
// Go 1.21 or later and github.com/go-netcore/core v1.0.2 or a compatible
// version are required. The module itself does not start an application, host
// an HTTP server, or provide a dependency injection container.
//
// # Design rules
//
// Implementations must not import higher-level implementation modules through
// this package. The dependency direction is:
//
//	implementation modules -> abs -> core
//
// Contracts should expose behavior through interfaces rather than concrete
// implementations. The reusable types in subpackages must remain independent of
// application startup and transport-specific integration code.
//
// # Packages
//
//	configuration/            configuration sources, providers, and trees
//	hosting/                  hosts, lifetime events, and hosted services
//	http/                     HTTP pipeline, request, response, and connection contracts
//	http/cookie/              cookie parsing and writing
//	http/features/            request-scoped feature data and collections
//	http/form/                query string and form values
//	http/header/              HTTP header names and default header implementation
//	http/lex/                 HTTP token validation
//	http/methods/             HTTP method constants and helpers
//	http/session/             HTTP session contracts
//	http/status/              HTTP status codes and descriptions
//	http2/                    HTTP/2 preface, connection, and stream contracts
//	routing/                  endpoints, endpoint sources, and routing contexts
//	security/                 claims, identities, principals, and security contracts
//	security/authentication/  authentication schemes, handlers, tickets, and services
//	security/authorization/   authorization policies, handlers, and services
//	security/claimTypes/      standard claim type names
//	server/                   HTTP server and server options contracts
//	websockets/               WebSocket handshake, connection, and options contracts
package abs
