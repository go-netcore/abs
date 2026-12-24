// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package header

import (
	"errors"
	"fmt"
	"io"
	"net/textproto"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)
import (
	"github.com/go-netcore/abs/http/lex"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/collection/generic"
)

// IHeader is a case-insensitive HTTP header collection for regular fields.
// Names are stored in canonical MIME form. HTTP/2 pseudo-headers beginning
// with ':' keep their exact names. Header values are preserved verbatim.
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
	// ToString serializes non-excluded fields into HTTP/1 wire format. It
	// returns an error whose message identifies an invalid header name or value
	// when validation fails and does not return a partial representation.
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
	ParseContentLength() (length int64, present bool, err error)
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
	_locker            sync.RWMutex
	_store             map[string][]string
	_trailers          map[string][]string
	_pStore            atomic.Pointer[storeHeaderProperty]
	_pTrailer          atomic.Pointer[trailerHeaderProperty]
	_pConnection       atomic.Pointer[listHeaderProperty]
	_pContentType      atomic.Pointer[rawHeaderProperty]
	_pDate             atomic.Pointer[rawHeaderProperty]
	_pLocation         atomic.Pointer[rawHeaderProperty]
	_pServer           atomic.Pointer[rawHeaderProperty]
	_pSetCookie        atomic.Pointer[rawHeaderProperty]
	_pTransferEncoding atomic.Pointer[listHeaderProperty]
}

const defaultHeaderResetRetainLimit = 32

// NewDefaultHeader creates an initialized HTTP header collection.
func NewDefaultHeader() *DefaultHeader {
	return &DefaultHeader{_store: make(map[string][]string)}
}

// NewDefaultHeaderFromStore creates a header collection from the supplied
// store. Regular field names are canonicalized and case variants are merged;
// already canonical stores retain map ownership. The caller must not mutate or
// retain the map after the call. This is intended for parsers that already
// built a private dictionary.
func NewDefaultHeaderFromStore(store map[string][]string) *DefaultHeader {
	return &DefaultHeader{_store: normalizeHeaderStore(store, false)}
}

func (t *DefaultHeader) Ctor() {
	t._locker.Lock()
	t._store = make(map[string][]string)
	t._trailers = nil
	t._locker.Unlock()
}

func (t *DefaultHeader) CtorStore(store map[string][]string) {
	normalized := normalizeHeaderStore(store, false)
	t._locker.Lock()
	t._store = normalized
	t._trailers = nil
	t._locker.Unlock()
}

// Reset removes all header values while preserving cached property wrappers.
// Small stores retain their allocated buckets for reuse; stores above the
// retention limit are released so pooled headers do not hold oversized maps.
func (t *DefaultHeader) Reset() {
	t._locker.Lock()
	if len(t._store) > defaultHeaderResetRetainLimit {
		t._store = nil
	} else {
		clear(t._store)
	}
	t._trailers = nil
	t._locker.Unlock()
}

var _ IHeader = (*DefaultHeader)(nil)

var (
	_ core.Property[map[string][]string] = (*storeHeaderProperty)(nil)
	_ core.Property[IHeader]             = (*trailerHeaderProperty)(nil)
	_ core.Property[[]string]            = (*rawHeaderProperty)(nil)
	_ core.Property[[]string]            = (*listHeaderProperty)(nil)
)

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

func canonicalHeaderKey(key string) string {
	if key == "" || key[0] == ':' {
		return key
	}
	return textproto.CanonicalMIMEHeaderKey(key)
}

func normalizeHeaderStore(store map[string][]string, cloneValues bool) map[string][]string {
	if store == nil {
		return make(map[string][]string)
	}
	canonical := true
	for key := range store {
		if canonicalHeaderKey(key) != key {
			canonical = false
			break
		}
	}
	if canonical && !cloneValues {
		return store
	}
	result := make(map[string][]string, len(store))
	if canonical {
		for key, values := range store {
			if cloneValues {
				result[key] = cloneHeaderValues(values)
			} else {
				result[key] = values
			}
		}
		return result
	}
	keys := make([]string, 0, len(store))
	for key := range store {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		name := canonicalHeaderKey(key)
		values := store[key]
		if cloneValues {
			values = cloneHeaderValues(values)
		} else {
			values = append([]string(nil), values...)
		}
		if existing, ok := result[name]; ok {
			result[name] = append(existing, values...)
		} else {
			result[name] = values
		}
	}
	return result
}

type storeHeaderProperty struct {
	_header *DefaultHeader
}

func (t *storeHeaderProperty) Get() map[string][]string {
	t._header._locker.RLock()
	defer t._header._locker.RUnlock()
	return cloneHeaderStore(t._header._store)
}

func (t *storeHeaderProperty) Set(store map[string][]string) {
	replacement := normalizeHeaderStore(store, true)
	t._header._locker.Lock()
	t._header._store = replacement
	t._header._locker.Unlock()
}

type rawHeaderProperty struct {
	_header *DefaultHeader
	_key    string
}

func (t *rawHeaderProperty) Get() []string {
	return t._header.Values(t._key)
}

func (t *rawHeaderProperty) Set(values []string) {
	t._header.SetValues(t._key, values)
}

type listHeaderProperty struct {
	_header *DefaultHeader
	_key    string
}

func (t *listHeaderProperty) Get() []string {
	return splitHeaderList(t._header.Values(t._key))
}

func (t *listHeaderProperty) Set(values []string) {
	t._header.SetValues(t._key, values)
}

type trailerHeaderProperty struct {
	_header *DefaultHeader
}

func (t *trailerHeaderProperty) Get() IHeader {
	t._header._locker.RLock()
	declarations := cloneHeaderValues(t._header._store[Trailer])
	trailers := cloneHeaderStore(t._header._trailers)
	t._header._locker.RUnlock()

	// The Trailer header carries a comma-separated field-name declaration,
	// while actual trailer values arrive separately after the message body.
	// Merge both views so callers see declared fields immediately and actual
	// values once they have been received.
	for _, declaration := range splitHeaderList(declarations) {
		if !lex.IsToken(declaration) {
			continue
		}
		key := textproto.CanonicalMIMEHeaderKey(declaration)
		if _, exists := trailers[key]; !exists {
			trailers[key] = nil
		}
	}
	for key := range trailers {
		if !lex.IsToken(key) {
			delete(trailers, key)
		}
	}
	return &DefaultHeader{_store: trailers}
}

func (t *trailerHeaderProperty) Set(value IHeader) {
	var trailers map[string][]string
	if value == nil {
		trailers = nil
	} else {
		trailers = normalizeTrailerStore(value.Store().Get())
	}
	t._header._locker.Lock()
	t._header._trailers = trailers
	t._header._locker.Unlock()
}

func normalizeTrailerStore(store map[string][]string) map[string][]string {
	if len(store) == 0 {
		return nil
	}
	normalized := normalizeHeaderStore(store, true)
	for key := range normalized {
		if !lex.IsToken(key) {
			delete(normalized, key)
		}
	}
	if len(normalized) == 0 {
		return nil
	}
	return normalized
}

// Store gets a detached snapshot of the header dictionary or replaces the
// complete dictionary. Regular field names are canonicalized and pseudo-header
// names beginning with ':' retain their exact spelling. Mutating the returned
// map does not affect the header.
func (t *DefaultHeader) Store() core.Property[map[string][]string] {
	if property := t._pStore.Load(); property != nil {
		return property
	}
	candidate := &storeHeaderProperty{_header: t}
	if t._pStore.CompareAndSwap(nil, candidate) {
		return candidate
	}
	return t._pStore.Load()
}

// Add appends the value to the header with the specified key.
func (t *DefaultHeader) Add(key string, value string) {
	key = canonicalHeaderKey(key)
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
	key = canonicalHeaderKey(key)
	t._locker.Lock()
	if t._store == nil {
		t._store = make(map[string][]string)
	}
	t._store[key] = cloneHeaderValues(values)
	t._locker.Unlock()
}

// Get returns the first value of the header with the specified key.
func (t *DefaultHeader) Get(key string) string {
	key = canonicalHeaderKey(key)
	t._locker.RLock()
	defer t._locker.RUnlock()
	if values := t._store[key]; len(values) > 0 {
		return values[0]
	}
	return ""
}

// Values returns a detached copy of the header values with the specified key.
func (t *DefaultHeader) Values(key string) []string {
	key = canonicalHeaderKey(key)
	t._locker.RLock()
	defer t._locker.RUnlock()
	return cloneHeaderValues(t._store[key])
}

// Del removes the header with the specified key.
func (t *DefaultHeader) Del(key string) {
	key = canonicalHeaderKey(key)
	t._locker.Lock()
	delete(t._store, key)
	t._locker.Unlock()
}

func (t *DefaultHeader) ContainsKey(key string) bool {
	key = canonicalHeaderKey(key)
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
	// RFC 6455 9.1: extension-list is a comma-separated list of extensions,
	// and each extension may carry semicolon-separated parameters. Quoted
	// parameter values can contain commas or semicolons, so the list must be
	// parsed before treating semicolons as parameter delimiters.
	r := make([]map[string]string, 0)
	for _, value := range t.SecWebSocketExtensions().Get() {
		source := textproto.TrimString(value)
		if source == "" {
			continue
		}
		extension, rest := generic.StringValue(source).NextToken()
		if extension == "" {
			continue
		}
		ext := map[string]string{"": string(extension)}
		source = textproto.TrimString(string(rest))
		valid := true
		for source != "" {
			if source[0] != ';' {
				valid = false
				break
			}
			source = textproto.TrimString(source[1:])
			name, remaining := generic.StringValue(source).NextToken()
			if name == "" {
				valid = false
				break
			}
			source = textproto.TrimString(string(remaining))
			value := ""
			if source != "" && source[0] == '=' {
				parsed, remaining, ok := nextHeaderTokenOrQuoted(textproto.TrimString(source[1:]))
				if !ok {
					valid = false
					break
				}
				value = parsed
				source = textproto.TrimString(remaining)
			}
			if source != "" && source[0] != ';' {
				valid = false
				break
			}
			ext[string(name)] = value
		}
		if valid {
			r = append(r, ext)
		}
	}
	return r
}

func nextHeaderTokenOrQuoted(source string) (value string, rest string, ok bool) {
	if source == "" {
		return "", source, false
	}
	if source[0] != '"' {
		token, remaining := generic.StringValue(source).NextToken()
		if token == "" {
			return "", source, false
		}
		return string(token), string(remaining), true
	}
	var builder strings.Builder
	for index := 1; index < len(source); index++ {
		switch source[index] {
		case '"':
			return builder.String(), source[index+1:], true
		case '\\':
			index++
			if index >= len(source) {
				return "", source, false
			}
			builder.WriteByte(source[index])
		default:
			builder.WriteByte(source[index])
		}
	}
	return "", source, false
}

// splitHeaderList splits comma-separated field values while preserving commas
// inside quoted strings and comments. It trims OWS and ignores empty list
// elements, which RFC 9110 permits recipients to do.
func splitHeaderList(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	result := make([]string, 0, len(values))
	for _, value := range values {
		start := 0
		inQuote := false
		escaped := false
		commentDepth := 0
		for index := 0; index < len(value); index++ {
			char := value[index]
			if escaped {
				escaped = false
				continue
			}
			if commentDepth > 0 {
				switch char {
				case '\\':
					escaped = true
				case '(':
					commentDepth++
				case ')':
					commentDepth--
				}
				continue
			}
			if inQuote {
				switch char {
				case '\\':
					escaped = true
				case '"':
					inQuote = false
				}
				continue
			}
			switch char {
			case '"':
				inQuote = true
			case '(':
				commentDepth++
			case ',':
				appendHeaderListItem(&result, value[start:index])
				start = index + 1
			}
		}
		appendHeaderListItem(&result, value[start:])
	}
	return result
}

func appendHeaderListItem(result *[]string, value string) {
	value = textproto.TrimString(value)
	if value != "" {
		*result = append(*result, value)
	}
}

func headerExcluded(exclude map[string]bool, key string) bool {
	if len(exclude) == 0 {
		return false
	}
	if excluded, ok := exclude[key]; ok {
		return excluded
	}
	for name, excluded := range exclude {
		if excluded && strings.EqualFold(name, key) {
			return true
		}
	}
	return false
}

// errInvalidHeaderName 当标头字段名不是有效令牌而无法序列化为HTTP/1有线格式时，将返回此错误。
var errInvalidHeaderName = errors.New("invalid header field name")

// errInvalidHeaderValue 当标头字段值包含RFC 9110不允许在字段值中使用的字节时，将返回此错误。
var errInvalidHeaderValue = errors.New("invalid header field value")

// validateHeaderFields 校验待序列化 Header 的名称和值，被 exclude 排除的字段不参与校验。
func validateHeaderFields(store map[string][]string, exclude map[string]bool) error {
	for key, values := range store {
		if headerExcluded(exclude, key) {
			continue
		}
		if !lex.IsToken(key) {
			return fmt.Errorf("%w: %q", errInvalidHeaderName, key)
		}
		for _, value := range values {
			if index := firstInvalidHeaderValueByte(value); index >= 0 {
				return fmt.Errorf("%w: header %q contains an invalid byte at offset %d", errInvalidHeaderValue, key, index)
			}
		}
	}
	return nil
}

// firstInvalidHeaderValueByte 返回首个不符合 RFC 9110 field-value 字节集的偏移，合法时返回 -1。
func firstInvalidHeaderValueByte(value string) int {
	for index := 0; index < len(value); index++ {
		c := value[index]
		if c == '\t' || (c >= 0x20 && c != 0x7f) {
			continue
		}
		return index
	}
	return -1
}

// ToString serializes non-excluded fields into HTTP/1 wire format.
func (t *DefaultHeader) ToString(exclude map[string]bool) (string, error) {
	store := t.Store().Get()
	if err := validateHeaderFields(store, exclude); err != nil {
		return "", err
	}
	var builder strings.Builder
	for key, values := range store {
		if headerExcluded(exclude, key) {
			continue
		}
		for _, value := range values {
			builder.WriteString(key)
			builder.WriteString(": ")
			builder.WriteString(textproto.TrimString(value))
			builder.WriteString("\r\n")
		}
	}
	return builder.String(), nil
}

// WriteTo writes the header fields in wire format without creating a detached
// store snapshot or an intermediate string. It validates every non-excluded
// field before writing so validation failures never emit a partial header
// block. The caller remains responsible for the terminating CRLF and for
// serializing the status line.
func (t *DefaultHeader) WriteTo(w io.Writer, exclude map[string]bool) error {
	if w == nil {
		return io.ErrClosedPipe
	}
	stringWriter, _ := w.(io.StringWriter)
	t._locker.RLock()
	defer t._locker.RUnlock()
	if err := validateHeaderFields(t._store, exclude); err != nil {
		return err
	}
	for key, values := range t._store {
		if headerExcluded(exclude, key) {
			continue
		}
		for _, value := range values {
			value = textproto.TrimString(value)
			for _, part := range [...]string{key, ": ", value, "\r\n"} {
				var err error
				if stringWriter != nil {
					_, err = stringWriter.WriteString(part)
				} else {
					_, err = w.Write([]byte(part))
				}
				if err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (t *DefaultHeader) rawProperty(key string) core.Property[[]string] {
	return &rawHeaderProperty{_header: t, _key: key}
}

func (t *DefaultHeader) listProperty(key string) core.Property[[]string] {
	return &listHeaderProperty{_header: t, _key: key}
}

func (t *DefaultHeader) cachedRawProperty(cache *atomic.Pointer[rawHeaderProperty], key string) core.Property[[]string] {
	if property := cache.Load(); property != nil {
		return property
	}
	candidate := &rawHeaderProperty{_header: t, _key: key}
	if cache.CompareAndSwap(nil, candidate) {
		return candidate
	}
	return cache.Load()
}

func (t *DefaultHeader) cachedListProperty(cache *atomic.Pointer[listHeaderProperty], key string) core.Property[[]string] {
	if property := cache.Load(); property != nil {
		return property
	}
	candidate := &listHeaderProperty{_header: t, _key: key}
	if cache.CompareAndSwap(nil, candidate) {
		return candidate
	}
	return cache.Load()
}

// ErrInvalidContentLength is returned when Content-Length field values are
// malformed or carry conflicting values.
var ErrInvalidContentLength = errors.New("invalid Content-Length header")

// ParseContentLength parses Content-Length field values using strict HTTP
// framing rules. Each value may be surrounded by optional whitespace and must
// otherwise contain only ASCII decimal digits. Multiple field values are
// accepted only when they resolve to the same numeric value. present reports
// whether at least one field value was supplied, including malformed values.
func (t *DefaultHeader) ParseContentLength() (length int64, present bool, err error) {
	values := t.Values(ContentLength)
	if len(values) == 0 {
		return 0, false, nil
	}
	var parsed int64
	for index, raw := range values {
		value := strings.Trim(raw, " \t")
		if value == "" {
			return 0, true, fmt.Errorf("%w: empty value", ErrInvalidContentLength)
		}
		for i := 0; i < len(value); i++ {
			if value[i] < '0' || value[i] > '9' {
				return 0, true, fmt.Errorf("%w: expected decimal digits", ErrInvalidContentLength)
			}
		}
		current, parseErr := strconv.ParseInt(value, 10, 64)
		if parseErr != nil {
			return 0, true, fmt.Errorf("%w: value out of range", ErrInvalidContentLength)
		}
		if index > 0 && current != parsed {
			return 0, true, fmt.Errorf("%w: conflicting repeated values", ErrInvalidContentLength)
		}
		parsed = current
	}
	return parsed, true, nil
}

// ContentLength returns the parsed Content-Length value, or zero when the
// field is absent, malformed, or carries conflicting values. It does not modify
// the stored header values. Callers that must distinguish an absent field from
// a malformed one should use ParseContentLength.
func (t *DefaultHeader) ContentLength() int64 {
	length, _, err := t.ParseContentLength()
	if err != nil {
		return 0
	}
	return length
}

func (t *DefaultHeader) Accept() core.Property[[]string] { return t.listProperty(Accept) }
func (t *DefaultHeader) AcceptCharset() core.Property[[]string] {
	return t.listProperty(AcceptCharset)
}
func (t *DefaultHeader) AcceptEncoding() core.Property[[]string] {
	return t.listProperty(AcceptEncoding)
}
func (t *DefaultHeader) AcceptLanguage() core.Property[[]string] {
	return t.listProperty(AcceptLanguage)
}
func (t *DefaultHeader) AcceptRanges() core.Property[[]string] {
	return t.listProperty(AcceptRanges)
}
func (t *DefaultHeader) AccessControlAllowCredentials() core.Property[[]string] {
	return t.rawProperty(AccessControlAllowCredentials)
}
func (t *DefaultHeader) AccessControlAllowHeaders() core.Property[[]string] {
	return t.listProperty(AccessControlAllowHeaders)
}
func (t *DefaultHeader) AccessControlAllowMethods() core.Property[[]string] {
	return t.listProperty(AccessControlAllowMethods)
}
func (t *DefaultHeader) AccessControlAllowOrigin() core.Property[[]string] {
	return t.rawProperty(AccessControlAllowOrigin)
}
func (t *DefaultHeader) AccessControlExposeHeaders() core.Property[[]string] {
	return t.listProperty(AccessControlExposeHeaders)
}
func (t *DefaultHeader) AccessControlMaxAge() core.Property[[]string] {
	return t.rawProperty(AccessControlMaxAge)
}
func (t *DefaultHeader) AccessControlRequestHeaders() core.Property[[]string] {
	return t.listProperty(AccessControlRequestHeaders)
}
func (t *DefaultHeader) AccessControlRequestMethod() core.Property[[]string] {
	return t.rawProperty(AccessControlRequestMethod)
}
func (t *DefaultHeader) Age() core.Property[[]string]    { return t.rawProperty(Age) }
func (t *DefaultHeader) Allow() core.Property[[]string]  { return t.listProperty(Allow) }
func (t *DefaultHeader) AltSvc() core.Property[[]string] { return t.listProperty(AltSvc) }
func (t *DefaultHeader) Authorization() core.Property[[]string] {
	return t.rawProperty(Authorization)
}
func (t *DefaultHeader) Baggage() core.Property[[]string] { return t.listProperty(Baggage) }
func (t *DefaultHeader) CacheControl() core.Property[[]string] {
	return t.listProperty(CacheControl)
}
func (t *DefaultHeader) Connection() core.Property[[]string] {
	return t.cachedListProperty(&t._pConnection, Connection)
}
func (t *DefaultHeader) ContentDisposition() core.Property[[]string] {
	return t.rawProperty(ContentDisposition)
}
func (t *DefaultHeader) ContentEncoding() core.Property[[]string] {
	return t.listProperty(ContentEncoding)
}
func (t *DefaultHeader) ContentLanguage() core.Property[[]string] {
	return t.listProperty(ContentLanguage)
}
func (t *DefaultHeader) ContentLocation() core.Property[[]string] {
	return t.rawProperty(ContentLocation)
}
func (t *DefaultHeader) ContentMD5() core.Property[[]string] { return t.rawProperty(ContentMD5) }
func (t *DefaultHeader) ContentRange() core.Property[[]string] {
	return t.rawProperty(ContentRange)
}
func (t *DefaultHeader) ContentSecurityPolicy() core.Property[[]string] {
	return t.rawProperty(ContentSecurityPolicy)
}
func (t *DefaultHeader) ContentSecurityPolicyReportOnly() core.Property[[]string] {
	return t.rawProperty(ContentSecurityPolicyReportOnly)
}
func (t *DefaultHeader) ContentType() core.Property[[]string] {
	return t.cachedRawProperty(&t._pContentType, ContentType)
}
func (t *DefaultHeader) CorrelationContext() core.Property[[]string] {
	return t.listProperty(CorrelationContext)
}
func (t *DefaultHeader) Cookie() core.Property[[]string] { return t.rawProperty(Cookie) }
func (t *DefaultHeader) Date() core.Property[[]string] {
	return t.cachedRawProperty(&t._pDate, Date)
}
func (t *DefaultHeader) ETag() core.Property[[]string]    { return t.rawProperty(ETag) }
func (t *DefaultHeader) Expires() core.Property[[]string] { return t.rawProperty(Expires) }
func (t *DefaultHeader) Expect() core.Property[[]string]  { return t.listProperty(Expect) }
func (t *DefaultHeader) From() core.Property[[]string]    { return t.rawProperty(From) }
func (t *DefaultHeader) GrpcAcceptEncoding() core.Property[[]string] {
	return t.listProperty(GrpcAcceptEncoding)
}
func (t *DefaultHeader) GrpcEncoding() core.Property[[]string] {
	return t.rawProperty(GrpcEncoding)
}
func (t *DefaultHeader) GrpcMessage() core.Property[[]string] {
	return t.rawProperty(GrpcMessage)
}
func (t *DefaultHeader) GrpcStatus() core.Property[[]string] {
	return t.rawProperty(GrpcStatus)
}
func (t *DefaultHeader) GrpcTimeout() core.Property[[]string] {
	return t.rawProperty(GrpcTimeout)
}
func (t *DefaultHeader) Host() core.Property[[]string]      { return t.rawProperty(Host) }
func (t *DefaultHeader) KeepAlive() core.Property[[]string] { return t.rawProperty(KeepAlive) }
func (t *DefaultHeader) IfMatch() core.Property[[]string]   { return t.listProperty(IfMatch) }
func (t *DefaultHeader) IfModifiedSince() core.Property[[]string] {
	return t.rawProperty(IfModifiedSince)
}
func (t *DefaultHeader) IfNoneMatch() core.Property[[]string] {
	return t.listProperty(IfNoneMatch)
}
func (t *DefaultHeader) IfRange() core.Property[[]string] { return t.rawProperty(IfRange) }
func (t *DefaultHeader) IfUnmodifiedSince() core.Property[[]string] {
	return t.rawProperty(IfUnmodifiedSince)
}
func (t *DefaultHeader) LastModified() core.Property[[]string] {
	return t.rawProperty(LastModified)
}
func (t *DefaultHeader) Link() core.Property[[]string] { return t.rawProperty(Link) }
func (t *DefaultHeader) Location() core.Property[[]string] {
	return t.cachedRawProperty(&t._pLocation, Location)
}
func (t *DefaultHeader) MaxForwards() core.Property[[]string] {
	return t.rawProperty(MaxForwards)
}
func (t *DefaultHeader) Origin() core.Property[[]string] { return t.rawProperty(Origin) }
func (t *DefaultHeader) Pragma() core.Property[[]string] { return t.listProperty(Pragma) }
func (t *DefaultHeader) ProxyAuthenticate() core.Property[[]string] {
	return t.rawProperty(ProxyAuthenticate)
}
func (t *DefaultHeader) ProxyAuthorization() core.Property[[]string] {
	return t.rawProperty(ProxyAuthorization)
}
func (t *DefaultHeader) ProxyConnection() core.Property[[]string] {
	return t.listProperty(ProxyConnection)
}
func (t *DefaultHeader) Range() core.Property[[]string]   { return t.rawProperty(Range) }
func (t *DefaultHeader) Referer() core.Property[[]string] { return t.rawProperty(Referer) }
func (t *DefaultHeader) RetryAfter() core.Property[[]string] {
	return t.rawProperty(RetryAfter)
}
func (t *DefaultHeader) RequestId() core.Property[[]string] { return t.rawProperty(RequestId) }
func (t *DefaultHeader) SecWebSocketAccept() core.Property[[]string] {
	return t.rawProperty(SecWebSocketAccept)
}
func (t *DefaultHeader) SecWebSocketKey() core.Property[[]string] {
	return t.rawProperty(SecWebSocketKey)
}
func (t *DefaultHeader) SecWebSocketProtocol() core.Property[[]string] {
	return t.listProperty(SecWebSocketProtocol)
}
func (t *DefaultHeader) SecWebSocketVersion() core.Property[[]string] {
	return t.listProperty(SecWebSocketVersion)
}
func (t *DefaultHeader) SecWebSocketExtensions() core.Property[[]string] {
	return t.listProperty(SecWebSocketExtensions)
}
func (t *DefaultHeader) Server() core.Property[[]string] {
	return t.cachedRawProperty(&t._pServer, Server)
}
func (t *DefaultHeader) SetCookie() core.Property[[]string] {
	return t.cachedRawProperty(&t._pSetCookie, SetCookie)
}
func (t *DefaultHeader) StrictTransportSecurity() core.Property[[]string] {
	return t.rawProperty(StrictTransportSecurity)
}
func (t *DefaultHeader) TE() core.Property[[]string] { return t.listProperty(TE) }
func (t *DefaultHeader) TransferEncoding() core.Property[[]string] {
	return t.cachedListProperty(&t._pTransferEncoding, TransferEncoding)
}
func (t *DefaultHeader) Translate() core.Property[[]string] { return t.rawProperty(Translate) }
func (t *DefaultHeader) TraceParent() core.Property[[]string] {
	return t.rawProperty(TraceParent)
}
func (t *DefaultHeader) TraceState() core.Property[[]string] { return t.listProperty(TraceState) }
func (t *DefaultHeader) Upgrade() core.Property[[]string]    { return t.listProperty(Upgrade) }
func (t *DefaultHeader) UpgradeInsecureRequests() core.Property[[]string] {
	return t.rawProperty(UpgradeInsecureRequests)
}
func (t *DefaultHeader) UserAgent() core.Property[[]string] { return t.rawProperty(UserAgent) }
func (t *DefaultHeader) Vary() core.Property[[]string]      { return t.listProperty(Vary) }
func (t *DefaultHeader) Via() core.Property[[]string]       { return t.listProperty(Via) }
func (t *DefaultHeader) Warning() core.Property[[]string]   { return t.listProperty(Warning) }
func (t *DefaultHeader) WebSocketSubProtocols() core.Property[[]string] {
	return t.listProperty(WebSocketSubProtocols)
}
func (t *DefaultHeader) WWWAuthenticate() core.Property[[]string] {
	return t.rawProperty(WWWAuthenticate)
}
func (t *DefaultHeader) XContentTypeOptions() core.Property[[]string] {
	return t.rawProperty(XContentTypeOptions)
}
func (t *DefaultHeader) XFrameOptions() core.Property[[]string] {
	return t.rawProperty(XFrameOptions)
}
func (t *DefaultHeader) XPoweredBy() core.Property[[]string] {
	return t.rawProperty(XPoweredBy)
}
func (t *DefaultHeader) XRequestedWith() core.Property[[]string] {
	return t.rawProperty(XRequestedWith)
}
func (t *DefaultHeader) XUACompatible() core.Property[[]string] {
	return t.rawProperty(XUACompatible)
}
func (t *DefaultHeader) XXSSProtection() core.Property[[]string] {
	return t.rawProperty(XXSSProtection)
}

func (t *DefaultHeader) Trailer() core.Property[IHeader] {
	if property := t._pTrailer.Load(); property != nil {
		return property
	}
	candidate := &trailerHeaderProperty{_header: t}
	if t._pTrailer.CompareAndSwap(nil, candidate) {
		return candidate
	}
	return t._pTrailer.Load()
}
