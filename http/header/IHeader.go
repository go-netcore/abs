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

// DefaultHeader is the default implementation of HTTP header based
// on built-in type 'map'.
type DefaultHeader map[string][]string

func (t DefaultHeader) Ctor() {}

// Store get or set  header dictionary.
func (t DefaultHeader) Store() core.Property[map[string][]string] {
	return core.PropertyFactory(func() map[string][]string {
		return t
	}, func(m map[string][]string) {
		for k, v := range m {
			t[k] = v
		}
	})
}
// Add the header value by the specified key. If the key
// already exists, append the value to the value array of
// the specified key.
func (t DefaultHeader) Add(key string, value string) {
	if _, ok := t[key]; ok {
		t[key] = append(t[key], value)
	} else {
		t[key] = []string{ value }
	}
}
// Set the header value by the specified key. If the key
// already exists, overwrite it.
func (t DefaultHeader) Set(key string, value string) {
	t[key] = []string{ value }
}
// Get the value with index 0 from the header value array
// by the specified key.
func (t DefaultHeader) Get(key string) string {
	if r, ok := t[key]; ok && len(r) > 0 {
		return r[0]
	}
	return ""
}
// Values represents header value array of the specified key.
func (t DefaultHeader) Values(key string) []string {
	return t[key]
}
// Del header value array by the specified key.
func (t DefaultHeader) Del(key string) {
	delete(t, key)
}

func (t DefaultHeader) ContainsKey(key string) bool {
	_, ok := t[key]
	return ok
}

func (t DefaultHeader) ContainsValue(name string, value string) bool {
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
func (t DefaultHeader) ParseWebSocketExtensions() []map[string]string {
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
					v, source = source[1:] .NextTokenOrQuoted()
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
func (t DefaultHeader) ToString(exclude map[string]bool) (string, error) {
	sb := strings.Builder{}
	var err error
	for k, vs := range t {
		if ex, ok := exclude[k]; ok && ex {
			continue
		}
		//跳过不合法的header key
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



func (t DefaultHeader) Accept() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(Accept)
	}, func(v []string) {
		t[Accept] = v
	})
}
func (t DefaultHeader) AcceptCharset() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(AcceptCharset)
	}, func(v []string) {
		t[AcceptCharset] = v
	})
}
func (t DefaultHeader) AcceptEncoding() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(AcceptEncoding)
	}, func(v []string) {
		t[AcceptEncoding] = v
	})
}
func (t DefaultHeader) AcceptLanguage() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(AcceptLanguage)
	}, func(v []string) {
		t[AcceptLanguage] = v
	})
}
func (t DefaultHeader) AcceptRanges() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(AcceptRanges)
	}, func(v []string) {
		t[AcceptRanges] = v
	})
}
func (t DefaultHeader) AccessControlAllowCredentials() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(AccessControlAllowCredentials)
	}, func(v []string) {
		t[AccessControlAllowCredentials] = v
	})
}
func (t DefaultHeader) AccessControlAllowHeaders() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(AccessControlAllowHeaders)
	}, func(v []string) {
		t[AccessControlAllowHeaders] = v
	})
}
func (t DefaultHeader) AccessControlAllowMethods() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(AccessControlAllowMethods)
	}, func(v []string) {
		t[AccessControlAllowMethods] = v
	})
}
func (t DefaultHeader) AccessControlAllowOrigin() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(AccessControlAllowOrigin)
	}, func(v []string) {
		t[AccessControlAllowOrigin] = v
	})
}
func (t DefaultHeader) AccessControlExposeHeaders() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(AccessControlExposeHeaders)
	}, func(v []string) {
		t[AccessControlExposeHeaders] = v
	})
}
func (t DefaultHeader) AccessControlMaxAge() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(AccessControlMaxAge)
	}, func(v []string) {
		t[AccessControlMaxAge] = v
	})
}
func (t DefaultHeader) AccessControlRequestHeaders() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(AccessControlRequestHeaders)
	}, func(v []string) {
		t[AccessControlRequestHeaders] = v
	})
}
func (t DefaultHeader) AccessControlRequestMethod() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(AccessControlRequestMethod)
	}, func(v []string) {
		t[AccessControlRequestMethod] = v
	})
}
func (t DefaultHeader) Age() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(Age)
	}, func(v []string) {
		t[Age] = v
	})
}
func (t DefaultHeader) Allow() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(Allow)
	}, func(v []string) {
		t[Allow] = v
	})
}
func (t DefaultHeader) AltSvc() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(AltSvc)
	}, func(v []string) {
		t[AltSvc] = v
	})
}
func (t DefaultHeader) Authorization() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(Authorization)
	}, func(v []string) {
		t[Authorization] = v
	})
}
func (t DefaultHeader) Baggage() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(Baggage)
	}, func(v []string) {
		t[Baggage] = v
	})
}
func (t DefaultHeader) CacheControl() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(CacheControl)
	}, func(v []string) {
		t[CacheControl] = v
	})
}
func (t DefaultHeader) Connection() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(Connection)
	}, func(v []string) {
		t[Connection] = v
	})
}
func (t DefaultHeader) ContentDisposition() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(ContentDisposition)
	}, func(v []string) {
		t[ContentDisposition] = v
	})
}
func (t DefaultHeader) ContentEncoding() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(ContentEncoding)
	}, func(v []string) {
		t[ContentEncoding] = v
	})
}
func (t DefaultHeader) ContentLanguage() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(ContentLanguage)
	}, func(v []string) {
		t[ContentLanguage] = v
	})
}
func (t DefaultHeader) ContentLength() int64 {
	cls := t[ContentLength]
	if len(cls) > 1 {
		// 根据RFC 7230 第3.3.2节, 防止多个Content-Length标头的值不同
		l := textproto.TrimString(cls[0])
		for _, rest := range cls[1:] {
			if l != textproto.TrimString(rest) {
				return 0
			}
		}
		t.Del(ContentLength)
		t.Set(ContentLength, l)
		cls = t[ContentLength]
	}
	r := int64(0)
	if n, err := strconv.ParseInt(t.Get(ContentLength), 10,63); err == nil {
		r = int64(n)
	}
	return r
}
func (t DefaultHeader) ContentLocation() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(ContentLocation)
	}, func(v []string) {
		t[ContentLocation] = v
	})
}
func (t DefaultHeader) ContentMD5() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(ContentMD5)
	}, func(v []string) {
		t[ContentMD5] = v
	})
}
func (t DefaultHeader) ContentRange() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(ContentRange)
	}, func(v []string) {
		t[ContentRange] = v
	})
}
func (t DefaultHeader) ContentSecurityPolicy() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(ContentSecurityPolicy)
	}, func(v []string) {
		t[ContentSecurityPolicy] = v
	})
}
func (t DefaultHeader) ContentSecurityPolicyReportOnly() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(ContentSecurityPolicyReportOnly)
	}, func(v []string) {
		t[ContentSecurityPolicyReportOnly] = v
	})
}
func (t DefaultHeader) ContentType() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(ContentType)
	}, func(v []string) {
		t[ContentType] = v
	})
}
func (t DefaultHeader) CorrelationContext() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(CorrelationContext)
	}, func(v []string) {
		t[CorrelationContext] = v
	})
}
func (t DefaultHeader) Cookie() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(Cookie)
	}, func(v []string) {
		t[Cookie] = v
	})
}
func (t DefaultHeader) Date() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(Date)
	}, func(v []string) {
		t[Date] = v
	})
}
func (t DefaultHeader) ETag() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(ETag)
	}, func(v []string) {
		t[ETag] = v
	})
}
func (t DefaultHeader) Expires() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(Expires)
	}, func(v []string) {
		t[Expires] = v
	})
}
func (t DefaultHeader) Expect() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(Expect)
	}, func(v []string) {
		t[Expect] = v
	})
}
func (t DefaultHeader) From() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(From)
	}, func(v []string) {
		t[From] = v
	})
}
func (t DefaultHeader) GrpcAcceptEncoding() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(GrpcAcceptEncoding)
	}, func(v []string) {
		t[GrpcAcceptEncoding] = v
	})
}
func (t DefaultHeader) GrpcEncoding() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(GrpcEncoding)
	}, func(v []string) {
		t[GrpcEncoding] = v
	})
}
func (t DefaultHeader) GrpcMessage() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(GrpcMessage)
	}, func(v []string) {
		t[GrpcMessage] = v
	})
}
func (t DefaultHeader) GrpcStatus() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(GrpcStatus)
	}, func(v []string) {
		t[GrpcStatus] = v
	})
}
func (t DefaultHeader) GrpcTimeout() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(GrpcTimeout)
	}, func(v []string) {
		t[GrpcTimeout] = v
	})
}
func (t DefaultHeader) Host() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(Host)
	}, func(v []string) {
		t[Host] = v
	})
}
func (t DefaultHeader) KeepAlive() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(KeepAlive)
	}, func(v []string) {
		t[KeepAlive] = v
	})
}
func (t DefaultHeader) IfMatch() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(IfMatch)
	}, func(v []string) {
		t[IfMatch] = v
	})
}
func (t DefaultHeader) IfModifiedSince() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(IfModifiedSince)
	}, func(v []string) {
		t[IfModifiedSince] = v
	})
}
func (t DefaultHeader) IfNoneMatch() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(IfNoneMatch)
	}, func(v []string) {
		t[IfNoneMatch] = v
	})
}
func (t DefaultHeader) IfRange() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(IfRange)
	}, func(v []string) {
		t[IfRange] = v
	})
}
func (t DefaultHeader) IfUnmodifiedSince() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(IfUnmodifiedSince)
	}, func(v []string) {
		t[IfUnmodifiedSince] = v
	})
}
func (t DefaultHeader) LastModified() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(LastModified)
	}, func(v []string) {
		t[LastModified] = v
	})
}
func (t DefaultHeader) Link() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(Link)
	}, func(v []string) {
		t[Link] = v
	})
}
func (t DefaultHeader) Location() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(Location)
	}, func(v []string) {
		t[Location] = v
	})
}
func (t DefaultHeader) MaxForwards() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(MaxForwards)
	}, func(v []string) {
		t[MaxForwards] = v
	})
}
func (t DefaultHeader) Origin() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(Origin)
	}, func(v []string) {
		t[Origin] = v
	})
}
func (t DefaultHeader) Pragma() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(Pragma)
	}, func(v []string) {
		t[Pragma] = v
	})
}
func (t DefaultHeader) ProxyAuthenticate() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(ProxyAuthenticate)
	}, func(v []string) {
		t[ProxyAuthenticate] = v
	})
}
func (t DefaultHeader) ProxyAuthorization() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(ProxyAuthorization)
	}, func(v []string) {
		t[ProxyAuthorization] = v
	})
}
func (t DefaultHeader) ProxyConnection() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(ProxyConnection)
	}, func(v []string) {
		t[ProxyConnection] = v
	})
}
func (t DefaultHeader) Range() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(Range)
	}, func(v []string) {
		t[Range] = v
	})
}
func (t DefaultHeader) Referer() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(Referer)
	}, func(v []string) {
		t[Referer] = v
	})
}
func (t DefaultHeader) RetryAfter() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(RetryAfter)
	}, func(v []string) {
		t[RetryAfter] = v
	})
}
func (t DefaultHeader) RequestId() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(RequestId)
	}, func(v []string) {
		t[RequestId] = v
	})
}
func (t DefaultHeader) SecWebSocketAccept() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(SecWebSocketAccept)
	}, func(v []string) {
		t[SecWebSocketAccept] = v
	})
}
func (t DefaultHeader) SecWebSocketKey() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(SecWebSocketKey)
	}, func(v []string) {
		t[SecWebSocketKey] = v
	})
}
func (t DefaultHeader) SecWebSocketProtocol() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(SecWebSocketProtocol)
	}, func(v []string) {
		t[SecWebSocketProtocol] = v
	})
}
func (t DefaultHeader) SecWebSocketVersion() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(SecWebSocketVersion)
	}, func(v []string) {
		t[SecWebSocketVersion] = v
	})
}
func (t DefaultHeader) SecWebSocketExtensions() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t[SecWebSocketExtensions]
	}, func(v []string) {
		t[SecWebSocketExtensions] = v
	})
}
func (t DefaultHeader) Server() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(Server)
	}, func(v []string) {
		t[Server] = v
	})
}
func (t DefaultHeader) SetCookie() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(SetCookie)
	}, func(v []string) {
		t[SetCookie] = v
	})
}
func (t DefaultHeader) StrictTransportSecurity() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(StrictTransportSecurity)
	}, func(v []string) {
		t[StrictTransportSecurity] = v
	})
}
func (t DefaultHeader) TE() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t[TE]
	}, func(v []string) {
		t[TE] = v
	})
}
var crlf = "\r\n"
func (t DefaultHeader) Trailer() core.Property[IHeader] {
	return core.PropertyFactory(func() IHeader {
		r := &DefaultHeader{}
		trailers := t.Values(Trailer)
		if len(trailers) == 0 {
			return r
		}
		h, err := textproto.NewReader(bufio.NewReader(bytes.NewBuffer([]byte(strings.Join(trailers, crlf) + crlf)))).ReadMIMEHeader()
		if err != nil && err != io.EOF {
			return r
		}
		r.Store().Set(h)
		return r
	}, func(v IHeader) {
		s := v.Store().Get()
		r := make([]string, 0)
		for k, val := range s {
			r = append(r, k + ":" + strings.Join(val, ";"))
		}
		t.Store().Get()[Trailer] = r
	})
}
func (t DefaultHeader) TransferEncoding() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(TransferEncoding)
	}, func(v []string) {
		t[TransferEncoding] = v
	})
}
func (t DefaultHeader) Translate() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(Translate)
	}, func(v []string) {
		t[Translate] = v
	})
}
func (t DefaultHeader) TraceParent() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(TraceParent)
	}, func(v []string) {
		t[TraceParent] = v
	})
}
func (t DefaultHeader) TraceState() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(TraceState)
	}, func(v []string) {
		t[TraceState] = v
	})
}
func (t DefaultHeader) Upgrade() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(Upgrade)
	}, func(v []string) {
		t[Upgrade] = v
	})
}
func (t DefaultHeader) UpgradeInsecureRequests() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(UpgradeInsecureRequests)
	}, func(v []string) {
		t[UpgradeInsecureRequests] = v
	})
}
func (t DefaultHeader) UserAgent() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(UserAgent)
	}, func(v []string) {
		t[UserAgent] = v
	})
}
func (t DefaultHeader) Vary() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(Vary)
	}, func(v []string) {
		t[Vary] = v
	})
}
func (t DefaultHeader) Via() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(Via)
	}, func(v []string) {
		t[Via] = v
	})
}
func (t DefaultHeader) Warning() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(Warning)
	}, func(v []string) {
		t[Warning] = v
	})
}
func (t DefaultHeader) WebSocketSubProtocols() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(WebSocketSubProtocols)
	}, func(v []string) {
		t[WebSocketSubProtocols] = v
	})
}
func (t DefaultHeader) WWWAuthenticate() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(WWWAuthenticate)
	}, func(v []string) {
		t[WWWAuthenticate] = v
	})
}
func (t DefaultHeader) XContentTypeOptions() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(XContentTypeOptions)
	}, func(v []string) {
		t[XContentTypeOptions] = v
	})
}
func (t DefaultHeader) XFrameOptions() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(XFrameOptions)
	}, func(v []string) {
		t[XFrameOptions] = v
	})
}
func (t DefaultHeader) XPoweredBy() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(XPoweredBy)
	}, func(v []string) {
		t[XPoweredBy] = v
	})
}
func (t DefaultHeader) XRequestedWith() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(XRequestedWith)
	}, func(v []string) {
		t[XRequestedWith] = v
	})
}
func (t DefaultHeader) XUACompatible() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(XUACompatible)
	}, func(v []string) {
		t[XUACompatible] = v
	})
}
func (t DefaultHeader) XXSSProtection() core.Property[[]string] {
	return core.PropertyFactory(func() []string {
		return t.parse(XXSSProtection)
	}, func(v []string) {
		t[XXSSProtection] = v
	})
}

func (t DefaultHeader) parse(key string) []string {
	if len(t[key]) > 1 {
		return t[key]
	}
	var headers []string
	for _, v := range t[key] {
		values := strings.Split(v, ",")
		for _, value := range values {
			if strings.Contains(value, ";") {
				value = strings.Split(value, ";")[0]
			}
			headers = append(headers, value)
		}
	}
	return headers
}