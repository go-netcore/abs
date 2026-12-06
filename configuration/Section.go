// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package configuration

import "encoding/json"
import (
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/logging"
)

type Section struct {
	IConfigurationProvider
	_key    string
	_value  string
	_source	any
	_logger logging.ILogger
}

func (t *Section) Ctor(root IConfigurationProvider, key string) {
	t._key = key
	t.IConfigurationProvider = root
	if v, ok := root.TryGet(key); ok {
		t._source = v
	}
	t._logger = core.New[*logging.Logger]()
	switch t._source.(type) {
	case string:
		t._value = t._source.(string)
	default:
		bytes, _ := json.Marshal(t._source)
		t._value =string(bytes)
	}
}

func (t *Section) Key() string {
	return t._key
}

func (t *Section) Value() string {
	return t._value
}

func (t *Section) GetSection(key string) IConfigurationSection {
	if v, ok := t._source.(map[string]any); ok {
		if s, o := v[key].(map[string]any); o {
			return core.New[*Section](&Provider{_name: key, _data: s}, key)
		}
	}
	return nil
}

func (t *Section) Bind(o any) {
	err := json.Unmarshal([]byte(t._value), o)
	if err != nil { t._logger.Error("bind section value error: %s\"", err.Error())}
}
