// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package session

import "time"

type ISessionFactory interface {
	Create(key string, idle time.Duration, timeout time.Duration, establish func() bool, isNew bool) ISession
}

