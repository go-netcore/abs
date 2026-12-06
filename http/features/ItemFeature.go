// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package features

import "github.com/go-netcore/core"

type ItemFeature struct {
	_items map[any]any
}

func (t *ItemFeature) Ctor() { t._items = make(map[any]any) }

func (t *ItemFeature) Ctor_(items map[any]any) {
	t._items = items
}

func (t *ItemFeature) Items() core.Property[map[any]any] {
	return core.PropertyFactory(func() map[any]any {
		return t._items
	}, func(m map[any]any) {
		t._items = m
	})
}
