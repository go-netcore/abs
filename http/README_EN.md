# Abstract definition of HTTP components

[![GoDoc](https://godoc.org/github.com/go-netcore?status.svg)](https://pkg.go.dev/github.com/go-netcore/abs@v1.0.0/http)

此包定义了用于处理HTTP消息的管道组件的标准抽象。

```text
http/                 # abstract components related to HTTP1.1
  ├── cookie/            # abstraction and implementation of HTTP cookies
  ├── features/          # abstract definitions of HTTP message feature data
  ├── form/              # abstract definitions of HTTP the form data
  ├── header/            # HTTP1.1 header implements in RFC 2616 and RFC 822.3
  ├── lex/               # char constants and validation related to HTTP headers
  ├── methods/           # constants and validation related to HTTP methods
  ├── session/           # session abstractions of HTTP1.1
  └── status/            # constants related HTTP status code
```
### 文档
* [API Reference](https://pkg.go.dev/github.com/go-netcore/abs@1.0.0/http)
* [Guide](http://doc.go-netcore.net/en/abs/http)

### 管道构建器

### 管道上下文

### HTTP消息的特征数据结构

### Session与Cookie

### HTTP相关常量定义

### [IHttpContext](https://pkg.go.dev/github.com/go-netcore/abs@1.0.0/http#IHttpContext)

### [IApplicationBuilder](https://pkg.go.dev/github.com/go-netcore/abs@1.0.0/http#IApplicationBuilder)