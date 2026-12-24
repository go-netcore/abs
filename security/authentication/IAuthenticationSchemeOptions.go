// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package authentication

import (
	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/core"
)

// IAuthenticationSchemeOptions defines configuration shared by authentication schemes.
type IAuthenticationSchemeOptions interface {
	// ClaimsIssuer returns a property for getting or setting the claims issuer.
	ClaimsIssuer() core.Property[string]

	// Events returns a property for getting or setting authentication events.
	Events() core.Property[any]

	// EventsType returns a property for getting or setting the authentication events type.
	EventsType() core.Property[core.Type]

	// ForwardDefault returns a property for getting or setting the default forwarding scheme.
	ForwardDefault() core.Property[string]

	// ForwardAuthenticate returns a property for getting or setting the authentication forwarding scheme.
	ForwardAuthenticate() core.Property[string]

	// ForwardChallenge returns a property for getting or setting the challenge forwarding scheme.
	ForwardChallenge() core.Property[string]

	// ForwardForbid returns a property for getting or setting the forbid forwarding scheme.
	ForwardForbid() core.Property[string]

	// ForwardSignIn returns a property for getting or setting the sign-in forwarding scheme.
	ForwardSignIn() core.Property[string]

	// ForwardSignOut returns a property for getting or setting the sign-out forwarding scheme.
	ForwardSignOut() core.Property[string]

	// ForwardDefaultSelector returns a property for getting or setting the forwarding scheme selector.
	ForwardDefaultSelector() core.Property[func(ctx http.IHttpContext) string]
}
