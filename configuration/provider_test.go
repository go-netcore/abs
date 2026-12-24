package configuration

import (
	"fmt"
	"sync"
	"testing"

	"github.com/go-netcore/core"
)

type testSectionProvider struct {
	Provider
}

func (t *testSectionProvider) Ctor() {
	t.Provider.Ctor()
}

func (t *testSectionProvider) Type() string { return "" }

func (t *testSectionProvider) GetSection(string) IConfigurationSection { return nil }

func (t *testSectionProvider) Load() {}

func (t *testSectionProvider) Bind(any) {}

func TestProviderMakeMapKeepsEveryScalarKey(t *testing.T) {
	provider := core.New[*Provider]()
	provider.MakeMap(map[string]any{"a": "one", "b": "two", "c": "three"})

	for key, want := range map[string]string{"a": "one", "b": "two", "c": "three"} {
		if got, ok := provider.TryGet(key); !ok || got != want {
			t.Fatalf("TryGet(%q) = (%v, %v), want %q", key, got, ok, want)
		}
	}
}

func TestProviderMakeMapExpandsNestedValues(t *testing.T) {
	provider := core.New[*Provider]()
	provider.MakeMap(map[string]any{
		"section": map[string]any{
			"name": "john",
			"nested": map[string]any{
				"value": 7,
			},
		},
		"list": []any{"a", "b"},
	})

	if value, ok := provider.TryGet("section:name"); !ok || value != "john" {
		t.Fatalf("section:name = (%v, %v)", value, ok)
	}
	if value, ok := provider.TryGet("section:nested:value"); !ok || value != 7 {
		t.Fatalf("section:nested:value = (%v, %v)", value, ok)
	}
	if value, ok := provider.TryGet("list:1"); !ok || value != "b" {
		t.Fatalf("list:1 = (%v, %v)", value, ok)
	}
	if _, ok := provider.TryGet("section"); !ok {
		t.Fatal("parent section key is missing")
	}
}

func TestProviderMakeMapReplacesPreviousSnapshot(t *testing.T) {
	provider := core.New[*Provider]()
	provider.MakeMap(map[string]any{"old": "value", "keep": "first"})
	provider.MakeMap(map[string]any{"keep": "second"})

	if _, ok := provider.TryGet("old"); ok {
		t.Fatal("reload retained a removed key")
	}
	if value, ok := provider.TryGet("keep"); !ok || value != "second" {
		t.Fatalf("keep = (%v, %v), want second", value, ok)
	}
}

func TestProviderMakeMapAcceptsNonStringNestedKeys(t *testing.T) {
	provider := core.New[*Provider]()
	provider.MakeMap(map[string]any{
		"section": map[any]any{1: "one"},
	})
	if value, ok := provider.TryGet("section:1"); !ok || value != "one" {
		t.Fatalf("section:1 = (%v, %v), want one", value, ok)
	}
}

func TestProviderDataReturnsSnapshot(t *testing.T) {
	provider := core.New[*Provider]()
	provider.MakeMap(map[string]any{"key": "value"})

	snapshot := provider.Data().Get()
	snapshot["key"] = "changed"
	snapshot["extra"] = "value"
	if value, ok := provider.TryGet("key"); !ok || value != "value" {
		t.Fatalf("snapshot mutated provider data: (%v, %v)", value, ok)
	}
	if _, ok := provider.TryGet("extra"); ok {
		t.Fatal("snapshot added a key to provider data")
	}
}

func TestProviderNestedValuesAreSnapshots(t *testing.T) {
	provider := core.New[*Provider]()
	provider.MakeMap(map[string]any{
		"section": map[string]any{"value": "original"},
		"items":   []any{"one", "two"},
	})

	sectionValue, _ := provider.TryGet("section")
	section := sectionValue.(map[string]any)
	section["value"] = "mutated"
	itemsValue, _ := provider.TryGet("items")
	items := itemsValue.([]any)
	items[0] = "mutated"

	value, ok := provider.TryGet("section")
	if !ok || value.(map[string]any)["value"] != "original" {
		t.Fatalf("nested map leaked provider state: %v", value)
	}
	value, ok = provider.TryGet("items")
	if !ok || value.([]any)[0] != "one" {
		t.Fatalf("nested slice leaked provider state: %v", value)
	}

	snapshot := provider.Data().Get()
	snapshot["section"].(map[string]any)["value"] = "snapshot"
	snapshot["items"].([]any)[0] = "snapshot"
	value, _ = provider.TryGet("section")
	if value.(map[string]any)["value"] != "original" {
		t.Fatalf("Data() nested map leaked provider state: %v", value)
	}
	value, _ = provider.TryGet("items")
	if value.([]any)[0] != "one" {
		t.Fatalf("Data() nested slice leaked provider state: %v", value)
	}
}

func TestProviderMakeMapDoesNotRetainInputNestedValues(t *testing.T) {
	provider := core.New[*Provider]()
	source := map[string]any{
		"section": map[string]any{"value": "original"},
		"items":   []any{"one"},
	}
	provider.MakeMap(source)
	source["section"].(map[string]any)["value"] = "mutated"
	source["items"].([]any)[0] = "mutated"

	value, _ := provider.TryGet("section")
	if value.(map[string]any)["value"] != "original" {
		t.Fatalf("MakeMap retained input map: %v", value)
	}
	value, _ = provider.TryGet("items")
	if value.([]any)[0] != "one" {
		t.Fatalf("MakeMap retained input slice: %v", value)
	}
}

func TestSectionNestedNavigation(t *testing.T) {
	provider := core.New[*testSectionProvider]()
	provider.Data().Set(map[string]any{
		"section": map[string]any{
			"name": "john",
			"nested": map[string]any{
				"value": 7,
			},
		},
	})

	section := core.New[*Section](provider, "section")
	nested := section.GetSection("nested")
	if nested == nil {
		t.Fatal("nested section is nil")
	}
	if nested.Key() != "nested" || nested.Value() == "" || nested.Value() == "null" {
		t.Fatalf("nested section = key %q value %q", nested.Key(), nested.Value())
	}
	bound := map[string]int{}
	nested.Bind(&bound)
	if bound["value"] != 7 {
		t.Fatalf("bound nested section = %v, want value 7", bound)
	}
}

func TestSectionRefreshesAfterProviderReplace(t *testing.T) {
	provider := core.New[*testSectionProvider]()
	provider.MakeMap(map[string]any{
		"section": map[string]any{
			"name": "john",
			"nested": map[string]any{
				"value": 7,
			},
		},
	})

	section := core.New[*Section](provider, "section")
	name := section.GetSection("name")
	nested := section.GetSection("nested")
	if name == nil || nested == nil {
		t.Fatal("initial sections are nil")
	}
	if name.Value() != "john" {
		t.Fatalf("name = %q, want john", name.Value())
	}

	provider.MakeMap(map[string]any{
		"section": map[string]any{
			"name": "jane",
			"nested": map[string]any{
				"value": 9,
			},
		},
	})

	if got := name.Value(); got != "jane" {
		t.Fatalf("name after reload = %q, want jane", got)
	}
	bound := map[string]int{}
	nested.Bind(&bound)
	if bound["value"] != 9 {
		t.Fatalf("bound nested section after reload = %v, want value 9", bound)
	}
}

func TestSectionRemovedNodeBecomesMissing(t *testing.T) {
	provider := core.New[*testSectionProvider]()
	provider.MakeMap(map[string]any{
		"section": map[string]any{
			"name":   "initial",
			"nested": map[string]any{"value": 7},
		},
	})

	section := core.New[*Section](provider, "section")
	nested := section.GetSection("nested")
	if nested == nil {
		t.Fatal("nested section is nil")
	}

	provider.MakeMap(map[string]any{
		"section": map[string]any{"name": "final"},
	})

	if got := nested.Value(); got != "null" {
		t.Fatalf("removed nested value = %q, want null", got)
	}
	if child := section.GetSection("nested"); child != nil {
		t.Fatalf("removed nested section = %#v, want nil", child)
	}
	if name := section.GetSection("name"); name == nil || name.Value() != "final" {
		t.Fatalf("remaining name section = %#v, want final", name)
	}
}

func TestSectionCtorResetsParent(t *testing.T) {
	provider := core.New[*testSectionProvider]()
	provider.Data().Set(map[string]any{
		"section": map[string]any{
			"nested": "old",
		},
		"replacement": "new",
	})

	section := core.New[*Section](provider, "section")
	nested := section.GetSection("nested")
	if nested == nil || nested.Value() != "old" {
		t.Fatalf("initial nested section = %#v, want old", nested)
	}

	nested.(*Section).Ctor(provider, "replacement")
	if got := nested.Value(); got != "new" {
		t.Fatalf("reinitialized section value = %q, want new", got)
	}
}

func TestSectionConcurrentReadAndReload(t *testing.T) {
	provider := core.New[*testSectionProvider]()
	provider.MakeMap(map[string]any{
		"section": map[string]any{
			"nested": map[string]any{"value": 0},
		},
	})
	section := core.New[*Section](provider, "section")
	nested := section.GetSection("nested")
	if nested == nil {
		t.Fatal("nested section is nil")
	}

	var wait sync.WaitGroup
	for worker := 0; worker < 4; worker++ {
		wait.Add(2)
		go func(worker int) {
			defer wait.Done()
			for i := 0; i < 200; i++ {
				provider.MakeMap(map[string]any{
					"section": map[string]any{
						"nested": map[string]any{"value": worker*1000 + i},
					},
				})
			}
		}(worker)
		go func() {
			defer wait.Done()
			for i := 0; i < 200; i++ {
				_ = section.Value()
				child := section.GetSection("nested")
				if child == nil {
					continue
				}
				_ = child.Value()
				_ = nested.Value()
				bound := map[string]int{}
				child.Bind(&bound)
			}
		}()
	}
	wait.Wait()
}

func TestProviderConcurrentReadAndReload(t *testing.T) {
	provider := core.New[*Provider]()
	provider.MakeMap(map[string]any{"key": "initial"})

	var wait sync.WaitGroup
	for worker := 0; worker < 8; worker++ {
		wait.Add(2)
		go func(worker int) {
			defer wait.Done()
			for i := 0; i < 300; i++ {
				provider.MakeMap(map[string]any{"key": fmt.Sprintf("%d-%d", worker, i)})
			}
		}(worker)
		go func() {
			defer wait.Done()
			for i := 0; i < 300; i++ {
				_, _ = provider.TryGet("key")
				_ = provider.Data().Get()
			}
		}()
	}
	wait.Wait()
}
