// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package features

import (
	"github.com/go-netcore/abs/security"
	"github.com/go-netcore/core"
)

// IHttpAuthenticationFeature exposes the authenticated user for the current
// request.
type IHttpAuthenticationFeature interface {
	// User returns a property that gets or sets the authenticated user principal.
	User() core.Property[*security.ClaimsPrincipal]
}
