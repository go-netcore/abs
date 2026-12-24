// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package cookie

// SameSiteMode controls the SameSite attribute written to a cookie.
type SameSiteMode int

const (
	// None allows cross-site use and requires Secure in the serialized cookie.
	None SameSiteMode = 0
	// Lax sends the cookie on same-site requests and top-level navigations.
	Lax SameSiteMode = 1
	// Strict sends the cookie only on same-site requests.
	Strict SameSiteMode = 2
)
