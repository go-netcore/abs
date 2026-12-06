// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package http

import "errors"

var (
	// ErrRequestBodyTooLarge 表示请求体超过服务端或绑定的上限。
	ErrRequestBodyTooLarge = errors.New("http: request body too large")
)
