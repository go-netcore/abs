// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package configuration

// IFileLoadExceptionContext describes a configuration file load failure passed
// to a load-error handler.
type IFileLoadExceptionContext interface {
	// Name returns the path or name of the file that failed to load.
	Name() string
	// Error returns the error encountered while loading the file.
	Error() error
}
