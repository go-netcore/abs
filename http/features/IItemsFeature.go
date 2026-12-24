// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package features

import "github.com/go-netcore/core"

// IItemFeature represents request-scoped key-value items.
type IItemFeature interface {
	// Items returns a property that gets or sets a snapshot of the request items.
	// The returned map is a copy; persist mutations through SetItem, RemoveItem,
	// or the property setter.
	Items() core.Property[map[any]any]
	// GetItem returns the item stored under key and reports whether it exists.
	GetItem(key any) (any, bool)
	// SetItem stores value under key.
	SetItem(key any, value any)
	// RemoveItem deletes the item stored under key.
	RemoveItem(key any)
}
