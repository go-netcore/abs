// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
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

func (t *MiddlewareFactory) Ctor() {}

func (t *MiddlewareFactory) Create(services core.IServiceProvider, typ core.Type, args ...any) IMiddleware {
	return services.CreateInstance(typ, args...).(IMiddleware)
}
