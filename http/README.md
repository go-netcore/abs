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
