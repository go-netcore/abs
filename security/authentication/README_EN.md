# Authentication Abstractions

<div align="left">

[中文](README.md) | English

</div>

`authentication` defines contracts for authentication schemes, handlers, tickets, results, and services.

## Core Contracts

- `IAuthenticationService` authenticates, challenges, forbids, signs in, and signs out.
- `IAuthenticationHandler` and `IAuthenticationRequestHandler` define scheme and request handlers.
- `IAuthenticationHandlerProvider` and `ISchemeProvider` resolve schemes and handlers.
- `IAuthenticationSchemeOptions` and `SchemeOptions` configure schemes and forwarding targets.
- `IAuthenticationTicket` and `IAuthenticateResult` represent authentication tickets and results.
- `IAuthenticationFeature` and `IAuthenticateResultFeature` expose authentication data in HTTP contexts.

Concrete protocols, credential validation, and cryptography are implemented by the higher-level security module.

[API Reference](https://pkg.go.dev/github.com/go-netcore/abs/security/authentication)
