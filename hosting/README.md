# 宿主组件抽象

<div align="left">

中文 | [English](README_EN.md)

</div>

`hosting` 定义应用宿主、宿主生命周期事件和后台托管服务契约。应用通过宿主统一管理依赖注入容器、启动流程和优雅停止流程。

## 核心契约

- `IHost`：提供 `Services`、阻塞式 `Run`、`RunAsync` 和 `StopAsync`。
- `IHostedService`：定义与应用一起启动和停止的后台服务。
- `IHostLifetime`：控制宿主启动与停止的等待行为。
- `IApplicationLifetime`：暴露应用启动、启动完成、正在停止和已停止的取消令牌，并支持主动停止应用。

具体宿主构建器和依赖注入集成由上层 `hosting` 实现模块提供。

[API 参考](https://pkg.go.dev/github.com/go-netcore/abs/hosting)
