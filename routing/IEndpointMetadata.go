// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package routing

// IEndpointMetadata defines basic behavior of endpoint metadata.
type IEndpointMetadata interface {
	// Get metadata by specified key.
	Get(key string) []any
	// Set metadata by specified key.
	Set(key string, value any)
}
