// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

// Package form defines query-string, URL-encoded form, and multipart form
// contracts and provides reusable default implementations.
//
// IFormValues exposes query and form fields, IFormFileValues provides uploaded
// files, and IFormFile represents one file. Values, FileValues, and File are
// default implementations. ErrBodyTooLarge reports a body that exceeds the
// configured parsing limit.
//
// # Core Objects
//
//	IFormValues
//	IFormFileValues
//	IFormFile
//	Values
//	FileValues
//	File
package form
