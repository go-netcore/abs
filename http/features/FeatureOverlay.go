// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package features

import (
	"sync"
	"sync/atomic"

	"github.com/go-netcore/core"
)

// FeatureOverlay overlays request-local features on an immutable base
// collection. It avoids cloning the base map and feature-entry slices for every
// request. Callers must not mutate the base collection after publishing it.
type FeatureOverlay struct {
	_locker       sync.RWMutex
	_snapshot     atomic.Pointer[featureOverlaySnapshot]
	_base         IFeatureCollection
	_local        []featureEntry
	_revision     atomic.Int64
	_baseRevision atomic.Int64
}

type featureOverlaySnapshot struct {
	_base          IFeatureCollection
	_local         []featureEntry
	_baseRevision  int64
	_localRevision int64
}

func (t *featureOverlaySnapshot) get(typ core.Type) any {
	for index := len(t._local) - 1; index >= 0; index-- {
		entry := t._local[index]
		if sameFeatureType(entry.typ, typ) {
			return entry.value
		}
	}
	if t._base == nil {
		return nil
	}
	return t._base.Get(typ)
}

func (t *featureOverlaySnapshot) revision() int {
	return int(t._baseRevision + t._localRevision)
}

// Ctor_ initializes an overlay over an immutable base collection.
func (t *FeatureOverlay) Ctor_(base IFeatureCollection) {
	if base == nil {
		panic("feature overlay base cannot be nil")
	}
	t._locker.Lock()
	t._snapshot.Store(nil)
	t._base = base
	clear(t._local)
	t._local = t._local[:0]
	t._revision.Store(0)
	// 基础集合发布后不可变，版本号只需读取一次。
	t._baseRevision.Store(int64(base.Revision()))
	t._locker.Unlock()
}

// Reset releases references and prepares the overlay for pooling. Callers must
// ensure that no Get, Clone, or other access runs concurrently with Reset.
func (t *FeatureOverlay) Reset() {
	if t == nil {
		return
	}
	t._locker.Lock()
	snapshot := t._snapshot.Swap(nil)
	if snapshot != nil {
		clear(snapshot._local)
		t._local = snapshot._local[:0]
	} else {
		clear(t._local)
		t._local = t._local[:0]
	}
	t._base = nil
	t._revision.Store(0)
	t._baseRevision.Store(0)
	t._locker.Unlock()
}

// Seal publishes an immutable snapshot so subsequent Get and Revision calls can
// read without locking. Seal is idempotent; Set after Seal uses copy-on-write
// and publishes a new snapshot.
func (t *FeatureOverlay) Seal() {
	if t == nil {
		return
	}
	t._locker.Lock()
	if t._snapshot.Load() != nil {
		t._locker.Unlock()
		return
	}
	if t._base == nil {
		t._locker.Unlock()
		panic("feature overlay is not initialized")
	}
	snapshot := &featureOverlaySnapshot{
		_base:          t._base,
		_local:         t._local,
		_baseRevision:  t._baseRevision.Load(),
		_localRevision: t._revision.Load(),
	}
	t._base = nil
	t._local = nil
	t._snapshot.Store(snapshot)
	t._locker.Unlock()
}

// Revision returns the combined base and local revision. Equality is what the
// FeatureReferences cache uses, so a base replacement invalidates local caches.
func (t *FeatureOverlay) Revision() int {
	if t == nil {
		return 0
	}
	if snapshot := t._snapshot.Load(); snapshot != nil {
		return snapshot.revision()
	}
	t._locker.RLock()
	defer t._locker.RUnlock()
	if snapshot := t._snapshot.Load(); snapshot != nil {
		return snapshot.revision()
	}
	return int(t._baseRevision.Load() + t._revision.Load())
}

// Get returns a local feature first. A locally stored nil masks the base value.
func (t *FeatureOverlay) Get(typ core.Type) any {
	if typ == nil {
		panic("feature type cannot be nil")
	}
	if snapshot := t._snapshot.Load(); snapshot != nil {
		return snapshot.get(typ)
	}
	t._locker.RLock()
	if snapshot := t._snapshot.Load(); snapshot != nil {
		t._locker.RUnlock()
		return snapshot.get(typ)
	}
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
	defer t._locker.Unlock()
	if snapshot := t._snapshot.Load(); snapshot != nil {
		local := make([]featureEntry, len(snapshot._local), len(snapshot._local)+1)
		copy(local, snapshot._local)
		local = setFeatureEntry(local, typ, feature)
		t._snapshot.Store(&featureOverlaySnapshot{
			_base:          snapshot._base,
			_local:         local,
			_baseRevision:  snapshot._baseRevision,
			_localRevision: snapshot._localRevision + 1,
		})
		return
	}
	t._local = setFeatureEntry(t._local, typ, feature)
	t._revision.Add(1)
}

func setFeatureEntry(local []featureEntry, typ core.Type, feature any) []featureEntry {
	for index := range local {
		if sameFeatureType(local[index].typ, typ) {
			local[index].value = feature
			return local
		}
	}
	return append(local, featureEntry{typ: typ, value: feature})
}

// Clone creates an independent overlay while preserving snapshot semantics.
func (t *FeatureOverlay) Clone() IFeatureCollection {
	if snapshot := t._snapshot.Load(); snapshot != nil {
		return cloneOverlaySnapshot(snapshot)
	}
	t._locker.RLock()
	if snapshot := t._snapshot.Load(); snapshot != nil {
		t._locker.RUnlock()
		return cloneOverlaySnapshot(snapshot)
	}
	base := t._base
	local := append([]featureEntry(nil), t._local...)
	revision := t._revision.Load()
	baseRevision := t._baseRevision.Load()
	t._locker.RUnlock()
	if base == nil {
		panic("feature overlay is not initialized")
	}
	clone := &FeatureOverlay{
		_base:  base.Clone(),
		_local: local,
	}
	clone._revision.Store(revision)
	clone._baseRevision.Store(baseRevision)
	return clone
}

func cloneOverlaySnapshot(snapshot *featureOverlaySnapshot) IFeatureCollection {
	if snapshot._base == nil {
		panic("feature overlay is not initialized")
	}
	clone := &FeatureOverlay{
		_base:  snapshot._base.Clone(),
		_local: append([]featureEntry(nil), snapshot._local...),
	}
	clone._revision.Store(snapshot._localRevision)
	clone._baseRevision.Store(snapshot._baseRevision)
	return clone
}
