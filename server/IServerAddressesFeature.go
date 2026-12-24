// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package server

import (
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/collection"
)

type AddressString string

func (t AddressString) CompareTo(target AddressString) int {
	if t == target {
		return 0
	}
	return -1
}

func (t AddressString) GetHashCode() uint32 {
	return 0
}

func (t AddressString) ToString() string {
	return string(t)
}

// IServerAddressesFeature is server listening address feature data class interface.
type IServerAddressesFeature interface {
	// Addresses list of Server listening.
	Addresses() collection.IList[AddressString]

	PreferHostingUrls() core.Property[bool]
}
