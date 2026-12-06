// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package cookie

type SecurePolicy int

const (
	SameAsRequest SecurePolicy = 0
	Always        SecurePolicy = 1
	NonePolicy    SecurePolicy = 2
)
