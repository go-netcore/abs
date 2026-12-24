// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package authorization

// IAuthorizationOptions defines storage and lookup for authorization policies.
type IAuthorizationOptions interface {
	// AddPolicy registers a policy built by the specified configuration callback.
	AddPolicy(name string, configure func(policy IAuthorizationPolicyBuilder))

	// Policy returns the authorization policy with the specified name.
	Policy(name string) IAuthorizationPolicy
}
