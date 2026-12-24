// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package http

import "net/http"

// IHttpStandardResponse adapts the framework HTTP response to the standard
// library http.ResponseWriter contract.
//
// Write and WriteHeader update the framework response. Call CommitHeaders before
// completing the framework response so staged standard-library headers are
// written back. If a handler hijacks the connection, Loaded reports true and the
// caller owns the connection; the framework response must not be completed again.
// Implementations may additionally implement http.Hijacker when the underlying
// host supports connection takeover.
type IHttpStandardResponse interface {
	http.ResponseWriter
	// Loaded reports whether the adapted response has been hijacked or detached.
	Loaded() bool
	// CommitHeaders writes staged standard-library headers back to the framework
	// response. Implementations should make repeated calls idempotent.
	CommitHeaders()
}
