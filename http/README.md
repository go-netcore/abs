# HTTP 组件抽象

<div align="left">

中文 | [English](README_EN.md)

</div>

`http` 定义框架 HTTP 处理管道、请求、响应、连接、中间件和请求级特性的契约。实现模块负责监听端口、解析报文、执行管道和管理连接生命周期。

## 处理管道

- `IApplicationBuilder` 构建中间件管道，支持 `Use`、`UseAsync`、`UseMiddleware`、`Map`、`MapWhen` 和 `Run`。
- `RequestHandler` 表示管道末端或单个处理步骤。
- `IMiddleware` 表示可由依赖注入容器实例化的对象型中间件。
- `IHttpContext` 聚合请求、响应、连接、Session、特性集合、用户身份和请求级 `Items`。

## HTTP 消息

- `IHttpRequest` 提供 URL、方法、协议、Header、Cookie、查询字符串、表单和请求体访问。
- `IHttpResponse` 提供状态码、Header、Cookie、内容类型、响应写入及启动/完成事件。
- `IHttpConnection` 表示底层连接信息。
- `IHttpContextFactory` 创建上下文，`IHttpApplication` 表示可执行的 HTTP 应用。

## 标准库适配

`IHttpContext.ToStd` 为当前请求返回标准库 `*http.Request` 和
`IHttpStandardResponse` 适配器，用于复用只接受 `http.ResponseWriter` 和
`*http.Request` 的组件。返回的请求应保持原请求的方法、URL、Header 和请求体；
`request.Context()` 是否与 `RequestAborted()` 联动由实现方明确约定。

`ToStd` 只创建适配器，不调用 handler，也不会自动完成框架响应。标准库 handler
返回后，调用方应执行以下步骤：

1. 检查 `IHttpStandardResponse.Loaded()`；返回 `true` 表示连接已被 Hijack，调用方接管连接，不得再次完成框架响应。
2. 未 Hijack 时调用 `CommitHeaders()`，将标准库 Header 写回框架响应。
3. 调用框架响应的 `CompleteAsync()` 完成响应交付。

缺少构造请求或响应适配器所需 Feature 时，实现必须明确失败，不应返回半可用对象。
适配器与上下文都只在当前请求生命周期内有效。

## 子包

- [cookie](cookie/README.md)：Cookie 解析、构建和响应写入。
- [features](features/README.md)：请求级特性数据。
- [form](form/README.md)：查询字符串和表单数据。
- [header](header/README.md)：Header 名称、访问器和默认实现。
- [lex](lex/README.md)：Token 和 Host Token 校验。
- [methods](methods/README.md)：HTTP 方法常量和判断函数。
- [session](session/README.md)：Session 契约。
- [status](status/README.md)：状态码和描述。

抽象层不保证具体实现的并发安全、连接复用或资源释放策略；实现必须明确并遵守对应契约。

[API 参考](https://pkg.go.dev/github.com/go-netcore/abs/http)
