// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package cookie

import (
	"net/textproto"
	"strconv"
	"strings"
	"time"
)

import (
	"github.com/go-netcore/abs/http/lex"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/collection"
	"github.com/go-netcore/core/collection/generic"
)

// ICookieBuilder describes a cookie and its serialization options.
//
// Cookie names must be RFC 6265 tokens. ToString returns an empty string for
// invalid names, and Build preserves every option configured on the builder.
type ICookieBuilder interface {
	// Name returns the cookie name property.
	Name() core.Property[string]
	// Value returns the cookie value property.
	Value() core.Property[string]
	// Path returns the cookie Path attribute property.
	Path() core.Property[string]
	// Domain returns the cookie Domain attribute property.
	Domain() core.Property[string]
	// HttpOnly returns the HttpOnly attribute property.
	HttpOnly() core.Property[bool]
	// SameSiteMode returns the SameSite attribute property. The attribute is
	// emitted only after it is explicitly set.
	SameSiteMode() core.Property[SameSiteMode]
	// Secure is a compatibility view over SecurePolicy: true selects Always and
	// false selects NonePolicy.
	Secure() core.Property[bool]
	// SecurePolicy returns the Secure attribute policy property.
	SecurePolicy() core.Property[SecurePolicy]
	// Expiration returns the cookie expiration property.
	Expiration() core.Property[time.Time]
	// MaxAge returns the cookie Max-Age property.
	MaxAge() core.Property[int]
	// IsEssential reports whether the cookie is essential to the application.
	IsEssential() core.Property[bool]
	// Build returns a copy of the configured cookie options.
	Build() Options
	// ToString serializes the cookie using isHttps for the SameAsRequest policy.
	// It returns an empty string when the cookie name is invalid.
	ToString(isHttps bool) string
}

// IRequestCookies is interface for HTTP request cookies.
type IRequestCookies interface {
	// Store cookie data by key value pair.
	Store() map[string]string
	// Cookies represents prepared cookie array.
	Cookies() []Builder
	// Count the quantity of cookies.
	Count() int
	// Keys represents the key collection of cookies.
	Keys() collection.ICollection[generic.StringValue]
	// ContainsKey reports whether a cookie with the specified key exists.
	ContainsKey(key string) bool
	// TryGetValue attempts to get the cookie value for the specified key.
	TryGetValue(key string) (ok bool, val string)
}

// IResponseCookies is interface for HTTP response cookies.
type IResponseCookies interface {
	// Append cookie value for specified key. isHttps controls the
	// SameAsRequest secure policy.
	Append(key string, val string, isHttps bool)
	// AppendWithOptions appends the cookie value of the specified key using
	// the specified options. isHttps controls the SameAsRequest secure policy.
	AppendWithOptions(key string, val string, options Options, isHttps bool)
	// Delete the cookie value for the specified key. isHttps controls the
	// SameAsRequest secure policy.
	Delete(key string, isHttps bool)
}

// TimeFormat is the HTTP date layout used for the cookie Expires attribute.
const TimeFormat = "Mon, 02 Jan 2006 15:04:05 GMT"

// Builder is the default implementation of ICookieBuilder. It combines a cookie
// name and value with the attributes provided by the embedded Options.
type Builder struct {
	// Options holds the cookie attributes shared with the builder.
	Options
	_name  string
	_value string
}

func (t *Builder) Ctor() {}

func (t *Builder) Ctor_(name, val string) {
	t._name = name
	t._value = val
}

// Name returns a property that gets or sets the cookie name.
func (t *Builder) Name() core.Property[string] {
	return core.PropertyFactory(func() string { return t._name }, func(s string) { t._name = s })
}

// Value returns a property that gets or sets the cookie value.
func (t *Builder) Value() core.Property[string] {
	return core.PropertyFactory(func() string { return t._value }, func(s string) { t._value = s })
}

// ToString serializes the cookie as a Set-Cookie header value, using isHttps
// to resolve the SameAsRequest secure policy. It returns an empty string when
// the cookie name is invalid.
func (t *Builder) ToString(isHttps bool) string {
	if t == nil || !lex.IsToken(t._name) {
		return ""
	}
	secure := isHttps
	switch t._cookieSecurePolicy {
	case Always:
		secure = true
	case NonePolicy:
		secure = false
	case SameAsRequest:
		secure = isHttps
	}
	if t._sameSiteModeSet && t._sameSiteMode == None {
		secure = true
	}
	// RFC 6265 Sec 4.1.
	const extraCookieLength = 110
	var b strings.Builder
	b.Grow(len(t._name) + len(t._value) + len(t._domain) + len(t._path) + extraCookieLength)
	b.WriteString(t._name)
	b.WriteRune('=')

	b.WriteString(t.sanitize("Cookie.Value", valid, t._value))
	if len(t._path) > 0 {
		b.WriteString("; Path=")
		b.WriteString(t.sanitize("Cookie.Path", valid, t._path))
	}
	if len(t._domain) > 0 {
		s := t._domain
		ok := false
		if len(s) == 0 || len(s) > 255 {
			ok = false
		} else {

		}
		if s[0] == '.' {
			s = s[1:]
		}
		last := byte('.')
		part := 0
		for i := 0; i < len(s); i++ {
			c := s[i]
			switch {
			default:
				ok = false
				break
			case 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z':
				ok = true
				part++
			case '0' <= c && c <= '9':
				part++
			case c == '-':
				if last == '.' {
					ok = false
					break
				}
				part++
			case c == '.':
				if last == '.' || last == '-' {
					ok = false
					break
				}
				if part > 63 || part == 0 {
					ok = false
					break
				}
				part = 0
			}
			last = c
		}
		if last == '-' || part > 63 {
			ok = false
		}
		if ok {
			d := t._domain
			if d[0] == '.' {
				d = d[1:]
			}
			b.WriteString("; Domain=")
			b.WriteString(d)
		} else {
			//log.Printf("net/http: invalid Cookie.Domain %q; dropping domain attribute", c.Domain)
		}
	}
	var buf [len(TimeFormat)]byte
	if t._expiration.Year() >= 1601 {
		b.WriteString("; Expires=")
		b.Write(t._expiration.UTC().AppendFormat(buf[:0], TimeFormat))
	}
	if t._maxAge > 0 {
		b.WriteString("; Max-Age=")
		b.Write(strconv.AppendInt(buf[:0], int64(t._maxAge), 10))
	} else if t._maxAge < 0 {
		b.WriteString("; Max-Age=0")
	}
	if t._httpOnly {
		b.WriteString("; HttpOnly")
	}
	if secure {
		b.WriteString("; Secure")
	}
	if t._sameSiteModeSet {
		switch t._sameSiteMode {
		case None:
			b.WriteString("; SameSite=None")
		case Lax:
			b.WriteString("; SameSite=Lax")
		case Strict:
			b.WriteString("; SameSite=Strict")
		}
	}
	return b.String()
}

// Build returns a copy of the builder's cookie options, including a copy of the
// configured extensions.
func (t *Builder) Build() Options {
	o := Options{
		_path:               t._path,
		_domain:             t._domain,
		_httpOnly:           t._httpOnly,
		_sameSiteMode:       t._sameSiteMode,
		_sameSiteModeSet:    t._sameSiteModeSet,
		_cookieSecurePolicy: t._cookieSecurePolicy,
		_expiration:         t._expiration,
		_isEssential:        t._isEssential,
		_maxAge:             t._maxAge,
	}
	if len(t._extensions) > 0 {
		o._extensions = append(o._extensions, t._extensions...)
	}
	return o
}

// sanitize 参数1用于日志字段名，暂不使用
func (t *Builder) sanitize(_ string, valid func(byte) bool, val string) string {
	ok := true
	for i := 0; i < len(val); i++ {
		if valid(val[i]) {
			continue
		}
		// 可以在此处加上log
		ok = false
		break
	}
	if ok {
		return val
	}
	buf := make([]byte, 0, len(val))
	for i := 0; i < len(val); i++ {
		if valid(val[i]) {
			buf = append(buf, val[i])
		}
	}
	return string(buf)
}

// Options holds the configurable attributes of a cookie, such as path, domain,
// security policy, expiration, and SameSite behavior.
type Options struct {
	_path               string
	_domain             string
	_httpOnly           bool
	_sameSiteMode       SameSiteMode
	_sameSiteModeSet    bool
	_cookieSecurePolicy SecurePolicy
	_expiration         time.Time
	_isEssential        bool
	_maxAge             int
	_extensions         []string
}

// Ctor initializes Options with its default zero values.
func (t *Options) Ctor() {}

// Path returns a property that gets or sets the cookie Path attribute.
func (t *Options) Path() core.Property[string] {
	return core.PropertyFactory(func() string { return t._path }, func(s string) { t._path = s })
}

// Domain returns a property that gets or sets the cookie Domain attribute.
func (t *Options) Domain() core.Property[string] {
	return core.PropertyFactory(func() string { return t._domain }, func(s string) { t._domain = s })
}

// HttpOnly returns a property that gets or sets whether the HttpOnly attribute
// is emitted.
func (t *Options) HttpOnly() core.Property[bool] {
	return core.PropertyFactory(func() bool { return t._httpOnly }, func(s bool) { t._httpOnly = s })
}

// SameSiteMode returns a property that gets or sets the SameSite attribute.
// Setting the property marks SameSite as explicitly configured; an unset
// SameSiteMode emits no SameSite attribute.
func (t *Options) SameSiteMode() core.Property[SameSiteMode] {
	return core.PropertyFactory(func() SameSiteMode { return t._sameSiteMode }, func(s SameSiteMode) {
		t._sameSiteMode = s
		t._sameSiteModeSet = true
	})
}

// Secure returns the explicit Secure compatibility view. Setting true selects
// Always and setting false selects NonePolicy. Use SecurePolicy for SameAsRequest.
func (t *Options) Secure() core.Property[bool] {
	return core.PropertyFactory(func() bool { return t._cookieSecurePolicy == Always }, func(s bool) {
		if s {
			t._cookieSecurePolicy = Always
		} else {
			t._cookieSecurePolicy = NonePolicy
		}
	})
}

// SecurePolicy returns a property that gets or sets the policy used to emit the
// Secure attribute.
func (t *Options) SecurePolicy() core.Property[SecurePolicy] {
	return core.PropertyFactory(func() SecurePolicy { return t._cookieSecurePolicy }, func(s SecurePolicy) { t._cookieSecurePolicy = s })
}

// HasSameSiteMode reports whether SameSiteMode was explicitly configured.
func (t *Options) HasSameSiteMode() bool {
	return t._sameSiteModeSet
}

// Expiration returns a property that gets or sets the cookie expiration time.
// Expiration times before 1601 are omitted from serialized cookies.
func (t *Options) Expiration() core.Property[time.Time] {
	return core.PropertyFactory(func() time.Time { return t._expiration }, func(s time.Time) { t._expiration = s })
}

// IsEssential returns a property that gets or sets whether the cookie is
// essential to the application.
func (t *Options) IsEssential() core.Property[bool] {
	return core.PropertyFactory(func() bool { return t._isEssential }, func(s bool) { t._isEssential = s })
}

// MaxAge returns a property that gets or sets the cookie Max-Age value in
// seconds. Positive values are emitted directly, negative values serialize as
// Max-Age=0, and zero omits Max-Age.
func (t *Options) MaxAge() core.Property[int] {
	return core.PropertyFactory(func() int { return t._maxAge }, func(s int) { t._maxAge = s })
}

// Extensions returns a copy of the extension attributes configured for the
// cookie.
func (t *Options) Extensions() []string {
	if t._extensions == nil {
		return make([]string, 0)
	}
	return append([]string(nil), t._extensions...)
}

// Parse raw strings of cookie.
func Parse(raws []string) (store map[string]string, cookies []Builder) {
	s := make(map[string]string)
	c := make([]Builder, 0)
	for _, line := range raws {
		line = textproto.TrimString(line)
		var part string
		for len(line) > 0 { // continue since we have rest
			part, line, _ = strings.Cut(line, ";")
			part = textproto.TrimString(part)
			if part == "" {
				continue
			}
			name, val, _ := strings.Cut(part, "=")
			name = textproto.TrimString(name)
			if !lex.IsToken(name) {
				continue
			}
			if len(val) > 1 && val[0] == '"' && val[len(val)-1] == '"' {
				val = val[1 : len(val)-1]
			}
			if !validValue(val) {
				continue
			}
			builder := Builder{}
			builder.Ctor_(name, val)
			c = append(c, builder)
			s[name] = val
		}
	}
	return s, c
}

func valid(b byte) bool {
	return b == 0x21 ||
		(0x23 <= b && b <= 0x2b) ||
		(0x2d <= b && b <= 0x3a) ||
		(0x3c <= b && b <= 0x5b) ||
		(0x5d <= b && b <= 0x7e)
}

func validValue(value string) bool {
	for i := 0; i < len(value); i++ {
		if !valid(value[i]) {
			return false
		}
	}
	return true
}
