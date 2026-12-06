# 配置组件抽象

<div align="left">

中文 | [English](README_EN.md)

</div>

`configuration` 定义应用配置的构建、加载、读取、分层访问和重载契约，并提供可复用的默认 `Provider`、`Section`、`FileProvider` 和 `FileSource`。

## 核心契约

- `IConfigurationBuilder`：收集配置源、设置基路径和文件加载错误处理器，并构建配置根。
- `IConfigurationRoot`：表示配置树，支持 `Reload`。
- `IConfigurationProvider`：以键值形式加载并查询配置，支持数据绑定。
- `IConfigurationSection`：按层级访问节点并绑定到对象。
- `IConfigurationSource` / `IFileConfigurationSource`：描述配置源和文件配置源。

## 默认实现

- `Provider` 负责键值配置数据。
- `Section` 提供层级节点视图。
- `FileSource` 与 `FileProvider` 提供文件配置的通用加载结构。

具体 JSON、YAML、环境变量等格式由上层模块实现。实现必须明确文件监视、重载和并发读取语义。

[API 参考](https://pkg.go.dev/github.com/go-netcore/abs/configuration)
