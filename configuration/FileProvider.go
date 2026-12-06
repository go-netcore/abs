// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package configuration

type FileProvider struct {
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

func (t *FileProvider) Source() IFileConfigurationSource { return t._source }
