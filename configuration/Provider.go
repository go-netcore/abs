// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package configuration

import "fmt"
import (
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/logging"
)

type Provider struct {
	_data  map[string]any
	Logger logging.ILogger
	_name  string
}

func (t *Provider) Ctor() {
	t._data = make(map[string]any)
	t.Logger = core.New[*logging.Logger]()
}

func (t *Provider) Ctor_(logger logging.ILogger) {
	t._data = make(map[string]any)
	t.Logger = logger
}

func (t *Provider) Data() core.Property[map[string]any] {
	return core.PropertyFactory(func() map[string]any { return t._data }, func(s map[string]any) { t._data = s })
}

func (t *Provider) Name() string {
	return t._name
}

func (t *Provider) TryGet(key string) (any, bool) {
	v, o := t._data[key]
	return v, o
}

func (t *Provider) Set(key string, value string) { t._data[key] = value }

func (t *Provider) MakeMap(source map[string]any) {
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
				t._data[rkey] = rva
			}
		} else {
			t._data[k] = v
			break
		}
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
			key += value + ":" + k.(string)
			ar := t.makeValue(v, key)
			for ak, av := range ar {
				r[ak] = av
			}
			p[k.(string)] = v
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
