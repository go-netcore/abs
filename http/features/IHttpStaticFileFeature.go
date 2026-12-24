// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package features

// IHttpStaticFileFeature exposes the root directories used for static file
// resolution.
type IHttpStaticFileFeature interface {
	// ContentRootPath returns the application content root path.
	ContentRootPath() string
	// WebRootPath returns the web root path used for static files.
	WebRootPath() string
}
