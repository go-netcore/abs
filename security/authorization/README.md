# 授权抽象

<div align="left">

中文 | [English](README_EN.md)

</div>

`authorization` 定义授权策略、策略构建器、授权处理器和授权服务契约。

## 核心契约

- `IAuthorizationService[TContext]`：执行授权并处理失败结果。
- `IAuthorizationPolicy` / `IAuthorizationPolicyBuilder`：描述和构建授权要求。
- `IAuthorizationHandler`：检查一个或多个授权要求。
- `IAuthorizationOptions` / `IAuthorizationPolicyProvider`：提供授权配置和策略。
- `IAuthorizationHandleContext`：授权执行上下文。
- `AuthorizeType`：匿名、默认、策略和角色四种授权类型。

具体策略存储、角色解析和失败响应由上层安全模块实现。

[API 参考](https://pkg.go.dev/github.com/go-netcore/abs/security/authorization)
