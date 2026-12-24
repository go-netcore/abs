# Cookie Abstractions and Defaults

<div align="left">

[中文](README.md) | English

</div>

`cookie` defines HTTP cookie reading, writing, and serialization contracts and provides the default `Builder` and `Options`.

## Contents

- `IRequestCookies` reads request-cookie counts, keys, and values.
- `IResponseCookies` appends, appends with options, or deletes response cookies; each method receives `isHttps` to resolve `SameAsRequest`.
- `ICookieBuilder` and `Builder` configure name, value, path, domain, HttpOnly, SameSite, SecurePolicy, expiration, and MaxAge and produce a `Set-Cookie` value through `ToString(isHttps)`.
- `Options`, `SameSiteMode`, and `SecurePolicy` define cookie policy.
- `Parse` parses a set of `Cookie` header values.

`Builder.ToString(isHttps)` rejects invalid cookie names. `SecurePolicy` controls the final `Secure` attribute: `Always` always emits it, `NonePolicy` omits it, and `SameAsRequest` follows `isHttps`. An explicit `SameSite=None` forces `Secure`; when `SameSiteMode` is not explicitly set, no `SameSite` attribute is emitted. `Secure()` is a compatibility view: setting `true` or `false` maps to `Always` or `NonePolicy`.

### Secure behavior matrix

| Configuration | `isHttps=false` | `isHttps=true` | Description |
| --- | --- | --- | --- |
| `SecurePolicy=SameAsRequest` (default) | omits `Secure` | emits `Secure` | follows the request protocol |
| `SecurePolicy=Always` | emits `Secure` | emits `Secure` | always secure |
| `SecurePolicy=NonePolicy` | omits `Secure` | omits `Secure` | overridden only by explicit `SameSite=None` |
| `Secure().Set(true)` | emits `Secure` | emits `Secure` | equivalent to `Always` |
| `Secure().Set(false)` | omits `Secure` | omits `Secure` | equivalent to `NonePolicy` |
| Explicit `SameSite=None` | emits `Secure` | emits `Secure` | safety constraint takes precedence over `NonePolicy` |

A zero-value `Builder` uses the default `SameAsRequest` policy and has no explicit `SameSiteMode`, so it omits `SameSite`; it emits `Secure` for HTTPS requests.

Implementations remain responsible for header commit timing and concurrent access.

[API Reference](https://pkg.go.dev/github.com/go-netcore/abs/http/cookie)
