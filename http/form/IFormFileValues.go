// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package form

import "github.com/go-netcore/core/collection"

// IFormFileValues provides access to files in a parsed multipart form.
type IFormFileValues interface {
	// GetFile returns the first file with the specified name. Repeated calls
	// reuse the opened handle until it is closed.
	GetFile(name string) (IFormFile, error)
	// GetFiles returns all files with the specified name in multipart order.
	// Repeated calls reuse opened handles until they are closed.
	GetFiles(name string) (collection.ReadonlyCollection[IFormFile], error)
	// RemoveAll closes all opened file handles and deletes temporary files
	// owned by the multipart form. It is safe to call more than once.
	RemoveAll() error
}
