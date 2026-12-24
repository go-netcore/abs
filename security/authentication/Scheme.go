// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package authentication

import (
	"github.com/go-netcore/core"
)

// Scheme represents an authentication scheme and its handler type.
type Scheme struct {
	_name        string
	_dname       string
	_handlerType core.Type
}

// Ctor initializes an empty authentication scheme.
func (t *Scheme) Ctor() {}

// Ctor_ initializes an authentication scheme with the specified name, display name, and handler type.
func (t *Scheme) Ctor_(name string, displayName string, handleType core.Type) {
	t._name = name
	t._dname = displayName
	t._handlerType = handleType
}

// Name returns the name of the scheme.
func (t *Scheme) Name() string {
	return t._name
}

// DisplayName returns the display name of the scheme.
func (t *Scheme) DisplayName() string {
	return t._dname
}

// HandleType returns the handler type of the scheme.
func (t *Scheme) HandleType() core.Type {
	return t._handlerType
}

// CompareTo returns zero when the scheme names match; otherwise, it returns -1.
func (t *Scheme) CompareTo(target *Scheme) int {
	if t._name == target._name {
		return 0
	}
	return -1
}

// GetHashCode returns the hash code of the runtime type.
func (t *Scheme) GetHashCode() uint32 { return core.GetType(t).GetHashCode() }

// ToString returns the display name of the scheme.
func (t *Scheme) ToString() string { return t._dname }
