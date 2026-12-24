// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package authorization

import "github.com/go-netcore/core/collection/generic"

// IAuthorizationPolicyBuilder builds an authorization policy from requirements.
type IAuthorizationPolicyBuilder interface {
	// AddRequirement adds an authorization requirement to the policy.
	AddRequirement(requirement IAuthorizationHandler)

	// RequireAuthenticatedUser requires an authenticated user.
	RequireAuthenticatedUser()

	// RequireClaim requires a claim of the specified type with an optional set of allowed values.
	RequireClaim(claimType string, allowedValues ...generic.StringValue)

	// RequireRoleClaim requires a role claim matching one of the specified roles.
	RequireRoleClaim(role ...generic.StringValue)

	// RequireUserName requires a user with the specified name.
	RequireUserName(name string)

	// Build constructs the authorization policy.
	Build() IAuthorizationPolicy
}
