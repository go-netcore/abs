// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package configuration

import (
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/IO"
)

// IFileConfigurationSource file type configuration source interface.
type IFileConfigurationSource interface {
	// FileProvider get or set file provider
	FileProvider() core.Property[IO.IFileProvider]
	// Path get or set file path with file name.
	Path() core.Property[string]
	// BasePath get or set root path.
	BasePath() core.Property[string]
	// Optional returns the property that indicates whether the file is optional.
	Optional() core.Property[bool]
	// ReloadOnChange get or set whether to reload when the file changed.
	ReloadOnChange() core.Property[bool]
	// OnLoadError returns the property containing the callback invoked when a
	// file load error occurs.
	OnLoadError() core.Property[core.EVENT_A1[IFileLoadExceptionContext]]
	// EnsureDefaults initializes default file-source settings from builder when
	// they are not already configured.
	EnsureDefaults(builder IConfigurationBuilder)
	// ResolveFileProvider assigns a default file provider when none is
	// configured.
	ResolveFileProvider()
}
