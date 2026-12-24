// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package authorization

import "github.com/go-netcore/abs/security"

// IAuthorizationHandleContext represents the state of an authorization evaluation.
type IAuthorizationHandleContext interface {
	// User returns the principal being authorized.
	User() *security.ClaimsPrincipal

	// Succeed marks the authorization evaluation as successful.
	Succeed()

	// Fail records the authorization failure reason.
	Fail(reason error)

	// Succeeded reports whether the authorization evaluation succeeded.
	Succeeded() bool

	// Failed reports whether the authorization evaluation failed.
	Failed() bool

	// Reasons returns the reason recorded for authorization failure.
	Reasons() error
}
