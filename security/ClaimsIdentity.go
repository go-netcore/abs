// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package security

import (
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/collection"
)

const (
	DefaultIssuer        string = ""
	DefaultNameClaimType string = ""
	DefaultRoleClaimType string = ""
)

type ClaimsIdentity struct {
	_authenticationType string
	_nameType           string
	_roleType      string
	_identity      IIdentity
	_claims        collection.IEnumerable[*Claim]
	_claimIdentity *ClaimsIdentity
}

func (t *ClaimsIdentity) Ctor() {
	t._claims = collection.AsEnumerable[*Claim](make([]*Claim, 0)...)
}
func (t *ClaimsIdentity) Ctor1(authenticationType string) {
	t.Ctor()
	t._authenticationType = authenticationType
}
func (t *ClaimsIdentity) Ctor2(identity IIdentity) {
	t.Ctor()
	t._identity = identity
}
func (t *ClaimsIdentity) Ctor3(claims collection.IEnumerable[*Claim]) {
	t.Ctor()
	t._claims = claims
}
func (t *ClaimsIdentity) Ctor4(claims collection.IEnumerable[*Claim], authenticationType string) {
	t.Ctor1(authenticationType)
	t._claims = claims
}
func (t *ClaimsIdentity) Ctor5(authenticationType string, nameType string, roleType string) {
	t.Ctor1(authenticationType)
	t._nameType = nameType
	t._roleType = roleType
}
func (t *ClaimsIdentity) Ctor6(claims collection.IEnumerable[*Claim], authenticationType string, nameType string, roleType string) {
	t.Ctor3(claims)
	t.Ctor5(authenticationType, nameType, roleType)
}
func (t *ClaimsIdentity) Ctor7(identity IIdentity, claims collection.IEnumerable[*Claim], authenticationType string, nameType string, roleType string) {
	t.Ctor2(identity)
	t.Ctor6(claims, authenticationType, nameType, roleType)
}
func (t *ClaimsIdentity) Ctor8(other *ClaimsIdentity) {
	t.Ctor()
	t._claimIdentity = other
}

func (t *ClaimsIdentity) AuthenticationType() string {
	return t._authenticationType
}

func (t *ClaimsIdentity) IsAuthenticated() bool {
	return t.Name() != ""
}

func (t *ClaimsIdentity) Name() string {
	claim := t.FindFirst(func(c *Claim) bool {
		return c._type == "name"
	})
	if claim != nil {
		return claim._type
	}
	return ""
}

func (t *ClaimsIdentity) Claims() collection.IEnumerable[*Claim] {
	return t._claims
}
func (t *ClaimsIdentity) Actor() *ClaimsIdentity {
	return t._claimIdentity
}

func (t *ClaimsIdentity) NameClaimType() string {
	return t._nameType
}

func (t *ClaimsIdentity) RoleClaimType() string {
	return t._roleType
}

func (t *ClaimsIdentity) FindAll(predicate func(*Claim) bool) collection.IEnumerable[*Claim] {
	return collection.ToList(t._claims).Where(predicate).AsEnumerable()
}

func (t *ClaimsIdentity) FindFirst(predicate func(*Claim) bool) *Claim {
	return collection.ToList(t._claims).FirstOrDefault(predicate)
}

func (t *ClaimsIdentity) CompareTo(target *ClaimsIdentity) int {
	if target._authenticationType == t._authenticationType {
		return 0
	}
	return -1
}

func (t *ClaimsIdentity) GetHashCode() uint32 {
	return core.GetType(t).GetHashCode()
}
func (t *ClaimsIdentity) ToString() string {
	return t._authenticationType
}
