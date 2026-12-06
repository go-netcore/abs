# HTTP消息解析后各部分的特征数据结构的抽象规范
<div align="left">

中文 | [English](README_EN.md)

</div>
### HTTP消息的特征数据结构的抽象规范
HTTP消息的特征数据结构规范是由[子包`features`](https://pkg.go.dev/github.com/go-netcore/abs@1.0.0/http/pkg-overview)定义，是将HTTP消息解析为多个部分后，每个部分的数据结构，包括但不限于：
* HTTP连接信息的特征数据结构规范[IHttpConnectionFeature](https://pkg.go.dev/github.com/go-netcore/abs@1.0.0/http/features#IHttpConectionFeature)
* HTTP请求的特征数据结构规范[IHttpRequestFeature](https://pkg.go.dev/github.com/go-netcore/abs@1.0.0/http/features#IHttpRequestFeature)
* HTTP响应的特征数据结构规范[IHttpResponseFeature](https://pkg.go.dev/github.com/go-netcore/abs@1.0.0/http/features#IHttpResponseFeature)
* HTTP协议升级的特征数据结构规范[IHttpUpgradeFeature](https://pkg.go.dev/github.com/go-netcore/abs@1.0.0/http/features#IHttpUpgradeFeature)
* HTTP消息日志的特征数据结构规范[IHttpLoggingFeature](https://pkg.go.dev/github.com/go-netcore/abs@1.0.0/http/features#IHttpLoggingFeature)
* HTTP静态文件访问的特征数据结构规范[IHttpStaticFileFeature](https://pkg.go.dev/github.com/go-netcore/abs@1.0.0/http/features#IHttpStaticFileFeature)
* WebSocket协议升级的特征数据结构规范[IHttpWebSocketFeature](https://pkg.go.dev/github.com/go-netcore/abs@1.0.0/http/features#IHttpWebSocketFeature)