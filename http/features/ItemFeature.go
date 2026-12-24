// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package features

import (
	"sync"

	"github.com/go-netcore/core"
)

// ItemFeature is the default thread-safe implementation of IItemFeature.
type ItemFeature struct {
	_mu    sync.RWMutex
	_items map[any]any
}

func (t *ItemFeature) Ctor() {
	t._mu.Lock()
	defer t._mu.Unlock()
	t._items = make(map[any]any)
}

func (t *ItemFeature) Ctor_(items map[any]any) {
	t._mu.Lock()
	defer t._mu.Unlock()
	t._items = cloneItems(items)
}

// Items returns a property that gets or sets a snapshot of the request items.
// The getter and setter copy the map to isolate callers from internal state.
func (t *ItemFeature) Items() core.Property[map[any]any] {
	return core.PropertyFactory(func() map[any]any {
		t._mu.RLock()
		defer t._mu.RUnlock()
		return cloneItems(t._items)
	}, func(m map[any]any) {
		t._mu.Lock()
		defer t._mu.Unlock()
		t._items = cloneItems(m)
	})
}

// GetItem returns the item stored under key and reports whether it exists.
func (t *ItemFeature) GetItem(key any) (any, bool) {
	t._mu.RLock()
	defer t._mu.RUnlock()
	value, ok := t._items[key]
	return value, ok
}

// SetItem stores value under key.
func (t *ItemFeature) SetItem(key any, value any) {
	t._mu.Lock()
	defer t._mu.Unlock()
	if t._items == nil {
		t._items = make(map[any]any)
	}
	t._items[key] = value
}

// RemoveItem deletes the item stored under key.
func (t *ItemFeature) RemoveItem(key any) {
	t._mu.Lock()
	defer t._mu.Unlock()
	delete(t._items, key)
}

func cloneItems(items map[any]any) map[any]any {
	if items == nil {
		return make(map[any]any)
	}
	result := make(map[any]any, len(items))
	for key, value := range items {
		result[key] = value
	}
	return result
}
