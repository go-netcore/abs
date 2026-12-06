// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package authentication

import (
	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/core"
)

type IAuthenticationSchemeOptions interface {
	ClaimsIssuer() core.Property[string]

	Events() core.Property[any]

	EventsType() core.Property[core.Type]

	ForwardDefault() core.Property[string]

	ForwardAuthenticate() core.Property[string]

	ForwardChallenge() core.Property[string]

	ForwardForbid() core.Property[string]

	ForwardSignIn() core.Property[string]

	ForwardSignOut() core.Property[string]

	ForwardDefaultSelector() core.Property[func(ctx http.IHttpContext) string]
}
