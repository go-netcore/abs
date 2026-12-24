// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

// Package header defines HTTP header access contracts and a concurrency-safe
// default implementation.
//
// IHeader provides add, set, get, multi-value, delete, and property-style
// operations. DefaultHeader protects its storage with an internal RWMutex and
// returns defensive copies from Store and Values. The package also defines
// standard, CORS, HTTP/2 pseudo-header, WebSocket, tracing, and security
// header-name constants.
//
// Regular HTTP field names are case-insensitive and stored in canonical MIME
// form. HTTP/2 pseudo-header names beginning with ':' retain their exact
// spelling. Header values are preserved verbatim.
//
// Property-style getters preserve raw field values for single-value and
// parameterized headers, while list fields are split on top-level commas
// outside quoted strings and comments. Cookie, Set-Cookie, Date, and other
// non-list headers are never comma-split.
//
// ToString and WriteTo serialize HTTP/1 wire format and are fail-closed.
// Invalid field names and values return errors whose messages start with
// "invalid header field name" and "invalid header field value", respectively.
// Allowed field-value bytes are HTAB, SP, VCHAR, and obs-text; CR/LF and other
// CTLs are rejected rather than rewritten. WriteTo validates every non-excluded
// field before writing, so validation failures never emit a partial header
// block. HTTP/2 pseudo-header names are not serialized through these HTTP/1 wire
// methods.
//
// Trailer separates the declaration list stored in the raw Trailer header from
// actual trailer values. Trailer().Get returns a merged snapshot containing
// valid declared field names (with nil values when no value has been received)
// and actual values. Trailer().Set replaces only actual values and never
// rewrites the raw Trailer header; Trailer().Set(nil) clears only actual
// values. Use Del(header.Trailer) to remove declarations.
//
// ParseContentLength performs strict Content-Length framing validation. Each
// field value may be surrounded by optional whitespace and must otherwise
// contain only ASCII decimal digits; repeated field values must resolve to the
// same numeric value. ContentLength is a compatibility helper that returns zero
// for absent, malformed, or conflicting values without modifying the stored
// header.
//
// # Core Objects
//
//	IHeader
//	DefaultHeader
//	NewDefaultHeader
package header
