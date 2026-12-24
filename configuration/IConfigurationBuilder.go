// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package configuration

import "time"
import "github.com/go-netcore/core"

// IConfigurationBuilder provides methods for building configuration.
type IConfigurationBuilder interface {
	// Properties returns a snapshot of the user-defined builder properties.
	// Internal properties, such as the file watcher, are not included.
	Properties() map[string]any
	// SetProperty sets a user-defined builder property.
	SetProperty(key string, value any)
	// GetProperty retrieves a user-defined builder property.
	GetProperty(key string) (any, bool)
	// Sources represents all configuration sources of the current builder
	Sources() []IConfigurationSource
	// Add configuration source to the current builder
	Add(source IConfigurationSource) IConfigurationBuilder
	// SetBasePath set the root path of the configuration file
	SetBasePath(string) IConfigurationBuilder
	// SetFileLoadExceptionHandler set a handler for handling file read exceptions
	SetFileLoadExceptionHandler(core.A1[IFileLoadExceptionContext])
	// GetFileLoadExceptionHandler get a handler for handling file read exceptions
	GetFileLoadExceptionHandler() core.A1[IFileLoadExceptionContext]
	// ReloadDelay gets or sets the file-status polling interval. It controls how
	// often watched files are checked; it is not a debounce delay after a change.
	ReloadDelay() core.Property[time.Duration]
	// Build configurator root instance
	Build() IConfigurationRoot
}
