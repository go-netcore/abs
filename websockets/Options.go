// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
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

// Options configures WebSocket handshake and connection behavior.
//
// Options values are independent configuration snapshots: Clone copies the
// synchronized properties and the AllowedOrigins slice so connections do not
// share mutable property state. Configure AllowedOrigins and AllowAnyOrigin
// before the service starts; modifying these fields while handshakes or
// connections are running is not concurrency-safe.
type Options struct {
	_state *optionsState
	// AllowedOrigins lists the origins permitted during the handshake when
	// AllowAnyOrigin is false.
	AllowedOrigins collection.List[generic.StringValue]
	// AllowAnyOrigin permits WebSocket handshakes from any origin when true.
	AllowAnyOrigin bool
}

var _optionsStateInit sync.RWMutex

// Ctor initializes the options with their default values.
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

// Clone returns an independent copy of the options, including a copy of
// AllowedOrigins. A nil receiver produces options initialized with defaults.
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

// KeepAliveInterval returns a property that gets or sets the heartbeat interval.
// The default is 120 seconds. A non-positive value disables heartbeats and
// half-open detection.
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

// Retry returns a property that gets or sets the number of heartbeat failures
// before the connection is aborted. Values less than one fall back to the
// default of 5.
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

// MaxReadBufferSize returns a property that gets or sets the maximum read buffer
// size. The default is 1 MiB. Non-positive values fall back to the default.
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

// MaxWriteBufferSize returns a property that gets or sets the maximum write
// buffer size. The default is 1 MiB. Non-positive values fall back to the
// default.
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

// HandshakeTimeout returns a property that gets or sets the timeout for the
// opening handshake during protocol upgrade. The default is 30 seconds.
// Non-positive values fall back to the default.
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

// CompressionLevel returns a property that gets or sets the message compression
// level. The default is 1. A value of -1 disables compression, while 0 falls
// back to the default. Setting a value outside -1..9 panics.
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

// AutoWriteContinuation returns a property that gets or sets whether messages
// larger than MaxWriteBufferSize are automatically fragmented into continuation
// frames. The default is false. Set this option to false and adjust
// MaxWriteBufferSize when the client does not support continuation frames.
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

// SendMessageTimeout returns a property that gets or sets the maximum duration
// of one SendAsync call, including all automatically generated continuation
// frames. The default is 30 seconds. Zero or a negative value disables the
// write deadline.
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

// IdleTimeout returns a property that gets or sets the maximum interval between
// inbound frames. The default is 5 minutes. A non-positive value disables the
// idle read deadline.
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
