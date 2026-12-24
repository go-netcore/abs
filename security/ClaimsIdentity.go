// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package security

import (
	"github.com/go-netcore/abs/security/claimTypes"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/collection"
)

const (
	DefaultIssuer        string = ""
	DefaultNameClaimType string = ""
	DefaultRoleClaimType string = ""
)

var defaultNameClaimTypes = []string{
	claimTypes.Name,
	"name",
	claimTypes.PreferredUserName,
	"preferred_username",
	"unique_name",
}

// ClaimsIdentity represents a collection of claims and associated authentication metadata.
type ClaimsIdentity struct {
	_authenticationType string
	_nameType           string
	_roleType           string
	_identity           IIdentity
	_claims             collection.IEnumerable[*Claim]
	_claimIdentity      *ClaimsIdentity
}

// Ctor initializes an empty identity.
func (t *ClaimsIdentity) Ctor() {
	t._claims = collection.AsEnumerable(make([]*Claim, 0)...)
}

// Ctor1 initializes an identity with the specified authentication type.
func (t *ClaimsIdentity) Ctor1(authenticationType string) {
	t.Ctor()
	t._authenticationType = authenticationType
}

// Ctor2 initializes an identity from another identity.
func (t *ClaimsIdentity) Ctor2(identity IIdentity) {
	t.Ctor()
	t._identity = identity
}

// Ctor3 initializes an identity with the specified claims.
func (t *ClaimsIdentity) Ctor3(claims collection.IEnumerable[*Claim]) {
	t.Ctor()
	t._claims = claims
}

// Ctor4 initializes an identity with the specified claims and authentication type.
func (t *ClaimsIdentity) Ctor4(claims collection.IEnumerable[*Claim], authenticationType string) {
	t.Ctor1(authenticationType)
	t._claims = claims
}

// Ctor5 initializes an identity with the specified authentication, name, and role claim types.
func (t *ClaimsIdentity) Ctor5(authenticationType string, nameType string, roleType string) {
	t.Ctor1(authenticationType)
	t._nameType = nameType
	t._roleType = roleType
}

// Ctor6 initializes an identity with the specified claims, authentication, name, and role claim types.
func (t *ClaimsIdentity) Ctor6(claims collection.IEnumerable[*Claim], authenticationType string, nameType string, roleType string) {
	t.Ctor5(authenticationType, nameType, roleType)
	t._claims = claims
}

// Ctor7 initializes an identity with another identity and the specified claims, authentication, name, and role claim types.
func (t *ClaimsIdentity) Ctor7(identity IIdentity, claims collection.IEnumerable[*Claim], authenticationType string, nameType string, roleType string) {
	t.Ctor6(claims, authenticationType, nameType, roleType)
	t._identity = identity
}

// Ctor8 initializes an identity with the specified actor identity.
func (t *ClaimsIdentity) Ctor8(other *ClaimsIdentity) {
	t.Ctor()
	t._claimIdentity = other
}

// AuthenticationType returns the authentication type of the identity.
func (t *ClaimsIdentity) AuthenticationType() string {
	return t._authenticationType
}

// IsAuthenticated reports whether the identity has a non-empty authentication type.
func (t *ClaimsIdentity) IsAuthenticated() bool {
	return t._authenticationType != ""
}

// Name returns the value of the claim identified as the identity name.
func (t *ClaimsIdentity) Name() string {
	for _, claimType := range t.nameClaimTypes() {
		if claim := t.FindFirst(func(c *Claim) bool { return c._type == claimType }); claim != nil {
			return claim._value
		}
	}
	return ""
}

func (t *ClaimsIdentity) nameClaimTypes() []string {
	if t._nameType == "" {
		return defaultNameClaimTypes
	}
	result := []string{t._nameType}
	for _, fallback := range defaultNameClaimTypes {
		if fallback != t._nameType {
			result = append(result, fallback)
		}
	}
	return result
}

// Claims returns an empty enumerable for a zero-value identity.
func (t *ClaimsIdentity) Claims() collection.IEnumerable[*Claim] {
	if t == nil || t._claims == nil {
		return collection.AsEnumerable[*Claim]()
	}
	return t._claims
}

// Actor returns the actor identity associated with the identity.
func (t *ClaimsIdentity) Actor() *ClaimsIdentity {
	return t._claimIdentity
}

// NameClaimType returns the claim type configured for the identity name.
func (t *ClaimsIdentity) NameClaimType() string {
	return t._nameType
}

// RoleClaimType returns the claim type configured for identity roles.
func (t *ClaimsIdentity) RoleClaimType() string {
	return t._roleType
}

// FindAll returns all claims that match the specified predicate.
func (t *ClaimsIdentity) FindAll(predicate func(*Claim) bool) collection.IEnumerable[*Claim] {
	claims := t.Claims()
	if claims.Count() == 0 {
		return claims
	}
	return collection.ToList(claims).Where(predicate).AsEnumerable()
}

// FindFirst returns the first claim that matches the specified predicate, or nil if none matches.
func (t *ClaimsIdentity) FindFirst(predicate func(*Claim) bool) *Claim {
	claims := t.Claims()
	if claims.Count() == 0 {
		return nil
	}
	return collection.ToList(claims).FirstOrDefault(predicate)
}

// CompareTo returns zero when the authentication types match; otherwise, it returns -1.
func (t *ClaimsIdentity) CompareTo(target *ClaimsIdentity) int {
	if target._authenticationType == t._authenticationType {
		return 0
	}
	return -1
}

// GetHashCode returns the hash code of the runtime type.
func (t *ClaimsIdentity) GetHashCode() uint32 {
	return core.GetType(t).GetHashCode()
}

// ToString returns the authentication type of the identity.
func (t *ClaimsIdentity) ToString() string {
	return t._authenticationType
}
