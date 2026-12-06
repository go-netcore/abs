# Routing Abstractions

<div align="left">

[中文](README.md) | English

</div>

`routing` defines contracts for HTTP endpoints, endpoint metadata, data sources, and routing contexts.

## Core Contracts

- `IEndpoint` contains a display name, request handler, and metadata.
- `IEndpointDataSource` provides endpoint snapshots keyed by HTTP method and path.
- `IEndpointDataSourceLookup` provides request-time single-item lookup.
- `IEndpointFeature` stores the selected endpoint in an HTTP feature collection.
- `IEndpointMetadata` and `IEndpointFilter` define metadata and routing filters.
- `IEndpointRouteBuilderBase` is the base route-builder contract.
- `IHttpContext` extends `http.IHttpContext` with access to the current endpoint.

Concrete route matching, parameter extraction, and endpoint execution are implemented by the higher-level routing module.

[API Reference](https://pkg.go.dev/github.com/go-netcore/abs/routing)
