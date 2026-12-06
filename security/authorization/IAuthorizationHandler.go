// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package authorization

import "github.com/go-netcore/core/threading"

type AuthorizeHandler func(context IAuthorizationHandleContext) threading.Task

type IAuthorizationHandler interface {
	HandleAsync(context IAuthorizationHandleContext) threading.Task
}
