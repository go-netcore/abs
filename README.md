# GO-NETCORE框架基础组件的抽象定义


[![GoDoc](https://godoc.org/github.com/go-netcore?status.svg)](https://godoc.org/github.com/go-netcore/abs)
[![MIT License](https://img.shields.io/github/license/go-netcore/abs?color=%230b0&style=flat-square)](https://github.com/go-netcore/abs/blob/main/LICENSE.txt)
[![Release](https://img.shields.io/github/release/go-netcore/abs.svg?style=flat-square)](https://github.com/go-netcore/abs/releases)

<div align="left">

中文 | [English](README_EN.md)

</div>

此包是[Go](http://golang.org/)实现的GO-NETCORE框架基础组件的抽象，为框架提供基础组件的规范，避免循环依赖，并为外部扩展提供空间和可能性。结构如下：

```text
abs/
  ├── configuration/           # 应用配置组件的抽象定义
  ├── hosting/                 # 宿主组件的抽象定义
  ├── http/                    # HTTP相关组件的抽象定义
  │     ├── cookie/               # HTTP cookie的抽象定义与默认实现
  │     ├── features/             # HTTP通信的特征数据结构的抽象定义
  │     ├── form/                 # HTTP表单数据的抽象定义
  │     ├── header/               # RFC 2616 and RFC 822.3中HTTP header的抽象定义与默认实现
  │     ├── lex/                  # 与HTTP标头相关的常量和验证
  │     ├── methods/              # 与HTTP请求方法相关的常量和验证
  │     ├── session/              # HTTP session的抽象定义
  │     └── status/               # HTTP状态码常量
  ├── routing/                 # 路由组件的抽象定义
  ├── security/                # 提供与安全相关的基础凭证
  │     ├── authentication/       # 认证的抽象定义
  │     ├── authorization/        # 授权的抽象定义
  │     └── claimTypes/           # 安全声明的默认名称，常量
  ├── server/                  # HTTP服务器的抽象定义
  └── websockets/              # WebSocket组件的抽象定义
```

### 文档
* [API参考](https://pkg.go.dev/github.com/go-netcore/abs#pkg-overview)
* [指南](http://doc.go-netcore.net/cn/abs)

### 子包导航
* [configuration](configuration/README.md)
* [hosting](hosting/README.md)
* [http](http/README.md)
* [routing](routing/README.md)
* [security](security/README.md)
* [server](server/README.md)
* [websockets](websockets/README.md)