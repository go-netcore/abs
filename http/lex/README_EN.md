# HTTP Token Validation

<div align="left">

[中文](README.md) | English

</div>

`lex` provides character tables and helpers for validating HTTP tokens and host tokens. It is intended for header names, cookie names, and similar syntax elements.

## Contents

- `Tokens`, `IsToken`, and `IsTokenRune` validate HTTP token syntax.
- `HostTokens` and `IsHostToken` validate host-related characters.

These helpers perform syntax checks only; they do not normalize values or enforce security policy.

[API Reference](https://pkg.go.dev/github.com/go-netcore/abs/http/lex)
