// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package session

import "github.com/go-netcore/core/threading"

const (
	// CookieName is the default name of the session cookie.
	CookieName string = ".GoNetCore.Session"
	// CookiePath is the default path attribute of the session cookie.
	CookiePath string = "/"
)

// ISession represents a server-side HTTP session for a single request.
type ISession interface {
	// IsAvailable loads the session if needed and reports whether it is
	// available for use.
	IsAvailable() bool
	// Id returns the server-side identifier of the session.
	Id() string
	// Keys returns the keys currently stored in the session.
	Keys() []string
	// LoadAsync loads the session data asynchronously, optionally observing
	// cancellationToken.
	LoadAsync(*threading.CancellationToken) threading.Task
	// CommitAsync persists pending session changes and refreshes the session
	// lifetime asynchronously, optionally observing cancellationToken.
	CommitAsync(*threading.CancellationToken) threading.Task
	// TryGetValue returns the raw byte value stored under key and reports
	// whether the key exists.
	TryGetValue(string) ([]byte, bool)
	// Set stores a raw byte value under key, replacing any existing value.
	Set(string, []byte)
	// Remove deletes the value stored under key.
	Remove(string)
	// Clear removes all values stored in the session.
	Clear()
	// GetInt returns the integer value stored under key, or zero when the key
	// is absent or the value cannot be decoded.
	GetInt(string) int
	// SetInt stores val as an integer under key.
	SetInt(string, int)
	// GetString returns the string value stored under key, or an empty string
	// when the key is absent.
	GetString(string) string
	// SetString stores val as a string under key.
	SetString(string, string)
}
