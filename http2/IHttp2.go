// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package http2

import "fmt"

// 实现单个客户端发起流的状态机。服务端不实现 Server Push，因此不包含
// reserved 状态；HEADERS/DATA 的收发只改变本端可见的流状态，不负责流控窗口。

// StreamState represents the HTTP/2 state of a client-initiated stream.
// Server push is not implemented, so reserved states are intentionally omitted.
type StreamState uint8

const (
	// StreamIdle is the initial state before the stream has been opened.
	StreamIdle StreamState = iota
	// StreamOpen indicates that both endpoints may send frames on the stream.
	StreamOpen
	// StreamHalfClosedLocal indicates that the local endpoint has sent
	// END_STREAM, while the remote endpoint may continue sending frames.
	StreamHalfClosedLocal
	// StreamHalfClosedRemote indicates that the remote endpoint has sent
	// END_STREAM, while the local endpoint may continue sending frames.
	StreamHalfClosedRemote
	// StreamClosed indicates that the stream has completed or been reset.
	StreamClosed
)

// String returns the RFC state name for diagnostics.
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

// IHttp2 represents a client-initiated HTTP/2 stream and its state transitions.
// It tracks stream state only; flow-control windows and frame serialization are
// handled by the higher-level http2 module.
type IHttp2 interface {
	// ID returns the stream identifier.
	ID() uint32
	// ReceiveData applies the receipt of a DATA frame and updates the remote-side
	// state when endStream is true. It returns an error if the frame is invalid
	// for the current stream state.
	ReceiveData(endStream bool) error
	// ReceiveHeaders applies the receipt of a HEADERS frame and updates the
	// remote-side state when endStream is true. It returns an error if the frame
	// is invalid for the current stream state.
	ReceiveHeaders(endStream bool) error
	// ReceiveReset applies a received RST_STREAM and closes the stream.
	ReceiveReset()
	// SendData applies the sending of a DATA frame and updates the local-side
	// state when endStream is true. It returns an error if the frame is invalid
	// for the current stream state.
	SendData(endStream bool) error
	// SendHeaders applies the sending of a HEADERS frame and updates the
	// local-side state when endStream is true. It returns an error if the frame
	// is invalid for the current stream state.
	SendHeaders(endStream bool) error
	// SendReset marks the stream as closed after a locally initiated RST_STREAM.
	SendReset()
	// State returns the current stream state.
	State() StreamState
}
