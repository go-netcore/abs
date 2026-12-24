package header

import (
	"bytes"
	"errors"
	"fmt"
	"net/textproto"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/go-netcore/core"
)

func TestDefaultHeaderFromStoreAndWriteTo(t *testing.T) {
	headers := NewDefaultHeaderFromStore(map[string][]string{
		ContentType: {"text/plain"},
		"X-Test":    {"one", "two"},
	})
	if got := headers.Get(ContentType); got != "text/plain" {
		t.Fatalf("Get(Content-Type) = %q", got)
	}
	if got := headers.ContentType().Get(); len(got) != 1 || got[0] != "text/plain" {
		t.Fatalf("ContentType().Get() = %#v", got)
	}

	var buffer bytes.Buffer
	if err := headers.WriteTo(&buffer, nil); err != nil {
		t.Fatalf("WriteTo() error = %v", err)
	}
	wire := buffer.String()
	for _, want := range []string{"Content-Type: text/plain\r\n", "X-Test: one\r\n", "X-Test: two\r\n"} {
		if !bytes.Contains([]byte(wire), []byte(want)) {
			t.Fatalf("WriteTo() = %q, missing %q", wire, want)
		}
	}

	buffer.Reset()
	if err := headers.WriteTo(&buffer, map[string]bool{"X-Test": true}); err != nil {
		t.Fatalf("WriteTo(exclude) error = %v", err)
	}
	if bytes.Contains(buffer.Bytes(), []byte("X-Test")) {
		t.Fatalf("WriteTo(exclude) retained excluded header: %q", buffer.String())
	}
}

type writeOnlyHeaderBuffer struct {
	data bytes.Buffer
}

func (t *writeOnlyHeaderBuffer) Write(p []byte) (int, error) {
	return t.data.Write(p)
}

type discardHeaderWriter struct{}

func (discardHeaderWriter) Write(p []byte) (int, error)       { return len(p), nil }
func (discardHeaderWriter) WriteString(s string) (int, error) { return len(s), nil }

func TestDefaultHeaderWriteToFallbackWriter(t *testing.T) {
	headers := NewDefaultHeader()
	headers.Set("X-Test", "value")
	writer := &writeOnlyHeaderBuffer{}
	if err := headers.WriteTo(writer, nil); err != nil {
		t.Fatalf("WriteTo() error = %v", err)
	}
	if !bytes.Contains(writer.data.Bytes(), []byte("X-Test: value\r\n")) {
		t.Fatalf("WriteTo() = %q", writer.data.String())
	}
}

func TestDefaultHeaderZeroValueAndSnapshotIsolation(t *testing.T) {
	var headers DefaultHeader
	headers.Add("X-Test", "one")
	headers.Add("X-Test", "two")

	values := headers.Values("X-Test")
	values[0] = "mutated"
	if got := headers.Get("X-Test"); got != "one" {
		t.Fatalf("Values returned a live slice: got %q", got)
	}

	store := headers.Store().Get()
	store["X-Test"][0] = "mutated"
	store["X-Added"] = []string{"value"}
	if got := headers.Get("X-Test"); got != "one" {
		t.Fatalf("Store returned a live map: got %q", got)
	}
	if headers.ContainsKey("X-Added") {
		t.Fatal("mutating Store snapshot changed the header")
	}

	headers.Store().Set(map[string][]string{
		"X-Replacement": {"value"},
	})
	if headers.ContainsKey("X-Test") || headers.Get("X-Replacement") != "value" {
		t.Fatalf("Store.Set did not replace the header: %#v", headers.Store().Get())
	}
}

func TestDefaultHeaderContentLength(t *testing.T) {
	headers := NewDefaultHeader()
	headers.Store().Set(map[string][]string{
		ContentLength: {" 42 ", "42"},
	})
	if got := headers.ContentLength(); got != 42 {
		t.Fatalf("ContentLength = %d, want 42", got)
	}
	if values := headers.Values(ContentLength); len(values) != 2 || values[0] != " 42 " || values[1] != "42" {
		t.Fatalf("ContentLength() modified stored values: %#v", values)
	}

	headers.Store().Set(map[string][]string{
		ContentLength: {"42", "43"},
	})
	if got := headers.ContentLength(); got != 0 {
		t.Fatalf("conflicting ContentLength = %d, want 0", got)
	}
}

func TestParseContentLength(t *testing.T) {
	tests := []struct {
		name    string
		values  []string
		want    int64
		present bool
		wantErr bool
	}{
		{name: "absent", values: nil},
		{name: "empty", values: []string{}},
		{name: "zero", values: []string{"0"}, want: 0, present: true},
		{name: "trimmed", values: []string{" \t42\t "}, want: 42, present: true},
		{name: "leading zeros", values: []string{"0042"}, want: 42, present: true},
		{name: "equivalent repeated values", values: []string{"42", "042"}, want: 42, present: true},
		{name: "plus sign", values: []string{"+5"}, present: true, wantErr: true},
		{name: "negative", values: []string{"-1"}, present: true, wantErr: true},
		{name: "empty value", values: []string{" \t "}, present: true, wantErr: true},
		{name: "internal whitespace", values: []string{"5 5"}, present: true, wantErr: true},
		{name: "comma list", values: []string{"5, 5"}, present: true, wantErr: true},
		{name: "non digit", values: []string{"0x10"}, present: true, wantErr: true},
		{name: "overflow", values: []string{"9223372036854775808"}, present: true, wantErr: true},
		{name: "conflicting values", values: []string{"42", "43"}, present: true, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			h := NewDefaultHeaderFromStore(map[string][]string{ContentLength: test.values})
			got, present, err := h.ParseContentLength()
			if present != test.present {
				t.Fatalf("present = %t, want %t", present, test.present)
			}
			if test.wantErr {
				if !errors.Is(err, ErrInvalidContentLength) {
					t.Fatalf("error = %v, want ErrInvalidContentLength", err)
				}
				if got != 0 {
					t.Fatalf("length = %d, want 0 on error", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("error = %v", err)
			}
			if got != test.want {
				t.Fatalf("length = %d, want %d", got, test.want)
			}
		})
	}
}

func TestDefaultHeaderCaseInsensitiveKeys(t *testing.T) {
	headers := NewDefaultHeader()
	headers.Set("content-type", "application/json")

	if got := headers.Get("Content-Type"); got != "application/json" {
		t.Fatalf("Get(Content-Type) = %q, want application/json", got)
	}
	if got := headers.Get("CONTENT-TYPE"); got != "application/json" {
		t.Fatalf("Get(CONTENT-TYPE) = %q, want application/json", got)
	}
	if got := headers.Values("content-type"); len(got) != 1 || got[0] != "application/json" {
		t.Fatalf("Values(content-type) = %#v, want [application/json]", got)
	}
	if got := headers.ContentType().Get(); len(got) != 1 || got[0] != "application/json" {
		t.Fatalf("ContentType().Get() = %#v, want [application/json]", got)
	}
	if !headers.ContainsKey("CoNtEnT-TyPe") {
		t.Fatal("ContainsKey() did not match a differently cased key")
	}

	store := headers.Store().Get()
	if len(store) != 1 {
		t.Fatalf("normalized store = %#v, want one canonical key", store)
	}
	if values, ok := store[ContentType]; !ok || len(values) != 1 || values[0] != "application/json" {
		t.Fatalf("normalized store[Content-Type] = %#v, present = %v", values, ok)
	}
	if _, ok := store["content-type"]; ok {
		t.Fatalf("normalized store retained a non-canonical key: %#v", store)
	}
	headers.Set("connection", "keep-alive")
	if !headers.ContainsValue("CONNECTION", "KEEP-ALIVE") {
		t.Fatal("ContainsValue() did not match a differently cased key and token value")
	}

	headers.Add("x-test", "one")
	headers.Add("X-TEST", "two")
	if got := headers.Values("X-Test"); len(got) != 2 || got[0] != "one" || got[1] != "two" {
		t.Fatalf("Add() with mixed case values = %#v, want [one two]", got)
	}

	headers.Set("X-test", "three")
	if got := headers.Values("x-TEST"); len(got) != 1 || got[0] != "three" {
		t.Fatalf("Set() with mixed case values = %#v, want [three]", got)
	}

	headers.SetValues("x-multi", []string{"first", "second"})
	if got := headers.Values("X-Multi"); len(got) != 2 || got[0] != "first" || got[1] != "second" {
		t.Fatalf("SetValues() with mixed case values = %#v, want [first second]", got)
	}

	headers.Del("X-TEST")
	if headers.ContainsKey("x-test") {
		t.Fatal("Del() did not remove a differently cased key")
	}
}

func TestDefaultHeaderContentLengthCaseInsensitive(t *testing.T) {
	headers := NewDefaultHeader()
	headers.Set("content-length", "42")
	if got := headers.ContentLength(); got != 42 {
		t.Fatalf("ContentLength() = %d, want 42", got)
	}
	if got := headers.Get("CONTENT-LENGTH"); got != "42" {
		t.Fatalf("Get(CONTENT-LENGTH) = %q, want 42", got)
	}

	headers.Store().Set(map[string][]string{
		"content-length": {"7"},
		"CONTENT-LENGTH": {"7"},
	})
	if got := headers.ContentLength(); got != 7 {
		t.Fatalf("ContentLength() after mixed case Store.Set = %d, want 7", got)
	}
	if store := headers.Store().Get(); len(store) != 1 {
		t.Fatalf("mixed case Store.Set produced %#v, want one canonical key", store)
	}
	if got := headers.Values(ContentLength); len(got) != 2 || got[0] != "7" || got[1] != "7" {
		t.Fatalf("content-length values = %#v, want [7 7] unchanged", got)
	}

	headers.Store().Set(map[string][]string{
		"content-length": {"7"},
		"CONTENT-LENGTH": {"8"},
	})
	if got := headers.ContentLength(); got != 0 {
		t.Fatalf("conflicting mixed case ContentLength = %d, want 0", got)
	}
}

func TestDefaultHeaderStoreNormalizesFieldNames(t *testing.T) {
	headers := NewDefaultHeaderFromStore(map[string][]string{
		"content-type": {"text/plain"},
		"X-Test":       {"canonical"},
		"x-test":       {"lower"},
	})
	store := headers.Store().Get()
	if len(store) != 2 {
		t.Fatalf("normalized store = %#v, want two keys", store)
	}
	if got := store[ContentType]; len(got) != 1 || got[0] != "text/plain" {
		t.Fatalf("store[Content-Type] = %#v, want [text/plain]", got)
	}
	if got := store["X-Test"]; len(got) != 2 || got[0] != "canonical" || got[1] != "lower" {
		t.Fatalf("store[X-Test] = %#v, want [canonical lower]", got)
	}
	if _, ok := store["content-type"]; ok {
		t.Fatalf("NewDefaultHeaderFromStore retained a non-canonical key: %#v", store)
	}
	if _, ok := store["x-test"]; ok {
		t.Fatalf("NewDefaultHeaderFromStore retained a merged lower-case key: %#v", store)
	}

	replacement := NewDefaultHeader()
	replacement.Store().Set(map[string][]string{
		"content-type": {"application/json"},
		"X-Test":       {"one"},
		"x-test":       {"two"},
	})
	store = replacement.Store().Get()
	if len(store) != 2 {
		t.Fatalf("Store.Set() produced %#v, want two keys", store)
	}
	if got := store[ContentType]; len(got) != 1 || got[0] != "application/json" {
		t.Fatalf("Store.Set()[Content-Type] = %#v, want [application/json]", got)
	}
	if got := store["X-Test"]; len(got) != 2 || got[0] != "one" || got[1] != "two" {
		t.Fatalf("Store.Set()[X-Test] = %#v, want [one two]", got)
	}
}

func TestDefaultHeaderPseudoHeaderKeysAreExact(t *testing.T) {
	headers := NewDefaultHeader()
	headers.Set(":method", "GET")
	headers.Set(":METHOD", "POST")
	headers.Set(":path", "/")

	if got := headers.Get(":method"); got != "GET" {
		t.Fatalf("Get(:method) = %q, want GET", got)
	}
	if got := headers.Get(":METHOD"); got != "POST" {
		t.Fatalf("Get(:METHOD) = %q, want POST", got)
	}
	if headers.ContainsKey(":Method") {
		t.Fatal("pseudo-header lookup unexpectedly ignored case")
	}
	store := headers.Store().Get()
	for _, key := range []string{":method", ":METHOD", ":path"} {
		if _, ok := store[key]; !ok {
			t.Fatalf("pseudo-header %q was not stored exactly: %#v", key, store)
		}
	}
}

func TestHeaderNameConstantsAreCanonical(t *testing.T) {
	names := []string{
		Baggage,
		ContentMD5,
		DNT,
		ETag,
		TE,
		TraceParent,
		TraceState,
		WWWAuthenticate,
		XUACompatible,
		XXSSProtection,
	}
	for _, name := range names {
		if canonical := textproto.CanonicalMIMEHeaderKey(name); canonical != name {
			t.Errorf("header constant %q is not canonical, want %q", name, canonical)
			continue
		}
		headers := NewDefaultHeader()
		headers.Set(name, "value")
		if got := headers.Get(name); got != "value" {
			t.Errorf("Get(%q) = %q, want value", name, got)
		}
		if _, ok := headers.Store().Get()[name]; !ok {
			t.Errorf("Store().Get() did not use canonical key %q", name)
		}
	}
}

func TestDefaultHeaderWireExclusionIsCaseInsensitive(t *testing.T) {
	headers := NewDefaultHeader()
	headers.Set("x-test", "value")

	wire, err := headers.ToString(map[string]bool{"X-TEST": true})
	if err != nil {
		t.Fatalf("ToString() error = %v", err)
	}
	if wire != "" {
		t.Fatalf("ToString(exclude) = %q, want empty", wire)
	}

	var buffer bytes.Buffer
	if err := headers.WriteTo(&buffer, map[string]bool{"x-test": true}); err != nil {
		t.Fatalf("WriteTo() error = %v", err)
	}
	if buffer.Len() != 0 {
		t.Fatalf("WriteTo(exclude) = %q, want empty", buffer.String())
	}

	wire, err = headers.ToString(map[string]bool{"X-TEST": false})
	if err != nil {
		t.Fatalf("ToString(include) error = %v", err)
	}
	if wire != "X-Test: value\r\n" {
		t.Fatalf("ToString(include) = %q, want canonical header line", wire)
	}
}

func TestDefaultHeaderWireSerializationRejectsInvalidNames(t *testing.T) {
	names := []string{"", "Bad Name", "X:Bad", "X\r\nInjected", ":path", "中文"}
	for _, name := range names {
		t.Run(fmt.Sprintf("%q", name), func(t *testing.T) {
			headers := NewDefaultHeader()
			headers.Store().Set(map[string][]string{
				"X-Good": {"value"},
				name:     {"value"},
			})

			wire, err := headers.ToString(nil)
			if !errors.Is(err, errInvalidHeaderName) {
				t.Fatalf("ToString() error = %v, want ErrInvalidHeaderName", err)
			}
			if wire != "" {
				t.Fatalf("ToString() returned partial wire %q", wire)
			}

			var buffer bytes.Buffer
			if err := headers.WriteTo(&buffer, nil); !errors.Is(err, errInvalidHeaderName) {
				t.Fatalf("WriteTo() error = %v, want ErrInvalidHeaderName", err)
			}
			if buffer.Len() != 0 {
				t.Fatalf("WriteTo() wrote partial header block %q", buffer.String())
			}

			wire, err = headers.ToString(map[string]bool{name: true})
			if err != nil {
				t.Fatalf("ToString(exclude invalid) error = %v", err)
			}
			if wire != "X-Good: value\r\n" {
				t.Fatalf("ToString(exclude invalid) = %q, want only valid header", wire)
			}
		})
	}
}

func TestDefaultHeaderWireSerializationRejectsInvalidValues(t *testing.T) {
	values := []string{
		"bad\x00value",
		"bad\x01value",
		"bad\x08value",
		"bad\nvalue",
		"bad\x0bvalue",
		"bad\x0cvalue",
		"bad\rvalue",
		"bad\x1fvalue",
		"bad\x7fvalue",
		"value\r\nX-Injected: yes",
	}
	for _, value := range values {
		t.Run(fmt.Sprintf("%q", value), func(t *testing.T) {
			headers := NewDefaultHeader()
			headers.Store().Set(map[string][]string{
				"X-Good": {"ok"},
				"X-Test": {value},
			})

			wire, err := headers.ToString(nil)
			if !errors.Is(err, errInvalidHeaderValue) {
				t.Fatalf("ToString() error = %v, want ErrInvalidHeaderValue", err)
			}
			if wire != "" {
				t.Fatalf("ToString() returned partial wire %q", wire)
			}

			var buffer bytes.Buffer
			if err := headers.WriteTo(&buffer, nil); !errors.Is(err, errInvalidHeaderValue) {
				t.Fatalf("WriteTo() error = %v, want ErrInvalidHeaderValue", err)
			}
			if buffer.Len() != 0 {
				t.Fatalf("WriteTo() wrote partial header block %q", buffer.String())
			}
		})
	}
}

func TestDefaultHeaderWireSerializationAllowsRFC9110FieldValues(t *testing.T) {
	tests := []struct {
		value string
		want  string
	}{
		{value: "", want: "X-Test: \r\n"},
		{value: "plain", want: "X-Test: plain\r\n"},
		{value: "with space", want: "X-Test: with space\r\n"},
		{value: "with\ttab", want: "X-Test: with\ttab\r\n"},
		{value: "obs\x80\xfftext", want: "X-Test: obs\x80\xfftext\r\n"},
		{value: " \tvalue\t ", want: "X-Test: value\r\n"},
	}
	for _, test := range tests {
		t.Run(fmt.Sprintf("%q", test.value), func(t *testing.T) {
			headers := NewDefaultHeader()
			headers.Set("X-Test", test.value)

			wire, err := headers.ToString(nil)
			if err != nil {
				t.Fatalf("ToString() error = %v", err)
			}
			if wire != test.want {
				t.Fatalf("ToString() = %q, want %q", wire, test.want)
			}

			var buffer bytes.Buffer
			if err := headers.WriteTo(&buffer, nil); err != nil {
				t.Fatalf("WriteTo() error = %v", err)
			}
			if buffer.String() != test.want {
				t.Fatalf("WriteTo() = %q, want %q", buffer.String(), test.want)
			}
		})
	}
}

func TestDefaultHeaderWriteToValidatesAllFieldsBeforeWriting(t *testing.T) {
	headers := NewDefaultHeader()
	headers.Store().Set(map[string][]string{
		"X-Good-1": {"one"},
		"X-Good-2": {"two"},
		"X-Good-3": {"three"},
		"X-Bad":    {"bad\r\nvalue"},
	})

	for iteration := 0; iteration < 100; iteration++ {
		var buffer bytes.Buffer
		if err := headers.WriteTo(&buffer, nil); !errors.Is(err, errInvalidHeaderValue) {
			t.Fatalf("WriteTo() iteration %d error = %v, want ErrInvalidHeaderValue", iteration, err)
		}
		if buffer.Len() != 0 {
			t.Fatalf("WriteTo() iteration %d wrote partial header block %q", iteration, buffer.String())
		}
	}

	writer := &writeOnlyHeaderBuffer{}
	if err := headers.WriteTo(writer, nil); !errors.Is(err, errInvalidHeaderValue) {
		t.Fatalf("WriteTo(fallback) error = %v, want ErrInvalidHeaderValue", err)
	}
	if writer.data.Len() != 0 {
		t.Fatalf("WriteTo(fallback) wrote partial header block %q", writer.data.String())
	}

	wire, err := headers.ToString(map[string]bool{"x-bad": true})
	if err != nil {
		t.Fatalf("ToString(exclude invalid) error = %v", err)
	}
	for _, want := range []string{"X-Good-1: one\r\n", "X-Good-2: two\r\n", "X-Good-3: three\r\n"} {
		if !strings.Contains(wire, want) {
			t.Fatalf("ToString(exclude invalid) = %q, missing %q", wire, want)
		}
	}
	if strings.Contains(wire, "X-Bad") {
		t.Fatalf("ToString(exclude invalid) = %q, retained invalid header", wire)
	}
}

func TestDefaultHeaderReset(t *testing.T) {
	headers := NewDefaultHeader()
	store := headers.Store()
	contentType := headers.ContentType()
	server := headers.Server()
	trailer := headers.Trailer()
	headers.Store().Set(map[string][]string{
		ContentLength: {"42"},
		ContentType:   {"application/json"},
		Server:        {"first", "second"},
		Trailer:       {"X-Check"},
		"X-Test":      {"value"},
	})
	actual := NewDefaultHeader()
	actual.Set("X-Check", "yes")
	headers.Trailer().Set(actual)
	if headers.ContentLength() != 42 {
		t.Fatalf("ContentLength = %d, want 42", headers.ContentLength())
	}

	headers.Reset()

	if got := store.Get(); len(got) != 0 {
		t.Fatalf("Store().Get() after Reset() = %#v, want empty", got)
	}
	if headers.ContainsKey("X-Test") || headers.ContentLength() != 0 {
		t.Fatal("Reset() retained header state")
	}
	if got := contentType.Get(); len(got) != 0 {
		t.Fatalf("cached ContentType().Get() after Reset() = %#v", got)
	}
	if got := server.Get(); len(got) != 0 {
		t.Fatalf("cached Server().Get() after Reset() = %#v", got)
	}
	if got := trailer.Get().Store().Get(); len(got) != 0 {
		t.Fatalf("cached Trailer().Get() after Reset() = %#v", got)
	}
	if headers.Store() != store || headers.ContentType() != contentType ||
		headers.Server() != server || headers.Trailer() != trailer {
		t.Fatal("Reset() discarded cached property wrappers")
	}

	contentType.Set([]string{"text/plain"})
	server.Set([]string{"third"})
	if got := headers.Get(ContentType); got != "text/plain" {
		t.Fatalf("ContentType().Set() after Reset() stored %q", got)
	}
	if got := server.Get(); len(got) != 1 || got[0] != "third" {
		t.Fatalf("Server().Set() after Reset() = %#v", got)
	}

	var zero DefaultHeader
	zero.Reset()
	zero.Set("X-Zero", "value")
	if got := zero.Get("X-Zero"); got != "value" {
		t.Fatalf("zero value after Reset() stored %q", got)
	}
}

func TestDefaultHeaderResetStoreRetention(t *testing.T) {
	headers := NewDefaultHeader()
	for index := 0; index < defaultHeaderResetRetainLimit; index++ {
		headers.Set(fmt.Sprintf("X-Test-%d", index), "value")
	}
	headers.Reset()
	if headers._store == nil {
		t.Fatal("Reset() released a small store")
	}

	for index := 0; index <= defaultHeaderResetRetainLimit; index++ {
		headers.Set(fmt.Sprintf("X-Large-%d", index), "value")
	}
	headers.Reset()
	if headers._store != nil {
		t.Fatalf("Reset() retained an oversized store with limit %d", defaultHeaderResetRetainLimit)
	}
	headers.Set("X-New", "value")
	if got := headers.Get("X-New"); got != "value" {
		t.Fatalf("header after oversized Reset() stored %q", got)
	}
}

func TestDefaultHeaderCachedProperties(t *testing.T) {
	tests := []struct {
		name     string
		key      string
		property func(*DefaultHeader) core.Property[[]string]
	}{
		{name: "Connection", key: Connection, property: func(h *DefaultHeader) core.Property[[]string] { return h.Connection() }},
		{name: "ContentType", key: ContentType, property: func(h *DefaultHeader) core.Property[[]string] { return h.ContentType() }},
		{name: "Date", key: Date, property: func(h *DefaultHeader) core.Property[[]string] { return h.Date() }},
		{name: "Location", key: Location, property: func(h *DefaultHeader) core.Property[[]string] { return h.Location() }},
		{name: "Server", key: Server, property: func(h *DefaultHeader) core.Property[[]string] { return h.Server() }},
		{name: "SetCookie", key: SetCookie, property: func(h *DefaultHeader) core.Property[[]string] { return h.SetCookie() }},
		{name: "TransferEncoding", key: TransferEncoding, property: func(h *DefaultHeader) core.Property[[]string] { return h.TransferEncoding() }},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var headers DefaultHeader
			first := test.property(&headers)
			second := test.property(&headers)
			if first != second {
				t.Fatal("cached property returned a different wrapper")
			}

			first.Set([]string{"first"})
			if got := headers.Get(test.key); got != "first" {
				t.Fatalf("Set() stored %q, want first", got)
			}
			if got := first.Get(); len(got) != 1 || got[0] != "first" {
				t.Fatalf("cached Get() = %#v, want [first]", got)
			}

			headers.Set(test.key, "second")
			if got := first.Get(); len(got) != 1 || got[0] != "second" {
				t.Fatalf("cached Get() did not observe Set(): %#v", got)
			}

			headers.Del(test.key)
			if got := first.Get(); len(got) != 0 {
				t.Fatalf("cached Get() did not observe Del(): %#v", got)
			}
		})
	}
}

func TestDefaultHeaderCachedStoreAndTrailerProperties(t *testing.T) {
	var headers DefaultHeader
	store := headers.Store()
	if store != headers.Store() {
		t.Fatal("Store() returned a different property wrapper")
	}
	store.Set(map[string][]string{ContentType: {"application/json"}})
	if got := store.Get()[ContentType]; len(got) != 1 || got[0] != "application/json" {
		t.Fatalf("Store().Get() = %#v", got)
	}
	headers.Set(ContentType, "text/plain")
	if got := store.Get()[ContentType]; len(got) != 1 || got[0] != "text/plain" {
		t.Fatalf("Store().Get() did not observe Set(): %#v", got)
	}

	trailer := headers.Trailer()
	if trailer != headers.Trailer() {
		t.Fatal("Trailer() returned a different property wrapper")
	}
	headers.Set(Trailer, "X-Check")
	if got := trailer.Get().Get("X-Check"); got != "" {
		t.Fatalf("declared Trailer().Get() = %q, want empty value", got)
	}
	declared := trailer.Get().Store().Get()
	if values, ok := declared["X-Check"]; !ok || values != nil {
		t.Fatalf("declared Trailer().Get() = %#v, want X-Check with nil value", declared)
	}
	replacement := NewDefaultHeader()
	replacement.Set("X-New", "value")
	trailer.Set(replacement)
	if got := headers.Get(Trailer); got != "X-Check" {
		t.Fatalf("Trailer().Set() modified declaration header: %q", got)
	}
	if got := headers.Trailer().Get().Get("X-New"); got != "value" {
		t.Fatalf("Trailer().Set() did not write replacement: %q", got)
	}
	replacement.Set("X-New", "changed")
	if got := headers.Trailer().Get().Get("X-New"); got != "value" {
		t.Fatalf("Trailer().Set() retained caller storage: %q", got)
	}
	trailer.Set(nil)
	if !headers.ContainsKey(Trailer) || headers.Get(Trailer) != "X-Check" {
		t.Fatal("Trailer().Set(nil) modified the declaration header")
	}
	cleared := headers.Trailer().Get().Store().Get()
	if _, exists := cleared["X-New"]; exists {
		t.Fatalf("Trailer().Set(nil) retained actual value: %#v", cleared)
	}
	if values, ok := cleared["X-Check"]; !ok || values != nil {
		t.Fatalf("Trailer().Set(nil) dropped declaration: %#v", cleared)
	}
}

func TestDefaultHeaderTrailerSeparatesDeclarationsAndValues(t *testing.T) {
	headers := NewDefaultHeader()
	declaration := " x-one, X-Two, bad name, x-one "
	headers.Set(Trailer, declaration)

	declared := headers.Trailer().Get().Store().Get()
	if len(declared) != 2 || declared["X-One"] != nil || declared["X-Two"] != nil {
		t.Fatalf("declared trailers = %#v, want X-One and X-Two with nil values", declared)
	}

	actual := NewDefaultHeader()
	actual.Store().Set(map[string][]string{
		"x-one":    {"a1", "a2"},
		"x-two":    {"b"},
		"X-Three":  {"c"},
		"bad name": {"ignored"},
	})
	headers.Trailer().Set(actual)
	if got := headers.Get(Trailer); got != declaration {
		t.Fatalf("raw Trailer header = %q, want %q", got, declaration)
	}
	merged := headers.Trailer().Get().Store().Get()
	if len(merged) != 3 {
		t.Fatalf("merged trailers = %#v, want three fields", merged)
	}
	if got := merged["X-One"]; len(got) != 2 || got[0] != "a1" || got[1] != "a2" {
		t.Fatalf("X-One = %#v, want [a1 a2]", got)
	}
	if got := merged["X-Two"]; len(got) != 1 || got[0] != "b" {
		t.Fatalf("X-Two = %#v, want [b]", got)
	}
	if got := merged["X-Three"]; len(got) != 1 || got[0] != "c" {
		t.Fatalf("X-Three = %#v, want [c]", got)
	}
	if _, exists := merged["bad name"]; exists {
		t.Fatalf("invalid trailer field was exposed: %#v", merged)
	}

	actual.Set("x-one", "mutated")
	if got := headers.Trailer().Get().Get("X-One"); got != "a1" {
		t.Fatalf("Trailer().Set() retained caller storage: %q", got)
	}

	headers.Del(Trailer)
	del := headers.Trailer().Get().Store().Get()
	if len(del) != 3 || del["X-One"][0] != "a1" || del["X-Two"][0] != "b" || del["X-Three"][0] != "c" {
		t.Fatalf("actual trailers after Del(Trailer) = %#v", del)
	}

	headers.Trailer().Set(nil)
	if got := headers.Trailer().Get().Store().Get(); len(got) != 0 {
		t.Fatalf("trailers after Set(nil) = %#v, want empty", got)
	}
}

func TestDefaultHeaderRawPropertiesPreserveValues(t *testing.T) {
	tests := []struct {
		name     string
		key      string
		value    string
		property func(*DefaultHeader) core.Property[[]string]
	}{
		{
			name:  "ContentType parameters",
			key:   ContentType,
			value: "application/json; charset=utf-8",
			property: func(h *DefaultHeader) core.Property[[]string] {
				return h.ContentType()
			},
		},
		{
			name:  "ContentDisposition quoted parameters",
			key:   ContentDisposition,
			value: `form-data; name="file"; filename="a;b.txt"`,
			property: func(h *DefaultHeader) core.Property[[]string] {
				return h.ContentDisposition()
			},
		},
		{
			name:  "Cookie list separated by semicolon",
			key:   Cookie,
			value: "session=abc; theme=dark",
			property: func(h *DefaultHeader) core.Property[[]string] {
				return h.Cookie()
			},
		},
		{
			name:  "SetCookie date comma",
			key:   SetCookie,
			value: "session=abc; Expires=Wed, 21 Oct 2026 07:28:00 GMT; Path=/",
			property: func(h *DefaultHeader) core.Property[[]string] {
				return h.SetCookie()
			},
		},
		{
			name:  "Date comma",
			key:   Date,
			value: "Mon, 02 Jan 2006 15:04:05 GMT",
			property: func(h *DefaultHeader) core.Property[[]string] {
				return h.Date()
			},
		},
		{
			name:  "Location comma",
			key:   Location,
			value: "/next?filter=a,b",
			property: func(h *DefaultHeader) core.Property[[]string] {
				return h.Location()
			},
		},
		{
			name:  "Authorization auth parameters",
			key:   Authorization,
			value: `Digest username="a,b", realm="x"`,
			property: func(h *DefaultHeader) core.Property[[]string] {
				return h.Authorization()
			},
		},
		{
			name:  "ETag quoted comma",
			key:   ETag,
			value: `W/"a,b"`,
			property: func(h *DefaultHeader) core.Property[[]string] {
				return h.ETag()
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			headers := NewDefaultHeader()
			headers.Set(test.key, test.value)
			if got := test.property(headers).Get(); !reflect.DeepEqual(got, []string{test.value}) {
				t.Fatalf("property Get() = %#v, want %#v", got, []string{test.value})
			}
			if got := headers.Values(test.key); !reflect.DeepEqual(got, []string{test.value}) {
				t.Fatalf("Values() = %#v, want %#v", got, []string{test.value})
			}
		})
	}

	headers := NewDefaultHeader()
	first := "session=abc; Expires=Wed, 21 Oct 2026 07:28:00 GMT; Path=/"
	second := "theme=dark; Path=/"
	headers.Add(SetCookie, first)
	headers.Add(SetCookie, second)
	if got := headers.SetCookie().Get(); !reflect.DeepEqual(got, []string{first, second}) {
		t.Fatalf("SetCookie().Get() = %#v, want %#v", got, []string{first, second})
	}
}

func TestDefaultHeaderListProperties(t *testing.T) {
	tests := []struct {
		name     string
		key      string
		values   []string
		want     []string
		property func(*DefaultHeader) core.Property[[]string]
	}{
		{
			name:   "Connection",
			key:    Connection,
			values: []string{"keep-alive, Upgrade"},
			want:   []string{"keep-alive", "Upgrade"},
			property: func(h *DefaultHeader) core.Property[[]string] {
				return h.Connection()
			},
		},
		{
			name:   "TransferEncoding",
			key:    TransferEncoding,
			values: []string{"gzip, chunked"},
			want:   []string{"gzip", "chunked"},
			property: func(h *DefaultHeader) core.Property[[]string] {
				return h.TransferEncoding()
			},
		},
		{
			name:   "IfNoneMatch quoted comma",
			key:    IfNoneMatch,
			values: []string{`W/"a", "b,c", "d"`},
			want:   []string{`W/"a"`, `"b,c"`, `"d"`},
			property: func(h *DefaultHeader) core.Property[[]string] {
				return h.IfNoneMatch()
			},
		},
		{
			name:   "Accept parameters",
			key:    Accept,
			values: []string{"text/html;level=1;q=0.7, application/json;q=0.9"},
			want:   []string{"text/html;level=1;q=0.7", "application/json;q=0.9"},
			property: func(h *DefaultHeader) core.Property[[]string] {
				return h.Accept()
			},
		},
		{
			name:   "Vary multiple physical values",
			key:    Vary,
			values: []string{"Accept-Encoding, User-Agent", "Origin"},
			want:   []string{"Accept-Encoding", "User-Agent", "Origin"},
			property: func(h *DefaultHeader) core.Property[[]string] {
				return h.Vary()
			},
		},
		{
			name:   "Via comment comma",
			key:    Via,
			values: []string{"1.1 proxy (comment, with comma), 1.0 cache"},
			want:   []string{"1.1 proxy (comment, with comma)", "1.0 cache"},
			property: func(h *DefaultHeader) core.Property[[]string] {
				return h.Via()
			},
		},
		{
			name:   "Warning quoted comma",
			key:    Warning,
			values: []string{`199 - "text, with comma"`},
			want:   []string{`199 - "text, with comma"`},
			property: func(h *DefaultHeader) core.Property[[]string] {
				return h.Warning()
			},
		},
		{
			name:   "WebSocket extensions parameters",
			key:    SecWebSocketExtensions,
			values: []string{`permessage-deflate; client_max_window_bits, x-test; foo="a,b"`},
			want:   []string{`permessage-deflate; client_max_window_bits`, `x-test; foo="a,b"`},
			property: func(h *DefaultHeader) core.Property[[]string] {
				return h.SecWebSocketExtensions()
			},
		},
		{
			name:   "empty list elements",
			key:    Connection,
			values: []string{"keep-alive, , Upgrade"},
			want:   []string{"keep-alive", "Upgrade"},
			property: func(h *DefaultHeader) core.Property[[]string] {
				return h.Connection()
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			headers := NewDefaultHeader()
			for _, value := range test.values {
				headers.Add(test.key, value)
			}
			if got := test.property(headers).Get(); !reflect.DeepEqual(got, test.want) {
				t.Fatalf("property Get() = %#v, want %#v", got, test.want)
			}
		})
	}
}

func TestDefaultHeaderParseWebSocketExtensions(t *testing.T) {
	headers := NewDefaultHeader()
	headers.Add(SecWebSocketExtensions, "permessage-deflate; client_max_window_bits; server_no_context_takeover")
	headers.Add(SecWebSocketExtensions, `x-custom; foo="a,b"; empty=""`)

	want := []map[string]string{
		{
			"":                           "permessage-deflate",
			"client_max_window_bits":     "",
			"server_no_context_takeover": "",
		},
		{
			"":      "x-custom",
			"foo":   "a,b",
			"empty": "",
		},
	}
	if got := headers.ParseWebSocketExtensions(); !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseWebSocketExtensions() = %#v, want %#v", got, want)
	}

	headers.Set(SecWebSocketExtensions, "bad; =value, good; token=value, also-bad trailing")
	want = []map[string]string{{"": "good", "token": "value"}}
	if got := headers.ParseWebSocketExtensions(); !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseWebSocketExtensions() malformed input = %#v, want %#v", got, want)
	}
}

func TestDefaultHeaderConcurrentAccess(t *testing.T) {
	headers := NewDefaultHeader()
	headers.Store().Set(map[string][]string{
		ContentLength: {"0"},
		ContentType:   {"text/plain"},
	})

	const (
		writers    = 16
		readers    = 16
		iterations = 200
	)
	var wait sync.WaitGroup
	for writer := 0; writer < writers; writer++ {
		wait.Add(1)
		go func(writer int) {
			defer wait.Done()
			key := fmt.Sprintf("X-Writer-%d", writer)
			for index := 0; index < iterations; index++ {
				value := strconv.Itoa(index)
				switch index % 5 {
				case 0:
					headers.Add(key, value)
				case 1:
					headers.Set(key, value)
				case 2:
					headers.Set(key, value)
					headers.Del(key)
				case 3:
					headers.Store().Set(map[string][]string{
						key: {"replacement-" + value},
					})
				default:
					headers.SetCookie().Set([]string{"session=" + value})
				}
			}
		}(writer)
	}
	for reader := 0; reader < readers; reader++ {
		wait.Add(1)
		go func(reader int) {
			defer wait.Done()
			key := fmt.Sprintf("X-Writer-%d", reader%writers)
			for index := 0; index < iterations; index++ {
				headers.Get(key)
				headers.Values(key)
				headers.ContainsKey(key)
				headers.ContainsValue(ContentType, "text/plain")
				headers.Store().Get()
				headers.ContentLength()
				headers.ContentType().Get()
				headers.SetCookie().Get()
				headers.ToString(nil)
			}
		}(reader)
	}
	wait.Wait()

	if headers.ContentLength() != 0 {
		t.Fatal("concurrent Store.Set unexpectedly retained Content-Length")
	}
}

func TestDefaultHeaderCachedPropertiesConcurrentAccess(t *testing.T) {
	headers := NewDefaultHeader()
	const (
		workers    = 16
		iterations = 100
	)
	var wait sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for index := 0; index < iterations; index++ {
				headers.Store().Set(map[string][]string{ContentType: {"text/plain"}})
				headers.Connection().Set([]string{"close"})
				headers.ContentType().Set([]string{"application/json"})
				headers.Date().Set([]string{"Mon, 02 Jan 2006 15:04:05 GMT"})
				headers.Location().Set([]string{"/next"})
				headers.Server().Set([]string{"test"})
				headers.SetCookie().Set([]string{"session=abc"})
				headers.TransferEncoding().Set([]string{"chunked"})
				headers.Set(Trailer, "X-Check")
				_ = headers.ContentType().Get()
				_ = headers.TransferEncoding().Get()
				_ = headers.Store().Get()
				_ = headers.Trailer().Get()
			}
		}()
	}
	wait.Add(1)
	go func() {
		defer wait.Done()
		for index := 0; index < iterations; index++ {
			headers.Reset()
			_ = headers.ContentType().Get()
			_ = headers.Store().Get()
		}
	}()
	wait.Wait()
}

var benchmarkHeaderProperty core.Property[[]string]

func BenchmarkDefaultHeaderPropertyLookup(b *testing.B) {
	headers := NewDefaultHeader()
	_ = headers.ContentType()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchmarkHeaderProperty = headers.ContentType()
	}
}

func BenchmarkDefaultHeaderPropertyGet(b *testing.B) {
	headers := NewDefaultHeader()
	headers.Set(ContentType, "application/json")
	_ = headers.ContentType()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = headers.ContentType().Get()
	}
}

func BenchmarkDefaultHeaderWriteToValidation(b *testing.B) {
	headers := NewDefaultHeader()
	headers.Set(Server, "test")
	headers.Set(ContentType, "application/json")
	headers.Set(ContentLength, "2")
	headers.Set("X-Test", "value")
	writer := discardHeaderWriter{}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := headers.WriteTo(writer, nil); err != nil {
			b.Fatal(err)
		}
	}
}
