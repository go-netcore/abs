// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package features

import (
	"github.com/go-netcore/abs/security"
	"github.com/go-netcore/core"
)

type IHttpAuthenticationFeature interface {
	User() core.Property[*security.ClaimsPrincipal]
}
