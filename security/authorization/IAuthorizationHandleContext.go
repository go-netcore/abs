// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package authorization

import "github.com/go-netcore/abs/security"

type IAuthorizationHandleContext interface {
	User() *security.ClaimsPrincipal
	Succeed()
	Fail(reason error)
	Succeeded() bool
	Failed() bool
	Reasons() error
}
