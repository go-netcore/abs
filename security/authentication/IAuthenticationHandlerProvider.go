// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package authentication

import (
	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/core/threading"
)

type IAuthenticationHandlerProvider interface {
	GetHandlerAsync(ctx http.IHttpContext, authenticationScheme string) threading.TaskAny[IAuthenticationHandler]
}
