// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package configuration

import "time"
import "github.com/go-netcore/core"

// IConfigurationBuilder provides methods for building configuration.
type IConfigurationBuilder interface {
	// Properties represents key-value pairs in configuration.
	Properties() map[string]any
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
	// ReloadDelay get or set reload delay time when file changed.
	ReloadDelay() core.Property[time.Duration]
	// Build configurator root instance
	Build() IConfigurationRoot
}
