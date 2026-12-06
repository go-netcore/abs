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
