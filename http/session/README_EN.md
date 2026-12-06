# HTTP Session Abstractions

<div align="left">

[中文](README.md) | English

</div>

`session` defines contracts for reading, modifying, loading, committing, and creating HTTP sessions and provides the default cookie name and path constants.

## Contents

- `ISession` reads and writes string and integer values, enumerates keys, removes and clears data, and loads and commits asynchronously.
- `ISessionFactory` creates sessions from a key, idle timeout, and timeout.
- `ISessionFeature` carries the current session in a feature collection.
- `CookieName` and `CookiePath` provide the default session-cookie name and path.

Session implementations must define concurrent load/commit behavior, storage-failure handling, and cross-request lifetime semantics.

[API Reference](https://pkg.go.dev/github.com/go-netcore/abs/http/session)
