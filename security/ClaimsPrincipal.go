// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package security

import (
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/collection"
)

type ClaimsPrincipal struct {
	_identity IIdentity
}

func (t *ClaimsPrincipal) Ctor() {

}

func (t *ClaimsPrincipal) Ctor1(identity IIdentity) {
	t._identity = identity
}

func (t *ClaimsPrincipal) Identity() IIdentity {
	return t._identity
}

func (t *ClaimsPrincipal) Claims() collection.IEnumerable[*Claim] {
	return t._identity.Claims()
}

func (t *ClaimsPrincipal) IsInRole(name string) bool {
	return collection.ToList(t._identity.Claims()).Any(func(claim *Claim) bool {
		return claim._type == name
	})
}

func (t *ClaimsPrincipal) FindFirst(predicate core.Predicate[*Claim]) *Claim {
	return collection.ToList(t._identity.Claims()).FirstOrDefault(predicate)
}
func (t *ClaimsPrincipal) FindAll(predicate core.Predicate[*Claim]) collection.IEnumerable[*Claim] {
	return collection.ToList(t._identity.Claims()).Where(predicate)
}
