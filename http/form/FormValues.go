// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package form

import (
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/url"
)

import (
	"github.com/go-netcore/abs/http/features"
	"github.com/go-netcore/abs/http/header"
	"github.com/go-netcore/abs/http/methods"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/collection"
)

type Values struct {
	Req		features.IHttpRequestFeature
	Forms	url.Values
}

func (t *Values) Ctor() {
	t.Forms = make(url.Values)
}

func (t *Values) Ctor_(r features.IHttpRequestFeature) {
	t.Ctor()
	t.Req = r
}
const maxFormSize = int64(10 << 20)
func (t *Values) Parse() error {
	if len(t.Forms) == 0 {
		m := t.Req.Method().Get()
		var err error
		//post forms
		if methods.IsPost(m) || methods.IsPut(m) || methods.IsPatch(m) {
			contentType := t.Req.Headers().Get().Get(header.ContentType)
			contentType, _, err = mime.ParseMediaType(contentType)
			if contentType == "application/x-www-form-urlencoded" {
				var b []byte
				b, err = io.ReadAll(io.LimitReader(t.Req.Body().Get(), maxFormSize+1))
				if int64(len(b)) > maxFormSize {
					return errors.New("POST Forms too large")
				}
				t.Forms, err = url.ParseQuery(string(b))
			}
		}
		//query forms
		var fms url.Values
		fms, err = url.ParseQuery(t.Req.Url().Get().RawQuery)
		for k, v := range fms {
			t.Forms[k] = append(t.Forms[k], v...)
		}
		return err
	}
	return nil
}

func (t *Values) Count() int {
	return len(t.Forms)
}

func (t *Values) ContainsKey(key string) bool {
	_, ok := t.Forms[key]
	return ok
}

func (t *Values) TryGet(key string) ([]string, bool) {
	r, ok := t.Forms[key]
	return r, ok
}

func (t *Values) Encode() string {
	return ""
}

func (t *Values) Files() (IFormFileValues, error) {
	v := t.Req.Headers().Get().Get(header.ContentType)
	if v == "" {
		return nil, errors.New("not found multipart/form-data in request Content-Type")
	}
	if t.Req.Body().Get() == nil {
		return nil, errors.New("missing form body")
	}
	d, params, err := mime.ParseMediaType(v)
	if err != nil || !(d == "multipart/form-data") {
		return nil, errors.New("not found multipart/form-data in request Content-Type")
	}
	boundary, ok := params["boundary"]
	if !ok {
		return nil, errors.New("not found multipart boundary param in Content-Type")
	}
	reader := multipart.NewReader(t.Req.Body().Get(), boundary)
	if fs, err := reader.ReadForm(32 << 20); err == nil {
		return &FileValues{ _fm: fs, _ff: make(map[string][]IFormFile) }, nil
	} else {
		return nil, err
	}
}

type FileValues struct {
	_fm		*multipart.Form
	_ff		map[string][]IFormFile

}

func (t *FileValues) Ctor() {}

func (t *FileValues) Ctor_(fm *multipart.Form) {
	t._fm = fm
}

func (t *FileValues) GetFile(name string) (IFormFile, error) {
	if fs, ok := t._fm.File[name]; ok && len(fs) > 0 {
		if f, err := fs[0].Open(); err == nil {
			ff := &File{f, fs[0]}
			t._ff[name] = append(t._ff[name], ff)
			return ff, nil
		} else {
			return nil, err
		}
	}
	return nil, errors.New("not found file: " + name)
}

func (t *FileValues) GetFiles(name string) (collection.ReadonlyCollection[IFormFile], error) {
	r := &collection.List[IFormFile]{}
	if vs, ok := t._fm.File[name]; ok {
		for _, v := range vs {
			if f, err := v.Open(); err == nil {
				ff := &File{f, v }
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

type File struct {
	_f		multipart.File
	_h		*multipart.FileHeader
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