// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package form

import "mime/multipart"

// IFormFile represents one uploaded file in a multipart form.
type IFormFile interface {
	// File returns the opened file. Call Close on the returned file to release
	// it, or call IFormFileValues.RemoveAll to release all files at once.
	File() multipart.File
	// FileHeader returns the original multipart file header.
	FileHeader() *multipart.FileHeader
	// CompareTo always returns 0. Ordering and equality comparison are not
	// supported; the method exists only to satisfy the comparer-shaped contract
	// and must not be used for sorting, lookup, or deduplication.
	CompareTo(target IFormFile) int
	// GetHashCode returns the type hash code of the file implementation.
	GetHashCode() uint32
	// ToString returns the original uploaded file name.
	ToString() string
}
