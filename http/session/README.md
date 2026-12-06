# HTTP Session 抽象

<div align="left">

中文 | [English](README_EN.md)

</div>

`session` 定义 HTTP Session 的读取、修改、加载、提交和工厂创建契约，并提供默认 Cookie 名称与路径常量。

## 核心内容

- `ISession`：读取/写入字符串和整数值、枚举键、删除和清空数据，并异步加载与提交。
- `ISessionFactory`：根据 Session 键、空闲时间和超时时间创建会话。
- `ISessionFeature`：在特性集合中承载当前 Session。
- `CookieName` 与 `CookiePath`：默认 Session Cookie 名称和路径。

Session 实现必须明确加载/提交的并发语义、存储后端失败处理和跨请求生命周期。

[API 参考](https://pkg.go.dev/github.com/go-netcore/abs/http/session)
