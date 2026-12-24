// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package http

//***************************************************************************
//* IMiddleware
//*
//* Create by 18lii 2022-4-14
//*
//* Define middleware interfaces that can be added to the application's
//* request pipeline.
//*
//***************************************************************************

import "github.com/go-netcore/core/threading"

// IMiddleware is the specification for middleware, any class
// that implements this interface can be used as a parameter
// for the 'IApplicationBuilder.UseMiddleware' method.
type IMiddleware interface {
	// InvokeAsync is middleware execution method, automatically called by
	// HTTP processing pipeline.
	InvokeAsync(context IHttpContext, next RequestHandler) threading.Task
}
