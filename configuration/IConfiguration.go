// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package configuration

// IConfiguration create by the instance of IConfigurationBuilder,
// represents a set of key/value configuration attribute.
type IConfiguration interface {
	// Get configuration information for the specified key
	Get(string) any
	// Set configuration information for the specified key
	Set(string, any)
	// Provider retrieve configuration provider for the specified name
	Provider(string) IConfigurationProvider
	// Providers retrieve all configuration providers for the current configuration instance
	Providers() map[string]IConfigurationProvider
	ConnectionString() string
}
