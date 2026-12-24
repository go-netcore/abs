// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package authentication

import (
	"github.com/go-netcore/abs/security"
	"github.com/go-netcore/core"
)

// IAuthenticateResult is abstract definition of the
// authentication result.
type IAuthenticateResult interface {
	// Ticket returns the authentication ticket associated with the result.
	Ticket() core.Property[IAuthenticationTicket]

	// Principal returns the principal associated with the result.
	Principal() core.Property[*security.ClaimsPrincipal]

	// None returns a property indicating whether no authentication result is available.
	None() core.Property[bool]

	// Succeeded reports whether authentication succeeded.
	Succeeded() bool

	// Failure returns the authentication failure error, if any.
	Failure() core.Property[error]
}
