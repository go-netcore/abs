// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package form

type IFormValues interface {
	Parse() error
	LastError() error
	Count() int
	ContainsKey(key string) bool
	// TryGet returns a snapshot of the values associated with key.
	TryGet(key string) ([]string, bool)
	Encode() string
	Files() (IFormFileValues, error)
	// RemoveAll releases temporary storage owned by parsed multipart data.
	RemoveAll() error
}
