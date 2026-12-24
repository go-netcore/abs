// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package authorization

// IAuthorizationMetadataFeature describes the authorization requirement
// attached to an endpoint.
type IAuthorizationMetadataFeature interface {
	AuthorizeType() uint
	Policy() string
}
