// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package security

import "github.com/go-netcore/core"

// Claim of security based on type/value.
type Claim struct {
	core.Object[*Claim]
	_type           string
	_value          string
	_valueType      string
	_issuer         string
	_originalIssuer string
	_subject        *ClaimsIdentity
}

func (t *Claim) Ctor() {}

func (t *Claim) Ctor1(typ string, value string) {
	t._type = typ
	t._value = value
}
func (t *Claim) Ctor2(typ string, value string, issuer string) {
	t.Ctor1(typ, value)
	t._issuer = issuer
}
func (t *Claim) Ctor3(typ string, value string, issuer string, valueType string) {
	t.Ctor2(typ, value, issuer)
	t._valueType = valueType
	t._issuer = issuer
}
func (t *Claim) Ctor4(typ string, value string, issuer string, valueType string, originalIssuer string) {
	t.Ctor3(typ, value, issuer, valueType)
	t._originalIssuer = originalIssuer
}
func (t *Claim) Ctor5(typ string, value string, issuer string, valueType string, originalIssuer string, subject *ClaimsIdentity) {
	t.Ctor4(typ, value, issuer, valueType, originalIssuer)
	t._subject = subject
}

// Type of claim, based on string, type identification for security statements.
func (t *Claim) Type() string {
	return t._type
}

func (t *Claim) Value() string {
	return t._value
}

func (t *Claim) ValueType() string {
	return t._valueType
}

func (t *Claim) Issuer() string {
	return t._issuer
}

func (t *Claim) OriginalIssuer() string {
	return t._originalIssuer
}

func (t *Claim) Subject() *ClaimsIdentity {
	return t._subject
}
