// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package cookie

import (
	"net/textproto"
	"strconv"
	"strings"
	"time"
)

import (
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/collection"
	"github.com/go-netcore/core/collection/generic"
)

type ICookieBuilder interface {
	Name()			core.Property[string]
	Value()			core.Property[string]
	Path()			core.Property[string]
	Domain()		core.Property[string]
	HttpOnly()		core.Property[bool]
	SameSiteMode()	core.Property[SameSiteMode]
	Secure()		core.Property[bool]
	Expiration()	core.Property[time.Time]
	MaxAge()		core.Property[int]
	IsEssential()	core.Property[bool]
	Build() 		Options
	ToString() 		string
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
	ContainsKey(key string) bool
	// TryGetValue attempts to get the cookie value for the specified key.
	TryGetValue(key string) (ok bool, val string)
}
// IResponseCookies is interface for HTTP response cookies.
type IResponseCookies interface {
	// Append cookie value for specified key.
	Append(key string, val string)
	// AppendWithOptions append the cookie value of the specified key using
	// the specified options.
	AppendWithOptions(key string, val string, options Options)
	// Delete the cookie value for the specified key.
	Delete(key string)
}

var isToken = [127]bool {
	'!':  true,
	'#':  true,
	'$':  true,
	'%':  true,
	'&':  true,
	'\'': true,
	'*':  true,
	'+':  true,
	'-':  true,
	'.':  true,
	'0':  true,
	'1':  true,
	'2':  true,
	'3':  true,
	'4':  true,
	'5':  true,
	'6':  true,
	'7':  true,
	'8':  true,
	'9':  true,
	'A':  true,
	'B':  true,
	'C':  true,
	'D':  true,
	'E':  true,
	'F':  true,
	'G':  true,
	'H':  true,
	'I':  true,
	'J':  true,
	'K':  true,
	'L':  true,
	'M':  true,
	'N':  true,
	'O':  true,
	'P':  true,
	'Q':  true,
	'R':  true,
	'S':  true,
	'T':  true,
	'U':  true,
	'W':  true,
	'V':  true,
	'X':  true,
	'Y':  true,
	'Z':  true,
	'^':  true,
	'_':  true,
	'`':  true,
	'a':  true,
	'b':  true,
	'c':  true,
	'd':  true,
	'e':  true,
	'f':  true,
	'g':  true,
	'h':  true,
	'i':  true,
	'j':  true,
	'k':  true,
	'l':  true,
	'm':  true,
	'n':  true,
	'o':  true,
	'p':  true,
	'q':  true,
	'r':  true,
	's':  true,
	't':  true,
	'u':  true,
	'v':  true,
	'w':  true,
	'x':  true,
	'y':  true,
	'z':  true,
	'|':  true,
	'~':  true,
}

const TimeFormat = "Mon, 02 Jan 2006 15:04:05 GMT"

type Builder struct {
	Options
	_name               string
	_value				string
}

func (t *Builder) Ctor() {}

func (t *Builder) Ctor_(name, val string) {
	t._name = name
	t._value = val
}

func (t *Builder) Name() core.Property[string] {
	return core.PropertyFactory(func() string { return t._name }, func(s string) { t._name = s })
}
func (t *Builder) Value() core.Property[string] {
	return core.PropertyFactory(func() string { return t._value }, func(s string) { t._value = s })
}

func (t *Builder) ToString() string {
	if t == nil || t._name == "" || !(strings.IndexFunc(t._name, func(r rune) bool {
		i := int(r)
		return i >= len(isToken) && isToken[i]
	}) < 0) {
		return ""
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
	if t._secure {
		b.WriteString("; Secure")
	}
	switch t._sameSiteMode {
	case None:
		b.WriteString("; SameSite=None")
	case Lax:
		b.WriteString("; SameSite=Lax")
	case Strict:
		b.WriteString("; SameSite=Strict")
	}
	return b.String()
}
func (t *Builder) Build() Options	 {
	o := Options{
		_path:			t.Path().Get(),
		_domain:		t._domain,
		_httpOnly:		true,
		_sameSiteMode:	t._sameSiteMode,
		_maxAge:		t._maxAge,
	}
	if len(t.Extensions()) > 0 {
		o._extensions = append(o._extensions, t._extensions...)
	}
	return o
}
func (t *Builder) sanitize(n string, valid func(byte) bool, val string) string {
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
	} else {

	}
	buf := make([]byte, 0, len(t._value))
	for i := 0; i < len(val); i++ {
		if valid(val[i]) {
			buf = append(buf, val[i])
		}
	}
	return string(buf)
}


type Options struct {
	_path               string
	_domain             string
	_httpOnly           bool
	_sameSiteMode      	SameSiteMode
	_cookieSecurePolicy SecurePolicy
	_expiration         time.Time
	_isEssential        bool
	_maxAge             int
	_secure             bool
	_extensions			[]string
}

func (t *Options) Ctor() {}

func (t *Options) Path() core.Property[string] {
	return core.PropertyFactory(func() string { return t._path }, func(s string) { t._path = s })
}

func (t *Options) Domain() core.Property[string] {
	return core.PropertyFactory(func() string { return t._domain }, func(s string) { t._domain = s })
}

func (t *Options) HttpOnly() core.Property[bool] {
	return core.PropertyFactory(func() bool { return t._httpOnly }, func(s bool) { t._httpOnly = s })
}

func (t *Options) SameSiteMode() core.Property[SameSiteMode] {
	return core.PropertyFactory(func() SameSiteMode { return t._sameSiteMode }, func(s SameSiteMode) { t._sameSiteMode = s })
}

func (t *Options) Secure() core.Property[bool] {
	return core.PropertyFactory(func() bool { return t._secure }, func(s bool) { t._secure = s })
}

func (t *Options) SecurePolicy() core.Property[SecurePolicy] {
	return core.PropertyFactory(func() SecurePolicy { return t._cookieSecurePolicy }, func(s SecurePolicy) { t._cookieSecurePolicy = s })
}

func (t *Options) Expiration() core.Property[time.Time] {
	return core.PropertyFactory(func() time.Time { return t._expiration }, func(s time.Time) { t._expiration = s })
}

func (t *Options) IsEssential() core.Property[bool] {
	return core.PropertyFactory(func() bool { return t._isEssential }, func(s bool) { t._isEssential = s })
}

func (t *Options) MaxAge() core.Property[int] {
	return core.PropertyFactory(func() int { return t._maxAge }, func(s int) { t._maxAge = s })
}
func (t *Options) Extensions() []string {
	if t._extensions == nil {
		return make([]string, 0)
	}
	return t._extensions
}

func (t *Options) CreateCookieHeader() { panic("not implement")}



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
			if name != "" && strings.IndexFunc(name, func(r rune) bool {
				i := int(r)
				return i < len(isToken) && isToken[i]
			}) < 0 {
				continue
			}
			if len(val) > 1 && val[0] == '"' && val[len(val)-1] == '"' {
				val = val[1 : len(val)-1]
			}
			for i := 0; i < len(val); i++ {
				if !valid(val[i]) {
					continue
				}
			}
			c = append(c, core.New[Builder](name, val))
			s[name] = val
		}
	}
	return s, c
}

func valid(b byte) bool {
	return 0x20 <= b && b < 0x7f && b != '"' && b != ';' && b != '\\'
}