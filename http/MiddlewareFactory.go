// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package http

//***************************************************************************
//* MiddlewareFactory
//*
//* Create by 18lii 2023-1-19
//*
//* Default implementation of IMiddleware, create middleware instance
//* by core.Type.
//***************************************************************************

import "github.com/go-netcore/core"

// MiddlewareFactory is default implementation of the
// IMiddleware interface.
type MiddlewareFactory struct {
	_serviceProvider core.IServiceProvider
}

// Ctor initializes an empty MiddlewareFactory.
func (t *MiddlewareFactory) Ctor() {}

// Create creates a middleware instance of typ using services and args.
func (t *MiddlewareFactory) Create(services core.IServiceProvider, typ core.Type, args ...any) IMiddleware {
	return services.CreateInstance(typ, args...).(IMiddleware)
}
