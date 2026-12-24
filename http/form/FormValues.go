// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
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
	"os"
	"sync"
	"sync/atomic"

	"github.com/go-netcore/abs/http/features"
	"github.com/go-netcore/abs/http/header"
	"github.com/go-netcore/abs/http/methods"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/collection"
)

// Values stores parsed query and form values and lazily parses multipart files.
type Values struct {
	// Req is the request feature used as the form data source.
	Req features.IHttpRequestFeature
	// Forms holds the merged query and URL-encoded form values.
	Forms url.Values

	_mu          sync.RWMutex
	_parsed      bool
	_parseErr    error
	_filesParsed bool
	_files       IFormFileValues
	_filesErr    error
}

// Ctor initializes the form map for a zero-value Values instance.
func (t *Values) Ctor() {
	t.Forms = make(url.Values)
}

// Ctor_ initializes Values with the specified request feature.
func (t *Values) Ctor_(r features.IHttpRequestFeature) {
	t.Ctor()
	t.Req = r
}

const (
	// maxFormSize 是 URL 编码表单体允许读取的最大字节数。
	maxFormSize = int64(10 << 20)
	// maxMultipartSize 是 multipart 表单体允许读取的最大字节数。
	maxMultipartSize = int64(32 << 20)
)

// ErrBodyTooLarge indicates that a form request body exceeds the parser limit.
var ErrBodyTooLarge = errors.New("form body is too large")

var errBodyTooLarge = ErrBodyTooLarge

// Parse reads query values and an optional URL-encoded body once and caches the
// result for subsequent calls.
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

// parseLocked 解析查询参数和 URL 编码表单体，并在已有错误上聚合新错误。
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

// parseUrlEncodedBody 读取并解析受大小限制的 URL 编码请求体。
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

// mergeFormValues 将来源表单值按顺序合并到目标表单中。
func mergeFormValues(target, source url.Values) {
	for key, values := range source {
		target[key] = append(target[key], values...)
	}
}

// Count returns the number of form keys.
func (t *Values) Count() int {
	t._mu.RLock()
	defer t._mu.RUnlock()
	return len(t.Forms)
}

// ContainsKey reports whether the form contains the specified key.
func (t *Values) ContainsKey(key string) bool {
	t._mu.RLock()
	defer t._mu.RUnlock()
	_, ok := t.Forms[key]
	return ok
}

// TryGet returns a copy of the values associated with key and reports whether
// the key exists.
func (t *Values) TryGet(key string) ([]string, bool) {
	t._mu.RLock()
	defer t._mu.RUnlock()
	r, ok := t.Forms[key]
	return append([]string(nil), r...), ok
}

// Encode returns the form values encoded in URL query format.
func (t *Values) Encode() string {
	t._mu.RLock()
	defer t._mu.RUnlock()
	return t.Forms.Encode()
}

// LastError returns the most recent form parsing error. Parse errors take
// precedence over multipart file parsing errors.
func (t *Values) LastError() error {
	t._mu.RLock()
	defer t._mu.RUnlock()
	if t._parseErr != nil {
		return t._parseErr
	}
	return t._filesErr
}

// Files lazily parses and returns the multipart file collection. The parsed
// collection is cached for subsequent calls.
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

// RemoveAll closes opened multipart file handles and releases temporary storage.
func (t *Values) RemoveAll() error {
	t._mu.Lock()
	defer t._mu.Unlock()
	if t._files == nil {
		return nil
	}
	return t._files.RemoveAll()
}

// parseFilesLocked 读取并解析 multipart 请求体，返回缓存的文件集合。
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

// FileValues provides cached access to files in a parsed multipart form.
type FileValues struct {
	_mu     sync.Mutex
	_fm     *multipart.Form
	_files  map[*multipart.FileHeader]*File
	_closed bool
}

// Ctor is the parameterless constructor for FileValues.
func (t *FileValues) Ctor() {}

// Ctor_ initializes FileValues from a parsed multipart form.
func (t *FileValues) Ctor_(fm *multipart.Form) {
	t._fm = fm
	t._files = make(map[*multipart.FileHeader]*File)
	t._closed = false
}

// errFormDataRemoved 表示 multipart 表单已经被 RemoveAll 关闭。
var errFormDataRemoved = errors.New("multipart form data has been removed")

var (
	_ IFormFileValues = (*FileValues)(nil)
	_ multipart.File  = (*trackedFile)(nil)
)

// GetFile returns the opened file for the first part with the specified name.
// Repeated calls reuse the opened handle until it is closed.
func (t *FileValues) GetFile(name string) (IFormFile, error) {
	if t == nil {
		return nil, errors.New("multipart form data is not available")
	}
	t._mu.Lock()
	defer t._mu.Unlock()
	if t._fm == nil {
		return nil, errors.New("multipart form data is not available")
	}
	if t._closed {
		return nil, errFormDataRemoved
	}
	files, ok := t._fm.File[name]
	if !ok || len(files) == 0 {
		return nil, errors.New("not found file: " + name)
	}
	header := files[0]
	if cached, ok := t._files[header]; ok {
		return cached, nil
	}
	file, err := openMultipartFile(header)
	if err != nil {
		return nil, err
	}
	if t._files == nil {
		t._files = make(map[*multipart.FileHeader]*File)
	}
	result := t.wrapOpenedFile(header, file)
	t._files[header] = result
	return result, nil
}

// GetFiles returns all opened files with the specified name in multipart order.
// Already opened handles are reused; newly opened handles are rolled back if a
// later part fails to open.
func (t *FileValues) GetFiles(name string) (collection.ReadonlyCollection[IFormFile], error) {
	if t == nil {
		return nil, errors.New("multipart form data is not available")
	}
	t._mu.Lock()
	defer t._mu.Unlock()
	if t._fm == nil {
		return nil, errors.New("multipart form data is not available")
	}
	if t._closed {
		return nil, errFormDataRemoved
	}
	headers, ok := t._fm.File[name]
	if !ok {
		return nil, errors.New("not found files: " + name)
	}

	pending := make(map[*multipart.FileHeader]multipart.File)
	pendingOrder := make([]*multipart.FileHeader, 0, len(headers))
	for _, header := range headers {
		if _, exists := t._files[header]; exists {
			continue
		}
		if _, exists := pending[header]; exists {
			continue
		}
		file, err := openMultipartFile(header)
		if err != nil {
			var closeErr error
			for _, pendingHeader := range pendingOrder {
				closeErr = errors.Join(closeErr, pending[pendingHeader].Close())
			}
			if closeErr != nil {
				return nil, errors.Join(err, closeErr)
			}
			return nil, err
		}
		pending[header] = file
		pendingOrder = append(pendingOrder, header)
	}

	if len(pendingOrder) > 0 {
		if t._files == nil {
			t._files = make(map[*multipart.FileHeader]*File)
		}
		for _, header := range pendingOrder {
			t._files[header] = t.wrapOpenedFile(header, pending[header])
		}
	}

	result := &collection.List[IFormFile]{}
	for _, header := range headers {
		result.Add(t._files[header])
	}
	return result.AsReadOnly(), nil
}

// RemoveAll closes all opened file handles and deletes the temporary files
// owned by the multipart form. It is safe to call more than once.
func (t *FileValues) RemoveAll() error {
	if t == nil {
		return nil
	}
	t._mu.Lock()
	if t._closed || t._fm == nil {
		t._mu.Unlock()
		return nil
	}
	t._closed = true
	files := make([]*File, 0, len(t._files))
	for _, file := range t._files {
		if file != nil {
			files = append(files, file)
		}
	}
	t._files = nil
	form := t._fm
	t._mu.Unlock()

	var result error
	for _, file := range files {
		if file._f == nil {
			continue
		}
		if err := file._f.Close(); err != nil {
			result = errors.Join(result, err)
		}
	}
	if err := form.RemoveAll(); err != nil {
		result = errors.Join(result, err)
	}
	return result
}

// openMultipartFile 打开并校验指定的 multipart 文件句柄。
func openMultipartFile(header *multipart.FileHeader) (multipart.File, error) {
	if header == nil {
		return nil, errors.New("multipart file header is not available")
	}
	file, err := header.Open()
	if err != nil {
		return nil, err
	}
	if file == nil {
		return nil, errors.New("multipart file is not available")
	}
	return file, nil
}

// wrapOpenedFile 将已打开句柄包装为受 FileValues 生命周期管理的文件对象。
func (t *FileValues) wrapOpenedFile(header *multipart.FileHeader, file multipart.File) *File {
	return &File{
		_f: &trackedFile{
			_file:   file,
			_owner:  t,
			_header: header,
		},
		_h: header,
	}
}

// release 从缓存中移除已关闭且仍然匹配的文件句柄。
func (t *FileValues) release(header *multipart.FileHeader, file *trackedFile) {
	if t == nil {
		return
	}
	t._mu.Lock()
	defer t._mu.Unlock()
	cached, ok := t._files[header]
	if !ok || cached == nil {
		return
	}
	tracked, ok := cached._f.(*trackedFile)
	if ok && tracked == file {
		delete(t._files, header)
	}
}

// trackedFile 管理底层 multipart 文件句柄的关闭状态和缓存回收。
type trackedFile struct {
	_file     multipart.File
	_owner    *FileValues
	_header   *multipart.FileHeader
	_closed   atomic.Bool
	_once     sync.Once
	_closeErr error
}

// Read 在句柄关闭后返回 os.ErrClosed，否则从底层文件读取。
func (t *trackedFile) Read(p []byte) (int, error) {
	if t._closed.Load() {
		return 0, os.ErrClosed
	}
	return t._file.Read(p)
}

// ReadAt 在句柄关闭后返回 os.ErrClosed，否则从指定偏移读取底层文件。
func (t *trackedFile) ReadAt(p []byte, off int64) (int, error) {
	if t._closed.Load() {
		return 0, os.ErrClosed
	}
	return t._file.ReadAt(p, off)
}

// Seek 在句柄关闭后返回 os.ErrClosed，否则调整底层文件读取偏移。
func (t *trackedFile) Seek(offset int64, whence int) (int64, error) {
	if t._closed.Load() {
		return 0, os.ErrClosed
	}
	return t._file.Seek(offset, whence)
}

// Close 关闭底层句柄、标记不可再用并从缓存中移除。
func (t *trackedFile) Close() error {
	t._once.Do(func() {
		t._closed.Store(true)
		if t._file != nil {
			t._closeErr = t._file.Close()
		}
		if t._owner != nil {
			t._owner.release(t._header, t)
		}
	})
	return t._closeErr
}

// readLimitedBody 最多读取 limit 字节，并在内容超限时返回 errBodyTooLarge。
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

// File is the default IFormFile implementation backed by an opened multipart file.
type File struct {
	_f multipart.File
	_h *multipart.FileHeader
}

// Ctor is the parameterless constructor for File.
func (t *File) Ctor() {}

// File returns the opened multipart file.
func (t *File) File() multipart.File {
	return t._f
}

// FileHeader returns the source multipart file header.
func (t *File) FileHeader() *multipart.FileHeader {
	return t._h
}

// CompareTo always returns 0. Ordering and equality comparison are not
// supported; the method exists only to satisfy the comparer-shaped contract
// and must not be used for sorting, lookup, or deduplication.
func (t *File) CompareTo(target IFormFile) int {
	return 0
}

// GetHashCode returns the type hash code of File.
func (t *File) GetHashCode() uint32 {
	return core.GetType(t).GetHashCode()
}

// ToString returns the original uploaded file name.
func (t *File) ToString() string {
	return t._h.Filename
}
