# 路由组件抽象

<div align="left">

中文 | [English](README_EN.md)

</div>

`routing` 定义 HTTP Endpoint、Endpoint 元数据、路由数据源和路由上下文契约。

## 核心契约

- `IEndpoint`：包含显示名称、请求处理器和元数据。
- `IEndpointDataSource`：按 HTTP 方法和路径提供 Endpoint 快照。
- `IEndpointDataSourceLookup`：提供请求期单项查询。
- `IEndpointFeature`：将当前 Endpoint 放入 HTTP 上下文特性集合。
- `IEndpointMetadata` / `IEndpointFilter`：Endpoint 元数据和路由过滤器。
- `IEndpointRouteBuilderBase`：路由构建器基础契约。
- `IHttpContext`：在 `http.IHttpContext` 上增加当前 Endpoint 的读写能力。

具体路由匹配、参数解析和 Endpoint 执行由上层路由模块实现。

[API 参考](https://pkg.go.dev/github.com/go-netcore/abs/routing)
