// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package routing

import "github.com/go-netcore/abs/http/methods"

// IEndpointDataSource represents a collection of HTTP endpoints indexed by
// request method and normalized endpoint path.
type IEndpointDataSource interface {
	// Endpoints returns the endpoint table grouped by HTTP method and normalized
	// endpoint path.
	Endpoints() map[methods.HttpMethod]map[string]IEndpoint
	// TryGetEndpoint returns the endpoint registered for the specified HTTP
	// method and normalized endpoint path. The boolean result reports whether a
	// matching endpoint exists. The path is used as an exact lookup key and is
	// not normalized.
	//
	// This is the lookup used by the request pipeline. After registration is
	// complete, implementations must allow concurrent read-only calls.
	TryGetEndpoint(method methods.HttpMethod, path string) (IEndpoint, map[string]string, bool)
}
