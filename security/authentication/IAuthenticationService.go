// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package authentication

import (
	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/abs/security"
	"github.com/go-netcore/core/threading"
)

type IAuthenticationService interface {
	AuthenticateAsync(ctx http.IHttpContext, scheme string) threading.TaskAny[IAuthenticateResult]
	ChallengeAsync(ctx http.IHttpContext, scheme string) threading.Task
	ForbidAsync(ctx http.IHttpContext, scheme string) threading.Task
	SignInAsync(ctx http.IHttpContext, scheme string, principal *security.ClaimsPrincipal) threading.Task
	SignOutAsync(ctx http.IHttpContext, scheme string) threading.Task
}
