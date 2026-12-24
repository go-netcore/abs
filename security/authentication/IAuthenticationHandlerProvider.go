// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package authentication

import (
	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/core/threading"
)

// IAuthenticationHandlerProvider resolves authentication handlers for schemes.
type IAuthenticationHandlerProvider interface {
	// GetHandlerAsync returns the handler for the specified authentication scheme.
	GetHandlerAsync(ctx http.IHttpContext, authenticationScheme string) threading.TaskAny[IAuthenticationHandler]
}
