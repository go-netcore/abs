// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package features

import (
	"github.com/go-netcore/core/IO"
	"github.com/go-netcore/core/threading"
)

// IHttpUpgradeFeature update protocol for HTTP.
type IHttpUpgradeFeature interface {
	// IsUpgradableRequest reports whether the current request can be upgraded to
	// another protocol.
	IsUpgradableRequest() bool
	// Connection is the value of the 'Connection' in the HTTP header.
	Connection() []string
	// UpgradeProtocol is the value of the 'Upgrade' in the HTTP header.
	UpgradeProtocol() string
	// RequestedProtocols returns the HTTP protocol of the request that may be
	// upgraded.
	RequestedProtocols() string
	// UpgradeAsync will asynchronous upgrade of HTTP connection.
	UpgradeAsync() threading.TaskAny[IO.Stream]
}
