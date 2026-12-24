// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package authentication

import (
	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/core"
)

// SchemeOptions represents common configuration for an authentication scheme.
type SchemeOptions struct {
	_claimsIssuer           string
	_events                 any
	_eventsType             core.Type
	_forwardDefault         string
	_forwardAuthenticate    string
	_forwardChallenge       string
	_forwardForbid          string
	_forwardSignIn          string
	_forwardSignOut         string
	_forwardDefaultSelector func(ctx http.IHttpContext) string
}

// Ctor initializes empty scheme options.
func (t *SchemeOptions) Ctor() {}

// ClaimsIssuer returns a property for getting or setting the claims issuer.
func (t *SchemeOptions) ClaimsIssuer() core.Property[string] {
	return core.PropertyFactory(func() string {
		return t._claimsIssuer
	}, func(s string) {
		t._claimsIssuer = s
	})
}

// Events returns a property for getting or setting authentication events.
func (t *SchemeOptions) Events() core.Property[any] {
	return core.PropertyFactory(func() any {
		return t._events
	}, func(s any) {
		t._events = s
	})
}

// EventsType returns a property for getting or setting the authentication events type.
func (t *SchemeOptions) EventsType() core.Property[core.Type] {
	return core.PropertyFactory(func() core.Type {
		return t._eventsType
	}, func(s core.Type) {
		t._eventsType = s
	})
}

// ForwardDefault returns a property for getting or setting the default forwarding scheme.
func (t *SchemeOptions) ForwardDefault() core.Property[string] {
	return core.PropertyFactory(func() string {
		return t._forwardDefault
	}, func(s string) {
		t._forwardDefault = s
	})
}

// ForwardAuthenticate returns a property for getting or setting the authentication forwarding scheme.
func (t *SchemeOptions) ForwardAuthenticate() core.Property[string] {
	return core.PropertyFactory(func() string {
		return t._forwardAuthenticate
	}, func(s string) {
		t._forwardAuthenticate = s
	})
}

// ForwardChallenge returns a property for getting or setting the challenge forwarding scheme.
func (t *SchemeOptions) ForwardChallenge() core.Property[string] {
	return core.PropertyFactory(func() string {
		return t._forwardChallenge
	}, func(s string) {
		t._forwardChallenge = s
	})
}

// ForwardForbid returns a property for getting or setting the forbid forwarding scheme.
func (t *SchemeOptions) ForwardForbid() core.Property[string] {
	return core.PropertyFactory(func() string {
		return t._forwardForbid
	}, func(s string) {
		t._forwardForbid = s
	})
}

// ForwardSignIn returns a property for getting or setting the sign-in forwarding scheme.
func (t *SchemeOptions) ForwardSignIn() core.Property[string] {
	return core.PropertyFactory(func() string {
		return t._forwardSignIn
	}, func(s string) {
		t._forwardSignIn = s
	})
}

// ForwardSignOut returns a property for getting or setting the sign-out forwarding scheme.
func (t *SchemeOptions) ForwardSignOut() core.Property[string] {
	return core.PropertyFactory(func() string {
		return t._forwardSignOut
	}, func(s string) {
		t._forwardSignOut = s
	})
}

// ForwardDefaultSelector returns a property for getting or setting the forwarding scheme selector.
func (t *SchemeOptions) ForwardDefaultSelector() core.Property[func(ctx http.IHttpContext) string] {
	return core.PropertyFactory(func() func(ctx http.IHttpContext) string {
		return t._forwardDefaultSelector
	}, func(s func(ctx http.IHttpContext) string) {
		t._forwardDefaultSelector = s
	})
}
