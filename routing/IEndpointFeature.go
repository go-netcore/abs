// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package routing

import "github.com/go-netcore/core"

// IEndpointFeature is a feature data wrapper for endpoints,
// serving as feature data for endpoints in HTTP context.
type IEndpointFeature interface {
	// Endpoint get or set instance of endpoint.
	Endpoint() core.Property[IEndpoint]
}
