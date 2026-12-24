// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

// Package security provides fundamental security objects and contracts.
//
// Claim, ClaimsIdentity, and ClaimsPrincipal model identity information used by
// authentication and authorization. IIdentity and IPrincipal define the
// corresponding contracts. The authentication, authorization, and claimTypes
// subpackages define scheme, policy, handler, and standard claim-name details.
//
// Concrete authentication and authorization protocols are implemented by the
// higher-level security module.
//
// # Core Objects
//
//	Claim
//	ClaimsIdentity
//	ClaimsPrincipal
//	IIdentity
//	IPrincipal
package security
