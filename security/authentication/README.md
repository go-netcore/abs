# 认证抽象

<div align="left">

中文 | [English](README_EN.md)

</div>

`authentication` 定义认证方案、认证处理器、认证票据、认证结果和认证服务契约。

## 核心契约

- `IAuthenticationService`：认证、Challenge、Forbid、登录和注销。
- `IAuthenticationHandler` / `IAuthenticationRequestHandler`：方案处理器和请求级处理器。
- `IAuthenticationHandlerProvider` / `ISchemeProvider`：解析认证方案及处理器。
- `IAuthenticationSchemeOptions` / `SchemeOptions`：方案配置和转发目标。
- `IAuthenticationTicket` / `IAuthenticateResult`：认证票据和结果。
- `IAuthenticationFeature` / `IAuthenticateResultFeature`：HTTP 上下文中的认证特性。

具体认证协议、凭证校验和加密由上层安全模块实现。

[API 参考](https://pkg.go.dev/github.com/go-netcore/abs/security/authentication)
