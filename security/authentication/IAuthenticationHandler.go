// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package authentication

import (
	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/core/threading"
)

// IAuthenticationHandler is abstract definition of the handler
// for the authentication.
type IAuthenticationHandler interface {
	// Initialize the handler by scheme.
	Initialize(scheme *Scheme)
	// AuthenticateAsync verify the identity information of
	// the current HTTP request.
	AuthenticateAsync(ctx http.IHttpContext) threading.TaskAny[IAuthenticateResult]
	// ChallengeAsync returns the status code 401 to HTTP response.
	ChallengeAsync(ctx http.IHttpContext) threading.Task
	// ForbidAsync returns the status code 403 to HTTP response.
	ForbidAsync(ctx http.IHttpContext) threading.Task
}
