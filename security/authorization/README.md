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
- `IAuthorizationMetadataFeature`：以 `__authorization_metadata` 为 key 写入 Endpoint Metadata 的显式授权契约；不依赖 Endpoint 显示名或路由路径。

具体策略存储、角色解析和失败响应由上层安全模块实现。

自定义 Endpoint 应使用 `__authorization_metadata` 写入实现 `IAuthorizationMetadataFeature` 的值：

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

[API 参考](https://pkg.go.dev/github.com/go-netcore/abs/security/authorization)
