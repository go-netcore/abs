// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package configuration

// IConfigurationRoot represents the root of a configuration hierarchy and
// supports reloading its providers.
type IConfigurationRoot interface {
	IConfiguration
	// Reload requests all configuration providers to reload their data.
	Reload()
}
