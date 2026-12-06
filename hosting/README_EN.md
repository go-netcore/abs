# Hosting Abstractions

<div align="left">

[中文](README.md) | English

</div>

`hosting` defines application hosts, lifetime events, and hosted-service contracts. A host coordinates the dependency injection container, startup, and graceful shutdown.

## Core Contracts

- `IHost` exposes `Services`, blocking `Run`, `RunAsync`, and `StopAsync`.
- `IHostedService` defines background services started and stopped with the application.
- `IHostLifetime` controls how host startup and shutdown wait for lifecycle events.
- `IApplicationLifetime` exposes started, stopping, and stopped cancellation tokens and supports requesting application shutdown.

The concrete host builder and dependency-injection integration are provided by the higher-level hosting implementation module.

[API Reference](https://pkg.go.dev/github.com/go-netcore/abs/hosting)
