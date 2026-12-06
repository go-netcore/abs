// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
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
	_ack  bool
	_log  bool
}

func (t *Options) Ctor() {
	t._log = true
}

const defaultMaxRequestBufferSize = 1024 << 10

// MaxRequestBufferSize get or set maximum size for request buffer,
// default is 1MB.
func (t *Options) MaxRequestBufferSize() core.Property[int64] {
	return core.PropertyFactory(func() int64 {
		if t._mrfs == 0 {
			t._mrfs = defaultMaxRequestBufferSize
		}
		return t._mrfs
	}, func(d int64) {
		if d <= 0 {
			panic("banality option invalid value: max request buffer size cannot be less 0")
		}
		t._mrfs = d
	})
}

const defaultMaxResponseBufferSize = 1024 << 10

// MaxResponseBufferSize get or set maximum value for response buffer,
// default is 1MB.
func (t *Options) MaxResponseBufferSize() core.Property[int64] {
	return core.PropertyFactory(func() int64 {
		if t._mwfs == 0 {
			t._mwfs = defaultMaxResponseBufferSize
		}
		return t._mwfs
	}, func(d int64) {
		if d <= 0 {
			panic("banality option invalid value: max response buffer size cannot be less 0")
		}
		t._mwfs = d
	})
}

const defaultMaxRequestBodySize = 28 << 20

// MaxRequestBodySize get or set maximum size for response body,
// default is 28MB
func (t *Options) MaxRequestBodySize() core.Property[int64] {
	return core.PropertyFactory(func() int64 {
		if t._mrbs == 0 {
			t._mrbs = defaultMaxRequestBodySize
		}
		return t._mrbs
	}, func(d int64) {
		if d <= 0 {
			panic("banality option invalid value: max request body size cannot be less 0")
		}
		t._mrbs = d
	})
}

const defaultMaxRequestHeaderCount = 100

// MaxRequestHeaderCount get or set maximum number of entries for request
// header, default is 100.
func (t *Options) MaxRequestHeaderCount() core.Property[int] {
	return core.PropertyFactory(func() int {
		if t._mrhc == 0 {
			t._mrhc = defaultMaxRequestHeaderCount
		}
		return t._mrhc
	}, func(d int) {
		if d <= 0 {
			panic("banality option invalid value: max request header count cannot be less 0")
		}
		t._mrhc = d
	})
}

const defaultRequestHeadersTimeout = time.Second * 30

// RequestHeadersTimeout get or set the timeout for reading request headers,
// default is 30s.
func (t *Options) RequestHeadersTimeout() core.Property[time.Duration] {
	return core.PropertyFactory(func() time.Duration {
		if t._rhto == 0 {
			t._rhto = defaultRequestHeadersTimeout
		}
		return t._rhto
	}, func(d time.Duration) {
		if d <= 0 {
			panic("banality option invalid value: request header read timeout cannot be less 0")
		}
		t._rhto = d
	})
}

const defaultKeepAliveTimeout = time.Second * 120

// KeepAliveTimeout get or set timeout for keep-alive of connection,
// default is 120s
func (t *Options) KeepAliveTimeout() core.Property[time.Duration] {
	return core.PropertyFactory(func() time.Duration {
		if t._kato == 0 {
			t._kato = defaultKeepAliveTimeout
		}
		return t._kato
	}, func(d time.Duration) {
		if d <= 0 {
			panic("banality option invalid value: keep alive timeout cannot be less 0")
		}
		t._kato = d
	})
}

const defaultRequestBodyTimeout = time.Second * 30

// RequestBodyTimeout Get or set the request body read time limit calculated from the completion
// of request header parsing, with a default of 30 seconds.
func (t *Options) RequestBodyTimeout() core.Property[time.Duration] {
	return core.PropertyFactory(func() time.Duration {
		if t._rbt == 0 {
			t._rbt = defaultRequestBodyTimeout
		}
		return t._rbt
	}, func(d time.Duration) {
		if d <= 0 {
			panic("banality option invalid value: request body timeout cannot be less than or equal to 0")
		}
		t._rbt = d
	})
}

const defaultResponseWriteTimeout = time.Second * 30

// ResponseWriteTimeout Get or set the deadline for a single response write, with a default of 30
// seconds. Each actual write will refresh the deadline to prevent active clients from being
// mistakenly damaged by a fixed absolute deadline.
func (t *Options) ResponseWriteTimeout() core.Property[time.Duration] {
	return core.PropertyFactory(func() time.Duration {
		if t._cwt == 0 {
			t._cwt = defaultResponseWriteTimeout
		}
		return t._cwt
	}, func(d time.Duration) {
		if d <= 0 {
			panic("banality option invalid value: response write timeout cannot be less than or equal to 0")
		}
		t._cwt = d
	})
}

const defaultMaxConcurrentConnection = 1 << 32

// 本地伪线程池的正数并发上限最小为 8；此处提前校验，避免服务启动后才在
// listener 任务中 panic。
const minMaxConcurrentConnection int64 = 8

// MaxConcurrentConnection get or set maximum number of concurrent
// connections, default is 1 << 32. A positive value cannot be less than 8.
func (t *Options) MaxConcurrentConnection() core.Property[int64] {
	return core.PropertyFactory(func() int64 {
		if t._mcc == 0 {
			t._mcc = defaultMaxConcurrentConnection
		}
		return t._mcc
	}, func(d int64) {
		if d <= 0 {
			panic("banality option invalid value: max concurrent connection cannot be less 0")
		}
		if d < minMaxConcurrentConnection {
			panic("banality option invalid value: max concurrent connection cannot be less than 8")
		}
		t._mcc = d
	})
}

// EnableLog get or set whether allow printing logs of server,
// default is true.
func (t *Options) EnableLog() core.Property[bool] {
	return core.PropertyFactory(func() bool {
		return t._log
	}, func(e bool) {
		t._log = e
	})
}

// AutoChunk get or set whether to automatically use chunk encoding for
// response exceeding the set value of MaxResponseBufferSize, default
// is false.
func (t *Options) AutoChunk() core.Property[bool] {
	return core.PropertyFactory(func() bool {
		return t._ack
	}, func(v bool) {
		t._ack = v
	})
}
