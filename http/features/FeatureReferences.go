// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package features

import (
	"fmt"
	"reflect"
	"sync"

	"github.com/go-netcore/core"
)

// FeatureReferences is the cache for IFeatureCollection to
// fetch instance of specified type quickly.
type FeatureReferences[T any] struct {
	_locker      sync.RWMutex
	_fetchLocker sync.Mutex
	_collection  IFeatureCollection
	_revision    int
	_generation  uint64
	// Cache holds caller-defined cached feature references used by Fetch.
	Cache T
}

func (t *FeatureReferences[T]) Ctor() {
	collection := core.New[*FeatureCollection]()
	t.CtorCollection(collection)
}

func (t *FeatureReferences[T]) CtorCollection(collection IFeatureCollection) {
	if collection == nil {
		panic("feature collection cannot be nil")
	}
	var c T
	t._locker.Lock()
	t.Cache = c
	t._collection = collection
	t._revision = collection.Revision()
	t._generation++
	t._locker.Unlock()
}

// Collection represents an instance of the referenced IFeatureCollection.
func (t *FeatureReferences[T]) Collection() IFeatureCollection {
	t._locker.RLock()
	defer t._locker.RUnlock()
	return t._collection
}

// Revision count of current collection, per call Set, revision value +1.
func (t *FeatureReferences[T]) Revision() int {
	t._locker.RLock()
	defer t._locker.RUnlock()
	return t._revision
}

// Fetch the TFeature from the instance of FeatureReferences[T],
// return the instance when the instance 'cache' is not nil,
// otherwise use delegation 'factory' to create a new instance
// and return.
func Fetch[T any, TFeature any, TState any](t *FeatureReferences[T], cached *TFeature, state TState, factory func(state TState) TFeature) TFeature {
	if t == nil {
		panic("feature references cannot be nil")
	}
	if cached == nil {
		panic("feature cache pointer cannot be nil")
	}
	for {
		t._locker.RLock()
		if t._collection == nil {
			t._locker.RUnlock()
			panic("feature references is not initialized")
		}
		collection := t._collection
		revision := t._revision
		cachedFeature := *cached
		currentRevision := collection.Revision()
		t._locker.RUnlock()

		if revision == currentRevision && !isNilValue(cachedFeature) {
			return cachedFeature
		}

		t._fetchLocker.Lock()
		feature, retry := fetchLocked(t, cached, state, factory)
		t._fetchLocker.Unlock()
		if !retry {
			return feature
		}
	}
}

func fetchLocked[T any, TFeature any, TState any](t *FeatureReferences[T], cached *TFeature, state TState, factory func(state TState) TFeature) (TFeature, bool) {
	t._locker.Lock()
	if t._collection == nil {
		t._locker.Unlock()
		panic("feature references is not initialized")
	}
	collection := t._collection
	generation := t._generation
	revision := collection.Revision()
	if t._revision != revision {
		var zeroCache T
		var zeroFeature TFeature
		t.Cache = zeroCache
		*cached = zeroFeature
		t._revision = revision
	}
	cachedFeature := *cached
	if !isNilValue(cachedFeature) {
		t._locker.Unlock()
		return cachedFeature, false
	}
	t._locker.Unlock()

	featureType := core.TypeOf[TFeature]()
	if stored := collection.Get(featureType); stored != nil {
		feature, ok := stored.(TFeature)
		if !ok {
			panic(fmt.Sprintf("feature stored for [%s] has type [%T]", featureType.FullName(), stored))
		}
		if !isNilValue(feature) {
			if !storeFetchedFeature(t, cached, collection, generation, revision, nil, feature) {
				return zero[TFeature](), true
			}
			return feature, false
		}
	}

	if factory == nil {
		if !storeFetchedFeature(t, cached, collection, generation, revision, nil, zero[TFeature]()) {
			return zero[TFeature](), true
		}
		return zero[TFeature](), false
	}

	feature := factory(state)
	if !storeFetchedFeature(t, cached, collection, generation, revision, featureType, feature) {
		return zero[TFeature](), true
	}
	return feature, false
}

func storeFetchedFeature[T any, TFeature any](t *FeatureReferences[T], cached *TFeature, collection IFeatureCollection, generation uint64, revision int, featureType core.Type, feature TFeature) bool {
	t._locker.Lock()
	defer t._locker.Unlock()
	if t._collection != collection || t._generation != generation || collection.Revision() != revision {
		return false
	}
	if featureType != nil && !isNilValue(feature) {
		setFeature(collection, featureType, feature)
	}
	*cached = feature
	t._revision = collection.Revision()
	return true
}

func setFeature(collection IFeatureCollection, typ core.Type, feature any) {
	if setter, ok := collection.(interface {
		setTrusted(core.Type, any)
	}); ok {
		setter.setTrusted(typ, feature)
		return
	}
	collection.Set(typ, feature)
}

func zero[T any]() T {
	var value T
	return value
}

func isNilValue[T any](value T) bool {
	reflected := reflect.ValueOf(value)
	if !reflected.IsValid() {
		return true
	}
	switch reflected.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return reflected.IsNil()
	default:
		return false
	}
}
