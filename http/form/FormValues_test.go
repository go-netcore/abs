package form

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/go-netcore/abs/http/features"
	"github.com/go-netcore/abs/http/header"
	"github.com/go-netcore/abs/http/methods"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/IO"
)

type formTestStream struct {
	IO.StreamBase
	mu        sync.Mutex
	reader    *bytes.Reader
	readBytes int64
}

func newFormTestStream(data []byte) *formTestStream {
	return &formTestStream{reader: bytes.NewReader(data)}
}

func (t *formTestStream) Read(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	n, err := t.reader.Read(p)
	t.readBytes += int64(n)
	return n, err
}

func (t *formTestStream) Readable() bool { return true }

func (t *formTestStream) bytesRead() int64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.readBytes
}

type formTestRequest struct {
	features.IHttpRequestFeature
	method  methods.HttpMethod
	url     *url.URL
	headers header.IHeader
	body    IO.Stream
}

func newFormTestRequest(method methods.HttpMethod, rawURL, body, contentType string) (*formTestRequest, *formTestStream) {
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		panic(err)
	}
	stream := newFormTestStream([]byte(body))
	headers := header.NewDefaultHeader()
	if contentType != "" {
		headers.Set(header.ContentType, contentType)
	}
	return &formTestRequest{
		method:  method,
		url:     parsedURL,
		headers: headers,
		body:    stream,
	}, stream
}

func (t *formTestRequest) Method() core.Property[methods.HttpMethod] {
	return core.PropertyFactory(func() methods.HttpMethod { return t.method }, func(value methods.HttpMethod) { t.method = value })
}

func (t *formTestRequest) Url() core.Property[*url.URL] {
	return core.PropertyFactory(func() *url.URL { return t.url }, func(value *url.URL) { t.url = value })
}

func (t *formTestRequest) Headers() core.Property[header.IHeader] {
	return core.PropertyFactory(func() header.IHeader { return t.headers }, func(value header.IHeader) { t.headers = value })
}

func (t *formTestRequest) Body() core.Property[IO.Stream] {
	return core.PropertyFactory(func() IO.Stream { return t.body }, func(value IO.Stream) { t.body = value })
}

func TestValuesParseInitializesZeroValueAndMergesBodyWithQuery(t *testing.T) {
	request, _ := newFormTestRequest(methods.Post(), "/form?q=query", "a=body", "application/x-www-form-urlencoded; charset=utf-8")
	values := &Values{Req: request}

	if err := values.Parse(); err != nil {
		t.Fatal(err)
	}
	if values.Forms == nil {
		t.Fatal("Parse did not initialize Forms")
	}
	for key, want := range map[string]string{"a": "body", "q": "query"} {
		got, ok := values.TryGet(key)
		if !ok || len(got) != 1 || got[0] != want {
			t.Fatalf("form %q = %v, %v; want %q", key, got, ok, want)
		}
	}
	if values.Count() != 2 {
		t.Fatalf("Count() = %d, want 2", values.Count())
	}
	if values.Encode() == "" {
		t.Fatal("Encode() returned an empty form")
	}
}

func TestValuesParseIsIdempotentAndReadsBodyOnce(t *testing.T) {
	request, stream := newFormTestRequest(methods.Post(), "/form?q=1", "a=1&b=2", "application/x-www-form-urlencoded")
	values := &Values{Req: request}

	if err := values.Parse(); err != nil {
		t.Fatal(err)
	}
	if err := values.Parse(); err != nil {
		t.Fatalf("second Parse failed: %v", err)
	}

	if got := stream.bytesRead(); got != int64(len("a=1&b=2")) {
		t.Fatalf("body read %d bytes across two Parse calls, want %d", got, len("a=1&b=2"))
	}
	if got, ok := values.TryGet("q"); !ok || len(got) != 1 {
		t.Fatalf("query value was duplicated: %v, %v", got, ok)
	}
}

func TestValuesParseRetainsErrorAndDoesNotReadBodyAgain(t *testing.T) {
	request, stream := newFormTestRequest(methods.Get(), "/form?bad=%zz", "ignored", "")
	values := &Values{Req: request}

	first := values.Parse()
	if first == nil {
		t.Fatal("Parse accepted an invalid query string")
	}
	second := values.Parse()
	if second == nil || second.Error() != first.Error() {
		t.Fatalf("second Parse error = %v, want %v", second, first)
	}
	if got := values.LastError(); got == nil || got.Error() != first.Error() {
		t.Fatalf("LastError() = %v, want %v", got, first)
	}
	if got := stream.bytesRead(); got != 0 {
		t.Fatalf("GET body was read %d bytes, want 0", got)
	}
}

func TestValuesFilesCachesMultipartBody(t *testing.T) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("comment", "hello"); err != nil {
		t.Fatal(err)
	}
	part, err := writer.CreateFormFile("upload", "hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(part, "file-content"); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	request, stream := newFormTestRequest(methods.Post(), "/upload", body.String(), writer.FormDataContentType())
	values := &Values{Req: request}
	if err := values.Parse(); err != nil {
		t.Fatal(err)
	}

	first, err := values.Files()
	if err != nil {
		t.Fatal(err)
	}
	second, err := values.Files()
	if err != nil {
		t.Fatalf("second Files failed: %v", err)
	}
	if first == nil || first != second {
		t.Fatal("Files did not return the cached multipart form")
	}
	if got := stream.bytesRead(); got != int64(body.Len()) {
		t.Fatalf("multipart body read %d bytes, want %d", got, body.Len())
	}

	file, err := first.GetFile("upload")
	if err != nil {
		t.Fatal(err)
	}
	defer file.File().Close()
	data, err := io.ReadAll(file.File())
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "file-content" || file.ToString() != "hello.txt" {
		t.Fatalf("file = %q (%q), want file-content (hello.txt)", data, file.ToString())
	}
}

func TestValuesFilesCachesParseFailure(t *testing.T) {
	request, stream := newFormTestRequest(methods.Post(), "/upload", "not a multipart body", "multipart/form-data; boundary=test")
	values := &Values{Req: request}

	first, firstErr := values.Files()
	if first != nil || firstErr == nil {
		t.Fatalf("Files() = %v, %v; want an error", first, firstErr)
	}
	readAfterFirst := stream.bytesRead()

	second, secondErr := values.Files()
	if second != nil || secondErr == nil || secondErr.Error() != firstErr.Error() {
		t.Fatalf("second Files() = %v, %v; want %v", second, secondErr, firstErr)
	}
	if got := stream.bytesRead(); got != readAfterFirst {
		t.Fatalf("body read again after failure: %d -> %d bytes", readAfterFirst, got)
	}
	if got := values.LastError(); got == nil || got.Error() != firstErr.Error() {
		t.Fatalf("LastError() = %v, want %v", got, firstErr)
	}
}

func TestValuesTryGetReturnsCopy(t *testing.T) {
	values := core.New[*Values]()
	values.Forms.Set("single", "value")

	got, ok := values.TryGet("single")
	if !ok || len(got) != 1 {
		t.Fatalf("TryGet() = %v, %v; want one value", got, ok)
	}
	got[0] = "mutated"

	again, _ := values.TryGet("single")
	if again[0] != "value" {
		t.Fatalf("TryGet() exposed internal slice: got %q after caller mutation", again[0])
	}
}

func TestReadLimitedBodyRejectsOversizeBody(t *testing.T) {
	if _, err := readLimitedBody(bytes.NewBufferString("12345"), 4); err == nil {
		t.Fatal("readLimitedBody() accepted an oversized body")
	}
	got, err := readLimitedBody(bytes.NewBufferString("1234"), 4)
	if err != nil || string(got) != "1234" {
		t.Fatalf("readLimitedBody() = %q, %v; want 1234", got, err)
	}
}

func TestValuesRemoveAllIsIdempotent(t *testing.T) {
	values := core.New[*Values]()
	if err := values.RemoveAll(); err != nil {
		t.Fatalf("RemoveAll() before parsing = %v, want nil", err)
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("upload", "hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(part, "file-content"); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request, _ := newFormTestRequest(methods.Post(), "/upload", body.String(), writer.FormDataContentType())
	values.Req = request
	if _, err := values.Files(); err != nil {
		t.Fatal(err)
	}
	if err := values.RemoveAll(); err != nil {
		t.Fatalf("RemoveAll() = %v, want nil", err)
	}
	if err := values.RemoveAll(); err != nil {
		t.Fatalf("second RemoveAll() = %v, want nil", err)
	}
}

type multipartTestFile struct {
	field    string
	filename string
	content  string
}

func newFileValuesForTest(t *testing.T, maxMemory int64, files ...multipartTestFile) (*FileValues, *multipart.Form) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for _, spec := range files {
		part, err := writer.CreateFormFile(spec.field, spec.filename)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(part, spec.content); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	form, err := multipart.NewReader(&body, writer.Boundary()).ReadForm(maxMemory)
	if err != nil {
		t.Fatal(err)
	}
	values := &FileValues{}
	values.Ctor_(form)
	t.Cleanup(func() {
		_ = values.RemoveAll()
		_ = form.RemoveAll()
	})
	return values, form
}

func fileValuesCacheCount(values *FileValues) int {
	values._mu.Lock()
	defer values._mu.Unlock()
	return len(values._files)
}

func TestFileValuesReusesOpenedFiles(t *testing.T) {
	values, _ := newFileValuesForTest(t, 0,
		multipartTestFile{field: "upload", filename: "first.txt", content: "first-content"},
		multipartTestFile{field: "upload", filename: "second.txt", content: "second-content"},
	)

	first, err := values.GetFile("upload")
	if err != nil {
		t.Fatal(err)
	}
	again, err := values.GetFile("upload")
	if err != nil {
		t.Fatal(err)
	}
	if first != again || first.File() != again.File() {
		t.Fatal("GetFile reopened a file that was already cached")
	}
	if got := fileValuesCacheCount(values); got != 1 {
		t.Fatalf("cache count after repeated GetFile = %d, want 1", got)
	}

	firstSet, err := values.GetFiles("upload")
	if err != nil {
		t.Fatal(err)
	}
	secondSet, err := values.GetFiles("upload")
	if err != nil {
		t.Fatal(err)
	}
	if firstSet.Count() != 2 || secondSet.Count() != 2 {
		t.Fatalf("GetFiles counts = %d, %d; want 2, 2", firstSet.Count(), secondSet.Count())
	}
	if got := fileValuesCacheCount(values); got != 2 {
		t.Fatalf("cache count after repeated GetFiles = %d, want 2", got)
	}
	firstArray := firstSet.ToArray()
	secondArray := secondSet.ToArray()
	if firstArray[0] != first || firstArray[0] != secondArray[0] || firstArray[1] != secondArray[1] {
		t.Fatal("GetFiles did not reuse cached file instances in multipart order")
	}

	data, err := io.ReadAll(firstArray[0].File())
	if err != nil || string(data) != "first-content" {
		t.Fatalf("first file = %q, %v; want first-content", data, err)
	}
	data, err = io.ReadAll(firstArray[1].File())
	if err != nil || string(data) != "second-content" {
		t.Fatalf("second file = %q, %v; want second-content", data, err)
	}
}

func TestFileValuesCloseEvictsAndReopens(t *testing.T) {
	values, _ := newFileValuesForTest(t, 0,
		multipartTestFile{field: "upload", filename: "hello.txt", content: "file-content"},
	)

	first, err := values.GetFile("upload")
	if err != nil {
		t.Fatal(err)
	}
	oldFile := first.File()
	if err := oldFile.Close(); err != nil {
		t.Fatalf("File().Close() = %v, want nil", err)
	}
	if err := oldFile.Close(); err != nil {
		t.Fatalf("second File().Close() = %v, want nil", err)
	}
	if _, err := oldFile.Read(make([]byte, 1)); !errors.Is(err, os.ErrClosed) {
		t.Fatalf("Read after Close() = %v, want %v", err, os.ErrClosed)
	}
	if got := fileValuesCacheCount(values); got != 0 {
		t.Fatalf("cache count after Close() = %d, want 0", got)
	}

	second, err := values.GetFile("upload")
	if err != nil {
		t.Fatal(err)
	}
	if second == first || second.File() == oldFile {
		t.Fatal("GetFile returned a closed file instead of reopening it")
	}
	data, err := io.ReadAll(second.File())
	if err != nil || string(data) != "file-content" {
		t.Fatalf("reopened file = %q, %v; want file-content", data, err)
	}
}

func TestFileValuesRemoveAllClosesOpenedFiles(t *testing.T) {
	values, _ := newFileValuesForTest(t, 0,
		multipartTestFile{field: "upload", filename: "hello.txt", content: "file-content"},
	)
	file, err := values.GetFile("upload")
	if err != nil {
		t.Fatal(err)
	}
	opened := file.File()
	if err := values.RemoveAll(); err != nil {
		t.Fatalf("RemoveAll() = %v, want nil", err)
	}
	if _, err := opened.Read(make([]byte, 1)); !errors.Is(err, os.ErrClosed) {
		t.Fatalf("Read after RemoveAll() = %v, want %v", err, os.ErrClosed)
	}
	if _, err := values.GetFile("upload"); !errors.Is(err, errFormDataRemoved) {
		t.Fatalf("GetFile() after RemoveAll() = %v, want %v", err, errFormDataRemoved)
	}
	if _, err := values.GetFiles("upload"); !errors.Is(err, errFormDataRemoved) {
		t.Fatalf("GetFiles() after RemoveAll() = %v, want %v", err, errFormDataRemoved)
	}
	if err := values.RemoveAll(); err != nil {
		t.Fatalf("second RemoveAll() = %v, want nil", err)
	}
}

func TestFileValuesGetFilesRollsBackOnOpenFailure(t *testing.T) {
	values, form := newFileValuesForTest(t, 10,
		multipartTestFile{field: "upload", filename: "first.txt", content: "data"},
		multipartTestFile{field: "upload", filename: "second.txt", content: strings.Repeat("x", 64)},
	)
	if err := form.RemoveAll(); err != nil {
		t.Fatalf("removing temporary file = %v", err)
	}

	files, err := values.GetFiles("upload")
	if err == nil || files != nil {
		t.Fatalf("GetFiles() = %v, %v; want an opening error", files, err)
	}
	if got := fileValuesCacheCount(values); got != 0 {
		t.Fatalf("cache count after partial open failure = %d, want 0", got)
	}

	first, err := values.GetFile("upload")
	if err != nil {
		t.Fatalf("in-memory file was not available after rollback: %v", err)
	}
	data, err := io.ReadAll(first.File())
	if err != nil || string(data) != "data" {
		t.Fatalf("first file after rollback = %q, %v; want data", data, err)
	}
}

func TestFileValuesConcurrentGetCloseAndRemoveAll(t *testing.T) {
	values, _ := newFileValuesForTest(t, 0,
		multipartTestFile{field: "upload", filename: "first.txt", content: "first-content"},
		multipartTestFile{field: "upload", filename: "second.txt", content: "second-content"},
	)
	const (
		workers    = 16
		iterations = 50
	)
	var (
		wg        sync.WaitGroup
		processed atomic.Int64
	)
	errs := make(chan error, workers+1)
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			for iteration := 0; iteration < iterations; iteration++ {
				file, err := values.GetFile("upload")
				if err != nil {
					if !errors.Is(err, errFormDataRemoved) {
						errs <- fmt.Errorf("GetFile worker %d iteration %d: %w", index, iteration, err)
					}
					continue
				}
				if index%4 == 0 {
					if err := file.File().Close(); err != nil && !errors.Is(err, os.ErrClosed) {
						errs <- fmt.Errorf("Close worker %d iteration %d: %w", index, iteration, err)
						continue
					}
				}
				files, err := values.GetFiles("upload")
				if err != nil {
					if !errors.Is(err, errFormDataRemoved) {
						errs <- fmt.Errorf("GetFiles worker %d iteration %d: %w", index, iteration, err)
					}
					continue
				}
				if files.Count() != 2 {
					errs <- fmt.Errorf("GetFiles worker %d iteration %d count = %d, want 2", index, iteration, files.Count())
					continue
				}
				if processed.Add(1) == workers*iterations/2 {
					if err := values.RemoveAll(); err != nil {
						errs <- fmt.Errorf("RemoveAll: %w", err)
					}
				}
			}
		}(worker)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
}
