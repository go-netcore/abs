// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package http2

import (
	"time"

	"github.com/go-netcore/core"
)

// 本文件只定义 HTTP/2 服务端的配置面，不创建连接，也不启动协议状态机。
// 配置值在服务启动后应视为只读；运行时组件通过各 getter 读取当前值。

// 默认值优先保证协议安全边界和可预测的内存上限，而不是追求最大吞吐。
// 需要调整时通过 AddHttp2 覆盖，不要在运行时直接修改 Options 字段。
const (
	defaultMaxConcurrentStreams        uint32 = 100
	defaultMaxFrameSize                uint32 = 16 << 10
	defaultMaxHeaderListSize           uint32 = 1 << 20
	defaultMaxHeaderBlockSize          uint32 = 1 << 20
	defaultMaxRequestBodySize          int64  = 28 << 20
	defaultMaxResponseBufferSize       int64  = 1 << 20
	defaultHeaderTableSize             uint32 = 4096
	defaultInitialStreamWindowSize     int32  = 65_535
	defaultInitialConnectionWindowSize int32  = 1 << 20
	defaultIdleTimeout                        = 2 * time.Minute
	defaultReadTimeout                        = 30 * time.Second
	defaultWriteTimeout                       = 30 * time.Second
	defaultPingTimeout                        = 15 * time.Second
	defaultMaxResetStreams             uint32 = 100
	defaultMaxContinuationFrames       uint32 = 16
)

// 协议允许范围。setter 用这些值做快速失败校验，避免非法配置进入运行时。
const (
	minFrameSize     uint32 = 16 << 10
	maxFrameSize     uint32 = (1 << 24) - 1
	maxWindowSize    int32  = (1 << 31) - 1
	maxStreamIDValue uint32 = (1 << 31) - 1
)

// Options configures server-side HTTP/2 transport behavior.
//
// Options may be changed during configuration but must be treated as read-only
// after the server starts. Property getters never modify the underlying
// configuration.
type Options struct {
	_mcs   uint32
	_mfs   uint32
	_mhls  uint32
	_mhbs  uint32
	_mrbs  int64
	_mrspb int64
	_hts   uint32
	_isws  int32
	_icws  int32
	_idle  time.Duration
	_read  time.Duration
	_write time.Duration
	_ping  time.Duration
	_mrs   uint32
	_mcf   uint32
	_h2c   bool
}

// Ctor initializes the options with production defaults.
func (t *Options) Ctor() {
	t._mcs = defaultMaxConcurrentStreams
	t._mfs = defaultMaxFrameSize
	t._mhls = defaultMaxHeaderListSize
	t._mhbs = defaultMaxHeaderBlockSize
	t._mrbs = defaultMaxRequestBodySize
	t._mrspb = defaultMaxResponseBufferSize
	t._hts = defaultHeaderTableSize
	t._isws = defaultInitialStreamWindowSize
	t._icws = defaultInitialConnectionWindowSize
	t._idle = defaultIdleTimeout
	t._read = defaultReadTimeout
	t._write = defaultWriteTimeout
	t._ping = defaultPingTimeout
	t._mrs = defaultMaxResetStreams
	t._mcf = defaultMaxContinuationFrames
	t._h2c = false
}

// MaxConcurrentStreams returns a property that gets or sets the maximum number
// of concurrent streams advertised to the peer. Values must be between 1 and
// 2147483647; invalid values panic.
func (t *Options) MaxConcurrentStreams() core.Property[uint32] {
	return core.PropertyFactory(func() uint32 {
		return t._mcs
	}, func(value uint32) {
		if value == 0 || value > maxStreamIDValue {
			panic("http2 max concurrent streams must be between 1 and 2147483647")
		}
		t._mcs = value
	})
}

// MaxFrameSize returns a property that gets or sets the maximum frame payload
// size accepted by the server and advertised through SETTINGS_MAX_FRAME_SIZE.
// Values must be between 16384 and 16777215; invalid values panic.
func (t *Options) MaxFrameSize() core.Property[uint32] {
	return core.PropertyFactory(func() uint32 {
		return t._mfs
	}, func(value uint32) {
		if value < minFrameSize || value > maxFrameSize {
			panic("http2 max frame size must be between 16384 and 16777215")
		}
		t._mfs = value
	})
}

// MaxHeaderListSize returns a property that gets or sets the maximum decoded
// header list size. Each field is charged for its name, value, and 32 bytes of
// overhead. Values must be greater than zero and no greater than 16 MiB;
// invalid values panic.
func (t *Options) MaxHeaderListSize() core.Property[uint32] {
	return core.PropertyFactory(func() uint32 {
		return t._mhls
	}, func(value uint32) {
		if value == 0 || value > defaultMaxHeaderBlockSize*16 {
			panic("http2 max header list size must be greater than zero and within the supported limit")
		}
		t._mhls = value
	})
}

// MaxHeaderBlockSize returns a property that gets or sets the maximum size of a
// complete HEADERS/CONTINUATION block before HPACK decoding, limiting header
// block amplification attacks. Values must be greater than zero and no greater
// than 16 MiB; invalid values panic.
func (t *Options) MaxHeaderBlockSize() core.Property[uint32] {
	return core.PropertyFactory(func() uint32 {
		return t._mhbs
	}, func(value uint32) {
		if value == 0 || value > defaultMaxHeaderBlockSize*16 {
			panic("http2 max header block size must be greater than zero and within the supported limit")
		}
		t._mhbs = value
	})
}

// MaxRequestBodySize returns a property that gets or sets the maximum decoded
// request body size for a single stream. Values must be greater than zero;
// non-positive values panic.
func (t *Options) MaxRequestBodySize() core.Property[int64] {
	return core.PropertyFactory(func() int64 {
		return t._mrbs
	}, func(value int64) {
		if value <= 0 {
			panic("http2 max request body size must be greater than zero")
		}
		t._mrbs = value
	})
}

// MaxResponseBufferSize returns a property that gets or sets the maximum number
// of response body bytes buffered in memory before switching to streaming
// writes. Values must be greater than zero; non-positive values panic.
func (t *Options) MaxResponseBufferSize() core.Property[int64] {
	return core.PropertyFactory(func() int64 {
		return t._mrspb
	}, func(value int64) {
		if value <= 0 {
			panic("http2 max response buffer size must be greater than zero")
		}
		t._mrspb = value
	})
}

// HeaderTableSize returns a property that gets or sets the initial HPACK dynamic
// table size advertised by the server. Values greater than 65536 panic.
func (t *Options) HeaderTableSize() core.Property[uint32] {
	return core.PropertyFactory(func() uint32 {
		return t._hts
	}, func(value uint32) {
		if value > defaultHeaderTableSize*16 {
			panic("http2 header table size exceeds the supported limit")
		}
		t._hts = value
	})
}

// InitialStreamWindowSize returns a property that gets or sets the initial
// per-stream flow-control window size. Values must be between 1 and 2147483647;
// invalid values panic.
func (t *Options) InitialStreamWindowSize() core.Property[int32] {
	return core.PropertyFactory(func() int32 {
		return t._isws
	}, func(value int32) {
		if value <= 0 || value > maxWindowSize {
			panic("http2 initial stream window size must be between 1 and 2147483647")
		}
		t._isws = value
	})
}

// InitialConnectionWindowSize returns a property that gets or sets the initial
// connection-level flow-control window size. Values must be between 1 and
// 2147483647; invalid values panic.
func (t *Options) InitialConnectionWindowSize() core.Property[int32] {
	return core.PropertyFactory(func() int32 {
		return t._icws
	}, func(value int32) {
		if value <= 0 || value > maxWindowSize {
			panic("http2 initial connection window size must be between 1 and 2147483647")
		}
		t._icws = value
	})
}

// IdleTimeout returns a property that gets or sets how long a connection may
// remain without active streams. When it expires, the server sends GOAWAY and
// closes the connection. Non-positive values panic.
func (t *Options) IdleTimeout() core.Property[time.Duration] {
	return durationProperty(&t._idle, "http2 idle timeout")
}

// ReadTimeout returns a property that gets or sets the timeout for reading a
// single frame. Non-positive values panic.
func (t *Options) ReadTimeout() core.Property[time.Duration] {
	return durationProperty(&t._read, "http2 read timeout")
}

// WriteTimeout returns a property that gets or sets the timeout for writing a
// single frame. Non-positive values panic.
func (t *Options) WriteTimeout() core.Property[time.Duration] {
	return durationProperty(&t._write, "http2 write timeout")
}

// PingTimeout returns a property that gets or sets the maximum time to wait for
// a PING ACK. Non-positive values panic.
func (t *Options) PingTimeout() core.Property[time.Duration] {
	return durationProperty(&t._ping, "http2 ping timeout")
}

// MaxResetStreams returns a property that gets or sets the maximum number of
// peer RST_STREAM frames allowed within a measurement window. Exceeding the
// limit is treated as abuse. Non-positive values panic.
func (t *Options) MaxResetStreams() core.Property[uint32] {
	return core.PropertyFactory(func() uint32 {
		return t._mrs
	}, func(value uint32) {
		if value == 0 {
			panic("http2 max reset streams must be greater than zero")
		}
		t._mrs = value
	})
}

// MaxContinuationFrames returns a property that gets or sets the maximum number
// of CONTINUATION frames allowed for a single header block. Non-positive values
// panic.
func (t *Options) MaxContinuationFrames() core.Property[uint32] {
	return core.PropertyFactory(func() uint32 {
		return t._mcf
	}, func(value uint32) {
		if value == 0 {
			panic("http2 max continuation frames must be greater than zero")
		}
		t._mcf = value
	})
}

// EnableH2C returns a property that gets or sets whether cleartext HTTP/2
// negotiation is enabled. It is disabled by default.
func (t *Options) EnableH2C() core.Property[bool] {
	return core.PropertyFactory(func() bool {
		return t._h2c
	}, func(value bool) {
		t._h2c = value
	})
}

// durationProperty 为所有时间配置提供统一的 >0 校验，避免出现零值或负值
// 被解释成“永不超时”。
func durationProperty(field *time.Duration, name string) core.Property[time.Duration] {
	return core.PropertyFactory(func() time.Duration {
		return *field
	}, func(value time.Duration) {
		if value <= 0 {
			panic(name + " must be greater than zero")
		}
		*field = value
	})
}
