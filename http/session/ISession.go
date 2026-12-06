// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package session

import "github.com/go-netcore/core/threading"

const (
	CookieName	string = ".GoNetCore.Session"
	CookiePath	string = "/"
)

type ISession interface {
	IsAvailable() bool
	Id() string
	Keys() []string
	LoadAsync(*threading.CancellationToken) threading.Task
	CommitAsync(*threading.CancellationToken) threading.Task
	TryGetValue(string) ([]byte, bool)
	Set(string, []byte)
	Remove(string)
	Clear()
	GetInt(string) int
	SetInt(string, int)
	GetString(string) string
	SetString(string, string)
}


