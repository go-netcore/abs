// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

// Package features defines request-scoped HTTP feature data and collections.
//
// IFeatureCollection stores feature instances by core.Type and supports
// revisions and cloning. FeatureCollection is a concurrency-safe default
// implementation. FeatureReferences caches a typed feature and invalidates the
// cache when the underlying collection changes.
//
// Feature interfaces describe request, response, connection, authentication,
// upgrade, WebSocket, HTTP/2, logging, and static-file data. Features normally
// have request lifetime and must not be shared as mutable objects across
// requests.
//
// # Core Objects
//
//	IFeatureCollection
//	FeatureCollection
//	FeatureReferences
//	IHttpRequestFeature
//	IHttpResponseFeature
//	IHttpConnectionFeature
//	IHttpsConnectionFeature
//	IHttpAuthenticationFeature
//	IHttpUpgradeFeature
//	IHttpWebSocketFeature
//	IHttp2ConnectionFeature
//	IHttpLoggingFeature
//	IHttpStaticFileFeature
//	IServiceProviderFeature
//	IItemFeature
package features
