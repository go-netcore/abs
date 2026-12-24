// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package authorization

// IAuthorizationPolicyProvider resolves authorization policies.
type IAuthorizationPolicyProvider interface {
	// GetPolicy returns the policy identified by the specified type and name.
	GetPolicy(typ uint, policy string) IAuthorizationPolicy
}
