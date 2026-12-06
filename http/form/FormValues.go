// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package form

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/url"
	"sync"

	"github.com/go-netcore/abs/http/features"
	"github.com/go-netcore/abs/http/header"
	"github.com/go-netcore/abs/http/methods"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/collection"
)

type Values struct {
	Req   features.IHttpRequestFeature
	Forms url.Values

	_mu          sync.RWMutex
	_parsed      bool
	_parseErr    error
	_filesParsed bool
	_files       IFormFileValues
	_filesErr    error
}

func (t *Values) Ctor() {
	t.Forms = make(url.Values)
}

func (t *Values) Ctor_(r features.IHttpRequestFeature) {
	t.Ctor()
	t.Req = r
}

const (
	maxFormSize      = int64(10 << 20)
	maxMultipartSize = int64(32 << 20)
)

// ErrBodyTooLarge 表示表单请求体超过解析器允许的上限。
var ErrBodyTooLarge = errors.New("form body is too large")

var errBodyTooLarge = ErrBodyTooLarge

func (t *Values) Parse() error {
	t._mu.Lock()
	defer t._mu.Unlock()
	if t._parsed {
		return t._parseErr
	}
	t._parsed = true
	if t.Forms == nil {
		t.Forms = make(url.Values)
	}
	t._parseErr = t.parseLocked()
	return t._parseErr
}

func (t *Values) parseLocked() error {
	if t.Req == nil {
		return errors.New("form request feature is not available")
	}

	var result error
	method := t.Req.Method().Get()
	if methods.IsPost(method) || methods.IsPut(method) || methods.IsPatch(method) {
		contentType := ""
		if headers := t.Req.Headers().Get(); headers != nil {
			contentType = headers.Get(header.ContentType)
		}
		if contentType != "" {
			mediaType, _, err := mime.ParseMediaType(contentType)
			if err != nil {
				result = errors.Join(result, fmt.Errorf("parse form content type: %w", err))
			} else if mediaType == "application/x-www-form-urlencoded" {
				bodyValues, err := t.parseUrlEncodedBody()
				if err != nil {
					result = errors.Join(result, err)
				}
				mergeFormValues(t.Forms, bodyValues)
			}
		}
	}

	rawURL := t.Req.Url().Get()
	if rawURL == nil {
		return errors.Join(result, errors.New("form request URL is not available"))
	}
	queryValues, err := url.ParseQuery(rawURL.RawQuery)
	if err != nil {
		result = errors.Join(result, fmt.Errorf("parse form query: %w", err))
	}
	mergeFormValues(t.Forms, queryValues)
	return result
}

func (t *Values) parseUrlEncodedBody() (url.Values, error) {
	body := t.Req.Body().Get()
	if body == nil {
		return nil, errors.New("form request body is not available")
	}
	data, err := io.ReadAll(io.LimitReader(body, maxFormSize+1))
	if err != nil {
		return nil, fmt.Errorf("read form body: %w", err)
	}
	if int64(len(data)) > maxFormSize {
		return nil, ErrBodyTooLarge
	}
	values, err := url.ParseQuery(string(data))
	if err != nil {
		return values, fmt.Errorf("parse form body: %w", err)
	}
	return values, nil
}

func mergeFormValues(target, source url.Values) {
	for key, values := range source {
		target[key] = append(target[key], values...)
	}
}

func (t *Values) Count() int {
	t._mu.RLock()
	defer t._mu.RUnlock()
	return len(t.Forms)
}

func (t *Values) ContainsKey(key string) bool {
	t._mu.RLock()
	defer t._mu.RUnlock()
	_, ok := t.Forms[key]
	return ok
}

func (t *Values) TryGet(key string) ([]string, bool) {
	t._mu.RLock()
	defer t._mu.RUnlock()
	r, ok := t.Forms[key]
	return append([]string(nil), r...), ok
}

func (t *Values) Encode() string {
	t._mu.RLock()
	defer t._mu.RUnlock()
	return t.Forms.Encode()
}

// LastError 返回最近一次表单操作产生的错误。
// 解析错误优先于文件解析错误。
func (t *Values) LastError() error {
	t._mu.RLock()
	defer t._mu.RUnlock()
	if t._parseErr != nil {
		return t._parseErr
	}
	return t._filesErr
}

func (t *Values) Files() (IFormFileValues, error) {
	t._mu.Lock()
	defer t._mu.Unlock()
	if t._filesParsed {
		return t._files, t._filesErr
	}
	t._filesParsed = true
	t._files, t._filesErr = t.parseFilesLocked()
	return t._files, t._filesErr
}

// RemoveAll 释放已解析 multipart 表单持有的临时存储。
func (t *Values) RemoveAll() error {
	t._mu.Lock()
	defer t._mu.Unlock()
	if t._files == nil {
		return nil
	}
	return t._files.RemoveAll()
}

func (t *Values) parseFilesLocked() (IFormFileValues, error) {
	if t.Req == nil {
		return nil, errors.New("form request feature is not available")
	}
	contentType := ""
	if headers := t.Req.Headers().Get(); headers != nil {
		contentType = headers.Get(header.ContentType)
	}
	if contentType == "" {
		return nil, errors.New("not found multipart/form-data in request Content-Type")
	}
	body := t.Req.Body().Get()
	if body == nil {
		return nil, errors.New("missing form body")
	}
	mediaType, params, err := mime.ParseMediaType(contentType)
	if err != nil || mediaType != "multipart/form-data" {
		return nil, errors.New("not found multipart/form-data in request Content-Type")
	}
	boundary, ok := params["boundary"]
	if !ok || boundary == "" {
		return nil, errors.New("not found multipart boundary param in Content-Type")
	}
	data, err := readLimitedBody(body, maxMultipartSize)
	if err != nil {
		if errors.Is(err, errBodyTooLarge) {
			return nil, ErrBodyTooLarge
		}
		return nil, fmt.Errorf("read multipart form body: %w", err)
	}
	form, err := multipart.NewReader(bytes.NewReader(data), boundary).ReadForm(int64(len(data)))
	if err != nil {
		if form != nil {
			_ = form.RemoveAll()
		}
		return nil, err
	}
	values := &FileValues{}
	values.Ctor_(form)
	return values, nil
}

type FileValues struct {
	_fm *multipart.Form
	_ff map[string][]IFormFile
}

func (t *FileValues) Ctor() {}

func (t *FileValues) Ctor_(fm *multipart.Form) {
	t._fm = fm
	t._ff = make(map[string][]IFormFile)
}

func (t *FileValues) GetFile(name string) (IFormFile, error) {
	if t == nil || t._fm == nil {
		return nil, errors.New("multipart form data is not available")
	}
	if fs, ok := t._fm.File[name]; ok && len(fs) > 0 {
		if f, err := fs[0].Open(); err == nil {
			ff := &File{f, fs[0]}
			if t._ff == nil {
				t._ff = make(map[string][]IFormFile)
			}
			t._ff[name] = append(t._ff[name], ff)
			return ff, nil
		} else {
			return nil, err
		}
	}
	return nil, errors.New("not found file: " + name)
}

func (t *FileValues) GetFiles(name string) (collection.ReadonlyCollection[IFormFile], error) {
	if t == nil || t._fm == nil {
		return nil, errors.New("multipart form data is not available")
	}
	r := &collection.List[IFormFile]{}
	if vs, ok := t._fm.File[name]; ok {
		for _, v := range vs {
			if f, err := v.Open(); err == nil {
				ff := &File{f, v}
				if t._ff == nil {
					t._ff = make(map[string][]IFormFile)
				}
				t._ff[name] = append(t._ff[name], ff)
				r.Add(ff)
			} else {
				return nil, err
			}
		}
		return r.AsReadOnly(), nil
	}
	return nil, errors.New("not found files: " + name)
}

// RemoveAll 删除 multipart 表单持有的临时文件。
func (t *FileValues) RemoveAll() error {
	if t == nil || t._fm == nil {
		return nil
	}
	return t._fm.RemoveAll()
}

func readLimitedBody(body io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, errBodyTooLarge
	}
	return data, nil
}

type File struct {
	_f multipart.File
	_h *multipart.FileHeader
}

func (t *File) Ctor() {}

func (t *File) File() multipart.File {
	return t._f
}
func (t *File) FileHeader() *multipart.FileHeader {
	return t._h
}
func (t *File) CompareTo(target IFormFile) int {
	return 0
}
func (t *File) GetHashCode() uint32 {
	return core.GetType(t).GetHashCode()
}
func (t *File) ToString() string {
	return t._h.Filename
}
