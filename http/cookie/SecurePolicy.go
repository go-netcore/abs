// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package cookie

// SecurePolicy controls whether a serialized cookie includes the Secure
// attribute.
type SecurePolicy int

const (
	// SameAsRequest sets Secure only when the request uses HTTPS.
	SameAsRequest SecurePolicy = 0
	// Always forces Secure on every response.
	Always SecurePolicy = 1
	// NonePolicy omits Secure unless SameSite=None requires it.
	NonePolicy SecurePolicy = 2
)
