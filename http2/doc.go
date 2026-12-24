// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

// Package http2 defines HTTP/2 protocol contracts.
//
// It provides the client preface and preface detection, the IHttp2 stream-state
// contract, stream state values, and configurable protocol options. Concrete
// frame processing, connection management, stream scheduling, and H2C
// negotiation are implemented by the higher-level http2 module.
//
// # Core Objects
//
//	ClientPreface
//	IsClientPreface
//	IHttp2
//	StreamState
//	Options
package http2
