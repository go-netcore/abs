// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package methods

type HttpMethod string

const (
	GET     HttpMethod = "GET"
	POST    HttpMethod = "POST"
	PUT     HttpMethod = "PUT"
	OPTIONS HttpMethod = "OPTIONS"
	DELETE  HttpMethod = "DELETE"
	HEAD    HttpMethod = "HEAD"
	TRACE   HttpMethod = "TRACE"
	CONNECT HttpMethod = "CONNECT"
	PATCH   HttpMethod = "PATCH"
)

func Connect() HttpMethod { return CONNECT }

func Get() HttpMethod { return GET }

func Post() HttpMethod { return POST }

func Put() HttpMethod { return PUT }

func Delete() HttpMethod { return DELETE }

func Options() HttpMethod { return OPTIONS }

func Head() HttpMethod { return HEAD }

func Trace() HttpMethod { return TRACE }

func Patch() HttpMethod { return PATCH }

func IsConnect(method HttpMethod) bool { return method == Connect() }

func IsGet(method HttpMethod) bool { return method == Get() }

func IsPost(method HttpMethod) bool { return method == Post() }

func IsPut(method HttpMethod) bool { return method == Put() }

func IsDelete(method HttpMethod) bool { return method == Delete() }

func IsOptions(method HttpMethod) bool { return method == Options() }

func IsHead(method HttpMethod) bool { return method == Head() }

func IsTrace(method HttpMethod) bool { return method == Trace() }

func IsPatch(method HttpMethod) bool { return method == Patch() }
