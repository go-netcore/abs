// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package http

//***************************************************************************
//* HTTP message processing delegate
//*
//* Create by 18lii 2022-4-16
//*
//* The delegated form of HTTP message processing flow, used for relevant
//* processing in the request pipeline of an application.
//*
//***************************************************************************

import "github.com/go-netcore/core/threading"

// RequestHandler is a delegate representing the processing pipeline.
type RequestHandler func(ctx IHttpContext) threading.Task
