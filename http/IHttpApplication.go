// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package http

//***************************************************************************
//* IHttpApplication
//*
//* Create by 18lii 2022-4-14
//*
//* Abstraction definition and default implementation of HTTP application
//* creation factory.
//*
//***************************************************************************

import (
	"github.com/go-netcore/abs/http/features"
	"github.com/go-netcore/core/threading"
)

// IHttpApplication provides the creation method of IHttpContext
// and processing pipeline entry point.
type IHttpApplication interface {
	// CreateContext is the method for creating an HTTP context
	// returns an instance of the IHttpContext.
	CreateContext(features features.IFeatureCollection) IHttpContext
	// ProcessRequestAsync is processing pipeline entry point,
	// the parameter is an instance of the IHttpContext.
	ProcessRequestAsync(ctx IHttpContext) threading.Task
}

// DefaultApplication is default implementation of IHttpApplication,
// this struct must be constructed by its constructor 'Ctor4Complete'.
//
// Suggest using constructor injection.
type DefaultApplication struct {
	_handler RequestHandler
	_factory IHttpContextFactory
}

func (t *DefaultApplication) Ctor() {}

func (t *DefaultApplication) Ctor_(handler RequestHandler, factory IHttpContextFactory) {
	t._handler = handler
	t._factory = factory
}

// CreateContext creating an HTTP context returns an instance of the IHttpContext.
func (t *DefaultApplication) CreateContext(feature features.IFeatureCollection) IHttpContext {
	return t._factory.Create(feature)
}

// ProcessRequestAsync handle a context instance of the IHttpContext.
func (t *DefaultApplication) ProcessRequestAsync(ctx IHttpContext) threading.Task {
	return t._handler(ctx)
}
