# GO-NETCORE框架HTTP组件的抽象定义

[![GoDoc](https://godoc.org/github.com/go-netcore?status.svg)](https://pkg.go.dev/github.com/go-netcore/abs@v1.0.0/http)

<div align="left">

中文 | [English](README_EN.md)

</div>

此包定义了用于处理HTTP消息的管道组件的标准抽象，为第三方扩展提供抽象规范。

```text
 http/                    # HTTP相关组件的抽象定义
   ├── cookie/               # HTTP cookie的抽象定义与默认实现
   ├── features/             # HTTP通信的特征数据结构的抽象定义
   ├── form/                 # HTTP表单数据的抽象定义
   ├── header/               # RFC 2616 and RFC 822.3中HTTP header的抽象定义与默认实现
   ├── lex/                  # 与HTTP标头相关的常量和验证
   ├── methods/              # 与HTTP请求方法相关的常量和验证
   ├── session/              # HTTP session的抽象定义
   └── status/               # HTTP状态码常量
```
### 文档
* [API 参考](https://pkg.go.dev/github.com/go-netcore/abs@1.0.0/http)
* [指南](http://doc.go-netcore.net/cn/abs/http)

### 管道构建器的抽象规范
[IApplicationBuilder](https://pkg.go.dev/github.com/go-netcore/abs@1.0.0/http#IApplicationBuilder)接口定义了管道构建器抽象规范。可配置委托型与对象型两种类型的中间件并可配置分支或短路以尽可能的满足HTTP消息的处理需求。

* #### 委托型中间件

委托型中间件是以委托形式注册到管道以处理HTTP消息的中间件，分为收敛型（IApplicationBuilder.Use(...)）与展开型（IApplicationBuilder.UseAsync(...)），对应不同级别的中间件。参阅接口文档了解详情。

* #### 对象型中间件

[IMiddleware]()接口是包装为对象的中间件抽象规范，因对象具备构造函数，所以可完全适配IoC模式。任何使用IApplicationBuilder.UseMiddleware(...)方法注册的中间件都必须实现此接口。

* #### 管道分支

管道分支是以委托形式注册到管道的特殊中间件，分为路径分支与谓语条件分支两种：
* 路径分支



* 谓语分支



* #### 管道短路

管道短路是以委托形式注册到管道的最终中间件，管道将不再进行后续调用，用户应在此委托中完成HTTP响应。

### 管道上下文的抽象规范
由[IHttpContext](https://pkg.go.dev/github.com/go-netcore/abs@1.0.0/http#IHttpContext)接口定义管道上下文的抽象规范。

### 管道上下文工厂的抽象规范
由[IHttpContextFactory]()接口定义管道上下文工厂的抽象规范，用于适配IoC模式。
### HTTP的请求与响应的抽象规范
[IHttpRequest]()接口与[IHttpResponse]()接口规范了HTTP请求/HTTP各应的数据结构，并作为属性由管道上下文IHttpContext承载。
### HTTP-Session的抽象规范

### HTTP-Cookie的定义与实现

默认实现了HTTP-Session与HTTP-Cookie
### HTTP相关常量定义
实现了RFC 2616中定义的HTTP1.1标准的常量（HTTP-header, HTTP-method, HTTP-status）
### HTTP应用的抽象规范
[IHttpApplication](https://pkg.go.dev/github.com/go-netcore/abs@1.0.0/http#IHttpApplicaton)
### 对象型中间件的抽象规范
[IMiddleware]()接口定义了对象型中间件的规范，通过`IApplicationBuilder.UseMiddleware(..)`方法注册此类型的中间件。此类型的中间件不同于委托型中间件，因为有构造函数的原因，完全适配依赖注入特性。
### HTTP消息处理管道
HTTP消息处理管道[RequestHandler]()是一个以IHttpContext为参数并返回伪线程Task的委托，由IApplicationBuilder配置并构建为调用链。

### 子包导航
* [cookie](https://pkg.go.dev/github.com/go-netcore/abs@1.0.0/http/cookie#pkg-overview)
* [features](https://pkg.go.dev/github.com/go-netcore/abs@1.0.0/http/features#pkg-overview)
* [form](https://pkg.go.dev/github.com/go-netcore/abs@1.0.0/http/form#pkg-overview)
* [header](https://pkg.go.dev/github.com/go-netcore/abs@1.0.0/http/header#pkg-overview)
* [lex](https://pkg.go.dev/github.com/go-netcore/abs@1.0.0/http/lex#pkg-overview)
* [methods](https://pkg.go.dev/github.com/go-netcore/abs@1.0.0/http/methods#pkg-overview)
* [session](https://pkg.go.dev/github.com/go-netcore/abs@1.0.0/http/session#pkg-overview)
* [status](https://pkg.go.dev/github.com/go-netcore/abs@1.0.0/http/status#pkg-overview)