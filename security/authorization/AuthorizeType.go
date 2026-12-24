// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package authorization

// AuthorizeType identifies the authorization mode applied to a request.
type AuthorizeType uint

const (
	AllowAnonymous AuthorizeType = 0
	Default        AuthorizeType = 1
	Policy         AuthorizeType = 2
	Roles          AuthorizeType = 3
)
