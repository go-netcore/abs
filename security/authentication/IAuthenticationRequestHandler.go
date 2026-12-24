// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package authentication

import (
	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/core/threading"
)

// IAuthenticationRequestHandler is an abstract interface
// defined for custom authentication handler.
type IAuthenticationRequestHandler interface {
	// HandleRequestAsync try set features.IHttpAuthenticationFeature
	// and IAuthenticateResultFeature into IHttpContext and returns
	// operation result
	HandleRequestAsync(http.IHttpContext) threading.TaskAny[bool]
}
