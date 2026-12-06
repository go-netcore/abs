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
	Endpoints() map[methods.HttpMethod]map[string]IEndpoint
}
