# Cookie 抽象与默认实现

<div align="left">

中文 | [English](README_EN.md)

</div>

`cookie` 定义 HTTP Cookie 的读取、写入和序列化契约，并提供默认 `Builder` 与 `Options`。

## 核心内容

- `IRequestCookies`：读取请求 Cookie 的数量、键集合和值。
- `IResponseCookies`：追加、带选项追加或删除响应 Cookie；各方法接收 `isHttps`，用于解析 `SameAsRequest` 策略。
- `ICookieBuilder` / `Builder`：配置名称、值、Path、Domain、HttpOnly、SameSite、SecurePolicy、Expiration 和 MaxAge，并通过 `ToString(isHttps)` 生成 `Set-Cookie` 值。
- `Options`、`SameSiteMode`、`SecurePolicy`：Cookie 策略。
- `Parse`：解析一组 `Cookie` Header 值。

`Builder.ToString(isHttps)` 会拒绝非法 Cookie 名称。`SecurePolicy` 决定最终 `Secure` 属性：`Always` 始终输出，`NonePolicy` 默认不输出，`SameAsRequest` 跟随 `isHttps`。显式 `SameSite=None` 会强制输出 `Secure`；未显式设置 `SameSiteMode` 时不输出 `SameSite` 属性。`Secure()` 是兼容视图，设置 `true/false` 分别映射为 `Always/NonePolicy`。

### Secure 行为矩阵

| 配置 | `isHttps=false` | `isHttps=true` | 说明 |
| --- | --- | --- | --- |
| `SecurePolicy=SameAsRequest`（默认） | 不输出 `Secure` | 输出 `Secure` | 跟随请求协议 |
| `SecurePolicy=Always` | 输出 `Secure` | 输出 `Secure` | 始终安全 |
| `SecurePolicy=NonePolicy` | 不输出 `Secure` | 不输出 `Secure` | 仅在显式 `SameSite=None` 时被覆盖 |
| `Secure().Set(true)` | 输出 `Secure` | 输出 `Secure` | 等价于 `Always` |
| `Secure().Set(false)` | 不输出 `Secure` | 不输出 `Secure` | 等价于 `NonePolicy` |
| 显式 `SameSite=None` | 输出 `Secure` | 输出 `Secure` | 安全约束优先于 `NonePolicy` |

零值 `Builder` 使用默认 `SameAsRequest`，未显式设置 `SameSiteMode`，因此不会输出 `SameSite` 属性；在 HTTPS 请求下会输出 `Secure`。

实现仍应负责 Header 提交时机和并发访问策略。

[API 参考](https://pkg.go.dev/github.com/go-netcore/abs/http/cookie)
