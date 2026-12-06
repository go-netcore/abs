// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

// Package header defines HTTP header access contracts and a concurrency-safe
// default implementation.
//
// IHeader provides add, set, get, multi-value, delete, and property-style
// operations. DefaultHeader protects its storage with an internal RWMutex and
// returns defensive copies from Store and Values. The package also defines
// standard, CORS, HTTP/2 pseudo-header, WebSocket, tracing, and security
// header-name constants.
//
// # Core Objects
//
//	IHeader
//	DefaultHeader
//	NewDefaultHeader
package header
