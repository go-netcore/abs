// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package http

//***************************************************************************
//*  IApplicationBuilder
//*
//*  Create by 18lii 2022-4-14
//*
//*  Basic behavior of application builder.
//*
//***************************************************************************

import (
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/threading"
)

// IApplicationBuilder configure pipeline for HTTP application.
type IApplicationBuilder interface {
	// ApplicationServices get or set dependency injection container carry by
	// the application pipeline.
	ApplicationServices() core.Property[core.IServiceProvider]
	// Properties returns a snapshot of user properties built during
	// application configuration, excluding framework-internal properties.
	Properties() map[string]any
	// SetProperty sets a user application property.
	SetProperty(key string, value any)
	// GetProperty returns the user application property for key and reports
	// whether it exists.
	GetProperty(key string) (any, bool)
	// Use the middleware delegation for HTTP pipeline.
	//
	// # Convergence type.
	Use(middleware func(next RequestHandler) RequestHandler)
	// UseAsync use the middleware delegation for HTTP pipeline.
	//
	// # Expand type.
	UseAsync(middleware func(ctx IHttpContext, next RequestHandler) threading.Task)
	// Run the pipeline endpoint delegation; After the pipeline
	// delegation is executed here, the middleware will no longer
	// be executed afterwards.
	//
	// Short-Circuit.
	Run(handler RequestHandler)
	// Map path branch for pipeline, the middleware based on path
	// matching.
	//
	// Delegate allows nesting.
	Map(path string, configure func(app IApplicationBuilder))
	// MapWhen is pipeline branch delegation based on definite predicate
	// results; When 'predicate' delegation returns true, the request will be mapped
	// to the new branch created by delegation handler.
	MapWhen(predicate func(ctx IHttpContext) bool, handler func(app IApplicationBuilder))
	// UseMiddleware uses the implementation of pipeline middleware based on the
	// IMiddleware interface, parameter 'middleware' is an instance that implements
	// the IMiddleware interface, parameter 'args' is arguments for
	// constructor of the middleware.
	UseMiddleware(middleware IMiddleware, args ...any)
	// New instance of IApplicationBuilder based on the current instance.
	New() IApplicationBuilder
	// Build the delegation as HTTP processing pipeline.
	Build() RequestHandler
}
