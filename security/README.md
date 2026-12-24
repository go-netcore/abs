# 安全组件抽象

<div align="left">

中文 | [English](README_EN.md)

</div>

`security` 提供 Claim、Identity、Principal 等基础安全对象，以及认证和授权契约。

## 核心对象

- `Claim`：表示名称、值、签发者等身份声明。
- `ClaimsIdentity`：表示一组 Claim 及认证类型。
- `ClaimsPrincipal`：表示一个或多个 Identity。
- `IIdentity` / `IPrincipal`：身份和主体契约。

## 子包

- [authentication](authentication/README.md)：认证方案、处理器、票据和认证服务契约。
- [authorization](authorization/README.md)：授权策略、处理器和授权服务契约。
- [claimTypes](claimTypes/README.md)：标准 Claim 名称常量。

认证与授权协议的具体实现由上层安全模块提供。

[API 参考](https://pkg.go.dev/github.com/go-netcore/abs/security)
