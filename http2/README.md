# HTTP/2 组件抽象

<div align="left">

中文 | [English](README_EN.md)

</div>

`http2` 定义 HTTP/2 客户端前言、连接状态、流状态和协议选项契约。

## 核心内容

- `ClientPreface`：HTTP/2 客户端连接前言。
- `IsClientPreface`：检查一段字节是否以合法客户端前言开始。
- `IHttp2`：HTTP/2 连接操作契约。
- `StreamState`：流状态枚举。
- `Options`：并发流、帧大小、Header 大小、窗口、超时、H2C 等配置属性。

具体的帧编解码、连接复用、流调度和错误处理由上层 `http2` 实现模块负责。

[API 参考](https://pkg.go.dev/github.com/go-netcore/abs/http2)
