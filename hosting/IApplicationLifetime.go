// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package hosting

import "github.com/go-netcore/core/threading"

// IApplicationLifetime can control application lifetime event,
// start event, started event, stopping event and stopped event
type IApplicationLifetime interface {
	ApplicationStarted() *threading.CancellationToken
	ApplicationStopping() *threading.CancellationToken
	ApplicationStopped() *threading.CancellationToken
	StopApplication()
}
