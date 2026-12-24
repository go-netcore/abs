// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package features

import "github.com/go-netcore/core"

// IHttpRequestIdentifierFeature exposes an identifier used to trace a request.
type IHttpRequestIdentifierFeature interface {
	// TraceIdentifier returns a property that gets or sets the request trace
	// identifier.
	TraceIdentifier() core.Property[string]
}
