// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package http2

import "fmt"

// 实现单个客户端发起流的状态机。服务端不实现 Server Push，因此不包含
// reserved 状态；HEADERS/DATA 的收发只改变本端可见的流状态，不负责流控窗口。

// StreamState 是客户端发起 stream 的 HTTP/2 状态。服务端不实现 push，因此
// 有意不包含 reserved 状态。
type StreamState uint8

const (
	StreamIdle StreamState = iota
	StreamOpen
	StreamHalfClosedLocal
	StreamHalfClosedRemote
	StreamClosed
)

// String 返回 RFC 状态名称，用于诊断。
func (t StreamState) String() string {
	switch t {
	case StreamIdle:
		return "idle"
	case StreamOpen:
		return "open"
	case StreamHalfClosedLocal:
		return "half-closed(local)"
	case StreamHalfClosedRemote:
		return "half-closed(remote)"
	case StreamClosed:
		return "closed"
	default:
		return fmt.Sprintf("unknown-stream-state(%d)", uint8(t))
	}
}

type IHttp2 interface {
	ID() uint32
	ReceiveData(endStream bool) error
	ReceiveHeaders(endStream bool) error
	ReceiveReset()
	SendData(endStream bool) error
	SendHeaders(endStream bool) error
	SendReset()
	State() StreamState
}
