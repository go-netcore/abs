// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package hosting

import "github.com/go-netcore/core/threading"

// IHostLifetime controls when a host is considered started and coordinates
// its graceful shutdown process.
type IHostLifetime interface {
	// WaitForStartAsync waits until the host can be considered started,
	// such as by starting hosted services. The supplied token can cancel
	// the wait.
	WaitForStartAsync(*threading.CancellationToken) threading.Task
	// StopAsync gracefully stops the host and its hosted services. The
	// supplied token can cancel the stop operation.
	StopAsync(*threading.CancellationToken) threading.Task
}
