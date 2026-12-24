// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package http

import "net/http"
import "github.com/go-netcore/abs/http/features"

// IHttpFeaturesBuilder builds the feature collection required by an HTTP
// context from a standard library request and response writer.
type IHttpFeaturesBuilder[TCache any] interface {
	// Build constructs the feature collection for w and r using the supplied
	// feature-reference cache.
	Build(f *features.FeatureReferences[TCache], w http.ResponseWriter, r *http.Request) (features.IFeatureCollection, error)
}
