// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package features

import (
	"sync"

	"github.com/go-netcore/core"
)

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

// GetItem 在 Feature 读锁内读取单项数据。
func (t *ItemFeature) GetItem(key any) (any, bool) {
	t._mu.RLock()
	defer t._mu.RUnlock()
	value, ok := t._items[key]
	return value, ok
}

// SetItem 在 Feature 写锁内写入单项数据。
func (t *ItemFeature) SetItem(key any, value any) {
	t._mu.Lock()
	defer t._mu.Unlock()
	if t._items == nil {
		t._items = make(map[any]any)
	}
	t._items[key] = value
}

// RemoveItem 在 Feature 写锁内删除单项数据。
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
