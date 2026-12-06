// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package form

import "mime/multipart"

type IFormFile interface {
	File() multipart.File
	FileHeader() *multipart.FileHeader
	CompareTo(target IFormFile) int
	GetHashCode() uint32
	ToString() string
}
