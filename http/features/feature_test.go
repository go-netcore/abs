package features

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-netcore/core"
)

type testFeature interface {
	Value() string
}

type testFeatureImpl struct {
	value string
}

func (f *testFeatureImpl) Value() string { return f.value }

type otherTestFeature interface {
	Other() string
}

type otherTestFeatureImpl struct {
	value string
}

func (f *otherTestFeatureImpl) Other() string { return f.value }

func TestFeatureCollectionSetGetCloneAndRevision(t *testing.T) {
	collection := core.New[*FeatureCollection]()
	original := &testFeatureImpl{value: "original"}

	Set[testFeature](original, collection)
	if got := Get[testFeature](collection); got != original {
		t.Fatalf("Get returned %v, want original feature", got)
	}
	revision := collection.Revision()
	if revision != 1 {
		t.Fatalf("Revision() = %d, want 1", revision)
	}

	clone := collection.Clone()
	if got := Get[testFeature](clone); got != original {
		t.Fatalf("clone returned %v, want original feature", got)
	}
	replacement := &testFeatureImpl{value: "replacement"}
	Set[testFeature](replacement, collection)
	if got := Get[testFeature](clone); got != original {
		t.Fatalf("clone was modified through the original collection: %v", got)
	}
	if got := Get[testFeature](collection); got != replacement {
		t.Fatalf("collection did not receive replacement: %v", got)
	}
	if collection.Revision() <= clone.Revision() {
		t.Fatalf("revision did not increase: clone=%d current=%d", clone.Revision(), collection.Revision())
	}
}

func TestFeatureCollectionValidation(t *testing.T) {
	collection := core.New[*FeatureCollection]()

	assertFeaturePanics(t, func() { collection.Get(nil) })
	assertFeaturePanics(t, func() { collection.Set(nil, &testFeatureImpl{}) })
	assertFeaturePanics(t, func() {
		collection.Set(core.TypeOf[testFeature](), struct{}{})
	})
	assertFeaturePanics(t, func() { Get[testFeature](nil) })
}

func TestFeatureOverlayLocalOverrideAndClone(t *testing.T) {
	base := core.New[*FeatureCollection]()
	original := &testFeatureImpl{value: "base"}
	Set[testFeature](original, base)

	overlay := &FeatureOverlay{}
	overlay.Ctor_(base)
	if got := Get[testFeature](overlay); got != original {
		t.Fatalf("overlay base value = %v, want original", got)
	}

	replacement := &testFeatureImpl{value: "request"}
	Set[testFeature](replacement, overlay)
	if got := Get[testFeature](overlay); got != replacement {
		t.Fatalf("overlay local value = %v, want replacement", got)
	}
	if got := Get[testFeature](base); got != original {
		t.Fatalf("overlay write changed base value: %v", got)
	}
	if overlay.Revision() <= base.Revision() {
		t.Fatalf("overlay revision = %d, want > base revision %d", overlay.Revision(), base.Revision())
	}

	clone := overlay.Clone()
	if got := Get[testFeature](clone); got != replacement {
		t.Fatalf("overlay clone value = %v, want replacement", got)
	}
	Set[testFeature](&testFeatureImpl{value: "clone-only"}, overlay)
	if got := Get[testFeature](clone); got != replacement {
		t.Fatalf("overlay clone was changed through original: %v", got)
	}

	overlay.Set(core.TypeOf[testFeature](), nil)
	if got := overlay.Get(core.TypeOf[testFeature]()); got != nil {
		t.Fatalf("locally stored nil did not mask base value: %v", got)
	}
	overlay.Reset()
	if overlay.Get(core.TypeOf[testFeature]()) != nil || overlay.Revision() != 0 {
		t.Fatal("overlay Reset retained state")
	}
}

func TestFeatureOverlaySealFreezesSnapshotAndCopiesOnWrite(t *testing.T) {
	base := core.New[*FeatureCollection]()
	baseFeature := &testFeatureImpl{value: "base"}
	baseOther := &otherTestFeatureImpl{value: "base-other"}
	Set[testFeature](baseFeature, base)
	Set[otherTestFeature](baseOther, base)

	overlay := &FeatureOverlay{}
	overlay.Ctor_(base)
	localFeature := &testFeatureImpl{value: "local"}
	localOther := &otherTestFeatureImpl{value: "local-other"}
	Set[testFeature](localFeature, overlay)
	Set[otherTestFeature](localOther, overlay)

	revision := overlay.Revision()
	overlay.Seal()
	if got := overlay.Revision(); got != revision {
		t.Fatalf("Seal changed revision: got %d, want %d", got, revision)
	}
	overlay.Seal()
	if got := overlay.Revision(); got != revision {
		t.Fatalf("repeated Seal changed revision: got %d, want %d", got, revision)
	}
	if got := Get[testFeature](overlay); got != localFeature {
		t.Fatalf("sealed overlay local value = %v, want local feature", got)
	}
	if got := Get[otherTestFeature](overlay); got != localOther {
		t.Fatalf("sealed overlay other value = %v, want local other feature", got)
	}

	clone := overlay.Clone()
	replacement := &testFeatureImpl{value: "replacement"}
	Set[testFeature](replacement, overlay)
	if got := overlay.Revision(); got != revision+1 {
		t.Fatalf("post-seal Set revision = %d, want %d", got, revision+1)
	}
	if got := Get[testFeature](overlay); got != replacement {
		t.Fatalf("post-seal replacement = %v, want replacement", got)
	}
	if got := Get[otherTestFeature](overlay); got != localOther {
		t.Fatalf("post-seal copy-on-write lost other feature: %v", got)
	}
	if got := Get[testFeature](clone); got != localFeature {
		t.Fatalf("post-seal Set mutated earlier clone: %v", got)
	}
	if got := Get[testFeature](base); got != baseFeature {
		t.Fatalf("post-seal Set mutated base: %v", got)
	}

	overlay.Seal()
	if got := overlay.Revision(); got != revision+1 {
		t.Fatalf("repeated post-seal Seal changed revision: got %d, want %d", got, revision+1)
	}
	if got := Get[testFeature](overlay); got != replacement {
		t.Fatalf("repeated post-seal Seal lost replacement: %v", got)
	}

	overlay.Set(core.TypeOf[testFeature](), nil)
	if got := overlay.Get(core.TypeOf[testFeature]()); got != nil {
		t.Fatalf("post-seal nil did not mask base value: %v", got)
	}
	if got := overlay.Revision(); got != revision+2 {
		t.Fatalf("post-seal nil revision = %d, want %d", got, revision+2)
	}
	if got := Get[testFeature](base); got != baseFeature {
		t.Fatalf("post-seal nil mutated base: %v", got)
	}
	if got := Get[testFeature](clone); got != localFeature {
		t.Fatalf("post-seal nil mutated earlier clone: %v", got)
	}

	cloneAfterSeal := overlay.Clone()
	cloneReplacement := &testFeatureImpl{value: "clone-only"}
	Set[testFeature](cloneReplacement, cloneAfterSeal)
	if got := overlay.Get(core.TypeOf[testFeature]()); got != nil {
		t.Fatalf("clone write leaked into sealed overlay: %v", got)
	}
	if got := Get[testFeature](cloneAfterSeal); got != cloneReplacement {
		t.Fatalf("clone write = %v, want clone replacement", got)
	}

	overlay.Reset()
	if overlay.Get(core.TypeOf[testFeature]()) != nil || overlay.Revision() != 0 {
		t.Fatal("sealed overlay Reset retained state")
	}
	overlay.Ctor_(base)
	if got := Get[testFeature](overlay); got != baseFeature {
		t.Fatalf("overlay reuse after Reset = %v, want base feature", got)
	}
}

func TestFeatureCollectionConcurrentAccessAndClone(t *testing.T) {
	collection := core.New[*FeatureCollection]()

	var wait sync.WaitGroup
	for worker := 0; worker < 8; worker++ {
		wait.Add(1)
		go func(worker int) {
			defer wait.Done()
			for i := 0; i < 200; i++ {
				Set[testFeature](&testFeatureImpl{value: "value"}, collection)
				_ = Get[testFeature](collection)
				_ = collection.Revision()
				clone := collection.Clone()
				_ = Get[testFeature](clone)
			}
		}(worker)
	}
	wait.Wait()

	if collection.Revision() != 8*200 {
		t.Fatalf("Revision() = %d, want %d", collection.Revision(), 8*200)
	}
}

func TestFeatureOverlayConcurrentAccessAndClone(t *testing.T) {
	base := core.New[*FeatureCollection]()
	overlay := &FeatureOverlay{}
	overlay.Ctor_(base)

	const workers = 8
	const iterations = 200
	var wait sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		wait.Add(1)
		go func(worker int) {
			defer wait.Done()
			for i := 0; i < iterations; i++ {
				Set[testFeature](&testFeatureImpl{value: "overlay"}, overlay)
				_ = Get[testFeature](overlay)
				_ = overlay.Revision()
				clone := overlay.Clone()
				_ = Get[testFeature](clone)
			}
		}(worker)
	}
	wait.Wait()

	wantRevision := 0 + workers*iterations
	if overlay.Revision() != wantRevision {
		t.Fatalf("overlay Revision() = %d, want %d", overlay.Revision(), wantRevision)
	}
	if clone := overlay.Clone(); clone.Revision() != wantRevision {
		t.Fatalf("overlay clone Revision() = %d, want %d", clone.Revision(), wantRevision)
	}
}

func TestFeatureOverlayConcurrentSealReadsAndWrites(t *testing.T) {
	base := core.New[*FeatureCollection]()
	overlay := &FeatureOverlay{}
	overlay.Ctor_(base)

	const workers = 8
	const iterations = 200
	var wait sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for i := 0; i < iterations; i++ {
				Set[testFeature](&testFeatureImpl{value: "overlay"}, overlay)
				_ = Get[testFeature](overlay)
				_ = overlay.Revision()
				clone := overlay.Clone()
				_ = Get[testFeature](clone)
			}
		}()
	}
	wait.Add(1)
	go func() {
		defer wait.Done()
		for i := 0; i < iterations*2; i++ {
			overlay.Seal()
			_ = Get[testFeature](overlay)
			_ = overlay.Revision()
		}
	}()
	wait.Wait()

	wantRevision := workers * iterations
	if got := overlay.Revision(); got != wantRevision {
		t.Fatalf("overlay Revision() = %d, want %d", got, wantRevision)
	}
	if clone := overlay.Clone(); clone.Revision() != wantRevision {
		t.Fatalf("overlay clone Revision() = %d, want %d", clone.Revision(), wantRevision)
	}
}

type referenceCache struct {
	Feature testFeature
	Pointer *testFeatureImpl
}

func TestFetchCachesInterfaceFeatureAndRefreshesOnRevision(t *testing.T) {
	reference := core.New[*FeatureReferences[referenceCache]]()
	var calls atomic.Int32
	factory := func(state string) testFeature {
		calls.Add(1)
		return &testFeatureImpl{value: state}
	}

	first := Fetch(reference, &reference.Cache.Feature, "first", factory)
	if first == nil || first.Value() != "first" || calls.Load() != 1 {
		t.Fatalf("unexpected first fetch: value=%v calls=%d", first, calls.Load())
	}
	second := Fetch(reference, &reference.Cache.Feature, "second", factory)
	if second != first || calls.Load() != 1 {
		t.Fatalf("cache was not reused: value=%v calls=%d", second, calls.Load())
	}

	external := &testFeatureImpl{value: "external"}
	reference.Collection().Set(core.TypeOf[testFeature](), external)
	third := Fetch(reference, &reference.Cache.Feature, "third", factory)
	if third != external || calls.Load() != 1 {
		t.Fatalf("revision did not refresh from collection: value=%v calls=%d", third, calls.Load())
	}
}

func TestFetchAfterFeatureOverlaySealRefreshesRevision(t *testing.T) {
	overlay := &FeatureOverlay{}
	overlay.Ctor_(core.New[*FeatureCollection]())
	overlay.Seal()

	reference := core.New[*FeatureReferences[referenceCache]]()
	reference.CtorCollection(overlay)
	var calls atomic.Int32
	factory := func(state string) testFeature {
		calls.Add(1)
		return &testFeatureImpl{value: state}
	}

	first := Fetch(reference, &reference.Cache.Feature, "sealed", factory)
	if first == nil || first.Value() != "sealed" || calls.Load() != 1 {
		t.Fatalf("unexpected sealed fetch: value=%v calls=%d", first, calls.Load())
	}
	if got := overlay.Revision(); got != 1 {
		t.Fatalf("sealed overlay revision after fetch = %d, want 1", got)
	}
	if got := overlay.Get(core.TypeOf[testFeature]()); got != first {
		t.Fatalf("sealed fetch did not publish feature: %v", got)
	}

	second := Fetch(reference, &reference.Cache.Feature, "ignored", factory)
	if second != first || calls.Load() != 1 {
		t.Fatalf("sealed cache was not reused: value=%v calls=%d", second, calls.Load())
	}

	external := &testFeatureImpl{value: "external"}
	overlay.Set(core.TypeOf[testFeature](), external)
	if got := overlay.Revision(); got != 2 {
		t.Fatalf("sealed overlay revision after Set = %d, want 2", got)
	}
	third := Fetch(reference, &reference.Cache.Feature, "ignored", factory)
	if third != external || calls.Load() != 1 {
		t.Fatalf("sealed revision did not refresh cache: value=%v calls=%d", third, calls.Load())
	}
}

func TestFetchTreatsTypedNilAsMissing(t *testing.T) {
	reference := core.New[*FeatureReferences[referenceCache]]()
	reference.Cache.Feature = (*testFeatureImpl)(nil)

	var calls atomic.Int32
	value := Fetch(reference, &reference.Cache.Feature, "created", func(state string) testFeature {
		calls.Add(1)
		return &testFeatureImpl{value: state}
	})
	if value == nil || value.Value() != "created" || calls.Load() != 1 {
		t.Fatalf("typed nil was not treated as missing: value=%v calls=%d", value, calls.Load())
	}
}

func TestFetchReturnsZeroWhenFeatureIsMissingAndFactoryIsNil(t *testing.T) {
	reference := core.New[*FeatureReferences[referenceCache]]()
	if value := Fetch(reference, &reference.Cache.Pointer, "unused", nil); value != nil {
		t.Fatalf("missing feature returned %v, want nil", value)
	}
}

func TestFetchConcurrentFirstCallCreatesOnce(t *testing.T) {
	reference := core.New[*FeatureReferences[referenceCache]]()
	var calls atomic.Int32
	factory := func(state int) testFeature {
		calls.Add(1)
		_ = reference.Collection().Revision()
		time.Sleep(10 * time.Millisecond)
		return &testFeatureImpl{value: "created"}
	}

	const workers = 64
	var wait sync.WaitGroup
	wait.Add(workers)
	for worker := 0; worker < workers; worker++ {
		go func(worker int) {
			defer wait.Done()
			value := Fetch(reference, &reference.Cache.Feature, worker, factory)
			if value == nil || value.Value() != "created" {
				t.Errorf("unexpected value: %v", value)
			}
		}(worker)
	}
	wait.Wait()

	if calls.Load() != 1 {
		t.Fatalf("factory executed %d times, want 1", calls.Load())
	}
}

func TestFetchAllowsFactoryToReadCollection(t *testing.T) {
	reference := core.New[*FeatureReferences[referenceCache]]()

	done := make(chan testFeature, 1)
	go func() {
		done <- Fetch(reference, &reference.Cache.Feature, "created", func(state string) testFeature {
			if reference.Collection() == nil {
				t.Error("factory observed a nil collection")
			}
			return &testFeatureImpl{value: state}
		})
	}()

	select {
	case feature := <-done:
		if feature == nil || feature.Value() != "created" {
			t.Fatalf("unexpected feature: %v", feature)
		}
	case <-time.After(time.Second):
		t.Fatal("Fetch deadlocked while the factory read Collection()")
	}
}

func TestFetchDiscardsFactoryResultWhenRevisionChanges(t *testing.T) {
	reference := core.New[*FeatureReferences[referenceCache]]()

	factoryStarted := make(chan struct{})
	releaseFactory := make(chan struct{})
	done := make(chan testFeature, 1)
	go func() {
		done <- Fetch(reference, &reference.Cache.Feature, "factory", func(state string) testFeature {
			close(factoryStarted)
			<-releaseFactory
			return &testFeatureImpl{value: state}
		})
	}()

	select {
	case <-factoryStarted:
	case <-time.After(time.Second):
		t.Fatal("factory did not start")
	}

	external := &testFeatureImpl{value: "external"}
	reference.Collection().Set(core.TypeOf[testFeature](), external)
	close(releaseFactory)

	select {
	case feature := <-done:
		if feature != external {
			t.Fatalf("Fetch returned stale factory result %v, want external feature", feature)
		}
	case <-time.After(time.Second):
		t.Fatal("Fetch did not retry after the collection revision changed")
	}
	if got := reference.Collection().Get(core.TypeOf[testFeature]()); got != external {
		t.Fatalf("collection feature = %v, want external feature", got)
	}
}

func TestFetchRejectsNilArguments(t *testing.T) {
	reference := core.New[*FeatureReferences[referenceCache]]()
	var cached *testFeatureImpl
	assertFeaturePanics(t, func() { Fetch[referenceCache, testFeatureImpl, int](nil, cached, 0, nil) })
	assertFeaturePanics(t, func() { Fetch[referenceCache, testFeatureImpl, int](reference, nil, 0, nil) })
}

func TestItemFeatureReturnsSnapshots(t *testing.T) {
	feature := core.New[*ItemFeature]()
	feature.Items().Set(map[any]any{"key": "value"})

	snapshot := feature.Items().Get()
	snapshot["key"] = "mutated"
	if got := feature.Items().Get()["key"]; got != "value" {
		t.Fatalf("Items() exposed internal map: got %q after caller mutation", got)
	}

	source := map[any]any{"key": "source"}
	feature.Ctor_(source)
	source["key"] = "mutated"
	if got := feature.Items().Get()["key"]; got != "source" {
		t.Fatalf("Ctor_ retained the source map: got %q", got)
	}

	feature.SetItem("single", "entry")
	if value, ok := feature.GetItem("single"); !ok || value != "entry" {
		t.Fatalf("GetItem(single) = %v, %v", value, ok)
	}
	feature.RemoveItem("single")
	if _, ok := feature.GetItem("single"); ok {
		t.Fatal("RemoveItem did not remove the item")
	}

	var wait sync.WaitGroup
	for worker := 0; worker < 8; worker++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for i := 0; i < 100; i++ {
				feature.Items().Set(map[any]any{"key": "value"})
				_ = feature.Items().Get()
			}
		}()
	}
	wait.Wait()
}

func assertFeaturePanics(t *testing.T, action func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	action()
}

func BenchmarkFetchCacheHit(b *testing.B) {
	reference := core.New[*FeatureReferences[referenceCache]]()
	reference.Cache.Feature = &testFeatureImpl{value: "cached"}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Fetch[referenceCache, testFeature, any](reference, &reference.Cache.Feature, nil, nil)
	}
}

func BenchmarkFeatureOverlayGetUnsealed(b *testing.B) {
	base := core.New[*FeatureCollection]()
	overlay := &FeatureOverlay{}
	overlay.Ctor_(base)
	Set[testFeature](&testFeatureImpl{value: "local"}, overlay)
	typ := core.TypeOf[testFeature]()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = overlay.Get(typ)
	}
}

func BenchmarkFeatureOverlayGetSealed(b *testing.B) {
	base := core.New[*FeatureCollection]()
	overlay := &FeatureOverlay{}
	overlay.Ctor_(base)
	Set[testFeature](&testFeatureImpl{value: "local"}, overlay)
	overlay.Seal()
	typ := core.TypeOf[testFeature]()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = overlay.Get(typ)
	}
}

func BenchmarkFeatureOverlayRevisionUnsealed(b *testing.B) {
	base := core.New[*FeatureCollection]()
	overlay := &FeatureOverlay{}
	overlay.Ctor_(base)
	Set[testFeature](&testFeatureImpl{value: "local"}, overlay)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = overlay.Revision()
	}
}

func BenchmarkFeatureOverlayRevisionSealed(b *testing.B) {
	base := core.New[*FeatureCollection]()
	overlay := &FeatureOverlay{}
	overlay.Ctor_(base)
	Set[testFeature](&testFeatureImpl{value: "local"}, overlay)
	overlay.Seal()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = overlay.Revision()
	}
}

func BenchmarkFeatureOverlaySetSealed(b *testing.B) {
	base := core.New[*FeatureCollection]()
	overlay := &FeatureOverlay{}
	overlay.Ctor_(base)
	Set[testFeature](&testFeatureImpl{value: "local"}, overlay)
	overlay.Seal()
	typ := core.TypeOf[testFeature]()
	feature := &testFeatureImpl{value: "replacement"}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		overlay.Set(typ, feature)
	}
}

func BenchmarkFeatureOverlayCloneSealed(b *testing.B) {
	base := core.New[*FeatureCollection]()
	overlay := &FeatureOverlay{}
	overlay.Ctor_(base)
	Set[testFeature](&testFeatureImpl{value: "local"}, overlay)
	overlay.Seal()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = overlay.Clone()
	}
}
