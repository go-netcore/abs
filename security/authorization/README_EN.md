# Authorization Abstractions

<div align="left">

[中文](README.md) | English

</div>

`authorization` defines contracts for authorization policies, policy builders, handlers, and services.

## Core Contracts

- `IAuthorizationService[TContext]` evaluates authorization and handles failure.
- `IAuthorizationPolicy` and `IAuthorizationPolicyBuilder` describe and build requirements.
- `IAuthorizationHandler` evaluates one or more requirements.
- `IAuthorizationOptions` and `IAuthorizationPolicyProvider` supply configuration and policies.
- `IAuthorizationHandleContext` represents the authorization-evaluation context.
- `AuthorizeType` defines anonymous, default, policy, and role authorization modes.
- `IAuthorizationMetadataFeature` is the explicit endpoint authorization contract stored under the `__authorization_metadata` key; it does not depend on the endpoint display name or route path.

Policy storage, role resolution, and failure responses are implemented by the higher-level security module.

Custom endpoints should store an `IAuthorizationMetadataFeature` implementation under the `__authorization_metadata` key:

```go
type endpointAuthorizationFeature struct {
	typ    uint
	policy string
}

func (f endpointAuthorizationFeature) AuthorizeType() uint { return f.typ }
func (f endpointAuthorizationFeature) Policy() string      { return f.policy }

metadata.Set("__authorization_metadata", endpointAuthorizationFeature{
	typ:    uint(authorization.Policy),
	policy: "admin",
})
```

[API Reference](https://pkg.go.dev/github.com/go-netcore/abs/security/authorization)
