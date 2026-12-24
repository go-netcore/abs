// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package server

import (
	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/abs/http/features"
	"github.com/go-netcore/core/threading"
)

// IServer is an abstraction of HTTP server, any class that implements this
// interface can be used for the framework.
type IServer interface {
	Features() features.IFeatureCollection
	// StartAsync start the server asynchronously.
	StartAsync(app http.IHttpApplication, cancellationToken *threading.CancellationToken) threading.Task
	// StopAsync stop the server asynchronously.
	StopAsync(*threading.CancellationToken) threading.Task
}
