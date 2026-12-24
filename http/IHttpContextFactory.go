// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package http

import "github.com/go-netcore/abs/http/features"

// IHttpContextFactory provides a method for create instance
// of IHttpContext. It is an abstraction used for external
// extensions.
type IHttpContextFactory interface {
	// Create creates an IHttpContext backed by the supplied feature collection.
	Create(features.IFeatureCollection) IHttpContext
}
