# Security Abstractions

<div align="left">

[中文](README.md) | English

</div>

`security` provides the fundamental `Claim`, identity, and principal objects together with authentication and authorization contracts.

## Core Objects

- `Claim` represents a named identity assertion, value, issuer, and related data.
- `ClaimsIdentity` groups claims and an authentication type.
- `ClaimsPrincipal` represents one or more identities.
- `IIdentity` and `IPrincipal` define identity and principal contracts.

## Subpackages

- [authentication](authentication/README_EN.md): authentication schemes, handlers, tickets, and services.
- [authorization](authorization/README_EN.md): authorization policies, handlers, and services.
- [claimTypes](claimTypes/README_EN.md): standard claim type constants.

Concrete authentication and authorization protocols are implemented by the higher-level security module.

[API Reference](https://pkg.go.dev/github.com/go-netcore/abs/security)
