# WebSocket 组件抽象

<div align="left">

中文 | [English](README_EN.md)

</div>

`websockets` 定义 WebSocket 握手、连接、消息收发、关闭状态和配置选项契约，并包含符合 RFC 6455 的状态码常量。

## 核心契约

- `IWebSocketSupervisor`：判断当前请求是否为 WebSocket 请求，并完成协议升级。
- `IWebSocket`：发送、接收、关闭消息并暴露连接状态。
- `Options`：握手、空闲、保活、读写缓冲、压缩和重试等配置。
- `WebSocketMessageType`、`WebSocketState`、`WebSocketCloseStatus`：协议枚举。
- `ValidCloseCodes`：合法关闭状态码集合。

握手和帧处理由上层 `websockets` 实现模块负责。

[API 参考](https://pkg.go.dev/github.com/go-netcore/abs/websockets)
