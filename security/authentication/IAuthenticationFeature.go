// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package authentication

import (
	"github.com/go-netcore/core"
)

// IAuthenticationFeature represents the feature data of
// authentication original information carried in the HTTP
// context.
type IAuthenticationFeature interface {
	// OriginalPathBase returns the original path base of the request.
	OriginalPathBase() core.Property[string]

	// OriginalPath returns the original path of the request.
	OriginalPath() core.Property[string]
}
