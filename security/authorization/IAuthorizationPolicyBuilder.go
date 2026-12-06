// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package authorization

import "github.com/go-netcore/core/collection/generic"

type IAuthorizationPolicyBuilder interface {
	AddRequirement(requirement IAuthorizationHandler)
	RequireAuthenticatedUser()
	RequireClaim(claimType string, allowedValues ...generic.StringValue)
	RequireRoleClaim(role ...generic.StringValue)
	RequireUserName(name string)
	Build() IAuthorizationPolicy
}
