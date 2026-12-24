// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package authentication

import (
	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/abs/security"
	"github.com/go-netcore/core/threading"
)

// IHttpContext is an extension interface of http.IHttpContext,
// which adds behaviors about authentication.
type IHttpContext interface {
	http.IHttpContext
	// AuthenticateAsync authenticate by specified scheme.
	AuthenticateAsync(scheme string) threading.TaskAny[IAuthenticateResult]
	// SignInAsync sign in by specified scheme and principal.
	SignInAsync(scheme string, principal *security.ClaimsPrincipal) threading.Task
	// SignOutAsync sign out by specified scheme.
	SignOutAsync(scheme string) threading.Task
	// ChallengeAsync challenge by specified scheme.
	ChallengeAsync(scheme string) threading.Task
	// ForbidAsync forbid by specified scheme.
	ForbidAsync(scheme string) threading.Task
}
