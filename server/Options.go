// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package server

import "time"
import "github.com/go-netcore/core"

// Options for configure HTTP server.
type Options struct {
	_mrfs int64
	_mwfs int64
	_mrbs int64
	_mrhc int
	_rhto time.Duration
	_kato time.Duration
	_mcc  int64
	_cwt  time.Duration
	_rbt  time.Duration
	_log  bool

	_pMaxRequestBufferSize    core.Property[int64]
	_pMaxResponseBufferSize   core.Property[int64]
	_pMaxRequestBodySize      core.Property[int64]
	_pMaxRequestHeaderCount   core.Property[int]
	_pRequestHeadersTimeout   core.Property[time.Duration]
	_pKeepAliveTimeout        core.Property[time.Duration]
	_pRequestBodyTimeout      core.Property[time.Duration]
	_pResponseWriteTimeout    core.Property[time.Duration]
	_pMaxConcurrentConnection core.Property[int64]
	_pEnableLog               core.Property[bool]
}

func (t *Options) Ctor() {
	if t._pMaxRequestBufferSize == nil {
		t._pMaxRequestBufferSize = core.PropertyFactory(func() int64 {
			return t._mrfs
		}, func(d int64) {
			if d <= 0 {
				panic("server option invalid value: max request buffer size cannot be less 0")
			}
			t._mrfs = d
		})
	}
	if t._pMaxResponseBufferSize == nil {
		t._pMaxResponseBufferSize = core.PropertyFactory(func() int64 {
			return t._mwfs
		}, func(d int64) {
			if d <= 0 {
				panic("server option invalid value: max response buffer size cannot be less 0")
			}
			t._mwfs = d
		})
	}
	if t._pMaxRequestBodySize == nil {
		t._pMaxRequestBodySize = core.PropertyFactory(func() int64 {
			return t._mrbs
		}, func(d int64) {
			if d <= 0 {
				panic("server option invalid value: max request body size cannot be less 0")
			}
			t._mrbs = d
		})
	}
	if t._pMaxRequestHeaderCount == nil {
		t._pMaxRequestHeaderCount = core.PropertyFactory(func() int {
			return t._mrhc
		}, func(d int) {
			if d <= 0 {
				panic("server option invalid value: max request header count cannot be less 0")
			}
			t._mrhc = d
		})
	}
	if t._pRequestHeadersTimeout == nil {
		t._pRequestHeadersTimeout = core.PropertyFactory(func() time.Duration {
			return t._rhto
		}, func(d time.Duration) {
			if d <= 0 {
				panic("server option invalid value: request header read timeout cannot be less 0")
			}
			t._rhto = d
		})
	}
	if t._pKeepAliveTimeout == nil {
		t._pKeepAliveTimeout = core.PropertyFactory(func() time.Duration {
			return t._kato
		}, func(d time.Duration) {
			if d <= 0 {
				panic("server option invalid value: keep alive timeout cannot be less 0")
			}
			t._kato = d
		})
	}
	if t._pRequestBodyTimeout == nil {
		t._pRequestBodyTimeout = core.PropertyFactory(func() time.Duration {
			return t._rbt
		}, func(d time.Duration) {
			if d <= 0 {
				panic("server option invalid value: request body timeout cannot be less than or equal to 0")
			}
			t._rbt = d
		})
	}
	if t._pResponseWriteTimeout == nil {
		t._pResponseWriteTimeout = core.PropertyFactory(func() time.Duration {
			return t._cwt
		}, func(d time.Duration) {
			if d <= 0 {
				panic("server option invalid value: response write timeout cannot be less than or equal to 0")
			}
			t._cwt = d
		})
	}
	if t._pMaxConcurrentConnection == nil {
		t._pMaxConcurrentConnection = core.PropertyFactory(func() int64 {
			return t._mcc
		}, func(d int64) {
			if d <= 0 {
				panic("server option invalid value: max concurrent connection cannot be less 0")
			}
			if d < minMaxConcurrentConnection {
				panic("server option invalid value: max concurrent connection cannot be less than 8")
			}
			t._mcc = d
		})
	}
	if t._pEnableLog == nil {
		t._pEnableLog = core.PropertyFactory(func() bool {
			return t._log
		}, func(e bool) {
			t._log = e
		})
	}

	t._mrfs = defaultMaxRequestBufferSize
	t._mwfs = defaultMaxResponseBufferSize
	t._mrbs = defaultMaxRequestBodySize
	t._mrhc = defaultMaxRequestHeaderCount
	t._rhto = defaultRequestHeadersTimeout
	t._kato = defaultKeepAliveTimeout
	t._mcc = defaultMaxConcurrentConnection
	t._cwt = defaultResponseWriteTimeout
	t._rbt = defaultRequestBodyTimeout
	t._log = true
}

const defaultMaxRequestBufferSize = 1024 << 10

// MaxRequestBufferSize get or set maximum size for request buffer,
// default is 1MB.
func (t *Options) MaxRequestBufferSize() core.Property[int64] {
	return t._pMaxRequestBufferSize
}

const defaultMaxResponseBufferSize = 1024 << 10

// MaxResponseBufferSize gets or sets the maximum in-memory response body
// buffer before the response starts. It is not a limit on the total response
// body size; writes after the response starts stream directly to the
// connection. Default is 1MB.
func (t *Options) MaxResponseBufferSize() core.Property[int64] {
	return t._pMaxResponseBufferSize
}

const defaultMaxRequestBodySize = 28 << 20

// MaxRequestBodySize get or set maximum size for response body,
// default is 28MB
func (t *Options) MaxRequestBodySize() core.Property[int64] {
	return t._pMaxRequestBodySize
}

const defaultMaxRequestHeaderCount = 100

// MaxRequestHeaderCount get or set maximum number of entries for request
// header, default is 100.
func (t *Options) MaxRequestHeaderCount() core.Property[int] {
	return t._pMaxRequestHeaderCount
}

const defaultRequestHeadersTimeout = time.Second * 30

// RequestHeadersTimeout get or set the timeout for reading request headers,
// default is 30s.
func (t *Options) RequestHeadersTimeout() core.Property[time.Duration] {
	return t._pRequestHeadersTimeout
}

const defaultKeepAliveTimeout = time.Second * 120

// KeepAliveTimeout get or set timeout for keep-alive of connection,
// default is 120s
func (t *Options) KeepAliveTimeout() core.Property[time.Duration] {
	return t._pKeepAliveTimeout
}

const defaultRequestBodyTimeout = time.Second * 30

// RequestBodyTimeout gets or sets the total request body deadline measured from the completion
// of request header parsing, with a default of 30 seconds. Later reads do not refresh the deadline.
func (t *Options) RequestBodyTimeout() core.Property[time.Duration] {
	return t._pRequestBodyTimeout
}

const defaultResponseWriteTimeout = time.Second * 30

// ResponseWriteTimeout Get or set the deadline for a single response write, with a default of 30
// seconds. Each actual write will refresh the deadline to prevent active clients from being
// mistakenly damaged by a fixed absolute deadline.
func (t *Options) ResponseWriteTimeout() core.Property[time.Duration] {
	return t._pResponseWriteTimeout
}

const defaultMaxConcurrentConnection = 1 << 32

// 本地伪线程池的正数并发上限最小为 8；此处提前校验，避免服务启动后才在
// listener 任务中 panic。
const minMaxConcurrentConnection int64 = 8

// MaxConcurrentConnection get or set maximum number of concurrent
// connections, default is 1 << 32. A positive value cannot be less than 8.
func (t *Options) MaxConcurrentConnection() core.Property[int64] {
	return t._pMaxConcurrentConnection
}

// EnableLog get or set whether allow printing logs of server,
// default is true.
func (t *Options) EnableLog() core.Property[bool] {
	return t._pEnableLog
}
