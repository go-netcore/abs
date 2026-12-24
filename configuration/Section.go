// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package configuration

import (
	"encoding/json"

	"github.com/go-netcore/core"
	"github.com/go-netcore/core/logging"
)

// Section is a configuration section that resolves its value from an
// IConfigurationProvider by key. Nested sections resolve through their parent
// chain so existing sections observe reloaded provider data.
type Section struct {
	_provider IConfigurationProvider
	_key      string
	_parent   *Section
	_logger   logging.ILogger
}

var _ IConfigurationSection = (*Section)(nil)

func (t *Section) Ctor(root IConfigurationProvider, key string) {
	t._key = key
	t._provider = root
	t._parent = nil
	t._logger = core.New[*logging.Logger]()
}

// Key returns the section key relative to its parent section or root provider.
func (t *Section) Key() string {
	return t._key
}

// Value returns the section value as a string. Strings are returned unchanged,
// other values are JSON-encoded, missing or nil values return "null", and
// encoding failures return an empty string.
func (t *Section) Value() string {
	value, ok := t.resolve()
	if !ok || value == nil {
		return "null"
	}
	if text, ok := value.(string); ok {
		return text
	}
	bytes, err := json.Marshal(value)
	if err != nil {
		return ""
	}
	return string(bytes)
}

// GetSection returns a child section for key when the current value is a map
// containing that key; otherwise it returns nil.
func (t *Section) GetSection(key string) IConfigurationSection {
	value, ok := t.resolve()
	if !ok {
		return nil
	}
	values, ok := value.(map[string]any)
	if !ok {
		return nil
	}
	if _, exists := values[key]; !exists {
		return nil
	}
	section := core.New[*Section](t._provider, key)
	section._parent = t
	return section
}

// Bind unmarshals the section value as JSON into obj. Decoding errors are
// logged and do not panic.
func (t *Section) Bind(o any) {
	err := json.Unmarshal([]byte(t.Value()), o)
	if err != nil {
		t._logger.Error("bind section value error: %s", err.Error())
	}
}

// resolve 每次从当前 provider 快照解析节点值；子节点沿父节点链读取，避免缓存旧数据。
func (t *Section) resolve() (any, bool) {
	if t._parent != nil {
		value, ok := t._parent.resolve()
		if !ok {
			return nil, false
		}
		values, ok := value.(map[string]any)
		if !ok {
			return nil, false
		}
		value, ok = values[t._key]
		return value, ok
	}
	if t._provider == nil {
		return nil, false
	}
	return t._provider.TryGet(t._key)
}
