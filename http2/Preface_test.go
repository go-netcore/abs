// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package http2

import "testing"

func TestClientPreface(t *testing.T) {
	if ClientPreface != "PRI * HTTP/2.0\r\n\r\nSM\r\n\r\n" {
		t.Fatalf("ClientPreface = %q", ClientPreface)
	}
	if !IsClientPreface([]byte(ClientPreface)) {
		t.Fatal("IsClientPreface() rejected the canonical preface")
	}
	if !IsClientPreface([]byte(ClientPreface + "frame-data")) {
		t.Fatal("IsClientPreface() rejected a preface with trailing bytes")
	}
	if IsClientPreface([]byte(ClientPreface[:len(ClientPreface)-1])) {
		t.Fatal("IsClientPreface() accepted a truncated preface")
	}
	if IsClientPreface([]byte("PRI * HTTP/1.1\r\n\r\nSM\r\n\r\n")) {
		t.Fatal("IsClientPreface() accepted a different protocol version")
	}
}
