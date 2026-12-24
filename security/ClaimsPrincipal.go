// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package security

import (
	"github.com/go-netcore/abs/security/claimTypes"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/collection"
)

var defaultRoleClaimTypes = []string{claimTypes.Role, "role", "roles"}

// ClaimsPrincipal represents a security principal backed by an identity.
type ClaimsPrincipal struct {
	_identity IIdentity
}

// Ctor initializes an empty principal.
func (t *ClaimsPrincipal) Ctor() {

}

// Ctor1 initializes a principal with the specified identity.
func (t *ClaimsPrincipal) Ctor1(identity IIdentity) {
	t._identity = identity
}

// Identity returns the identity associated with the principal.
func (t *ClaimsPrincipal) Identity() IIdentity {
	return t._identity
}

// Claims returns an empty enumerable when the principal has no identity.
func (t *ClaimsPrincipal) Claims() collection.IEnumerable[*Claim] {
	if t == nil || t._identity == nil {
		return collection.AsEnumerable[*Claim]()
	}
	claims := t._identity.Claims()
	if claims == nil {
		return collection.AsEnumerable[*Claim]()
	}
	return claims
}

// IsInRole reports whether the principal has a role claim with the specified name.
func (t *ClaimsPrincipal) IsInRole(name string) bool {
	if t == nil || t._identity == nil {
		return false
	}
	roleClaimTypes := t.roleClaimTypes()
	return collection.ToList(t.Claims()).Any(func(claim *Claim) bool {
		if claim == nil || claim._value != name {
			return false
		}
		for _, claimType := range roleClaimTypes {
			if claim._type == claimType {
				return true
			}
		}
		return false
	})
}

func (t *ClaimsPrincipal) roleClaimTypes() []string {
	if identity, ok := t._identity.(interface{ RoleClaimType() string }); ok {
		if roleClaimType := identity.RoleClaimType(); roleClaimType != "" {
			return []string{roleClaimType}
		}
	}
	return defaultRoleClaimTypes
}

// FindFirst returns the first claim that matches the specified predicate, or nil if none matches.
func (t *ClaimsPrincipal) FindFirst(predicate core.Predicate[*Claim]) *Claim {
	claims := t.Claims()
	if claims.Count() == 0 {
		return nil
	}
	return collection.ToList(claims).FirstOrDefault(predicate)
}

// FindAll returns all claims that match the specified predicate.
func (t *ClaimsPrincipal) FindAll(predicate core.Predicate[*Claim]) collection.IEnumerable[*Claim] {
	claims := t.Claims()
	if claims.Count() == 0 {
		return claims
	}
	return collection.ToList(claims).Where(predicate)
}
