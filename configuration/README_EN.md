# Configuration Abstractions

<div align="left">

[中文](README.md) | English

</div>

`configuration` defines contracts for building, loading, reading, navigating, and reloading application configuration. It also provides reusable defaults: `Provider`, `Section`, `FileProvider`, and `FileSource`.

## Core Contracts

- `IConfigurationBuilder` collects sources, configures the base path and file-load error handler, and builds a configuration root.
- `IConfigurationRoot` represents the configuration tree and supports `Reload`.
- `IConfigurationProvider` loads and queries key/value configuration and supports binding.
- `IConfigurationSection` navigates hierarchical nodes and binds them to objects.
- `IConfigurationSource` and `IFileConfigurationSource` describe configuration and file sources.

## Default Implementations

- `Provider` stores key/value configuration data.
- `Section` exposes hierarchical node views.
- `FileSource` and `FileProvider` provide reusable file-based loading structure.

Concrete JSON, YAML, environment-variable, and other formats are implemented by higher-level modules. Implementations must document their file-watching, reload, and concurrent-read behavior.

[API Reference](https://pkg.go.dev/github.com/go-netcore/abs/configuration)
