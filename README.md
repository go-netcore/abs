# GO-NETCORE 基础组件抽象

[![Go Reference](https://pkg.go.dev/badge/github.com/go-netcore/abs.svg)](https://pkg.go.dev/github.com/go-netcore/abs)
[![Go 1.21+](https://img.shields.io/badge/Go-1.21%2B-00ADD8?logo=go&style=flat-square)](https://go.dev/dl/)
[![Apache-2.0 License](https://img.shields.io/badge/license-Apache--2.0-blue.svg?style=flat-square)](LICENSE)
[![Latest Tag](https://img.shields.io/github/v/tag/go-netcore/abs.svg?style=flat-square)](https://github.com/go-netcore/abs/tags)

<div align="left">

中文 | [English](README_EN.md)

</div>

`abs` 定义 GO-NETCORE 框架各组件共享的接口、值类型和少量通用默认实现。具体组件（配置、HTTP、路由、安全、服务器等）在独立模块中实现这些契约，因此 `abs` 不包含应用启动器、HTTP 服务器或依赖注入容器。

该分层用于避免基础组件之间的循环依赖，并允许外部实现替换框架默认组件。

## 使用要求

- Go 1.21 或更高版本。
- 依赖 `github.com/go-netcore/core v1.0.8` 或兼容版本。
- `abs` 以契约为核心，并提供少量可复用默认实现；不包含应用启动器、HTTP 服务器或依赖注入容器。

## 安装

```bash
go get github.com/go-netcore/abs@latest
```

## 包结构

```text
abs/
├── configuration/           # 配置源、配置提供程序和配置树
├── hosting/                 # 宿主、宿主生命周期和托管服务
├── http/                    # HTTP 管道、请求、响应和连接契约
│   ├── cookie/              # Cookie 解析与写入
│   ├── features/            # 请求级特性数据和特性集合
│   ├── form/                # 查询字符串与表单数据
│   ├── header/              # HTTP Header 名称与默认实现
│   ├── lex/                 # HTTP Token 校验
│   ├── methods/             # HTTP 方法常量与判断函数
│   ├── session/             # HTTP Session 契约
│   └── status/              # HTTP 状态码和描述
├── http2/                   # HTTP/2 客户端前言、连接与流状态契约
├── routing/                 # Endpoint、路由数据源和路由上下文
├── security/                # Claim、Identity 和 Principal
│   ├── authentication/      # 认证契约
│   ├── authorization/       # 授权契约
│   └── claimTypes/          # 默认 Claim 名称
├── server/                  # HTTP 服务器和服务器选项契约
└── websockets/              # WebSocket 握手、连接和选项契约
```

## 使用方式

业务或实现模块通过接口接收框架对象，而不依赖具体服务器或容器实现：

```go
package middleware

import (
	abshttp "github.com/go-netcore/abs/http"
	"github.com/go-netcore/abs/http/status"
	"github.com/go-netcore/core/threading"
)

func OK(ctx abshttp.IHttpContext) threading.Task {
	ctx.Response().StatusCode().Set(status.OK)
	return ctx.Response().WriteAsync("ok", "text/plain; charset=utf-8", "utf-8", nil)
}
```

HTTP Feature 契约同时包含连接级 TLS 状态：`IHttpsConnectionFeature.ConnectionState()` 返回握手快照，`ClientCertificates()` 表示对端出示的客户端证书链。实现类型应满足对应接口的并发和生命周期约束；`abs` 不对具体实现的数据竞争、连接复用或资源释放策略作隐式保证。

## 文档

- [API 参考](https://pkg.go.dev/github.com/go-netcore/abs)
- [指南](https://doc.go-netcore.net/cn/abs)
- [源码仓库](https://github.com/go-netcore/abs)

## 子包导航

- [configuration](configuration/README.md)
- [hosting](hosting/README.md)
- [http](http/README.md)
- [http2](http2/README.md)
- [routing](routing/README.md)
- [security](security/README.md)
- [server](server/README.md)
- [websockets](websockets/README.md)

## 许可证

本项目使用 [Apache License 2.0](LICENSE)。
