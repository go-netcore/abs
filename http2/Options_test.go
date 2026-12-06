package http2

import (
	"testing"
	"time"

	"github.com/go-netcore/core"
)

func newTestOptions() *Options {
	options := core.New[*Options]()
	return options
}

func expectPanic(t *testing.T, action func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	action()
}

func TestOptionsDefaults(t *testing.T) {
	options := newTestOptions()
	tests := []struct {
		name string
		got  any
		want any
	}{
		{"MaxConcurrentStreams", options.MaxConcurrentStreams().Get(), uint32(100)},
		{"MaxFrameSize", options.MaxFrameSize().Get(), uint32(16 << 10)},
		{"MaxHeaderListSize", options.MaxHeaderListSize().Get(), uint32(1 << 20)},
		{"MaxHeaderBlockSize", options.MaxHeaderBlockSize().Get(), uint32(1 << 20)},
		{"MaxRequestBodySize", options.MaxRequestBodySize().Get(), int64(28 << 20)},
		{"MaxResponseBufferSize", options.MaxResponseBufferSize().Get(), int64(1 << 20)},
		{"HeaderTableSize", options.HeaderTableSize().Get(), uint32(4096)},
		{"InitialStreamWindowSize", options.InitialStreamWindowSize().Get(), int32(65535)},
		{"InitialConnectionWindowSize", options.InitialConnectionWindowSize().Get(), int32(1 << 20)},
		{"IdleTimeout", options.IdleTimeout().Get(), 2 * time.Minute},
		{"ReadTimeout", options.ReadTimeout().Get(), 30 * time.Second},
		{"WriteTimeout", options.WriteTimeout().Get(), 30 * time.Second},
		{"PingTimeout", options.PingTimeout().Get(), 15 * time.Second},
		{"MaxResetStreams", options.MaxResetStreams().Get(), uint32(100)},
		{"MaxContinuationFrames", options.MaxContinuationFrames().Get(), uint32(16)},
		{"EnableH2C", options.EnableH2C().Get(), false},
	}
	for _, test := range tests {
		if test.got != test.want {
			t.Fatalf("%s default = %v, want %v", test.name, test.got, test.want)
		}
	}
}

func TestOptionsSettersAcceptBoundaries(t *testing.T) {
	options := newTestOptions()
	options.MaxConcurrentStreams().Set(1)
	options.MaxFrameSize().Set(16 << 10)
	options.MaxFrameSize().Set((1 << 24) - 1)
	options.MaxHeaderListSize().Set(1)
	options.MaxHeaderBlockSize().Set(1)
	options.MaxRequestBodySize().Set(1)
	options.MaxResponseBufferSize().Set(1)
	options.HeaderTableSize().Set(0)
	options.InitialStreamWindowSize().Set(1)
	options.InitialStreamWindowSize().Set((1 << 31) - 1)
	options.InitialConnectionWindowSize().Set(1)
	options.InitialConnectionWindowSize().Set((1 << 31) - 1)
	options.IdleTimeout().Set(time.Nanosecond)
	options.ReadTimeout().Set(time.Nanosecond)
	options.WriteTimeout().Set(time.Nanosecond)
	options.PingTimeout().Set(time.Nanosecond)
	options.MaxResetStreams().Set(1)
	options.MaxContinuationFrames().Set(1)
	options.EnableH2C().Set(true)

	if !options.EnableH2C().Get() || options.MaxFrameSize().Get() != (1<<24)-1 {
		t.Fatal("boundary setters did not persist values")
	}
}

func TestOptionsRejectInvalidValues(t *testing.T) {
	tests := []struct {
		name   string
		action func(*Options)
	}{
		{"MaxConcurrentStreams zero", func(o *Options) { o.MaxConcurrentStreams().Set(0) }},
		{"MaxConcurrentStreams high bit", func(o *Options) { o.MaxConcurrentStreams().Set(1 << 31) }},
		{"MaxFrameSize too small", func(o *Options) { o.MaxFrameSize().Set((16 << 10) - 1) }},
		{"MaxFrameSize too large", func(o *Options) { o.MaxFrameSize().Set(1 << 24) }},
		{"MaxHeaderListSize zero", func(o *Options) { o.MaxHeaderListSize().Set(0) }},
		{"MaxHeaderBlockSize zero", func(o *Options) { o.MaxHeaderBlockSize().Set(0) }},
		{"MaxRequestBodySize zero", func(o *Options) { o.MaxRequestBodySize().Set(0) }},
		{"MaxResponseBufferSize zero", func(o *Options) { o.MaxResponseBufferSize().Set(0) }},
		{"HeaderTableSize too large", func(o *Options) { o.HeaderTableSize().Set(4096*16 + 1) }},
		{"InitialStreamWindowSize zero", func(o *Options) { o.InitialStreamWindowSize().Set(0) }},
		{"InitialConnectionWindowSize zero", func(o *Options) { o.InitialConnectionWindowSize().Set(0) }},
		{"IdleTimeout zero", func(o *Options) { o.IdleTimeout().Set(0) }},
		{"ReadTimeout negative", func(o *Options) { o.ReadTimeout().Set(-time.Second) }},
		{"WriteTimeout zero", func(o *Options) { o.WriteTimeout().Set(0) }},
		{"PingTimeout zero", func(o *Options) { o.PingTimeout().Set(0) }},
		{"MaxResetStreams zero", func(o *Options) { o.MaxResetStreams().Set(0) }},
		{"MaxContinuationFrames zero", func(o *Options) { o.MaxContinuationFrames().Set(0) }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			expectPanic(t, func() { test.action(newTestOptions()) })
		})
	}
}
