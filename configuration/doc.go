// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

// Package configuration defines application configuration contracts.
//
// IConfigurationBuilder collects configuration sources and builds an
// IConfigurationRoot. Providers load key/value data, IConfigurationSection
// exposes hierarchical nodes, and configuration values can be bound to Go
// objects. The package also provides reusable Provider, Section, FileSource,
// and FileProvider implementations.
//
// Concrete file formats and reload policies are supplied by implementation
// modules. Implementations must define their concurrency, file-watching, and
// error-reporting behavior.
//
// # Core Objects
//
//	IConfiguration
//	IConfigurationBuilder
//	IConfigurationProvider
//	IConfigurationRoot
//	IConfigurationSection
//	IConfigurationSource
//	IFileConfigurationSource
//	IFileLoadExceptionContext
//	Provider
//	Section
//	FileSource
//	FileProvider
package configuration
