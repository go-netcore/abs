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

## Section 行为

- `Section` 不缓存构造时的节点值。`Value()`、`GetSection()` 和 `Bind()` 每次从 provider 的当前快照解析数据，因此 provider 重载后，已创建的 `Section` 会自动反映新值。
- 节点在重载后被删除时，已有 `Section` 的 `Value()` 返回 `"null"`，`GetSection(key)` 返回 `nil`；需要重新读取节点时应从 provider 重新获取 `Section`。
- 单次 `Section` 读取操作使用一致的 provider 快照，但连续调用之间发生重载时可能观察到不同版本。`Section` 读取可与 provider 重载并发执行。
- 业务代码应通过 `IConfigurationSection` 的 `Key()`、`Value()`、`GetSection()` 和 `Bind()` 访问节点。`Section` 仅实现 `IConfigurationSection`，不实现 `IConfigurationProvider`，也不提供 `Name()`、`Type()`、`TryGet()`、`Set()`、`Data()` 和 `Load()` 等 provider 方法；需要 provider 操作时应通过配置根或具体 provider 进行。

具体 JSON、YAML、环境变量等格式由上层模块实现。实现必须明确文件监视、重载和并发读取语义。

[API 参考](https://pkg.go.dev/github.com/go-netcore/abs/configuration)
