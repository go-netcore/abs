// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package authentication

import (
	"github.com/go-netcore/core/collection"
	"github.com/go-netcore/core/threading"
)

type ISchemeProvider interface {
	GetAllSchemesAsync() threading.TaskAny[collection.IList[*Scheme]]
	GetSchemeAsync(name string) threading.TaskAny[*Scheme]
	GetDefaultAuthenticateSchemeAsync() threading.TaskAny[*Scheme]
	GetDefaultChallengeSchemeAsync() threading.TaskAny[*Scheme]
	GetDefaultForbidSchemeAsync() threading.TaskAny[*Scheme]
	GetDefaultSignInSchemeAsync() threading.TaskAny[*Scheme]
	GetDefaultSignOutSchemeAsync() threading.TaskAny[*Scheme]
	AddScheme(scheme *Scheme)
	RemoveScheme(name string)
	GetRequestHandlerSchemesAsync() threading.TaskAny[[]*Scheme]
}
