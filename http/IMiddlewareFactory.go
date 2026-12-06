// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package http

//***************************************************************************
//* IMiddlewareFactory
//*
//* Create by 18lii 2022-4-16
//*
//* Create an application pipeline using middleware based on the specified
//* type of context.
//*
//***************************************************************************

import "github.com/go-netcore/core"

// IMiddlewareFactory is used to create middleware that conforms to
// the IMiddleware interface. The framework has its implementation
// built-in.
type IMiddlewareFactory interface {
	Create(core.IServiceProvider, core.Type, ...any) IMiddleware
}
