// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package configuration

// IConfigurationSection configure node interface
type IConfigurationSection interface {
	// Key current node key
	Key() string
	// Value current node value
	Value() string
	// GetSection retrieve the configuration node data corresponding to
	// the specified key based on the current node
	GetSection(key string) IConfigurationSection
	// Bind the current node data to the specified object
	Bind(obj any)
}
