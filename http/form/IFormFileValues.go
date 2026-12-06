// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package form

import "github.com/go-netcore/core/collection"

type IFormFileValues interface {
	GetFile(name string) (IFormFile, error)
	GetFiles(name string) (collection.ReadonlyCollection[IFormFile], error)
	// RemoveAll deletes temporary files owned by the multipart form.
	RemoveAll() error
}
