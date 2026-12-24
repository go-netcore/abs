// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package security

import "github.com/go-netcore/core/collection"

// IIdentity defines the contract for identity information used in security contexts.
type IIdentity interface {
	// AuthenticationType returns the authentication type of the identity.
	AuthenticationType() string

	// IsAuthenticated reports whether the identity is authenticated.
	IsAuthenticated() bool

	// Name returns the name of the identity.
	Name() string

	// Claims returns the claims associated with the identity.
	Claims() collection.IEnumerable[*Claim]
}
