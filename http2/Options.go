// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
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

// Options 配置服务端 HTTP/2 传输行为。
//
// Options 在配置阶段可变，服务启动后必须视为只读。所有 getter 都不会修改
// 底层配置。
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

// Ctor 初始化生产环境默认值。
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

// MaxConcurrentStreams 是服务端向对端公布的最大并发流数量。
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

// MaxFrameSize 是服务端可接受的最大帧 payload 大小，同时通过
// SETTINGS_MAX_FRAME_SIZE 公布给对端。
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

// MaxHeaderListSize 是服务端可接受的最大解码后 header list 大小。计算时每个
// 字段按 name、value 和 32 字节额外开销累加。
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

// MaxHeaderBlockSize 限制 HPACK 解码前单个完整 HEADERS/CONTINUATION 块的大小，
// 防止 header block 放大攻击。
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

// MaxRequestBodySize 是单个 stream 可接受的最大解码后请求体大小。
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

// MaxResponseBufferSize 是响应体在内存中的最大缓冲量；超过后必须切换为
// 流式写出。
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

// HeaderTableSize 是服务端公布的初始 HPACK 动态表大小。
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

// InitialStreamWindowSize 是每个 stream 的初始流控窗口。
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

// InitialConnectionWindowSize 是连接级初始流控窗口。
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

// IdleTimeout 是连接在没有活跃 stream 时允许保持的最长时间；超时后服务端
// 发送 GOAWAY 并关闭连接。
func (t *Options) IdleTimeout() core.Property[time.Duration] {
	return durationProperty(&t._idle, "http2 idle timeout")
}

// ReadTimeout 是单次帧读取的期限。
func (t *Options) ReadTimeout() core.Property[time.Duration] {
	return durationProperty(&t._read, "http2 read timeout")
}

// WriteTimeout 是单次帧写入的期限。
func (t *Options) WriteTimeout() core.Property[time.Duration] {
	return durationProperty(&t._write, "http2 write timeout")
}

// PingTimeout 是等待 PING ACK 的最长时间。
func (t *Options) PingTimeout() core.Property[time.Duration] {
	return durationProperty(&t._ping, "http2 ping timeout")
}

// MaxResetStreams 是统计窗口内允许的对端 RST_STREAM 最大数量；超过后按滥用
// 行为处理。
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

// MaxContinuationFrames 限制单个 header block 可使用的 CONTINUATION 帧数量。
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

// EnableH2C 开启明文 HTTP/2 协商，默认关闭。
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
