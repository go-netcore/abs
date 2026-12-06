package websockets

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/go-netcore/core"
	"github.com/go-netcore/core/collection"
	"github.com/go-netcore/core/collection/generic"
)

func TestOptionsDefaultsAndZeroValue(t *testing.T) {
	values := []*Options{{}, {}}
	values[1].Ctor()
	for _, options := range values {
		if got := options.KeepAliveInterval().Get(); got != 120*time.Second {
			t.Fatalf("keepalive = %s", got)
		}
		if got := options.Retry().Get(); got != 5 {
			t.Fatalf("retry = %d", got)
		}
		if got := options.MaxReadBufferSize().Get(); got != 1<<20 {
			t.Fatalf("read buffer = %d", got)
		}
		if got := options.MaxWriteBufferSize().Get(); got != 1<<20 {
			t.Fatalf("write buffer = %d", got)
		}
		if got := options.HandshakeTimeout().Get(); got != 30*time.Second {
			t.Fatalf("handshake timeout = %s", got)
		}
		if got := options.CompressionLevel().Get(); got != 1 {
			t.Fatalf("compression = %d", got)
		}
		if got := options.SendMessageTimeout().Get(); got != 30*time.Second {
			t.Fatalf("send timeout = %s", got)
		}
		if got := options.IdleTimeout().Get(); got != 5*time.Minute {
			t.Fatalf("idle timeout = %s", got)
		}
	}
}

func TestOptionsConcurrentGetSet(t *testing.T) {
	options := &Options{}
	const workers = 16
	const iterations = 200
	var wait sync.WaitGroup
	wait.Add(workers)
	for worker := 0; worker < workers; worker++ {
		go func(worker int) {
			defer wait.Done()
			for index := 0; index < iterations; index++ {
				options.KeepAliveInterval().Set(time.Duration(worker*iterations+index) * time.Millisecond)
				_ = options.KeepAliveInterval().Get()
				options.Retry().Set(worker + 1)
				_ = options.Retry().Get()
				options.MaxReadBufferSize().Set(int64(worker*iterations + index + 1))
				_ = options.MaxReadBufferSize().Get()
				options.MaxWriteBufferSize().Set(int64(worker*iterations + index + 1))
				_ = options.MaxWriteBufferSize().Get()
				options.HandshakeTimeout().Set(time.Duration(index+1) * time.Millisecond)
				_ = options.HandshakeTimeout().Get()
				options.SendMessageTimeout().Set(time.Duration(index+1) * time.Millisecond)
				_ = options.SendMessageTimeout().Get()
				options.IdleTimeout().Set(time.Duration(index+1) * time.Millisecond)
				_ = options.IdleTimeout().Get()
				options.CompressionLevel().Set(index%9 + 1)
				_ = options.CompressionLevel().Get()
				options.AutoWriteContinuation().Set(index%2 == 0)
				_ = options.AutoWriteContinuation().Get()
			}
		}(worker)
	}
	wait.Wait()
}

func TestOptionsCloneIsIndependent(t *testing.T) {
	options := core.New[*Options]()
	options.KeepAliveInterval().Set(time.Second)
	options.IdleTimeout().Set(2 * time.Second)
	options.AllowAnyOrigin = true
	options.AllowedOrigins = collection.List[generic.StringValue]{generic.StringValue("https://example.com")}

	clone := options.Clone()
	clone.KeepAliveInterval().Set(3 * time.Second)
	clone.IdleTimeout().Set(4 * time.Second)
	clone.AllowAnyOrigin = false
	clone.AllowedOrigins = append(clone.AllowedOrigins, generic.StringValue("https://other.example"))

	if got := options.KeepAliveInterval().Get(); got != time.Second {
		t.Fatalf("original keepalive foi altered: %s", got)
	}
	if got := options.IdleTimeout().Get(); got != 2*time.Second {
		t.Fatalf("original idle timeout was altered: %s", got)
	}
	if !options.AllowAnyOrigin || len(options.AllowedOrigins) != 1 {
		t.Fatalf("original origin settings were altered: any=%v origins=%v", options.AllowAnyOrigin, options.AllowedOrigins)
	}
	if clone.KeepAliveInterval().Get() != 3*time.Second || clone.IdleTimeout().Get() != 4*time.Second {
		t.Fatal("clone values were not updated independently")
	}
}

func TestOptionsDisableAndDefaultRules(t *testing.T) {
	options := core.New[*Options]()
	options.KeepAliveInterval().Set(0)
	options.SendMessageTimeout().Set(0)
	options.IdleTimeout().Set(-time.Second)
	options.CompressionLevel().Set(-1)
	options.MaxReadBufferSize().Set(0)
	if got := options.KeepAliveInterval().Get(); got != 0 {
		t.Fatalf("keepalive disable = %s", got)
	}
	if got := options.SendMessageTimeout().Get(); got != 0 {
		t.Fatalf("send timeout disable = %s", got)
	}
	if got := options.IdleTimeout().Get(); got != -time.Second {
		t.Fatalf("idle timeout disable = %s", got)
	}
	if got := options.CompressionLevel().Get(); got != -1 {
		t.Fatalf("compression disable = %d", got)
	}
	if got := options.MaxReadBufferSize().Get(); got != 1<<20 {
		t.Fatalf("read buffer fallback = %d", got)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("invalid compression level did not panic")
		}
	}()
	options.CompressionLevel().Set(99)
	_ = fmt.Sprintf("%v", options)
}
