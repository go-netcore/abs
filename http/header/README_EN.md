# HTTP Header Abstractions and Defaults

<div align="left">

[中文](README.md) | English

</div>

`header` provides common HTTP header names, a header-access contract, and a concurrency-safe default implementation.

## Contents

- `IHeader` adds, replaces, reads, and removes headers and supports multi-value and property-style access.
- `DefaultHeader` and `NewDefaultHeader` protect header storage with an internal read/write lock.
- Constants cover standard headers, CORS, HTTP/2 pseudo-headers, WebSockets, tracing, and common security headers.
- Helpers handle cookies and strict Content-Length parsing.

## Header Name and Case Rules

- Regular HTTP field names are case-insensitive per RFC 9110. `Add`, `Set`, `SetValues`, `Get`, `Values`, `Del`, `ContainsKey`, `ContainsValue`, and the exclusion maps passed to `ToString` and `WriteTo` ignore case.
- `DefaultHeader` canonicalizes and stores regular field names with `textproto.CanonicalMIMEHeaderKey`, so keys returned by `Store().Get()` use canonical spelling (for example, `Content-Type` and `Etag`). Use canonical keys when consuming that map directly, and prefer `Get` or `Values` for normal access.
- HTTP/2 pseudo-header names beginning with `:` retain their exact spelling and are not passed through regular-name canonicalization. The HTTP/2 layer remains responsible for requiring lowercase names on the wire.
- Header values are preserved verbatim. `ParseContentLength` strictly parses `Content-Length`: it accepts only ASCII decimal digits with optional surrounding OWS, requires repeated field values to resolve to the same numeric value, and distinguishes a missing field, a valid `0`, and an invalid value. `ContentLength()` is a compatibility helper that returns `0` for absent, malformed, or conflicting values without modifying the stored header.

`Store` and `Values` return copies so callers cannot bypass synchronization by mutating the internal map or slices. Whether a header remains mutable after response start is decided by the HTTP implementation.

## HTTP/1 Wire Validation

- `ToString` and `WriteTo` emit only non-excluded fields. String serialization uses the HTTP/1 `Name: value\r\n` format.
- Header names must be valid HTTP tokens; otherwise a non-nil error whose message starts with `invalid header field name` is returned instead of silently skipping the field.
- Header values accept HTAB, SP, VCHAR, and obs-text. NUL, DEL, CR, LF, and all other CTLs except HTAB return a non-nil error whose message starts with `invalid header field value` instead of rewriting CR/LF to spaces.
- Validation errors currently do not expose public sentinel variables; callers should treat a non-nil `error` as failure.
- `WriteTo` validates every pending field before writing, so validation failures never emit a partial header block. `ToString` returns an empty string when validation fails.
- HTTP/2 pseudo-header names beginning with `:` cannot be serialized through these HTTP/1 wire methods; the HTTP/2 encoding path handles them directly.

## Property Getter Semantics

- Raw-value properties such as `ContentType`, `ContentDisposition`, `Cookie`, `SetCookie`, `Date`, `Location`, and `Server` return copies of the physical header values without splitting on commas or removing parameters after `;`.
- List properties such as `Connection`, `TransferEncoding`, `Accept`, `IfNoneMatch`, `Vary`, and `WebSocketSubProtocols` split on top-level commas outside quoted strings and comments, trim OWS around each item, and preserve semicolon parameters inside each item.
- `Cookie` and `SetCookie` are never split on commas. Cookie parsing handles the semicolon separators in `Cookie`, while commas in `Set-Cookie` expiry dates remain intact.
- `Trailer` separates protocol declarations from actual trailer values. The raw `Trailer` header (for example, `Trailer: X-One, X-Two`) stores only the declaration list. `Trailer().Get()` returns a merged snapshot: valid declared fields appear with nil values, and received trailer values replace entries with the same name. `Trailer().Set()` replaces only actual values with a canonicalized deep copy and never rewrites the raw `Trailer` header; `Trailer().Set(nil)` clears only actual values, while declarations are removed by calling `Del(Trailer)`. Invalid declaration fields are omitted from the structured snapshot while the raw header store remains unchanged.

[API Reference](https://pkg.go.dev/github.com/go-netcore/abs/http/header)
