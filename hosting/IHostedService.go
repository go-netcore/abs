// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package hosting

import "github.com/go-netcore/core/threading"

// IHostedService service running within the host
type IHostedService interface {
	// StartAsync start the service asynchronously.
	StartAsync(*threading.CancellationToken) threading.Task
	// StopAsync stop the service asynchronously.
	StopAsync(*threading.CancellationToken) threading.Task
}
