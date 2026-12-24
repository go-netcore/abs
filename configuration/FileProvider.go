// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package configuration

// FileProvider is a configuration provider backed by an
// IFileConfigurationSource.
type FileProvider struct {
	// Provider provides the shared configuration provider state and behavior.
	Provider
	_source IFileConfigurationSource
}

func (t *FileProvider) Ctor(source IFileConfigurationSource) {
	t.Provider.Ctor()
	if source == nil {
		panic("file configuration provider error: the source cannot be nil")
	}
	t._source = source
}

// Source returns the file configuration source associated with the provider.
func (t *FileProvider) Source() IFileConfigurationSource { return t._source }
