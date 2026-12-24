// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

// Package authorization defines authorization contracts.
//
// IAuthorizationService evaluates authorization and handles failure. Policy
// interfaces describe requirements, and IAuthorizationPolicyBuilder constructs
// policies for authenticated users, claims, roles, and user names.
// IAuthorizationHandler evaluates requirements, while options and policy
// providers supply configuration. AuthorizeType identifies anonymous, default,
// policy, and role modes. IAuthorizationMetadataFeature attaches an
// authorization type and policy to an endpoint through the
// "__authorization_metadata" metadata key; the endpoint display name is not part
// of this contract.
//
// Concrete policy storage, role resolution, and failure responses are provided
// by the higher-level security module.
//
// # Core Objects
//
//	IAuthorizationService
//	IAuthorizationPolicy
//	IAuthorizationPolicyBuilder
//	IAuthorizationHandler
//	IAuthorizationOptions
//	IAuthorizationPolicyProvider
//	IAuthorizationHandleContext
//	AuthorizeType
//	IAuthorizationMetadataFeature
package authorization
