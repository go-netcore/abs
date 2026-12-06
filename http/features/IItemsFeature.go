// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package features

import "github.com/go-netcore/core"

type IItemFeature interface {
	// Items 返回线程安全快照；修改必须通过 Set 或单项 API 持久化。
	Items() core.Property[map[any]any]
	// GetItem 在 Feature 锁内读取单项数据。
	GetItem(key any) (any, bool)
	// SetItem 在 Feature 锁内写入单项数据。
	SetItem(key any, value any)
	// RemoveItem 在 Feature 锁内删除单项数据。
	RemoveItem(key any)
}
