# HTTP Abstractions

<div align="left">

[中文](README.md) | English

</div>

`http` defines contracts for the framework HTTP pipeline, requests, responses, connections, middleware, and request-scoped features. Implementation modules bind ports, parse messages, execute the pipeline, and manage connection lifetimes.

## Pipeline

- `IApplicationBuilder` builds middleware pipelines with `Use`, `UseAsync`, `UseMiddleware`, `Map`, `MapWhen`, and `Run`.
- `RequestHandler` represents a pipeline endpoint or processing step.
- `IMiddleware` represents an object middleware that can be created by the dependency injection container.
- `IHttpContext` combines request, response, connection, session, features, user identity, and request-scoped `Items`.

## HTTP Messages

- `IHttpRequest` exposes URL, method, protocol, headers, cookies, query string, form data, and the request body.
- `IHttpResponse` exposes status code, headers, cookies, content type, body writing, and start/completion events.
- `IHttpConnection` describes the underlying connection.
- `IHttpContextFactory` creates contexts and `IHttpApplication` represents an executable HTTP application.

## Standard Library Adapter

`IHttpContext.ToStd` returns a standard-library `*http.Request` and an
`IHttpStandardResponse` adapter for the current request. It allows components that
only accept `http.ResponseWriter` and `*http.Request` to be reused. The returned
request should preserve the original method, URL, headers, and body; whether
`request.Context()` is linked to `RequestAborted()` is defined by the
implementation.

`ToStd` only creates the adapters. It does not invoke a handler or complete the
framework response. After a standard handler returns, callers should:

1. Check `IHttpStandardResponse.Loaded()`. A true value means the connection was
   hijacked; the caller owns it and must not complete the framework response.
2. For a non-hijacked response, call `CommitHeaders()` to write staged
   standard-library headers back to the framework response.
3. Call the framework response's `CompleteAsync()` to finish delivery.

An implementation must fail explicitly when required request or response features
are unavailable rather than returning a partially usable adapter. The adapters and
context are valid only for the lifetime of the current request.

## Subpackages

- [cookie](cookie/README_EN.md): cookie parsing, building, and response writing.
- [features](features/README_EN.md): request-scoped feature data.
- [form](form/README_EN.md): query string and form values.
- [header](header/README_EN.md): header names, accessors, and the default implementation.
- [lex](lex/README_EN.md): token and host-token validation.
- [methods](methods/README_EN.md): HTTP method constants and helpers.
- [session](session/README_EN.md): session contracts.
- [status](status/README_EN.md): status codes and descriptions.

The abstraction layer does not guarantee concurrency safety, connection reuse, or disposal for a concrete implementation. Implementations must define and honor those behaviors.

[API Reference](https://pkg.go.dev/github.com/go-netcore/abs/http)
