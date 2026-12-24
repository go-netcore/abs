// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package authentication

// IAuthenticateResultFeature represents the feature data of
// the authentication result carried in the HTTP context.
type IAuthenticateResultFeature interface {
	// AuthenticationResult returns the authentication result stored in the feature.
	AuthenticationResult() IAuthenticateResult
}
