// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package http

import "github.com/go-netcore/abs/http/features"

// IHttpContextFactory provides a method for create instance
// of IHttpContext. It is an abstraction used for external
// extensions.
type IHttpContextFactory interface {
	Create(features.IFeatureCollection) IHttpContext
}
