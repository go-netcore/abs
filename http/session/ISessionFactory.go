// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package session

import "time"

// ISessionFactory creates server-side session instances.
type ISessionFactory interface {
	// Create creates a session for key with the supplied idle timeout and I/O
	// timeout. The establish callback checks whether session establishment is
	// still permitted, and isNew reports whether key identifies a new session.
	Create(key string, idle time.Duration, timeout time.Duration, establish func() bool, isNew bool) ISession
}
