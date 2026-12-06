// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package configuration

import "os"
import (
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/IO"
)

type FileSource struct {
	_fileProvider   IO.IFileProvider
	_path           string
	_basePath		string
	_reloadDelay	int
	_onloadError	core.EVENT_A1[IFileLoadExceptionContext]
	_watcher		*IO.FileWatcher
	_optional       bool
	_reloadOnchange bool
}

func (t *FileSource) Ctor() {}

func (t *FileSource) FileProvider() core.Property[IO.IFileProvider] {
	return core.PropertyFactory(func() IO.IFileProvider { return t._fileProvider }, func(f IO.IFileProvider) { t._fileProvider = f })
}

func (t *FileSource) Path() core.Property[string] {
	return core.PropertyFactory(func() string { return t._path }, func(s string) { t._path = s })
}

func (t *FileSource) BasePath() core.Property[string] {
	return core.PropertyFactory(func() string { return t._basePath }, func(s string) { t._basePath = s })
}

func (t *FileSource) Optional() core.Property[bool] {
	return core.PropertyFactory(func() bool { return t._optional }, func(b bool) { t._optional = b })
}

func (t *FileSource) ReloadOnChange() core.Property[bool] {
	return core.PropertyFactory(func() bool { return t._reloadOnchange }, func(b bool) { t._reloadOnchange = b })
}


func (t *FileSource) OnLoadError() core.Property[core.EVENT_A1[IFileLoadExceptionContext]] {
	return core.PropertyFactory(func() core.EVENT_A1[IFileLoadExceptionContext] {
		return t._onloadError
	}, func(a core.EVENT_A1[IFileLoadExceptionContext]) {
		t._onloadError = a
	})
}

func (t *FileSource) EnsureDefaults(builder IConfigurationBuilder) {
	if t._fileProvider == nil {
		t._fileProvider = t
	}
	t._watcher = builder.Properties()["__watcher"].(*IO.FileWatcher)
	if builder.GetFileLoadExceptionHandler() != nil {
		t._onloadError = builder.GetFileLoadExceptionHandler()
	}
}

func (t *FileSource) ResolveFileProvider() {}

func (t *FileSource) GetFileInfo() (IO.IFileInfo, error) {
	if info, err := os.Stat(t._basePath + "/" + t._path); err == nil {
		if file, err := os.Open(t._path); err == nil {
			return &fileInfo{ _file: file, _info: info }, nil
		} else {
			if t._onloadError != nil {
				t._onloadError.Invoke(&loadExceptionContext{ _name: t._path, _err: err })
			}

			return nil, err
		}
	} else {
		if t._onloadError != nil {
			t._onloadError.Invoke(&loadExceptionContext{ _name: t._path, _err: err })
		}
		panic("not found configuration file '" + t._basePath + "/" + t._path + "'" )
		return nil, err
	}
}

func (t *FileSource) Watch() core.IChangeToken {
	token, err := t._watcher.Watch(t._basePath + "/" + t._path)
	if err != nil {
		panic("monitor file error: " + err.Error())
	}
	return token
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
	_name	string
	_err	error
}

func (t *loadExceptionContext) Name() string {
	return t._name
}
func (t *loadExceptionContext) Error() error {
	return t._err
}