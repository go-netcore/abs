// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

// Package abs provides the basic abstractions for the GO-NETCORE framework.
//
// The package defines implementation specifications for necessary
// framework components, decoupling specific implementations from
// architectural design to provide a mechanism for expansion complying
// with the Open/Closed Principle.
//
// Avoid cyclic dependencies.
//
// # Structure:
//
//  abs/
//    ├── configuration/           # Abstract definition of application configuration components
//    ├── hosting/                 # Abstract definition of host components
//    ├── http/                    # Abstract definition of HTTP-related components
//    │     ├── cookie/               # Abstract definition and default implementation of HTTP cookies
//    │     ├── features/             # Abstract definition of data structures for HTTP communication characteristics
//    │     ├── form/                 # Abstract definition of HTTP form data
//    │     ├── header/               # Abstract definition and default implementation of HTTP headers according to RFC 2616 and RFC 822.3
//    │     ├── lex/                  # Constants and validation related to HTTP headers
//    │     ├── methods/              # Constants and validation related to HTTP request methods
//    │     ├── session/              # Abstract definition of HTTP sessions
//    │     └── status/               # Constants for HTTP status codes
//    ├── routing/                 # Abstract definition of routing components
//    ├── security/                # Provides basic credentials related to security
//    │     ├── authentication/       # Abstract definition of authentication
//    │     ├── authorization/        # Abstract definition of authorization
//    │     └── claimTypes/           # Default names for security claims, constants
//    ├── server/                  # Abstract definition of HTTP servers
//    └── websockets/              # Abstract definition of WebSocket components
//
package abs


