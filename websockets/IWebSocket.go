// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package websockets

import "bytes"
import "github.com/go-netcore/core/threading"

type WebSocketMessageType int

// RFC6455, Chapter 11, Section 8
const (
	// TextMessage represents the text data messages. The payload is UTF-8 encoded text data.
	TextMessage WebSocketMessageType = 1
	// BinaryMessage represents binary data message
	BinaryMessage WebSocketMessageType = 2
	// CloseMessage represents the closure message. Optional, payload containing numerical code and text
	CloseMessage WebSocketMessageType = 8
	// PingMessage represents the ping message，the payload is UTF-8 encoded text data.
	PingMessage WebSocketMessageType = 9
	// PongMessage represents the pong message，the payload is UTF-8 encoded text data.
	PongMessage WebSocketMessageType = 10
)

type WebSocketState int

const (
	None          WebSocketState = 0
	Connecting    WebSocketState = 1
	Open          WebSocketState = 2
	CloseSent     WebSocketState = 3
	CloseReceived WebSocketState = 4
	Closed        WebSocketState = 5
	Aborted       WebSocketState = 6
)

type WebSocketCloseStatus uint32

const (
	Normal             WebSocketCloseStatus = 1000
	Unavailable        WebSocketCloseStatus = 1001
	ProtocolError      WebSocketCloseStatus = 1002
	InvalidMessageType WebSocketCloseStatus = 1003
	Empty              WebSocketCloseStatus = 1005
	Abnormal           WebSocketCloseStatus = 1006
	InvalidPayloadData WebSocketCloseStatus = 1007
	PolicyViolation    WebSocketCloseStatus = 1008
	MessageTooLarge    WebSocketCloseStatus = 1009
	MandatoryExtension WebSocketCloseStatus = 1010
	ServerError        WebSocketCloseStatus = 1011
	ServiceRestart     WebSocketCloseStatus = 1012
	TryAgainLater      WebSocketCloseStatus = 1013
	TLSHandshake       WebSocketCloseStatus = 1015
)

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

// IWebSocket provides operations about the WebSocket.
type IWebSocket interface {
	// SendAsync write the message to client asynchronously.
	SendAsync(messageType WebSocketMessageType, payload []byte, cancellationToken *threading.CancellationToken) threading.TaskAny[error]
	// ReceiveAsync receive the message from client asynchronously.
	ReceiveAsync(buffer *bytes.Buffer, cancellationToken *threading.CancellationToken) threading.TaskAny[IReceiveResult]
	// CloseAsync actively close the connection of client
	CloseAsync(status WebSocketCloseStatus, description string, cancellationToken *threading.CancellationToken) threading.Task
	// State represents status of connection.
	State() WebSocketState
	// Options return the options of websocket.
	Options() Options
}

// IReceiveResult encapsulates received message of the WebSocket.
type IReceiveResult interface {
	// Count represents length of receive message
	Count() int64
	MessageType() WebSocketMessageType
	Error() error
}

type IWebSocketCloseError interface {
	Code() WebSocketCloseStatus
	Error() string
}
