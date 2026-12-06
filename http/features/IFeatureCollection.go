// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package features

import "github.com/go-netcore/core"

// IFeatureCollection is HTTP Context Feature Data Collection Interface,
// used to carry feature data of applications/server in HTTP context instance.
type IFeatureCollection interface {
	// Revision get revised version of features
	Revision() int
	// Get feature data of a specified type
	Get(core.Type) any
	// Set feature data of a specified type
	Set(core.Type, any)
	// Clone new features by current collection
	Clone() IFeatureCollection
}
