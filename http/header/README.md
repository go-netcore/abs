# HTTP Header 抽象与默认实现

<div align="left">

中文 | [English](README_EN.md)

</div>

`header` 提供常用 HTTP Header 名称、Header 访问契约和并发安全的默认实现。

## 核心内容

- `IHeader`：添加、覆盖、读取、删除 Header，支持多值和属性式访问。
- `DefaultHeader` / `NewDefaultHeader`：使用内部读写锁保护 Header 存储。
- 标准 Header、CORS、HTTP/2 伪 Header、WebSocket、追踪和常见安全 Header 名称常量。
- Cookie、Content-Length 等 Header 的规范化和校验辅助。

`Store` 和 `Values` 返回副本，避免调用方绕过同步直接修改内部 map 或切片。Header 在响应开始后是否仍可修改由 HTTP 实现决定。

[API 参考](https://pkg.go.dev/github.com/go-netcore/abs/http/header)
