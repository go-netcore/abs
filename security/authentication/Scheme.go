// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package authentication

import (
	"github.com/go-netcore/core"
)

type Scheme struct {
	_name        string
	_dname       string
	_handlerType core.Type
}

func (t *Scheme) Ctor() {}

func (t *Scheme) Ctor_(name string, displayName string, handleType core.Type) {
	t._name = name
	t._dname = displayName
	t._handlerType = handleType
}

func (t *Scheme) Name() string {
	return t._name
}

func (t *Scheme) DisplayName() string {
	return t._dname
}

func (t *Scheme) HandleType() core.Type {
	return t._handlerType
}

func (t *Scheme) CompareTo(target *Scheme) int {
	if t._name == target._name {
		return 0
	}
	return -1
}

func (t *Scheme) GetHashCode() uint32 { return core.GetType(t).GetHashCode() }
func (t *Scheme) ToString() string    { return t._dname }
