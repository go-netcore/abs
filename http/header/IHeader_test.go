package header

import (
	"bytes"
	"fmt"
	"strconv"
	"sync"
	"testing"
)

func TestDefaultHeaderFromStoreAndWriteTo(t *testing.T) {
	headers := NewDefaultHeaderFromStore(map[string][]string{
		ContentType: {"text/plain"},
		"X-Test":    {"one", "two"},
	})
	if got := headers.Get(ContentType); got != "text/plain" {
		t.Fatalf("Get(Content-Type) = %q", got)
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
	if values := headers.Values(ContentLength); len(values) != 1 || values[0] != "42" {
		t.Fatalf("normalized Content-Length = %#v", values)
	}

	headers.Store().Set(map[string][]string{
		ContentLength: {"42", "43"},
	})
	if got := headers.ContentLength(); got != 0 {
		t.Fatalf("conflicting ContentLength = %d, want 0", got)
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
