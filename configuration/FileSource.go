// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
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

// FileSource is a reusable file configuration source. It resolves relative
// paths against BasePath and implements the default file provider when none is
// configured.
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

// FileProvider returns the property used to get or set the provider that loads
// the configured file.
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

// Path returns the property containing the configuration file path. Relative
// paths are resolved against BasePath.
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

// BasePath returns the property containing the base directory for relative
// paths.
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

// Optional returns the property that indicates whether the file is optional.
// When false, a missing or unreadable file is treated as required.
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

// ReloadOnChange returns the property that controls whether the file is watched
// and reloaded when it changes.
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

// OnLoadError returns the property containing the callback invoked when a file
// load error occurs.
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

// EnsureDefaults initializes the default file provider, file watcher, and
// load-error handler from builder when they are not already set.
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

// ResolveFileProvider sets the source itself as the file provider when no
// provider has been configured.
func (t *FileSource) ResolveFileProvider() {
	t._mu.Lock()
	if t._fileProvider == nil {
		t._fileProvider = t
	}
	t._mu.Unlock()
}

// GetFileInfo opens the resolved file and returns its file handle and metadata.
// If opening fails, it invokes the configured load-error callback and returns
// the error. The caller is responsible for closing the returned file.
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

// Watch registers the resolved path with the shared file watcher and returns a
// change token. It panics when monitoring cannot be established.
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
