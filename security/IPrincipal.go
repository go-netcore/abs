// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package security

// IPrincipal defines the contract for a security principal.
type IPrincipal interface {
	// Identity returns the identity associated with the principal.
	Identity() IIdentity

	// IsInRole reports whether the principal belongs to the specified role.
	IsInRole(role string) bool
}
