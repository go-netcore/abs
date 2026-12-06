// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

// Package server defines HTTP server contracts.
//
// IServer starts and stops an HTTP application. Options configures request,
// response, connection, keep-alive, and timeout limits. Server feature
// contracts expose listening addresses and TLS certificate configuration.
//
// Network listening, protocol parsing, and connection management are provided
// by the higher-level server implementation module.
//
// # Core Objects
//
//	IServer
//	Options
//	IServerAddressesFeature
//	IServerCertificateFeature
//	IServerError
package server
