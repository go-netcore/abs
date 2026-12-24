// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package routing

import (
	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/core/threading"
)

// IEndpointFilter defines a filter that runs before the selected endpoint
// handler. Filters are invoked in registration order.
type IEndpointFilter interface {
	// OnRouting runs before the selected endpoint handler. The returned task
	// must not be nil. A successful task whose result is nil or is not an error
	// continues the filter pipeline. A non-nil error result, faulted task, or
	// canceled task stops subsequent filters and the endpoint handler.
	OnRouting(http.IHttpContext) threading.TaskAny[any]
}
