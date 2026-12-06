// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

// Package security provides basic security credentials and abstraction definitions.
//
// The package defines security-related objects such as claims, principals, and
// identities. The objects are the foundation for implementing authentication
// and authorization.
//
//    security/                # provides basic security credentials
//      ├── authentication/    # abstract definitions for authentication
//      ├── authorization/     # abstract definitions for authorization
//      └── claimTypes/        # default names of the security claim
//
// # Core Object
//
// Claim,
// ClaimsIdentity,
// ClaimsPrincipal,
// IIdentity,
// IPrincipal
package security
// @ Create by 18lii 2025-3-25