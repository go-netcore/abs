// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package authentication

import (
	"github.com/go-netcore/abs/security"
	"github.com/go-netcore/core"
)

// IAuthenticateResult is abstract definition of the
// authentication result.
type IAuthenticateResult interface {
	Ticket() core.Property[IAuthenticationTicket]
	Principal() core.Property[*security.ClaimsPrincipal]
	None() core.Property[bool]
	Succeeded() bool
	Failure() core.Property[error]
}
