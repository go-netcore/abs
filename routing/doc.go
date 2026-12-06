// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

// Package routing defines endpoint-based HTTP routing contracts.
//
// IEndpoint wraps an HTTP request handler together with metadata. Endpoint data
// sources expose snapshots or request-time lookup, IEndpointFeature carries the
// selected endpoint in the HTTP context, and routing IHttpContext extends the
// base HTTP context with endpoint access.
//
// Concrete route matching, parameter extraction, and endpoint execution are
// implemented by the higher-level routing module.
//
// # Core Objects
//
//	IEndpoint
//	IEndpointDataSource
//	IEndpointDataSourceLookup
//	IEndpointFeature
//	IEndpointMetadata
//	IEndpointFilter
//	IEndpointRouteBuilderBase
//	IHttpContext
package routing
