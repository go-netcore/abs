// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package session

import "github.com/go-netcore/core"

// ISessionFeature exposes the current request's session through a feature
// collection.
type ISessionFeature interface {
	// Session returns a property that gets or sets the current session.
	Session() core.Property[ISession]
}
