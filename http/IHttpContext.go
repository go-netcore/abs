// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package http

//***************************************************************************
//* Abstract definition of HTTP Context
//*
//* Create by 18lii 2022-4-14
//*
//* Description:
//* 1. Context used by HTTP message processing pipeline.
//* 2. Encapsulation of HTTP message processing flow.
//*
//***************************************************************************

import (
	"github.com/go-netcore/abs/http/features"
	"github.com/go-netcore/abs/http/session"
	"github.com/go-netcore/abs/security"
	"github.com/go-netcore/abs/websockets"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/threading"
)

// IHttpContext encapsulates all HTTP information about an
// individual HTTP request and provides operations.
type IHttpContext interface {
	Request() IHttpRequest
	Response() IHttpResponse
	Connection() IHttpConnection
	// RequestServices get or set IoC container for HTTP context
	RequestServices() core.Property[core.IServiceProvider]
	// RequestAborted get or set HTTP request abort cancellation token
	RequestAborted() core.Property[*threading.CancellationToken]
	// Session get or set HTTP session stuff.
	Session() core.Property[session.ISession]
	// Features represents metadata of feature data.
	Features() features.IFeatureCollection
	// Items 返回请求级数据的快照；修改必须通过 SetItem 和 RemoveItem，
	// 由底层 Feature 统一同步，避免并发读写 map。
	Items() map[any]any
	// GetItem 读取一个请求级数据。
	GetItem(key any) (any, bool)
	// SetItem 写入一个请求级数据。
	SetItem(key any, value any)
	// RemoveItem 删除一个请求级数据。
	RemoveItem(key any)
	// Abort current request by server.
	Abort()
	// WebSocket get an instance of websocket manager.
	WebSocket() websockets.IWebSocketSupervisor
	// User get identity verification information.
	User() core.Property[*security.ClaimsPrincipal]
}
