# Cookie 抽象与默认实现

<div align="left">

中文 | [English](README_EN.md)

</div>

`cookie` 定义 HTTP Cookie 的读取、写入和序列化契约，并提供默认 `Builder` 与 `Options`。

## 核心内容

- `IRequestCookies`：读取请求 Cookie 的数量、键集合和值。
- `IResponseCookies`：追加、带选项追加或删除响应 Cookie。
- `ICookieBuilder` / `Builder`：配置名称、值、Path、Domain、HttpOnly、SameSite、Secure、Expiration 和 MaxAge，并生成 `Set-Cookie` 值。
- `Options`、`SameSiteMode`、`SecurePolicy`：Cookie 策略。
- `Parse`：解析一组 `Cookie` Header 值。

`Builder.ToString` 会拒绝非法 Cookie 名称。实现仍应负责 Header 提交时机和并发访问策略。

[API 参考](https://pkg.go.dev/github.com/go-netcore/abs/http/cookie)
