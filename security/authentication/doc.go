// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

// Package authentication defines authentication contracts.
//
// IAuthenticationService exposes authenticate, challenge, forbid, sign-in, and
// sign-out operations. IHttpContext exposes the same operations against the
// current request. Handler and provider contracts resolve schemes and their
// implementations. SchemeOptions configures forwarding, events, and issuers.
// Tickets, results, and HTTP feature interfaces carry authentication state
// through the request pipeline.
//
// Concrete protocols, credential validation, and cryptography are implemented
// by the higher-level security module.
//
// # Core Objects
//
//	IAuthenticationService
//	IAuthenticationHandler
//	IAuthenticationHandlerProvider
//	IAuthenticationSchemeOptions
//	IAuthenticationTicket
//	IAuthenticateResult
//	Scheme
//	SchemeOptions
package authentication
