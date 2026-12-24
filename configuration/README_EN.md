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

## Section Behavior

- `Section` does not cache the node value captured at construction. `Value()`, `GetSection()`, and `Bind()` resolve data from the provider's current snapshot on every call, so existing `Section` instances reflect new values after a provider reload.
- When a node is removed after a reload, an existing `Section` returns `"null"` from `Value()`, and `GetSection(key)` returns `nil`. Reacquire the `Section` from the provider when navigating from a node that may have been removed.
- Each individual `Section` read uses a consistent provider snapshot, but consecutive calls may observe different versions if a reload occurs between them. `Section` reads may run concurrently with provider reloads.
- Application code should access nodes through `IConfigurationSection` methods: `Key()`, `Value()`, `GetSection()`, and `Bind()`. `Section` implements only `IConfigurationSection`, not `IConfigurationProvider`, and does not expose provider methods such as `Name()`, `Type()`, `TryGet()`, `Set()`, `Data()`, or `Load()`. Use the configuration root or the concrete provider when provider operations are required.

Concrete JSON, YAML, environment-variable, and other formats are implemented by higher-level modules. Implementations must document their file-watching, reload, and concurrent-read behavior.

[API Reference](https://pkg.go.dev/github.com/go-netcore/abs/configuration)
