// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package authentication

import (
	"github.com/go-netcore/core/collection"
	"github.com/go-netcore/core/threading"
)

// ISchemeProvider manages the authentication schemes available to the application.
type ISchemeProvider interface {
	// GetAllSchemesAsync returns all registered authentication schemes.
	GetAllSchemesAsync() threading.TaskAny[collection.IList[*Scheme]]

	// GetSchemeAsync returns the authentication scheme with the specified name.
	GetSchemeAsync(name string) threading.TaskAny[*Scheme]

	// GetDefaultAuthenticateSchemeAsync returns the default authentication scheme.
	GetDefaultAuthenticateSchemeAsync() threading.TaskAny[*Scheme]

	// GetDefaultChallengeSchemeAsync returns the default challenge scheme.
	GetDefaultChallengeSchemeAsync() threading.TaskAny[*Scheme]

	// GetDefaultForbidSchemeAsync returns the default forbid scheme.
	GetDefaultForbidSchemeAsync() threading.TaskAny[*Scheme]

	// GetDefaultSignInSchemeAsync returns the default sign-in scheme.
	GetDefaultSignInSchemeAsync() threading.TaskAny[*Scheme]

	// GetDefaultSignOutSchemeAsync returns the default sign-out scheme.
	GetDefaultSignOutSchemeAsync() threading.TaskAny[*Scheme]

	// AddScheme registers an authentication scheme.
	AddScheme(scheme *Scheme)

	// RemoveScheme removes the authentication scheme with the specified name.
	RemoveScheme(name string)

	// GetRequestHandlerSchemesAsync returns the schemes whose handlers process requests.
	GetRequestHandlerSchemesAsync() threading.TaskAny[[]*Scheme]
}
