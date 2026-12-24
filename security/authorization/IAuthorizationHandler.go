// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package authorization

import "github.com/go-netcore/core/threading"

// AuthorizeHandler handles an authorization context.
type AuthorizeHandler func(context IAuthorizationHandleContext) threading.Task

// IAuthorizationHandler evaluates an authorization requirement.
type IAuthorizationHandler interface {
	// HandleAsync evaluates the authorization context.
	HandleAsync(context IAuthorizationHandleContext) threading.Task
}
