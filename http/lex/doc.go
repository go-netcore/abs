// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

// Package lex provides HTTP lexical validation helpers.
//
// IsToken, IsTokenRune, and Tokens validate HTTP token syntax. IsHostToken and
// HostTokens validate host-related characters. The package performs syntax
// checks only and does not normalize values or enforce security policy.
//
// # Core Objects
//
//	Tokens
//	HostTokens
//	IsToken
//	IsTokenRune
//	IsHostToken
package lex
