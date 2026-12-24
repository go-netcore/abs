// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package form

// IFormValues describes parsed query and form values.
type IFormValues interface {
	// Parse reads query values and an optional URL-encoded body once.
	Parse() error
	// LastError returns the most recent parse or multipart file error. Parse
	// errors take precedence over file parsing errors.
	LastError() error
	// Count returns the number of form keys.
	Count() int
	// ContainsKey reports whether the form contains key.
	ContainsKey(key string) bool
	// TryGet returns a snapshot of the values associated with key.
	TryGet(key string) ([]string, bool)
	// Encode returns the form values encoded in URL query format.
	Encode() string
	// Files lazily parses and returns the multipart file collection.
	Files() (IFormFileValues, error)
	// RemoveAll closes opened multipart file handles and releases temporary
	// storage owned by parsed multipart data.
	RemoveAll() error
}
