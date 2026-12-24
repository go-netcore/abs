// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package authentication

import (
	"github.com/go-netcore/abs/security"
	"github.com/go-netcore/core/threading"
)

// IAuthenticationSignHandler defines an authentication handler that supports sign-in and sign-out.
type IAuthenticationSignHandler interface {
	IAuthenticationHandler
	// SignInAsync signs in the specified principal.
	SignInAsync(user *security.ClaimsPrincipal) threading.Task

	// SignOutAsync signs out the current user.
	SignOutAsync() threading.Task
}
