// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package authentication

import "github.com/go-netcore/abs/security"

type IAuthenticationTicket interface {
	AuthenticationScheme() string
	Principal() *security.ClaimsPrincipal
}
