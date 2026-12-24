// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package configuration

import "github.com/go-netcore/core"

// IConfigurationProvider provides operations for configuration.
type IConfigurationProvider interface {
	// Name provider name
	Name() string
	// Type provider type description
	Type() string
	// TryGet attempts to get the configuration value associated with the specified key.
	TryGet(key string) (value any, ok bool)
	// Set the configuration value associated with the specified key.
	Set(key string, value string)
	// Data table of the current provider
	Data() core.Property[map[string]any]
	// GetSection get the configuration section of the specified node
	GetSection(string) IConfigurationSection
	// Load configuration source.
	Load()
	// Bind the data of the current configuration provider to the specified object.
	Bind(o any)
}
