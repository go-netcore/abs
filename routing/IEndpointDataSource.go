// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package routing

import "github.com/go-netcore/abs/http/methods"

// IEndpointDataSource is an abstract interface for a collection
// of endpoint data.
//
// One of the basic interfaces for endpoint functionality.
type IEndpointDataSource interface {
	// Endpoints 返回端点表的完整快照。
	//
	// 实现必须保证返回的 map 不与内部状态共享，调用方可以安全修改返回值；
	// 请求期热路径应优先通过 IEndpointDataSourceLookup 做单项查询。
	Endpoints() map[methods.HttpMethod]map[string]IEndpoint
}

// IEndpointDataSourceLookup 是 IEndpointDataSource 的可选单项查询扩展。
//
// 实现该接口可以提供 O(1) 或等价复杂度的锁内查询，避免每个请求复制完整路由表。
type IEndpointDataSourceLookup interface {
	IEndpointDataSource
	// TryGetEndpoint 查找指定方法和规范化路径对应的端点。
	TryGetEndpoint(method methods.HttpMethod, path string) (IEndpoint, bool)
}
