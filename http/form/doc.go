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
// GetFile and GetFiles reuse an opened handle for the same upload part until it
// is closed. Call IFormFileValues.RemoveAll when finished so all handles are
// closed and temporary files are removed.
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
