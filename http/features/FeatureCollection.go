// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package features

import (
	"sync"
	"sync/atomic"
)

import "github.com/go-netcore/core"

type featureEntry struct {
	typ   core.Type
	value any
}

// FeatureCollection is implementation of IFeatureCollection,
// it collects object instances by specified core.Type.
type FeatureCollection struct {
	_features map[uint32][]featureEntry
	_revision atomic.Int64
	_locker   sync.RWMutex
}

func (t *FeatureCollection) Ctor() {
	t._features = make(map[uint32][]featureEntry)
}

// Revision count of current collection, per call Set, revision value +1.
func (t *FeatureCollection) Revision() int {
	return int(t._revision.Load())
}

// Get an instance by the specified type.
func (t *FeatureCollection) Get(typ core.Type) any {
	if typ == nil {
		panic("feature type cannot be nil")
	}
	t._locker.RLock()
	defer t._locker.RUnlock()
	for _, entry := range t._features[typ.Guid()] {
		if sameFeatureType(entry.typ, typ) {
			return entry.value
		}
	}
	return nil
}

// Set an instance by the specified type.
func (t *FeatureCollection) Set(typ core.Type, feature any) {
	if typ == nil {
		panic("feature type cannot be nil")
	}
	if feature != nil && !core.GetType(feature).AssignableTo(typ) {
		panic("the feature must can assign to the key type")
	}
	t.setTrusted(typ, feature)
}

func (t *FeatureCollection) setTrusted(typ core.Type, feature any) {
	t._locker.Lock()
	defer t._locker.Unlock()
	guid := typ.Guid()
	for i, entry := range t._features[guid] {
		if sameFeatureType(entry.typ, typ) {
			t._features[guid][i].value = feature
			t._revision.Add(1)
			return
		}
	}
	t._features[guid] = append(t._features[guid], featureEntry{typ: typ, value: feature})
	t._revision.Add(1)
}

// Clone returns a new FeatureCollection containing the same feature entries and
// revision as the current collection.
func (t *FeatureCollection) Clone() IFeatureCollection {
	t._locker.RLock()
	defer t._locker.RUnlock()
	fs := make(map[uint32][]featureEntry, len(t._features))
	for key, entries := range t._features {
		fs[key] = append([]featureEntry(nil), entries...)
	}
	clone := &FeatureCollection{_features: fs}
	clone._revision.Store(t._revision.Load())
	return clone
}

// Get is an extension method for the IFeatureCollection.Get()
func Get[T any](features IFeatureCollection) T {
	if features == nil {
		panic("feature collection cannot be nil")
	}
	value := features.Get(core.TypeOf[T]())
	if value == nil {
		var zero T
		return zero
	}
	result, ok := value.(T)
	if !ok {
		panic("the feature stored in the collection has an unexpected type")
	}
	return result
}

// Set is an extension method for the IFeatureCollection.Set()
func Set[TKey any](feature any, features IFeatureCollection) {
	features.Set(core.TypeOf[TKey](), feature)
}

func sameFeatureType(left, right core.Type) bool {
	return left != nil && right != nil &&
		left.Guid() == right.Guid() &&
		left.ReflectionReference() == right.ReflectionReference()
}
