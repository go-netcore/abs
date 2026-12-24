// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package websockets

import "bytes"
import "github.com/go-netcore/core/threading"

// WebSocketMessageType identifies the opcode of a WebSocket message or control
// frame.
type WebSocketMessageType int

// RFC 6455, Chapter 11, Section 8.
const (
	// TextMessage represents a UTF-8 text data message.
	TextMessage WebSocketMessageType = 1
	// BinaryMessage represents a binary data message.
	BinaryMessage WebSocketMessageType = 2
	// CloseMessage represents a close control frame. Its optional payload
	// contains a two-byte status code followed by a UTF-8 reason.
	CloseMessage WebSocketMessageType = 8
	// PingMessage represents a ping control frame. Its payload is arbitrary
	// application data.
	PingMessage WebSocketMessageType = 9
	// PongMessage represents a pong control frame. Its payload is arbitrary
	// application data.
	PongMessage WebSocketMessageType = 10
)

// WebSocketState identifies the lifecycle state of a WebSocket connection.
type WebSocketState int

const (
	// None indicates that no connection state is available, such as for an
	// uninitialized connection.
	None WebSocketState = 0
	// Connecting indicates that the opening handshake is in progress.
	Connecting WebSocketState = 1
	// Open indicates that the opening handshake completed and the connection is
	// ready to transfer messages.
	Open WebSocketState = 2
	// CloseSent indicates that the local endpoint has sent a close frame.
	CloseSent WebSocketState = 3
	// CloseReceived indicates that the local endpoint has received a close frame.
	CloseReceived WebSocketState = 4
	// Closed indicates that the closing handshake completed and the connection is
	// closed.
	Closed WebSocketState = 5
	// Aborted indicates that the connection terminated abnormally.
	Aborted WebSocketState = 6
)

// WebSocketCloseStatus represents an RFC 6455 close status code.
type WebSocketCloseStatus uint32

const (
	// Normal indicates a normal closure (1000).
	Normal WebSocketCloseStatus = 1000
	// Unavailable indicates that an endpoint is going away or the server is
	// shutting down (1001).
	Unavailable WebSocketCloseStatus = 1001
	// ProtocolError indicates that the endpoint detected a protocol error (1002).
	ProtocolError WebSocketCloseStatus = 1002
	// InvalidMessageType indicates that the endpoint received a data type it
	// cannot accept (1003).
	InvalidMessageType WebSocketCloseStatus = 1003
	// Empty is a reserved status indicating that no close status was received; it
	// must not appear in a close frame (1005).
	Empty WebSocketCloseStatus = 1005
	// Abnormal is a reserved status indicating an abnormal closure; it must not
	// appear in a close frame (1006).
	Abnormal WebSocketCloseStatus = 1006
	// InvalidPayloadData indicates that message data was inconsistent with its
	// type, such as invalid UTF-8 in a text message (1007).
	InvalidPayloadData WebSocketCloseStatus = 1007
	// PolicyViolation indicates that a message violated endpoint policy (1008).
	PolicyViolation WebSocketCloseStatus = 1008
	// MessageTooLarge indicates that a received message was too large to process
	// (1009).
	MessageTooLarge WebSocketCloseStatus = 1009
	// MandatoryExtension indicates that a required extension was not negotiated
	// (1010).
	MandatoryExtension WebSocketCloseStatus = 1010
	// ServerError indicates that an unexpected condition prevented the server
	// from fulfilling the request (1011).
	ServerError WebSocketCloseStatus = 1011
	// ServiceRestart indicates that the server is restarting (1012).
	ServiceRestart WebSocketCloseStatus = 1012
	// TryAgainLater indicates that the service is overloaded and the request may
	// be retried later (1013).
	TryAgainLater WebSocketCloseStatus = 1013
	// TLSHandshake is a reserved status indicating a TLS handshake failure; it
	// must not appear in a close frame (1015).
	TLSHandshake WebSocketCloseStatus = 1015
)

// ValidCloseCodes reports whether each defined close status may appear in a
// WebSocket close frame. Reserved statuses Empty, Abnormal, and TLSHandshake
// are marked false.
var ValidCloseCodes = map[WebSocketCloseStatus]bool{
	Normal:             true,
	Unavailable:        true,
	ProtocolError:      true,
	InvalidMessageType: true,
	Empty:              false,
	Abnormal:           false,
	InvalidPayloadData: true,
	PolicyViolation:    true,
	MessageTooLarge:    true,
	MandatoryExtension: true,
	ServerError:        true,
	ServiceRestart:     true,
	TryAgainLater:      true,
	TLSHandshake:       false,
}

// IWebSocket provides asynchronous message transfer and lifecycle operations
// for a WebSocket connection.
type IWebSocket interface {
	// SendAsync sends a message or control frame with the specified type and
	// payload.
	SendAsync(messageType WebSocketMessageType, payload []byte, cancellationToken *threading.CancellationToken) threading.TaskAny[error]
	// ReceiveAsync receives the next complete message or control frame and writes
	// its payload into buffer.
	ReceiveAsync(buffer *bytes.Buffer, cancellationToken *threading.CancellationToken) threading.TaskAny[IReceiveResult]
	// CloseAsync starts or completes the closing handshake with the specified
	// status and description.
	CloseAsync(status WebSocketCloseStatus, description string, cancellationToken *threading.CancellationToken) threading.Task
	// State returns the current connection lifecycle state.
	State() WebSocketState
	// Options returns the options associated with the connection.
	Options() Options
}

// IReceiveResult describes the result of one ReceiveAsync call.
type IReceiveResult interface {
	// Count returns the number of payload bytes written for the received message
	// or control frame.
	Count() int64
	// MessageType returns the type of the received message or control frame.
	MessageType() WebSocketMessageType
	// Error returns the error that terminated the receive operation, or nil on
	// success.
	Error() error
}

// IWebSocketCloseError represents a WebSocket close error with a close status
// code and reason.
type IWebSocketCloseError interface {
	// Code returns the close status code associated with the error.
	Code() WebSocketCloseStatus
	// Error returns the human-readable close reason.
	Error() string
}
