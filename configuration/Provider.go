// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package configuration

import (
	"fmt"
	"reflect"
	"sync"

	"github.com/go-netcore/core"
	"github.com/go-netcore/core/logging"
)

type Provider struct {
	_locker sync.RWMutex
	_data   map[string]any
	Logger  logging.ILogger
	_name   string
}

func (t *Provider) Ctor() {
	t._data = make(map[string]any)
	t.Logger = core.New[*logging.Logger]()
}

func (t *Provider) Ctor_(logger logging.ILogger) {
	t._data = make(map[string]any)
	if logger == nil {
		logger = core.New[*logging.Logger]()
	}
	t.Logger = logger
}

// Data returns a deep snapshot of the provider data. The setter also stores a
// deep snapshot, so callers cannot mutate provider state through map or slice
// aliases.
func (t *Provider) Data() core.Property[map[string]any] {
	return core.PropertyFactory(t.dataSnapshot, func(values map[string]any) {
		snapshot := cloneStringMap(values)
		t._locker.Lock()
		t._data = snapshot
		t._locker.Unlock()
	})
}

func (t *Provider) Name() string {
	return t._name
}

// TryGet returns a deep snapshot of the requested value. Mutable nested maps
// and slices are copied before they leave the provider lock.
func (t *Provider) TryGet(key string) (any, bool) {
	t._locker.RLock()
	v, exists := t._data[key]
	t._locker.RUnlock()
	if !exists {
		return nil, false
	}
	return cloneValue(v), true
}

func (t *Provider) Set(key string, value string) {
	t._locker.Lock()
	if t._data == nil {
		t._data = make(map[string]any)
	}
	t._data[key] = value
	t._locker.Unlock()
}

func (t *Provider) MakeMap(source map[string]any) {
	result := make(map[string]any)
	for k, v := range source {
		var m any
		var ok bool
		m, ok = v.(map[any]any)
		if !ok {
			m, ok = v.(map[string]any)
			if !ok {
				m, ok = v.([]any)
			}
		}
		if ok {
			rv := t.makeValue(m, k)
			for rkey, rva := range rv {
				result[rkey] = rva
			}
		} else {
			result[k] = v
		}
	}
	t._locker.Lock()
	t._data = cloneStringMap(result)
	t._locker.Unlock()
}

func (t *Provider) dataSnapshot() map[string]any {
	t._locker.RLock()
	defer t._locker.RUnlock()
	return cloneStringMap(t._data)
}

func cloneStringMap(source map[string]any) map[string]any {
	if source == nil {
		return nil
	}
	result := make(map[string]any, len(source))
	for key, value := range source {
		result[key] = cloneValue(value)
	}
	return result
}

func cloneValue(value any) any {
	if value == nil {
		return nil
	}
	switch typed := value.(type) {
	case map[string]any:
		return cloneStringMap(typed)
	case map[any]any:
		result := make(map[any]any, len(typed))
		for key, item := range typed {
			result[key] = cloneValue(item)
		}
		return result
	case []any:
		result := make([]any, len(typed))
		for index, item := range typed {
			result[index] = cloneValue(item)
		}
		return result
	}

	reflected := reflect.ValueOf(value)
	switch reflected.Kind() {
	case reflect.Map:
		result := reflect.MakeMapWithSize(reflected.Type(), reflected.Len())
		iter := reflected.MapRange()
		for iter.Next() {
			result.SetMapIndex(iter.Key(), cloneReflectValue(iter.Value()))
		}
		return result.Interface()
	case reflect.Slice:
		if reflected.IsNil() {
			return value
		}
		result := reflect.MakeSlice(reflected.Type(), reflected.Len(), reflected.Len())
		for index := 0; index < reflected.Len(); index++ {
			result.Index(index).Set(cloneReflectValue(reflected.Index(index)))
		}
		return result.Interface()
	case reflect.Array:
		result := reflect.New(reflected.Type()).Elem()
		for index := 0; index < reflected.Len(); index++ {
			result.Index(index).Set(cloneReflectValue(reflected.Index(index)))
		}
		return result.Interface()
	default:
		return value
	}
}

func cloneReflectValue(value reflect.Value) reflect.Value {
	if !value.IsValid() {
		return value
	}
	if value.Kind() == reflect.Interface {
		if value.IsNil() {
			return reflect.Zero(value.Type())
		}
		cloned := cloneValue(value.Interface())
		if cloned == nil {
			return reflect.Zero(value.Type())
		}
		return reflect.ValueOf(cloned)
	}
	switch value.Kind() {
	case reflect.Map, reflect.Slice, reflect.Array:
		cloned := cloneValue(value.Interface())
		if cloned == nil {
			return reflect.Zero(value.Type())
		}
		return reflect.ValueOf(cloned)
	default:
		return value
	}
}

func (t *Provider) makeValue(source any, value string) map[string]any {
	var key string
	r := make(map[string]any)
	p := make(map[string]any)
	switch source.(type) {
	case map[any]any:
		for k, v := range source.(map[any]any) {
			key = ""
			key += value + ":" + fmt.Sprint(k)
			ar := t.makeValue(v, key)
			for ak, av := range ar {
				r[ak] = av
			}
			p[fmt.Sprint(k)] = v
		}
		r[value] = p
	case map[string]any:
		for k, v := range source.(map[string]any) {
			key = ""
			key += value + ":" + k
			ar := t.makeValue(v, key)
			for ak, av := range ar {
				r[ak] = av
			}
			p[k] = v
		}
		r[value] = p
	case []any:
		for k, v := range source.([]any) {
			key = ""
			key += value + ":" + fmt.Sprintf("%d", k)
			mr := t.makeValue(v, key)
			for mk, mv := range mr {
				r[mk] = mv
			}
		}
		r[value] = source
	default:
		r[value] = source
	}
	return r
}
