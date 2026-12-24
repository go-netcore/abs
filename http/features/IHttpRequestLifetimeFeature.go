// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package features

import (
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/threading"
)

// IHttpRequestLifetimeFeature exposes request lifetime cancellation controls.
type IHttpRequestLifetimeFeature interface {
	// RequestAborted returns a property that gets or sets the request
	// cancellation token.
	RequestAborted() core.Property[*threading.CancellationToken]
	// Abort cancels the request lifetime token.
	Abort()
}
