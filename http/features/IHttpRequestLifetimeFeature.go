// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package features

import (
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/threading"
)

type IHttpRequestLifetimeFeature interface {
	RequestAborted() core.Property[*threading.CancellationToken]
	Abort()
}
