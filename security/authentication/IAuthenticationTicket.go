// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package authentication

import "github.com/go-netcore/abs/security"

// IAuthenticationTicket represents an authentication scheme and its associated principal.
type IAuthenticationTicket interface {
	// AuthenticationScheme returns the name of the authentication scheme.
	AuthenticationScheme() string

	// Principal returns the principal associated with the ticket.
	Principal() *security.ClaimsPrincipal
}
