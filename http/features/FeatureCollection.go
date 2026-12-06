// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package features

import (
	"sync"
)
import "github.com/go-netcore/core"

// FeatureCollection is implementation of IFeatureCollection,
// it collects object instances by specified core.Type.
type FeatureCollection struct {
	_features	map[uint32]any
	_revision 	int
	_locker		sync.Mutex
}

func (t *FeatureCollection) Ctor() {
	t._features = make(map[uint32]any)
}

// Revision count of current collection, per call Set, revision value +1.
func (t *FeatureCollection) Revision() int {
	t._locker.Lock()
	defer t._locker.Unlock()
	return t._revision
}
// Get an instance by the specified type.
func (t *FeatureCollection) Get(typ core.Type) any {
	t._locker.Lock()
	defer t._locker.Unlock()
	return t._features[typ.Guid()]
}
// Set an instance by the specified type.
func (t *FeatureCollection) Set(typ core.Type, feature any) {
	t._locker.Lock()
	defer t._locker.Unlock()
	if feature != nil && !core.GetType(feature).AssignableTo(typ) {
		panic("the feature must can assign to the key type")
	}
	t._features[typ.Guid()] = feature
	t._revision++
}
// Clone new features by current collection.
func (t *FeatureCollection) Clone() IFeatureCollection {
	fs := make(map[uint32]any)
	for k, v := range t._features {
		fs[k] = v
	}
	return &FeatureCollection{ _revision: t._revision,  _features: fs }
}

// Get is an extension method for the IFeatureCollection.Get()
func Get[T any](features IFeatureCollection) T {
	r, _ := features.Get(core.TypeOf[T]()).(T)
	return r
}
// Set is an extension method for the IFeatureCollection.Set()
func Set[TKey any](feature any, features IFeatureCollection) {
	features.Set(core.TypeOf[TKey](), feature)
}
