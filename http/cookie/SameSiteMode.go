// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package cookie

type SameSiteMode int

const (
	None   SameSiteMode = 0
	Lax    SameSiteMode = 1
	Strict SameSiteMode = 2
)
