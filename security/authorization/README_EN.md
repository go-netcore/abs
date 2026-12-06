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

Policy storage, role resolution, and failure responses are implemented by the higher-level security module.

[API Reference](https://pkg.go.dev/github.com/go-netcore/abs/security/authorization)
