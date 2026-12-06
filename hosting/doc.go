// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

// Package hosting defines application host and lifecycle contracts.
//
// A host owns the application service provider, starts and stops hosted
// services, and exposes application lifecycle cancellation signals. Concrete
// host builders and dependency-injection integration are provided by the
// higher-level hosting implementation module.
//
// # Core Objects
//
//	IHost
//	IHostedService
//	IHostLifetime
//	IApplicationLifetime
package hosting
