# HTTP 特性数据抽象

<div align="left">

中文 | [English](README_EN.md)

</div>

`features` 定义 HTTP 请求级特性数据和特性集合契约。服务端、HTTP/2、Session、路由和认证等组件通过特性集合共享与请求相关的对象，而不必扩张核心上下文接口。

## 核心内容

- `IFeatureCollection`：按 `core.Type` 存取特性，支持版本号、并发访问和快照克隆。
- `FeatureCollection`：基于读写锁的默认集合实现。
- `FeatureReferences[T]`：带缓存、单飞创建和版本失效机制的特性引用。
- `Fetch` / `Get` / `Set`：泛型辅助函数。
- HTTP 请求、响应、连接、认证、升级、WebSocket、HTTP/2、日志和静态文件等特性接口。
- `IHttpsConnectionFeature`：通过 `ConnectionState()` 暴露连接级 TLS 握手快照，通过 `ClientCertificates()` 暴露对端客户端证书链。

特性通常属于单个请求。实现不得在请求结束后继续向同一集合写入，也不应跨请求共享可变特性实例。

[API 参考](https://pkg.go.dev/github.com/go-netcore/abs/http/features)
