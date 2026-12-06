# Cookie Abstractions and Defaults

<div align="left">

[中文](README.md) | English

</div>

`cookie` defines HTTP cookie reading, writing, and serialization contracts and provides the default `Builder` and `Options`.

## Contents

- `IRequestCookies` reads request-cookie counts, keys, and values.
- `IResponseCookies` appends, appends with options, or deletes response cookies.
- `ICookieBuilder` and `Builder` configure name, value, path, domain, HttpOnly, SameSite, Secure, expiration, and MaxAge and produce a `Set-Cookie` value.
- `Options`, `SameSiteMode`, and `SecurePolicy` define cookie policy.
- `Parse` parses a set of `Cookie` header values.

`Builder.ToString` rejects invalid cookie names. Implementations remain responsible for header commit timing and concurrent access.

[API Reference](https://pkg.go.dev/github.com/go-netcore/abs/http/cookie)
