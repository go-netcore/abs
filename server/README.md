# HTTP 服务器抽象

<div align="left">

中文 | [English](README_EN.md)

</div>

`server` 定义 HTTP 服务器、服务器选项、监听地址、证书和错误契约。网络监听、协议解析和连接管理由上层服务器实现模块负责。

## 核心契约

- `IServer`：启动和停止 HTTP 应用，并暴露服务器特性集合。
- `Options`：请求体、请求头、响应缓冲、连接数、Keep-Alive 和超时等配置。
- `IServerAddressesFeature`：监听地址列表和 Hosting URL 偏好。
- `IServerCertificateFeature`：证书、私钥、TLS 协议和 `tls.Config` 生成。
- `IServerError`：服务器错误码和描述。

[API 参考](https://pkg.go.dev/github.com/go-netcore/abs/server)
