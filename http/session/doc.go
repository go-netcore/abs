// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

// Package session defines HTTP session contracts.
//
// ISession exposes session identity, key enumeration, loading, committing, and
// typed value access. ISessionFactory creates sessions with idle and absolute
// timeout settings. ISessionFeature carries the current session in a feature
// collection. CookieName and CookiePath provide default cookie settings.
//
// Implementations must define concurrent load/commit behavior, storage errors,
// and cross-request lifetime semantics.
//
// # Core Objects
//
//	ISession
//	ISessionFactory
//	ISessionFeature
//	CookieName
//	CookiePath
package session
