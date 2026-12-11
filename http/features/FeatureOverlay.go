// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package features

import (
	"sync"

	"github.com/go-netcore/core"
)

// FeatureOverlay overlays request-local features on an immutable base
// collection. It avoids cloning the base map and feature-entry slices for every
// request. Callers must not mutate the base collection after publishing it.
type FeatureOverlay struct {
	_locker       sync.RWMutex
	_base         IFeatureCollection
	_local        []featureEntry
	_revision     int
	_baseRevision int
}

// Ctor_ initializes an overlay over an immutable base collection.
func (t *FeatureOverlay) Ctor_(base IFeatureCollection) {
	if base == nil {
		panic("feature overlay base cannot be nil")
	}
	t._locker.Lock()
	t._base = base
	t._local = t._local[:0]
	t._revision = 0
	// 基础集合发布后不可变，版本号只需读取一次。
	t._baseRevision = base.Revision()
	t._locker.Unlock()
}

// Reset releases references and prepares the overlay for pooling.
func (t *FeatureOverlay) Reset() {
	if t == nil {
		return
	}
	t._locker.Lock()
	t._base = nil
	t._local = t._local[:0]
	t._revision = 0
	t._baseRevision = 0
	t._locker.Unlock()
}

// Revision returns the combined base and local revision. Equality is what the
// FeatureReferences cache uses, so a base replacement invalidates local caches.
func (t *FeatureOverlay) Revision() int {
	if t == nil {
		return 0
	}
	t._locker.RLock()
	revision := t._baseRevision + t._revision
	t._locker.RUnlock()
	return revision
}

// Get returns a local feature first. A locally stored nil masks the base value.
func (t *FeatureOverlay) Get(typ core.Type) any {
	if typ == nil {
		panic("feature type cannot be nil")
	}
	t._locker.RLock()
	for index := len(t._local) - 1; index >= 0; index-- {
		entry := t._local[index]
		if sameFeatureType(entry.typ, typ) {
			value := entry.value
			t._locker.RUnlock()
			return value
		}
	}
	base := t._base
	t._locker.RUnlock()
	if base == nil {
		return nil
	}
	return base.Get(typ)
}

// Set stores a validated request-local feature.
func (t *FeatureOverlay) Set(typ core.Type, feature any) {
	if typ == nil {
		panic("feature type cannot be nil")
	}
	if feature != nil && !core.GetType(feature).AssignableTo(typ) {
		panic("the feature must can assign to the key type")
	}
	t.setTrusted(typ, feature)
}

func (t *FeatureOverlay) setTrusted(typ core.Type, feature any) {
	t._locker.Lock()
	for index := range t._local {
		if sameFeatureType(t._local[index].typ, typ) {
			t._local[index].value = feature
			t._revision++
			t._locker.Unlock()
			return
		}
	}
	t._local = append(t._local, featureEntry{typ: typ, value: feature})
	t._revision++
	t._locker.Unlock()
}

// Clone creates an independent overlay while preserving snapshot semantics.
func (t *FeatureOverlay) Clone() IFeatureCollection {
	t._locker.RLock()
	base := t._base
	local := append([]featureEntry(nil), t._local...)
	revision := t._revision
	baseRevision := t._baseRevision
	t._locker.RUnlock()
	if base == nil {
		panic("feature overlay is not initialized")
	}
	return &FeatureOverlay{
		_base:         base.Clone(),
		_local:        local,
		_revision:     revision,
		_baseRevision: baseRevision,
	}
}
