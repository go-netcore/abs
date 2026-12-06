// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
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
	// Optional get or set whether the current file source is required.
	Optional() core.Property[bool]
	// ReloadOnChange get or set whether to reload when the file changed.
	ReloadOnChange() core.Property[bool]
	// OnLoadError get or set load file exception context.
	OnLoadError() core.Property[core.EVENT_A1[IFileLoadExceptionContext]]
	EnsureDefaults(builder IConfigurationBuilder)
	ResolveFileProvider()
}
