// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package features

import (
	"github.com/go-netcore/ginject"
	"unsafe"
)
import "github.com/go-netcore/core"

// FeatureReferences is the cache for IFeatureCollection to
// fetch instance of specified type quickly.
type FeatureReferences[T any] struct {
	_collection IFeatureCollection
	_revision   int
	Cache       T
}

func (t *FeatureReferences[T]) Ctor() {
	fs := &ginject.ServiceCollection{}
	fs.Ctor()
	t._collection = &FeatureCollection{ _features: make(map[uint32]any) }
	t._revision = 0
	var c T
	*(*T)(unsafe.Pointer(&t.Cache)) = c
}

func (t *FeatureReferences[T]) CtorCollection(collection IFeatureCollection) {
	var c T
	*(*T)(unsafe.Pointer(&t.Cache)) = c
	t._collection = collection
}
// Collection represents an instance of the referenced IFeatureCollection.
func (t *FeatureReferences[T]) Collection() IFeatureCollection {
	return t._collection
}
// Revision count of current collection, per call Set, revision value +1.
func (t *FeatureReferences[T]) Revision() int {
	return t._revision
}

// Fetch the TFeature from the instance of FeatureReferences[T],
// return the instance when the instance 'cache' is not nil,
// otherwise use delegation 'factory' to create a new instance
// and return.
func Fetch[T any, TFeature any, TState any](t *FeatureReferences[T], cached *TFeature, state TState, factory func(state TState) TFeature) TFeature {
	revision := t.Collection().Revision()
	flush := t.Revision() != revision
	if flush {
		var def T
		*(*T)(unsafe.Pointer(&t.Cache)) = def
	}
	if __nil(cached) {
		f := t.Collection().Get(core.TypeOf[TFeature]())
		if f != nil {
			*(*TFeature)(unsafe.Pointer(cached)) = f.(TFeature)
		}
		if __nil(cached) {
			if factory == nil {
				return *cached
			}
			*(*TFeature)(unsafe.Pointer(cached)) = factory(state)
			t._collection.Set(core.TypeOf[TFeature](), *cached)
			t._revision = t.Collection().Revision()
		} else {
			if flush {
				t._revision = revision
			}
		}
	}
	return *cached
}

// Used to determine whether an object is empty,
// implemented by assembly.
func __nil(any) bool
