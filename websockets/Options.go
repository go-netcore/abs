// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package websockets

import (
	"sync"
	"time"
)
import (
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/collection"
	"github.com/go-netcore/core/collection/generic"
)

const (
	_keepAliveInterval = time.Second * 120
	_retry             = 5
	_writerBufferSize  = 1 << 20
	_readerBufferSize  = 1 << 20
	_handshakeTimeout  = time.Second * 30
	_compressionLevel  = 1
	_writeTimeout      = time.Second * 30
	_idleTimeout       = time.Minute * 5
)

// optionsState 保存可并发读写的配置。默认值只在这里初始化，Getter 不会惰性写回。
type optionsState struct {
	_mu               sync.RWMutex
	keepAliveInterval time.Duration
	retry             int
	readBufferSize    int64
	writeBufferSize   int64
	handshakeTimeout  time.Duration
	compressionLevel  int
	autoContinuation  bool
	writeTimeout      time.Duration
	idleTimeout       time.Duration
}

func (t *optionsState) Ctor() {
	t.keepAliveInterval = _keepAliveInterval
	t.retry = _retry
	t.readBufferSize = _readerBufferSize
	t.writeBufferSize = _writerBufferSize
	t.handshakeTimeout = _handshakeTimeout
	t.compressionLevel = _compressionLevel
	t.writeTimeout = _writeTimeout
	t.idleTimeout = _idleTimeout
}

// Options of the WebSocket.
//
// Options are replicable configuration snapshots. IWebSocket. Options and handshake process return Clone,
// Therefore, connections will not share the same mutable state. AllowedOrigins and AllowAnyOrigin
// Configuration should be completed before service startup; Modifying these two fields during runtime is
// not considered a concurrent secure operation.
type Options struct {
	_state         *optionsState
	AllowedOrigins collection.List[generic.StringValue]
	AllowAnyOrigin bool
}

var _optionsStateInit sync.RWMutex

func (t *Options) Ctor() {
	_optionsStateInit.Lock()
	defer _optionsStateInit.Unlock()
	t._state = &optionsState{}
	t._state.Ctor()
}

// stateRef 返回稳定的状态指针。零值 Options 也可以使用，初始化过程有锁保护。
func (t *Options) stateRef() *optionsState {
	_optionsStateInit.RLock()
	state := t._state
	_optionsStateInit.RUnlock()
	if state != nil {
		return state
	}
	_optionsStateInit.Lock()
	defer _optionsStateInit.Unlock()
	if t._state == nil {
		t._state = &optionsState{}
		t._state.Ctor()
	}
	return t._state
}

// Clone 返回一份独立配置快照，包括独立的 AllowedOrigins 切片。
func (t *Options) Clone() Options {
	if t == nil {
		options := Options{}
		options.Ctor()
		return options
	}
	source := t.stateRef()
	source._mu.RLock()
	state := &optionsState{
		keepAliveInterval: source.keepAliveInterval,
		retry:             source.retry,
		readBufferSize:    source.readBufferSize,
		writeBufferSize:   source.writeBufferSize,
		handshakeTimeout:  source.handshakeTimeout,
		compressionLevel:  source.compressionLevel,
		autoContinuation:  source.autoContinuation,
		writeTimeout:      source.writeTimeout,
		idleTimeout:       source.idleTimeout,
	}
	source._mu.RUnlock()
	origins := make(collection.List[generic.StringValue], len(t.AllowedOrigins))
	copy(origins, t.AllowedOrigins)
	return Options{_state: state, AllowedOrigins: origins, AllowAnyOrigin: t.AllowAnyOrigin}
}

// KeepAliveInterval get or set heartbeat interval time, default is 120s.
// A non-positive value disables heartbeat and half-open detection.
func (t *Options) KeepAliveInterval() core.Property[time.Duration] {
	return core.PropertyFactory(func() time.Duration {
		state := t.stateRef()
		state._mu.RLock()
		defer state._mu.RUnlock()
		return state.keepAliveInterval
	}, func(duration time.Duration) {
		state := t.stateRef()
		state._mu.Lock()
		state.keepAliveInterval = duration
		state._mu.Unlock()
	})
}

// Retry get or set the number of heartbeat failures before the connection is
// aborted. Values less than one use the default of 5.
func (t *Options) Retry() core.Property[int] {
	return core.PropertyFactory(func() int {
		state := t.stateRef()
		state._mu.RLock()
		defer state._mu.RUnlock()
		if state.retry <= 0 {
			return _retry
		}
		return state.retry
	}, func(value int) {
		state := t.stateRef()
		state._mu.Lock()
		state.retry = value
		state._mu.Unlock()
	})
}

// MaxReadBufferSize get or set maximum value of the read buffer,
// default is 1M. Non-positive values use the default.
func (t *Options) MaxReadBufferSize() core.Property[int64] {
	return core.PropertyFactory(func() int64 {
		state := t.stateRef()
		state._mu.RLock()
		defer state._mu.RUnlock()
		if state.readBufferSize <= 0 {
			return _readerBufferSize
		}
		return state.readBufferSize
	}, func(value int64) {
		state := t.stateRef()
		state._mu.Lock()
		state.readBufferSize = value
		state._mu.Unlock()
	})
}

// MaxWriteBufferSize get or set maximum value of the write buffer,
// default is 1M. Non-positive values use the default.
func (t *Options) MaxWriteBufferSize() core.Property[int64] {
	return core.PropertyFactory(func() int64 {
		state := t.stateRef()
		state._mu.RLock()
		defer state._mu.RUnlock()
		if state.writeBufferSize <= 0 {
			return _writerBufferSize
		}
		return state.writeBufferSize
	}, func(value int64) {
		state := t.stateRef()
		state._mu.Lock()
		state.writeBufferSize = value
		state._mu.Unlock()
	})
}

// HandshakeTimeout get or set the timeout for handshake during
// protocol upgrade, default is 30s. Non-positive values use the default.
func (t *Options) HandshakeTimeout() core.Property[time.Duration] {
	return core.PropertyFactory(func() time.Duration {
		state := t.stateRef()
		state._mu.RLock()
		defer state._mu.RUnlock()
		if state.handshakeTimeout <= 0 {
			return _handshakeTimeout
		}
		return state.handshakeTimeout
	}, func(duration time.Duration) {
		state := t.stateRef()
		state._mu.Lock()
		state.handshakeTimeout = duration
		state._mu.Unlock()
	})
}

// CompressionLevel get or set compression level of messages, default
// is 1; When set to -1, compression is not supported, and when set
// to 0, use default value.
func (t *Options) CompressionLevel() core.Property[int] {
	return core.PropertyFactory(func() int {
		state := t.stateRef()
		state._mu.RLock()
		defer state._mu.RUnlock()
		if state.compressionLevel == 0 {
			return _compressionLevel
		}
		return state.compressionLevel
	}, func(value int) {
		if value < -1 || value > 9 {
			panic("websocket options error: invalid compression level ")
		}
		state := t.stateRef()
		state._mu.Lock()
		state.compressionLevel = value
		state._mu.Unlock()
	})
}

// AutoWriteContinuation get or set Whether to automatically shard
// messages larger than the MaxWriteBufferSize, default is false;
// When the client does not support continuation frames, please set
// this option to false and adjust the value of the MaxWriteBufferSize
// parameter appropriately.
func (t *Options) AutoWriteContinuation() core.Property[bool] {
	return core.PropertyFactory(func() bool {
		state := t.stateRef()
		state._mu.RLock()
		defer state._mu.RUnlock()
		return state.autoContinuation
	}, func(value bool) {
		state := t.stateRef()
		state._mu.Lock()
		state.autoContinuation = value
		state._mu.Unlock()
	})
}

// SendMessageTimeout get or set the maximum duration of one SendAsync call,
// including all automatically generated continuation frames. Zero or a
// negative value disables the write deadline.
func (t *Options) SendMessageTimeout() core.Property[time.Duration] {
	return core.PropertyFactory(func() time.Duration {
		state := t.stateRef()
		state._mu.RLock()
		defer state._mu.RUnlock()
		return state.writeTimeout
	}, func(duration time.Duration) {
		state := t.stateRef()
		state._mu.Lock()
		state.writeTimeout = duration
		state._mu.Unlock()
	})
}

// IdleTimeout get or set the maximum interval between inbound frames. A
// non-positive value disables the idle read deadline.
func (t *Options) IdleTimeout() core.Property[time.Duration] {
	return core.PropertyFactory(func() time.Duration {
		state := t.stateRef()
		state._mu.RLock()
		defer state._mu.RUnlock()
		return state.idleTimeout
	}, func(duration time.Duration) {
		state := t.stateRef()
		state._mu.Lock()
		state.idleTimeout = duration
		state._mu.Unlock()
	})
}
