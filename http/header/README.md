# HTTP Header 抽象与默认实现

<div align="left">

中文 | [English](README_EN.md)

</div>

`header` 提供常用 HTTP Header 名称、Header 访问契约和并发安全的默认实现。

## 核心内容

- `IHeader`：添加、覆盖、读取、删除 Header，支持多值和属性式访问。
- `DefaultHeader` / `NewDefaultHeader`：使用内部读写锁保护 Header 存储。
- 标准 Header、CORS、HTTP/2 伪 Header、WebSocket、追踪和常见安全 Header 名称常量。
- Cookie 处理以及 Content-Length 严格解析辅助。

## Header 名称与大小写规则

- 普通 HTTP Header 名称按 RFC 9110 大小写不敏感处理；`Add`、`Set`、`SetValues`、`Get`、`Values`、`Del`、`ContainsKey`、`ContainsValue` 以及 `ToString`、`WriteTo` 的排除表均忽略大小写。
- `DefaultHeader` 使用 `textproto.CanonicalMIMEHeaderKey` 规范化并存储普通 Header 名称，因此 `Store().Get()` 返回的键为规范形式（例如 `Content-Type`、`Etag`）。直接消费该 map 时应使用规范键，业务读写优先使用 `Get`、`Values` 等接口。
- 以 `:` 开头的 HTTP/2 伪 Header 保持原始拼写，不做普通 Header 规范化；HTTP/2 线上字段名称必须小写的约束由 HTTP/2 协议层负责。
- Header 值原样保存；`ParseContentLength` 严格解析 `Content-Length`，只接受两侧可含 OWS 的 ASCII 十进制数字，重复字段值必须数值一致，并区分字段缺失、合法 `0` 与非法值。`ContentLength()` 作为兼容入口，在缺失、非法或冲突时返回 `0`，且不会修改内部存储。

`Store` 和 `Values` 返回副本，避免调用方绕过同步直接修改内部 map 或切片。Header 在响应开始后是否仍可修改由 HTTP 实现决定。

## HTTP/1 线格式校验

- `ToString` 与 `WriteTo` 只输出未被 `exclude` 排除的字段，字符串序列化保持 HTTP/1 的 `Name: value\r\n` 格式。
- Header 名称必须是合法 HTTP token；否则返回非 nil 错误，错误文本以 `invalid header field name` 开头，不再静默跳过。
- Header 值允许 HTAB、SP、VCHAR 和 obs-text；NUL、DEL、CR、LF 及除 HTAB 外的 CTL 返回非 nil 错误，错误文本以 `invalid header field value` 开头，不再把 CR/LF 替换为空格。
- 当前校验错误不提供公开的哨兵变量，调用方应以返回的 `error` 非 nil 判定失败。
- `WriteTo` 在写入前校验全部待写字段，校验失败不会写出半截 Header；`ToString` 校验失败返回空字符串。
- 以 `:` 开头的 HTTP/2 伪 Header 不能通过 HTTP/1 线格式方法序列化，由 HTTP/2 编码路径自行处理。

## 属性 getter 语义

- `ContentType`、`ContentDisposition`、`Cookie`、`SetCookie`、`Date`、`Location`、`Server` 等原始值属性返回物理 Header 值的副本，不按逗号拆分，也不删除 `;` 后的参数。
- `Connection`、`TransferEncoding`、`Accept`、`IfNoneMatch`、`Vary`、`WebSocketSubProtocols` 等列表属性按引号外和注释外的顶层逗号拆分，清理元素前后的 OWS，并保留元素内部的 `;` 参数。
- `Cookie` 与 `SetCookie` 不按逗号拆分；Cookie 的 `;` 分隔由 Cookie 解析器处理，`Set-Cookie` 的 `Expires` 日期逗号按原值保留。
- `Trailer` 区分协议声明与实际 Trailer 值。原始 `Trailer` Header（例如 `Trailer: X-One, X-Two`）只保存声明列表；`Trailer().Get()` 返回合并快照：合法声明字段先以空值列出，实际 Trailer 值到达后覆盖同名项。`Trailer().Set()` 只替换实际值并进行规范化深拷贝，不会改写原始 `Trailer` Header；`Trailer().Set(nil)` 只清空实际值，删除声明需调用 `Del(Trailer)`。非法声明字段会从结构化快照中忽略，但原始 Header 存储保持不变。

[API 参考](https://pkg.go.dev/github.com/go-netcore/abs/http/header)
