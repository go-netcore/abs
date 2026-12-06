// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package configuration

import (
	"errors"
	"os"
	"path/filepath"
	"sync"

	"github.com/go-netcore/core"
	"github.com/go-netcore/core/IO"
)

type FileSource struct {
	_mu             sync.RWMutex
	_fileProvider   IO.IFileProvider
	_path           string
	_basePath       string
	_onloadError    core.EVENT_A1[IFileLoadExceptionContext]
	_watcher        *IO.FileWatcher
	_optional       bool
	_reloadOnchange bool
}

func (t *FileSource) Ctor() {}

func (t *FileSource) FileProvider() core.Property[IO.IFileProvider] {
	return core.PropertyFactory(func() IO.IFileProvider {
		t._mu.RLock()
		defer t._mu.RUnlock()
		return t._fileProvider
	}, func(f IO.IFileProvider) {
		t._mu.Lock()
		t._fileProvider = f
		t._mu.Unlock()
	})
}

func (t *FileSource) Path() core.Property[string] {
	return core.PropertyFactory(func() string {
		t._mu.RLock()
		defer t._mu.RUnlock()
		return t._path
	}, func(s string) {
		t._mu.Lock()
		t._path = s
		t._mu.Unlock()
	})
}

func (t *FileSource) BasePath() core.Property[string] {
	return core.PropertyFactory(func() string {
		t._mu.RLock()
		defer t._mu.RUnlock()
		return t._basePath
	}, func(s string) {
		t._mu.Lock()
		t._basePath = s
		t._mu.Unlock()
	})
}

func (t *FileSource) Optional() core.Property[bool] {
	return core.PropertyFactory(func() bool {
		t._mu.RLock()
		defer t._mu.RUnlock()
		return t._optional
	}, func(b bool) {
		t._mu.Lock()
		t._optional = b
		t._mu.Unlock()
	})
}

func (t *FileSource) ReloadOnChange() core.Property[bool] {
	return core.PropertyFactory(func() bool {
		t._mu.RLock()
		defer t._mu.RUnlock()
		return t._reloadOnchange
	}, func(b bool) {
		t._mu.Lock()
		t._reloadOnchange = b
		t._mu.Unlock()
	})
}

func (t *FileSource) OnLoadError() core.Property[core.EVENT_A1[IFileLoadExceptionContext]] {
	return core.PropertyFactory(func() core.EVENT_A1[IFileLoadExceptionContext] {
		t._mu.RLock()
		defer t._mu.RUnlock()
		return t._onloadError
	}, func(a core.EVENT_A1[IFileLoadExceptionContext]) {
		t._mu.Lock()
		t._onloadError = a
		t._mu.Unlock()
	})
}

func (t *FileSource) EnsureDefaults(builder IConfigurationBuilder) {
	if builder == nil {
		panic("configuration builder cannot be nil")
	}
	t._mu.Lock()
	if t._fileProvider == nil {
		t._fileProvider = t
	}
	if provider, ok := builder.(interface{ GetFileWatcher() *IO.FileWatcher }); ok {
		t._watcher = provider.GetFileWatcher()
	}
	if t._onloadError == nil {
		t._onloadError = builder.GetFileLoadExceptionHandler()
	}
	t._mu.Unlock()
}

func (t *FileSource) ResolveFileProvider() {
	t._mu.Lock()
	if t._fileProvider == nil {
		t._fileProvider = t
	}
	t._mu.Unlock()
}

func (t *FileSource) GetFileInfo() (IO.IFileInfo, error) {
	path := t.fullPath()
	info, err := os.Stat(path)
	if err != nil {
		t.reportLoadError(path, err)
		return nil, err
	}
	file, err := os.Open(path)
	if err != nil {
		t.reportLoadError(path, err)
		return nil, err
	}
	return &fileInfo{_file: file, _info: info}, nil
}

func (t *FileSource) Watch() core.IChangeToken {
	token, err := t.TryWatch()
	if err != nil {
		panic("monitor file error: " + err.Error())
	}
	return token
}

// TryWatch registers the source path with the shared watcher and returns an
// error instead of panicking when monitoring cannot be established.
func (t *FileSource) TryWatch() (core.IChangeToken, error) {
	t._mu.RLock()
	watcher := t._watcher
	t._mu.RUnlock()
	if watcher == nil {
		return nil, errors.New("file watcher is not initialized")
	}
	return watcher.Watch(t.fullPath())
}

func (t *FileSource) fullPath() string {
	t._mu.RLock()
	path := t._path
	basePath := t._basePath
	t._mu.RUnlock()
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(basePath, path)
}

func (t *FileSource) reportLoadError(path string, err error) {
	t._mu.RLock()
	handler := t._onloadError
	t._mu.RUnlock()
	if handler != nil {
		handler.Invoke(&loadExceptionContext{_name: path, _err: err})
	}
}

type fileInfo struct {
	_file *os.File
	_info os.FileInfo
}

func (t *fileInfo) File() *os.File {
	return t._file
}

func (t *fileInfo) FileInfo() os.FileInfo {
	return t._info
}

type loadExceptionContext struct {
	_name string
	_err  error
}

func (t *loadExceptionContext) Name() string {
	return t._name
}
func (t *loadExceptionContext) Error() error {
	return t._err
}
