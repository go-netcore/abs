// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package security

import "github.com/go-netcore/core/collection"

type IIdentity interface {
	AuthenticationType() string
	IsAuthenticated() bool
	Name() string
	Claims() collection.IEnumerable[*Claim]
}
