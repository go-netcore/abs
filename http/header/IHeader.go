// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package header

import (
	"bufio"
	"bytes"
	"io"
	"net/textproto"
	"strconv"
	"strings"
	"sync"
)
import (
	"github.com/go-netcore/abs/http/lex"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/collection/generic"
)

type IHeader interface {
	// Store HTTP header list.
	Store() core.Property[map[string][]string]
	// Add the header value of the specified key. If the key already exists,
	// append the value to the value array of the specified key.
	Add(key string, value string)
	// Set the header value of the specified key. If the key already exists,
	// overwrite the value array of the specified key.
	Set(key string, value string)
	// Get the value with index 0 from the header value array of the
	// specified key.
	Get(key string) string
	// Values get the header value array of the specified key.
	Values(key string) []string
	// Del the header value of the specified key.
	Del(key string)
	// ContainsKey determine whether the specified key exists.
	ContainsKey(key string) bool
	// ContainsValue determine whether the array containing the
	// specified key contains the specified value.
	ContainsValue(key string, value string) bool
	// ParseWebSocketExtensions resolve the 'Extensions' item in the
	// header.
	ParseWebSocketExtensions() []map[string]string
	// ToString output 'wire' format string.
	ToString(exclude map[string]bool) (string, error)
	Accept() core.Property[[]string]
	AcceptCharset() core.Property[[]string]
	AcceptEncoding() core.Property[[]string]
	AcceptLanguage() core.Property[[]string]
	AcceptRanges() core.Property[[]string]
	AccessControlAllowCredentials() core.Property[[]string]
	AccessControlAllowHeaders() core.Property[[]string]
	AccessControlAllowMethods() core.Property[[]string]
	AccessControlAllowOrigin() core.Property[[]string]
	AccessControlExposeHeaders() core.Property[[]string]
	AccessControlMaxAge() core.Property[[]string]
	AccessControlRequestHeaders() core.Property[[]string]
	AccessControlRequestMethod() core.Property[[]string]
	Age() core.Property[[]string]
	Allow() core.Property[[]string]
	AltSvc() core.Property[[]string]
	Authorization() core.Property[[]string]
	Baggage() core.Property[[]string]
	CacheControl() core.Property[[]string]
	Connection() core.Property[[]string]
	ContentDisposition() core.Property[[]string]
	ContentEncoding() core.Property[[]string]
	ContentLanguage() core.Property[[]string]
	ContentLength() int64
	ContentLocation() core.Property[[]string]
	ContentMD5() core.Property[[]string]
	ContentRange() core.Property[[]string]
	ContentSecurityPolicy() core.Property[[]string]
	ContentSecurityPolicyReportOnly() core.Property[[]string]
	ContentType() core.Property[[]string]
	CorrelationContext() core.Property[[]string]
	Cookie() core.Property[[]string]
	Date() core.Property[[]string]
	ETag() core.Property[[]string]
	Expires() core.Property[[]string]
	Expect() core.Property[[]string]
	From() core.Property[[]string]
	GrpcAcceptEncoding() core.Property[[]string]
	GrpcEncoding() core.Property[[]string]
	GrpcMessage() core.Property[[]string]
	GrpcStatus() core.Property[[]string]
	GrpcTimeout() core.Property[[]string]
	Host() core.Property[[]string]
	KeepAlive() core.Property[[]string]
	IfMatch() core.Property[[]string]
	IfModifiedSince() core.Property[[]string]
	IfNoneMatch() core.Property[[]string]
	IfRange() core.Property[[]string]
	IfUnmodifiedSince() core.Property[[]string]
	LastModified() core.Property[[]string]
	Link() core.Property[[]string]
	Location() core.Property[[]string]
	MaxForwards() core.Property[[]string]
	Origin() core.Property[[]string]
	Pragma() core.Property[[]string]
	ProxyAuthenticate() core.Property[[]string]
	ProxyAuthorization() core.Property[[]string]
	ProxyConnection() core.Property[[]string]
	Range() core.Property[[]string]
	Referer() core.Property[[]string]
	RetryAfter() core.Property[[]string]
	RequestId() core.Property[[]string]
	SecWebSocketAccept() core.Property[[]string]
	SecWebSocketKey() core.Property[[]string]
	SecWebSocketProtocol() core.Property[[]string]
	SecWebSocketVersion() core.Property[[]string]
	SecWebSocketExtensions() core.Property[[]string]
	Server() core.Property[[]string]
	SetCookie() core.Property[[]string]
	StrictTransportSecurity() core.Property[[]string]
	TE() core.Property[[]string]
	Trailer() core.Property[IHeader]
	TransferEncoding() core.Property[[]string]
	Translate() core.Property[[]string]
	TraceParent() core.Property[[]string]
	TraceState() core.Property[[]string]
	Upgrade() core.Property[[]string]
	UpgradeInsecureRequests() core.Property[[]string]
	UserAgent() core.Property[[]string]
	Vary() core.Property[[]string]
	Via() core.Property[[]string]
	Warning() core.Property[[]string]
	WebSocketSubProtocols() core.Property[[]string]
	WWWAuthenticate() core.Property[[]string]
	XContentTypeOptions() core.Property[[]string]
	XFrameOptions() core.Property[[]string]
	XPoweredBy() core.Property[[]string]
	XRequestedWith() core.Property[[]string]
	XUACompatible() core.Property[[]string]
	XXSSProtection() core.Property[[]string]
}

// DefaultHeader is the default, concurrency-safe implementation of HTTP
// headers. It must be used through a pointer. The zero value is ready for use.
type DefaultHeader struct {
	_locker sync.RWMutex
	_store  map[string][]string
}

// NewDefaultHeader creates an initialized HTTP header collection.
func NewDefaultHeader() *DefaultHeader {
	return &DefaultHeader{_store: make(map[string][]string)}
}

// NewDefaultHeaderFromStore creates a header collection by taking ownership of
// the supplied store. The caller must not mutate or retain the map after the
// call. This is intended for parsers that already built a private dictionary.
func NewDefaultHeaderFromStore(store map[string][]string) *DefaultHeader {
	if store == nil {
		store = make(map[string][]string)
	}
	return &DefaultHeader{_store: store}
}

func (t *DefaultHeader) Ctor() {
	t._locker.Lock()
	t._store = make(map[string][]string)
	t._locker.Unlock()
}

var _ IHeader = (*DefaultHeader)(nil)

func cloneHeaderValues(values []string) []string {
	if values == nil {
		return nil
	}
	return append([]string(nil), values...)
}

func cloneHeaderStore(store map[string][]string) map[string][]string {
	result := make(map[string][]string, len(store))
	for key, values := range store {
		result[key] = cloneHeaderValues(values)
	}
	return result
}

// Store gets a detached snapshot of the header dictionary or replaces the
// complete dictionary. Mutating the returned map does not affect the header.
func (t *DefaultHeader) Store() core.Property[map[string][]string] {
	return core.PropertyFactory(func() map[string][]string {
		t._locker.RLock()
		defer t._locker.RUnlock()
		return cloneHeaderStore(t._store)
	}, func(m map[string][]string) {
		replacement := cloneHeaderStore(m)
		t._locker.Lock()
		t._store = replacement
		t._locker.Unlock()
	})
}

// Add appends the value to the header with the specified key.
func (t *DefaultHeader) Add(key string, value string) {
	t._locker.Lock()
	if t._store == nil {
		t._store = make(map[string][]string)
	}
	t._store[key] = append(t._store[key], value)
	t._locker.Unlock()
}

// Set overwrites the header with the specified key.
func (t *DefaultHeader) Set(key string, value string) {
	t.SetValues(key, []string{value})
}

// SetValues overwrites the header values with the specified key.
func (t *DefaultHeader) SetValues(key string, values []string) {
	t._locker.Lock()
	if t._store == nil {
		t._store = make(map[string][]string)
	}
	t._store[key] = cloneHeaderValues(values)
	t._locker.Unlock()
}

// Get returns the first value of the header with the specified key.
func (t *DefaultHeader) Get(key string) string {
	t._locker.RLock()
	defer t._locker.RUnlock()
	if values := t._store[key]; len(values) > 0 {
		return values[0]
	}
	return ""
}

// Values returns a detached copy of the header values with the specified key.
func (t *DefaultHeader) Values(key string) []string {
	t._locker.RLock()
	defer t._locker.RUnlock()
	return cloneHeaderValues(t._store[key])
}

// Del removes the header with the specified key.
func (t *DefaultHeader) Del(key string) {
	t._locker.Lock()
	delete(t._store, key)
	t._locker.Unlock()
}

func (t *DefaultHeader) ContainsKey(key string) bool {
	t._locker.RLock()
	_, ok := t._store[key]
	t._locker.RUnlock()
	return ok
}

func (t *DefaultHeader) ContainsValue(name string, value string) bool {
headers:
	for _, s := range t.Values(name) {
		for {
			source := generic.StringValue(s)
			var target generic.StringValue
			target, source = source.SkipSpace().NextToken()
			if target == "" {
				continue headers
			}
			if target.EqualASCIIDisregardCase(generic.StringValue(value)) {
				return true
			}
			source = source.SkipSpace()
			if source != "" && source[0] != ',' {
				continue headers
			}
			if source == "" {
				continue headers
			}
			source = source[1:]
		}
	}
	return false
}

func (t *DefaultHeader) ParseWebSocketExtensions() []map[string]string {
	// From RFC 6455:
	r := make([]map[string]string, 0)
headers:
	for _, s := range t.SecWebSocketExtensions().Get() {
		source := generic.StringValue(s)
		for {
			var target generic.StringValue
			target, source = source.SkipSpace().NextToken()
			if target == "" {
				continue headers
			}
			ext := map[string]string{"": string(target)}
			for {
				source = source.SkipSpace()
				if !strings.HasPrefix(string(source), ";") {
					break
				}
				var k generic.StringValue
				k, source = source[1:].SkipSpace().NextToken()
				if k == "" {
					continue headers
				}
				source = source.SkipSpace()
				var v generic.StringValue
				if strings.HasPrefix(string(source), "=") {
					v, source = source[1:].NextTokenOrQuoted()
					source = source.SkipSpace()
				}
				if source != "" && source[0] != ',' && source[0] != ';' {
					continue headers
				}
				ext[string(k)] = string(v)
			}
			if source != "" && source[0] != ',' {
				continue headers
			}
			r = append(r, ext)
			if source == "" {
				continue headers
			}
			s = s[1:]
		}
	}
	return r
}

var newline = strings.NewReplacer("\n", " ", "\r", " ")

// ToString output wire format string.
func (t *DefaultHeader) ToString(exclude map[string]bool) (string, error) {
	sb := strings.Builder{}
	var err error
	for k, vs := range t.Store().Get() {
		if ex, ok := exclude[k]; ok && ex {
			continue
		}
		// Skip invalid header keys.
		if !lex.IsToken(k) {
			continue
		}
		for _, v := range vs {
			v = newline.Replace(v)
			v = textproto.TrimString(v)
			for _, s := range []string{k, ": ", v, "\r\n"} {
				_, err = sb.WriteString(s)
			}
		}
	}
	return sb.String(), err
}

// WriteTo writes the header fields in wire format without creating a detached
// store snapshot or an intermediate string. The caller remains responsible for
// the terminating CRLF and for serializing the status line.
func (t *DefaultHeader) WriteTo(w io.Writer, exclude map[string]bool) error {
	if w == nil {
		return io.ErrClosedPipe
	}
	t._locker.RLock()
	defer t._locker.RUnlock()
	for k, vs := range t._store {
		if ex, ok := exclude[k]; ok && ex {
			continue
		}
		if !lex.IsToken(k) {
			continue
		}
		for _, v := range vs {
			v = newline.Replace(v)
			v = textproto.TrimString(v)
			for _, part := range []string{k, ": ", v, "\r\n"} {
				if _, err := io.WriteString(w, part); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (t *DefaultHeader) stringProperty(key string) core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(key)
	}, func(values []string) {
		t.SetValues(key, values)
	})
}

func (t *DefaultHeader) valuesProperty(key string) core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.Values(key)
	}, func(values []string) {
		t.SetValues(key, values)
	})
}

// ContentLength validates repeated Content-Length fields and returns the value.
func (t *DefaultHeader) ContentLength() int64 {
	t._locker.Lock()
	defer t._locker.Unlock()
	values := t._store[ContentLength]
	if len(values) > 1 {
		// RFC 7230 3.3.2: repeated Content-Length values must be identical.
		first := textproto.TrimString(values[0])
		for _, value := range values[1:] {
			if first != textproto.TrimString(value) {
				return 0
			}
		}
		values = []string{first}
		t._store[ContentLength] = values
	}
	if len(values) == 0 {
		return 0
	}
	length, err := strconv.ParseInt(values[0], 10, 63)
	if err != nil {
		return 0
	}
	return length
}

func (t *DefaultHeader) Accept() core.Property[[]string] { return t.stringProperty(Accept) }
func (t *DefaultHeader) AcceptCharset() core.Property[[]string] {
	return t.stringProperty(AcceptCharset)
}
func (t *DefaultHeader) AcceptEncoding() core.Property[[]string] {
	return t.stringProperty(AcceptEncoding)
}
func (t *DefaultHeader) AcceptLanguage() core.Property[[]string] {
	return t.stringProperty(AcceptLanguage)
}
func (t *DefaultHeader) AcceptRanges() core.Property[[]string] {
	return t.stringProperty(AcceptRanges)
}
func (t *DefaultHeader) AccessControlAllowCredentials() core.Property[[]string] {
	return t.stringProperty(AccessControlAllowCredentials)
}
func (t *DefaultHeader) AccessControlAllowHeaders() core.Property[[]string] {
	return t.stringProperty(AccessControlAllowHeaders)
}
func (t *DefaultHeader) AccessControlAllowMethods() core.Property[[]string] {
	return t.stringProperty(AccessControlAllowMethods)
}
func (t *DefaultHeader) AccessControlAllowOrigin() core.Property[[]string] {
	return t.stringProperty(AccessControlAllowOrigin)
}
func (t *DefaultHeader) AccessControlExposeHeaders() core.Property[[]string] {
	return t.stringProperty(AccessControlExposeHeaders)
}
func (t *DefaultHeader) AccessControlMaxAge() core.Property[[]string] {
	return t.stringProperty(AccessControlMaxAge)
}
func (t *DefaultHeader) AccessControlRequestHeaders() core.Property[[]string] {
	return t.stringProperty(AccessControlRequestHeaders)
}
func (t *DefaultHeader) AccessControlRequestMethod() core.Property[[]string] {
	return t.stringProperty(AccessControlRequestMethod)
}
func (t *DefaultHeader) Age() core.Property[[]string]    { return t.stringProperty(Age) }
func (t *DefaultHeader) Allow() core.Property[[]string]  { return t.stringProperty(Allow) }
func (t *DefaultHeader) AltSvc() core.Property[[]string] { return t.stringProperty(AltSvc) }
func (t *DefaultHeader) Authorization() core.Property[[]string] {
	return t.stringProperty(Authorization)
}
func (t *DefaultHeader) Baggage() core.Property[[]string] { return t.stringProperty(Baggage) }
func (t *DefaultHeader) CacheControl() core.Property[[]string] {
	return t.stringProperty(CacheControl)
}
func (t *DefaultHeader) Connection() core.Property[[]string] { return t.stringProperty(Connection) }
func (t *DefaultHeader) ContentDisposition() core.Property[[]string] {
	return t.stringProperty(ContentDisposition)
}
func (t *DefaultHeader) ContentEncoding() core.Property[[]string] {
	return t.stringProperty(ContentEncoding)
}
func (t *DefaultHeader) ContentLanguage() core.Property[[]string] {
	return t.stringProperty(ContentLanguage)
}
func (t *DefaultHeader) ContentLocation() core.Property[[]string] {
	return t.stringProperty(ContentLocation)
}
func (t *DefaultHeader) ContentMD5() core.Property[[]string] { return t.stringProperty(ContentMD5) }
func (t *DefaultHeader) ContentRange() core.Property[[]string] {
	return t.stringProperty(ContentRange)
}
func (t *DefaultHeader) ContentSecurityPolicy() core.Property[[]string] {
	return t.stringProperty(ContentSecurityPolicy)
}
func (t *DefaultHeader) ContentSecurityPolicyReportOnly() core.Property[[]string] {
	return t.stringProperty(ContentSecurityPolicyReportOnly)
}
func (t *DefaultHeader) ContentType() core.Property[[]string] { return t.stringProperty(ContentType) }
func (t *DefaultHeader) CorrelationContext() core.Property[[]string] {
	return t.stringProperty(CorrelationContext)
}
func (t *DefaultHeader) Cookie() core.Property[[]string]  { return t.stringProperty(Cookie) }
func (t *DefaultHeader) Date() core.Property[[]string]    { return t.stringProperty(Date) }
func (t *DefaultHeader) ETag() core.Property[[]string]    { return t.stringProperty(ETag) }
func (t *DefaultHeader) Expires() core.Property[[]string] { return t.stringProperty(Expires) }
func (t *DefaultHeader) Expect() core.Property[[]string]  { return t.stringProperty(Expect) }
func (t *DefaultHeader) From() core.Property[[]string]    { return t.stringProperty(From) }
func (t *DefaultHeader) GrpcAcceptEncoding() core.Property[[]string] {
	return t.stringProperty(GrpcAcceptEncoding)
}
func (t *DefaultHeader) GrpcEncoding() core.Property[[]string] {
	return t.stringProperty(GrpcEncoding)
}
func (t *DefaultHeader) GrpcMessage() core.Property[[]string] {
	return t.stringProperty(GrpcMessage)
}
func (t *DefaultHeader) GrpcStatus() core.Property[[]string] {
	return t.stringProperty(GrpcStatus)
}
func (t *DefaultHeader) GrpcTimeout() core.Property[[]string] {
	return t.stringProperty(GrpcTimeout)
}
func (t *DefaultHeader) Host() core.Property[[]string]      { return t.stringProperty(Host) }
func (t *DefaultHeader) KeepAlive() core.Property[[]string] { return t.stringProperty(KeepAlive) }
func (t *DefaultHeader) IfMatch() core.Property[[]string]   { return t.stringProperty(IfMatch) }
func (t *DefaultHeader) IfModifiedSince() core.Property[[]string] {
	return t.stringProperty(IfModifiedSince)
}
func (t *DefaultHeader) IfNoneMatch() core.Property[[]string] {
	return t.stringProperty(IfNoneMatch)
}
func (t *DefaultHeader) IfRange() core.Property[[]string] { return t.stringProperty(IfRange) }
func (t *DefaultHeader) IfUnmodifiedSince() core.Property[[]string] {
	return t.stringProperty(IfUnmodifiedSince)
}
func (t *DefaultHeader) LastModified() core.Property[[]string] {
	return t.stringProperty(LastModified)
}
func (t *DefaultHeader) Link() core.Property[[]string]     { return t.stringProperty(Link) }
func (t *DefaultHeader) Location() core.Property[[]string] { return t.stringProperty(Location) }
func (t *DefaultHeader) MaxForwards() core.Property[[]string] {
	return t.stringProperty(MaxForwards)
}
func (t *DefaultHeader) Origin() core.Property[[]string] { return t.stringProperty(Origin) }
func (t *DefaultHeader) Pragma() core.Property[[]string] { return t.stringProperty(Pragma) }
func (t *DefaultHeader) ProxyAuthenticate() core.Property[[]string] {
	return t.stringProperty(ProxyAuthenticate)
}
func (t *DefaultHeader) ProxyAuthorization() core.Property[[]string] {
	return t.stringProperty(ProxyAuthorization)
}
func (t *DefaultHeader) ProxyConnection() core.Property[[]string] {
	return t.stringProperty(ProxyConnection)
}
func (t *DefaultHeader) Range() core.Property[[]string]   { return t.stringProperty(Range) }
func (t *DefaultHeader) Referer() core.Property[[]string] { return t.stringProperty(Referer) }
func (t *DefaultHeader) RetryAfter() core.Property[[]string] {
	return t.stringProperty(RetryAfter)
}
func (t *DefaultHeader) RequestId() core.Property[[]string] { return t.stringProperty(RequestId) }
func (t *DefaultHeader) SecWebSocketAccept() core.Property[[]string] {
	return t.stringProperty(SecWebSocketAccept)
}
func (t *DefaultHeader) SecWebSocketKey() core.Property[[]string] {
	return t.stringProperty(SecWebSocketKey)
}
func (t *DefaultHeader) SecWebSocketProtocol() core.Property[[]string] {
	return t.stringProperty(SecWebSocketProtocol)
}
func (t *DefaultHeader) SecWebSocketVersion() core.Property[[]string] {
	return t.stringProperty(SecWebSocketVersion)
}
func (t *DefaultHeader) SecWebSocketExtensions() core.Property[[]string] {
	return t.stringProperty(SecWebSocketExtensions)
}
func (t *DefaultHeader) Server() core.Property[[]string]    { return t.stringProperty(Server) }
func (t *DefaultHeader) SetCookie() core.Property[[]string] { return t.stringProperty(SetCookie) }
func (t *DefaultHeader) StrictTransportSecurity() core.Property[[]string] {
	return t.stringProperty(StrictTransportSecurity)
}
func (t *DefaultHeader) TE() core.Property[[]string] { return t.valuesProperty(TE) }
func (t *DefaultHeader) TransferEncoding() core.Property[[]string] {
	return t.stringProperty(TransferEncoding)
}
func (t *DefaultHeader) Translate() core.Property[[]string] { return t.stringProperty(Translate) }
func (t *DefaultHeader) TraceParent() core.Property[[]string] {
	return t.stringProperty(TraceParent)
}
func (t *DefaultHeader) TraceState() core.Property[[]string] { return t.stringProperty(TraceState) }
func (t *DefaultHeader) Upgrade() core.Property[[]string]    { return t.stringProperty(Upgrade) }
func (t *DefaultHeader) UpgradeInsecureRequests() core.Property[[]string] {
	return t.stringProperty(UpgradeInsecureRequests)
}
func (t *DefaultHeader) UserAgent() core.Property[[]string] { return t.stringProperty(UserAgent) }
func (t *DefaultHeader) Vary() core.Property[[]string]      { return t.stringProperty(Vary) }
func (t *DefaultHeader) Via() core.Property[[]string]       { return t.stringProperty(Via) }
func (t *DefaultHeader) Warning() core.Property[[]string]   { return t.stringProperty(Warning) }
func (t *DefaultHeader) WebSocketSubProtocols() core.Property[[]string] {
	return t.stringProperty(WebSocketSubProtocols)
}
func (t *DefaultHeader) WWWAuthenticate() core.Property[[]string] {
	return t.stringProperty(WWWAuthenticate)
}
func (t *DefaultHeader) XContentTypeOptions() core.Property[[]string] {
	return t.stringProperty(XContentTypeOptions)
}
func (t *DefaultHeader) XFrameOptions() core.Property[[]string] {
	return t.stringProperty(XFrameOptions)
}
func (t *DefaultHeader) XPoweredBy() core.Property[[]string] {
	return t.stringProperty(XPoweredBy)
}
func (t *DefaultHeader) XRequestedWith() core.Property[[]string] {
	return t.stringProperty(XRequestedWith)
}
func (t *DefaultHeader) XUACompatible() core.Property[[]string] {
	return t.stringProperty(XUACompatible)
}
func (t *DefaultHeader) XXSSProtection() core.Property[[]string] {
	return t.stringProperty(XXSSProtection)
}

var crlf = "\r\n"

func (t *DefaultHeader) Trailer() core.Property[IHeader] {
	return core.PropertyFactory(func() IHeader {
		result := NewDefaultHeader()
		trailers := t.Values(Trailer)
		if len(trailers) == 0 {
			return result
		}
		parsed, err := textproto.NewReader(bufio.NewReader(bytes.NewBuffer([]byte(strings.Join(trailers, crlf) + crlf)))).ReadMIMEHeader()
		if err != nil && err != io.EOF {
			return result
		}
		result.Store().Set(parsed)
		return result
	}, func(value IHeader) {
		if value == nil {
			t.Del(Trailer)
			return
		}
		store := value.Store().Get()
		trailers := make([]string, 0, len(store))
		for key, values := range store {
			trailers = append(trailers, key+":"+strings.Join(values, ";"))
		}
		t.SetValues(Trailer, trailers)
	})
}

func (t *DefaultHeader) parse(key string) []string {
	values := t.Values(key)
	if len(values) > 1 {
		return values
	}
	var headers []string
	for _, v := range values {
		split := strings.Split(v, ",")
		for _, value := range split {
			if strings.Contains(value, ";") {
				value = strings.Split(value, ";")[0]
			}
			headers = append(headers, value)
		}
	}
	return headers
}
