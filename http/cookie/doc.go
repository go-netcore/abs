// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

// Package cookie defines HTTP cookie contracts and default implementations.
//
// IRequestCookies reads request cookies, while IResponseCookies appends and
// deletes response cookies. Response cookie methods accept isHttps so that
// SecurePolicy=SameAsRequest can be resolved at serialization time. Builder
// and Options provide reusable cookie construction, including path, domain,
// expiration, SameSite, SecurePolicy, and HttpOnly settings. ToString(isHttps)
// emits Secure according to SecurePolicy and always emits Secure for an
// explicitly configured SameSite=None. An unset SameSiteMode emits no
// SameSite attribute. Parse decodes Cookie header values.
//
// Response implementations remain responsible for header commit timing and
// concurrent access to cookie state.
//
// # Core Objects
//
//	ICookieBuilder
//	IRequestCookies
//	IResponseCookies
//	Builder
//	Options
//	SameSiteMode
//	SecurePolicy
package cookie
