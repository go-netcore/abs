// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package authentication

import (
	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/abs/security"
	"github.com/go-netcore/core/threading"
)

// IAuthenticationService defines authentication operations for HTTP requests.
type IAuthenticationService interface {
	// AuthenticateAsync authenticates the request using the specified scheme.
	AuthenticateAsync(ctx http.IHttpContext, scheme string) threading.TaskAny[IAuthenticateResult]

	// ChallengeAsync challenges the request using the specified scheme.
	ChallengeAsync(ctx http.IHttpContext, scheme string) threading.Task

	// ForbidAsync forbids the request using the specified scheme.
	ForbidAsync(ctx http.IHttpContext, scheme string) threading.Task

	// SignInAsync signs in the specified principal using the specified scheme.
	SignInAsync(ctx http.IHttpContext, scheme string, principal *security.ClaimsPrincipal) threading.Task

	// SignOutAsync signs out the current user using the specified scheme.
	SignOutAsync(ctx http.IHttpContext, scheme string) threading.Task
}
