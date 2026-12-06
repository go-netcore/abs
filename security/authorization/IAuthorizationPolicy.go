// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package authorization

// IAuthorizationPolicy represents an authorization policy.
type IAuthorizationPolicy interface {
	// Handler returns the handler used to evaluate the policy.
	Handler() AuthorizeHandler
}
