// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package routing

import (
	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/core"
)

// IEndpointRouteBuilderBase is the endpoint routing builder abstract
// interface definition.
//
// One of the basic interfaces for endpoint.
type IEndpointRouteBuilderBase interface {
	// DataSources get the endpoint data source.
	DataSources() IEndpointDataSource
	// ServiceProvider get the dependency injection container instance.
	ServiceProvider() core.IServiceProvider
	// CreateApplicationBuilder create application builder for
	// endpoint.
	CreateApplicationBuilder() http.IApplicationBuilder
}
