// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package routing

import "github.com/go-netcore/abs/http"

// IEndpoint is an abstraction of the endpoint, representing accessible
// routing objects for HTTP.
type IEndpoint interface {
	// DisplayName represents endpoint identifier.
	DisplayName() string
	// RequestHandler represents the handler of endpoint.
	RequestHandler() http.RequestHandler
	// Metadata represents the metadata carried by the endpoint.
	Metadata() IEndpointMetadata
}
