// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package websockets

import "time"
import (
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/collection"
	"github.com/go-netcore/core/collection/generic"
)

const (
	_keepAliveInterval = time.Second * 120
	_retry = 5
	_writerBufferSize = 1 << 20
	_readerBufferSize = 1 << 20
	_handshakeTimeout = time.Second * 30
	_compressionLevel	= 1
	_writeTimeout	= time.Hour * 1000
)

// Options of the WebSocket.
type Options struct {
	_keepAliveInterval 	time.Duration                        //心跳间隔时间，默认为120秒
	_retry             	int                                  //连接重试次数，默认为5次
	AllowedOrigins    	collection.List[generic.StringValue] //允许连接的域名集合，为nil或集合为空时，表示作域名不检查
	_readBufferSize		int64                               //接收缓冲区大小，默认为1M
	_writeBufferSize	int64                                  //发送缓冲区大小，默认为1M
	_handshakeTimeout	time.Duration                         //握手超时时间
	_compressionLevel 	int                                   //压缩级别，0为不允许，取值范围1-9
	_autoContinuation	bool                                  //是否自动分片
	_writeTimeout		time.Duration
}

func (t *Options) Ctor() {}

// KeepAliveInterval get or set heartbeat interval time, default is 120s.
func (t *Options) KeepAliveInterval() core.Property[time.Duration] {
	return core.PropertyFactory(func() time.Duration {
		if t._keepAliveInterval <= 0 {
			t._keepAliveInterval = _keepAliveInterval
		}
		return t._keepAliveInterval
	}, func(duration time.Duration) {
		t._keepAliveInterval = duration
	})
}
// Retry get or set the number of retries when the heartbeat fails,
// default is 5.
func (t *Options) Retry() core.Property[int] {
	return core.PropertyFactory(func() int {
		if t._retry <= 0 {
			t._retry = _retry
		}
		return t._retry
	}, func(i int) {
		t._retry = i
	})
}
// MaxReadBufferSize get or set maximum value of the read buffer,
// default is 1M.
func (t *Options) MaxReadBufferSize() core.Property[int64] {
	return core.PropertyFactory(func() int64 {
		if t._readBufferSize <= 0 {
			t._readBufferSize = _readerBufferSize
		}
		return t._readBufferSize
	}, func(i int64) {
		t._readBufferSize = i
	})
}
// MaxWriteBufferSize get or set maximum value of the write buffer,
// default is 1M.
func (t *Options) MaxWriteBufferSize() core.Property[int64] {
	return core.PropertyFactory(func() int64 {
		if t._writeBufferSize <= 0 {
			t._writeBufferSize = _writerBufferSize
		}
		return t._writeBufferSize
	}, func(i int64) {
		t._writeBufferSize = i
	})
}
// HandshakeTimeout get or set the timeout for handshake during
// protocol upgrade, default is 30s.
func (t *Options) HandshakeTimeout() core.Property[time.Duration] {
	return core.PropertyFactory(func() time.Duration {
		if t._handshakeTimeout <= 0 {
			t._handshakeTimeout = _handshakeTimeout
		}
		return t._handshakeTimeout
	}, func(duration time.Duration) {
		t._handshakeTimeout = duration
	})
}

// CompressionLevel get or set compression level of messages, default
// is 1; When set to -1, compression is not supported, and when set
// to 0, use default value.
func (t *Options) CompressionLevel() core.Property[int] {
	return core.PropertyFactory(func() int {
		if t._compressionLevel == 0 {
			t._compressionLevel = _compressionLevel
		}
		return t._compressionLevel
	}, func(b int) {
		if b < -1 || b > 9 {
			panic("websocket options error: invalid compression level ")
		}
		t._compressionLevel = b
	})
}
// AutoWriteContinuation get or set Whether to automatically shard
// messages larger than the MaxWriteBufferSize, default is false;
// When the client does not support continuation frames, please set
// this option to false and adjust the value of the MaxWriteBufferSize
// parameter appropriately.
func (t *Options) AutoWriteContinuation() core.Property[bool] {
	return core.PropertyFactory(func() bool {
		return t._autoContinuation
	}, func(b bool) {
		t._autoContinuation = b
	})
}
// SendMessageTimeout get or set the timeout of send message.
func (t *Options) SendMessageTimeout() core.Property[time.Duration] {
	return core.PropertyFactory(func() time.Duration {
		if t._writeTimeout <= 0 {
			t._writeTimeout = _writeTimeout
		}
		return t._writeTimeout
	}, func(duration time.Duration) {
		t._writeTimeout = duration
	})
}
