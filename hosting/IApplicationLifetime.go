// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package hosting

import "github.com/go-netcore/core/threading"

// IApplicationLifetime exposes cancellation signals for application
// lifecycle events and allows the application to request shutdown.
type IApplicationLifetime interface {
	// ApplicationStarted returns a token that is canceled when the
	// application has completed startup.
	ApplicationStarted() *threading.CancellationToken
	// ApplicationStopping returns a token that is canceled when the
	// application is requested to stop.
	ApplicationStopping() *threading.CancellationToken
	// ApplicationStopped returns a token that is canceled when the
	// application has completed shutdown.
	ApplicationStopped() *threading.CancellationToken
	// StopApplication requests a graceful shutdown of the application.
	StopApplication()
}
