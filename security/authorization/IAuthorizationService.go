// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package authorization

import (
	"github.com/go-netcore/abs/security/authentication"
	"github.com/go-netcore/core/threading"
)

// IAuthorizationService evaluates authorization and handles authorization failures.
type IAuthorizationService[TContext any] interface {
	// AuthorizeAsync authorizes the context using the specified authentication result.
	AuthorizeAsync(context IAuthorizationHandleContext, result authentication.IAuthenticateResult) threading.Task

	// FailAsync handles an authorization failure for the specified context.
	FailAsync(context TContext) threading.Task
}
