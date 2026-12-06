// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package authorization

import (
	"github.com/go-netcore/abs/security/authentication"
	"github.com/go-netcore/core/threading"
)

type IAuthorizationService[TContext any] interface {
	AuthorizeAsync(context IAuthorizationHandleContext, result authentication.IAuthenticateResult) threading.Task
	FailAsync(context TContext) threading.Task
}
