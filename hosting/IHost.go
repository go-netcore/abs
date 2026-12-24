// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package hosting

//***************************************************************************
//* Abstract definition of application host
//*
//* Create by 18lii 2022-4-16
//*
//* Description:
//* Defined the basic behavior of the application host.
//*
//***************************************************************************

import (
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/threading"
)

// IHost provides basic behaviors for the host object.
type IHost interface {
	// Services represents the dependency injection container.
	Services() core.IServiceProvider
	// Run the host and blocking current thread.
	Run()
	// RunAsync run host asynchronous version
	RunAsync(*threading.CancellationToken) threading.Task
	// StopAsync asynchronous stop host
	StopAsync(*threading.CancellationToken) threading.Task
}
