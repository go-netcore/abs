// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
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

// Ctor initializes an empty claim.
func (t *Claim) Ctor() {}

// Ctor1 initializes a claim with the specified type and value.
func (t *Claim) Ctor1(typ string, value string) {
	t._type = typ
	t._value = value
}

// Ctor2 initializes a claim with the specified type, value, and issuer.
func (t *Claim) Ctor2(typ string, value string, issuer string) {
	t.Ctor1(typ, value)
	t._issuer = issuer
}

// Ctor3 initializes a claim with the specified type, value, issuer, and value type.
func (t *Claim) Ctor3(typ string, value string, issuer string, valueType string) {
	t.Ctor2(typ, value, issuer)
	t._valueType = valueType
	t._issuer = issuer
}

// Ctor4 initializes a claim with the specified type, value, issuer, value type, and original issuer.
func (t *Claim) Ctor4(typ string, value string, issuer string, valueType string, originalIssuer string) {
	t.Ctor3(typ, value, issuer, valueType)
	t._originalIssuer = originalIssuer
}

// Ctor5 initializes a claim with the specified type, value, issuer, value type, original issuer, and subject.
func (t *Claim) Ctor5(typ string, value string, issuer string, valueType string, originalIssuer string, subject *ClaimsIdentity) {
	t.Ctor4(typ, value, issuer, valueType, originalIssuer)
	t._subject = subject
}

// Type of claim, based on string, type identification for security statements.
func (t *Claim) Type() string {
	return t._type
}

// Value returns the value of the claim.
func (t *Claim) Value() string {
	return t._value
}

// ValueType returns the value type of the claim.
func (t *Claim) ValueType() string {
	return t._valueType
}

// Issuer returns the issuer of the claim.
func (t *Claim) Issuer() string {
	return t._issuer
}

// OriginalIssuer returns the original issuer of the claim.
func (t *Claim) OriginalIssuer() string {
	return t._originalIssuer
}

// Subject returns the identity to which the claim belongs.
func (t *Claim) Subject() *ClaimsIdentity {
	return t._subject
}
