package gist

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unicode"
)

const (
	// DefaultBaseURL is the public Gist API origin.
	DefaultBaseURL = "https://api.getgist.com"
	// Version is the Go SDK release version.
	Version = "1.0.0"

	defaultOpenTimeout = 5 * time.Second
	defaultReadTimeout = 30 * time.Second
	defaultMaxRetries  = 2
	userAgentPrefix    = "gist-api-go/" + Version
)

type config struct {
	baseURL     string
	openTimeout time.Duration
	readTimeout time.Duration
	maxRetries  int
	pause       func(time.Duration)
}

func defaultConfig() *config {
	return &config{
		baseURL:     DefaultBaseURL,
		openTimeout: defaultOpenTimeout,
		readTimeout: defaultReadTimeout,
		maxRetries:  defaultMaxRetries,
	}
}

// Option configures a Client or Transport.
type Option func(*config) error

// WithBaseURL sets the absolute HTTP(S) API base URL.
func WithBaseURL(baseURL string) Option {
	return func(cfg *config) error {
		normalized, err := normalizeBaseURL(baseURL)
		if err != nil {
			return err
		}
		cfg.baseURL = normalized
		return nil
	}
}

// WithOpenTimeout sets the connect/open timeout. It accepts time.Duration or
// numeric seconds and rejects non-positive or non-numeric values.
func WithOpenTimeout(value any) Option {
	return func(cfg *config) error {
		duration, err := parseTimeout("open_timeout", value)
		if err != nil {
			return err
		}
		cfg.openTimeout = duration
		return nil
	}
}

// WithReadTimeout sets the response read timeout. It accepts time.Duration or
// numeric seconds and rejects non-positive or non-numeric values.
func WithReadTimeout(value any) Option {
	return func(cfg *config) error {
		duration, err := parseTimeout("read_timeout", value)
		if err != nil {
			return err
		}
		cfg.readTimeout = duration
		return nil
	}
}

// WithMaxRetries sets the number of extra attempts after the first attempt.
// Zero disables retries.
func WithMaxRetries(value any) Option {
	return func(cfg *config) error {
		retries, err := parseMaxRetries(value)
		if err != nil {
			return err
		}
		cfg.maxRetries = retries
		return nil
	}
}

// WithPause replaces retry sleeping, primarily for deterministic tests.
func WithPause(pause func(time.Duration)) Option {
	return func(cfg *config) error {
		cfg.pause = pause
		return nil
	}
}

// Transport performs authenticated HTTP requests with response decoding and
// bounded, write-safe retries.
type Transport struct {
	accessToken string
	baseURL     string
	scheme      string
	host        string
	basePath    string
	openTimeout time.Duration
	readTimeout time.Duration
	maxRetries  int
	pause       func(time.Duration)
	httpClient  *http.Client
}

// NewTransport constructs a Transport with the same validation and defaults as
// NewClient. It is useful for low-level requests and tests.
func NewTransport(accessToken string, opts ...Option) (*Transport, error) {
	token, err := normalizeToken(accessToken)
	if err != nil {
		return nil, err
	}
	cfg := defaultConfig()
	for _, option := range opts {
		if option == nil {
			continue
		}
		if err := option(cfg); err != nil {
			return nil, err
		}
	}
	parsed, err := url.Parse(cfg.baseURL)
	if err != nil {
		return nil, &ArgumentError{Message: "base_url must be an http(s) URL"}
	}
	basePath := strings.TrimRight(parsed.EscapedPath(), "/")
	if basePath == "/" {
		basePath = ""
	}
	dialer := &net.Dialer{Timeout: cfg.openTimeout}
	httpTransport := &http.Transport{
		TLSHandshakeTimeout: cfg.openTimeout,
		DisableKeepAlives:   true,
		ForceAttemptHTTP2:   false,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			conn, dialErr := dialer.DialContext(ctx, network, addr)
			if dialErr != nil {
				return nil, dialErr
			}
			return &readTimeoutConn{Conn: conn, readTimeout: cfg.readTimeout}, nil
		},
	}
	client := &http.Client{
		Transport: httpTransport,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	return &Transport{
		accessToken: token,
		baseURL:     cfg.baseURL,
		scheme:      parsed.Scheme,
		host:        parsed.Host,
		basePath:    basePath,
		openTimeout: cfg.openTimeout,
		readTimeout: cfg.readTimeout,
		maxRetries:  cfg.maxRetries,
		pause:       cfg.pause,
		httpClient:  client,
	}, nil
}

type readTimeoutConn struct {
	net.Conn
	readTimeout time.Duration
	mu          sync.Mutex
	armed       bool
}

// armReadTimeout starts the response read deadline once the request has been
// written. net/http starts a background read as soon as a connection opens,
// so setting the deadline in Read would cut slow uploads short.
func (c *readTimeoutConn) armReadTimeout() {
	if c.readTimeout <= 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.armed = true
	_ = c.Conn.SetReadDeadline(time.Now().Add(c.readTimeout))
}

func (c *readTimeoutConn) Read(p []byte) (int, error) {
	if c.readTimeout > 0 {
		c.mu.Lock()
		if c.armed {
			_ = c.Conn.SetReadDeadline(time.Now().Add(c.readTimeout))
		}
		c.mu.Unlock()
	}
	return c.Conn.Read(p)
}

func unwrapReadTimeoutConn(conn net.Conn) *readTimeoutConn {
	for conn != nil {
		if wrapped, ok := conn.(*readTimeoutConn); ok {
			return wrapped
		}
		unwrapper, ok := conn.(interface{ NetConn() net.Conn })
		if !ok {
			return nil
		}
		conn = unwrapper.NetConn()
	}
	return nil
}

// BaseURL returns the normalized base URL without credentials.
func (t *Transport) BaseURL() string { return t.baseURL }

func (t Transport) String() string {
	return fmt.Sprintf("gist.Transport{base_url=%q}", t.baseURL)
}

func (t Transport) GoString() string { return t.String() }

func userAgent() string {
	return userAgentPrefix + " go/" + runtime.Version()
}

type requestSpec struct {
	method         string
	path           string
	query          map[string]any
	bodyJSON       []byte
	hasBody        bool
	rawBody        []byte
	rawContentType string
	expect         string
}

type responseData struct {
	status  int
	headers map[string][]string
	body    string
	data    any
}

// RequestOptions are low-level options for Transport.Request.
type RequestOptions struct {
	Query  map[string]any
	Body   any
	Expect string
}

// FollowOptions are low-level options for Transport.FollowLink.
type FollowOptions struct {
	Method string
	Body   any
	Expect string
}

// Request performs one low-level authenticated request and returns the decoded
// JSON value (nil for an empty 2xx body). Expect is the optional success marker.
func (t *Transport) Request(ctx context.Context, method, path string, opts ...RequestOptions) (any, error) {
	var options RequestOptions
	if len(opts) > 0 {
		options = opts[0]
	}
	spec := requestSpec{
		method: method,
		path:   path,
		query:  options.Query,
		expect: options.Expect,
	}
	if options.Body != nil {
		encoded, err := json.Marshal(options.Body)
		if err != nil {
			return nil, &ArgumentError{Message: "request body must be JSON serializable"}
		}
		spec.bodyJSON = encoded
		spec.hasBody = true
	}
	response, err := t.request(ctx, spec)
	if err != nil {
		return nil, err
	}
	return response.data, nil
}

// GetLink follows a pagination link as a GET against the configured base URL.
func (t *Transport) GetLink(ctx context.Context, link string, expect ...string) (any, error) {
	marker := ""
	if len(expect) > 0 {
		marker = expect[0]
	}
	response, err := t.followLink(ctx, link, http.MethodGet, nil, false, marker)
	if err != nil {
		return nil, err
	}
	return response.data, nil
}

// FollowLink follows a pagination link using the supplied method and body
// against the configured base URL.
func (t *Transport) FollowLink(ctx context.Context, link string, opts ...FollowOptions) (any, error) {
	var options FollowOptions
	if len(opts) > 0 {
		options = opts[0]
	}
	method := options.Method
	if method == "" {
		method = http.MethodGet
	}
	var bodyJSON []byte
	hasBody := false
	if options.Body != nil {
		encoded, err := json.Marshal(options.Body)
		if err != nil {
			return nil, &ArgumentError{Message: "request body must be JSON serializable"}
		}
		bodyJSON = encoded
		hasBody = true
	}
	response, err := t.followLink(ctx, link, method, bodyJSON, hasBody, options.Expect)
	if err != nil {
		return nil, err
	}
	return response.data, nil
}

type phaseTracker struct {
	mu         sync.Mutex
	gotConn    bool
	dialErr    error
	tlsStarted bool
	tlsErr     error
}

func (p *phaseTracker) setDialErr(err error) {
	p.mu.Lock()
	p.dialErr = err
	p.mu.Unlock()
}

func (p *phaseTracker) setTLSStarted() {
	p.mu.Lock()
	p.tlsStarted = true
	p.mu.Unlock()
}

func (p *phaseTracker) setTLSErr(err error) {
	p.mu.Lock()
	p.tlsErr = err
	p.mu.Unlock()
}

func (p *phaseTracker) setGotConn() {
	p.mu.Lock()
	p.gotConn = true
	p.mu.Unlock()
}

func (p *phaseTracker) snapshot() (gotConn, tlsStarted bool, dialErr, tlsErr error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.gotConn, p.tlsStarted, p.dialErr, p.tlsErr
}

func (t *Transport) newHTTPRequest(ctx context.Context, method, fullURL string, payload []byte, contentType string, tracker *phaseTracker) (*http.Request, error) {
	var body io.Reader
	if payload != nil {
		body = bytes.NewReader(payload)
	}
	request, err := http.NewRequestWithContext(ctx, method, fullURL, body)
	if err != nil {
		return nil, &ArgumentError{Message: "invalid request"}
	}
	if payload != nil {
		request.ContentLength = int64(len(payload))
		request.GetBody = nil
	}
	request.Header.Set("Authorization", "Bearer "+t.accessToken)
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", userAgent())
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	var timeoutConn atomic.Pointer[readTimeoutConn]
	trace := &httptrace.ClientTrace{
		ConnectDone: func(_, _ string, err error) {
			if err != nil {
				tracker.setDialErr(err)
			}
		},
		TLSHandshakeStart: func() { tracker.setTLSStarted() },
		TLSHandshakeDone: func(_ tls.ConnectionState, err error) {
			if err != nil {
				tracker.setTLSErr(err)
			}
		},
		GotConn: func(info httptrace.GotConnInfo) {
			tracker.setGotConn()
			if wrapped := unwrapReadTimeoutConn(info.Conn); wrapped != nil {
				timeoutConn.Store(wrapped)
			}
		},
		WroteRequest: func(info httptrace.WroteRequestInfo) {
			if info.Err == nil {
				if wrapped := timeoutConn.Load(); wrapped != nil {
					wrapped.armReadTimeout()
				}
			}
		},
	}
	return request.WithContext(httptrace.WithClientTrace(request.Context(), trace)), nil
}

func (t *Transport) request(ctx context.Context, spec requestSpec) (*responseData, error) {
	method := strings.ToUpper(spec.method)
	if method == "" {
		method = http.MethodGet
	}
	requestPath := spec.path
	if requestPath == "" {
		requestPath = "/"
	}
	if !strings.HasPrefix(requestPath, "/") {
		requestPath = "/" + requestPath
	}
	requestPath = appendQuery(requestPath, spec.query)
	fullURL := t.scheme + "://" + t.host + t.basePath + requestPath
	if _, err := url.Parse(fullURL); err != nil {
		return nil, &ArgumentError{Message: "invalid request path"}
	}

	var payload []byte
	var contentType string
	if spec.hasBody {
		payload = spec.bodyJSON
		contentType = "application/json"
	} else if spec.rawBody != nil {
		payload = spec.rawBody
		contentType = spec.rawContentType
	}

	attempt := 0
	for {
		if err := ctx.Err(); err != nil {
			return nil, newConnectionError(connErrorGeneric, err)
		}
		tracker := &phaseTracker{}
		request, err := t.newHTTPRequest(ctx, method, fullURL, payload, contentType, tracker)
		if err != nil {
			return nil, err
		}
		response, doErr := t.httpClient.Do(request)
		if doErr != nil {
			failure := classifyFailure(doErr, tracker, ctx, false)
			if failure.retryableFor(method) && attempt < t.maxRetries && ctx.Err() == nil {
				if waitErr := t.wait(ctx, backoffDelay(attempt)); waitErr != nil {
					return nil, newConnectionError(connErrorGeneric, waitErr)
				}
				attempt++
				continue
			}
			return nil, newConnectionError(failure.kind, doErr)
		}
		responseBody, readErr := io.ReadAll(response.Body)
		_ = response.Body.Close()
		if readErr != nil {
			failure := classifyFailure(readErr, tracker, ctx, true)
			if failure.retryableFor(method) && attempt < t.maxRetries && ctx.Err() == nil {
				if waitErr := t.wait(ctx, backoffDelay(attempt)); waitErr != nil {
					return nil, newConnectionError(connErrorGeneric, waitErr)
				}
				attempt++
				continue
			}
			return nil, newConnectionError(failure.kind, readErr)
		}
		decoded, apiErr := t.decodeResponse(response.StatusCode, normalizeHeaders(response.Header), string(responseBody), spec.expect)
		if apiErr != nil {
			t.redactError(apiErr)
			if retryableAPIError(method, apiErr) && attempt < t.maxRetries && ctx.Err() == nil {
				if waitErr := t.wait(ctx, apiRetryDelay(apiErr, attempt)); waitErr != nil {
					return nil, newConnectionError(connErrorGeneric, waitErr)
				}
				attempt++
				continue
			}
			return nil, apiErr
		}
		return decoded, nil
	}
}

type failurePhase int

const (
	phaseConnect failurePhase = iota
	phaseTLS
	phaseRequest
)

type transportFailure struct {
	phase failurePhase
	kind  connErrorKind
}

func (f transportFailure) retryableFor(method string) bool {
	switch f.phase {
	case phaseConnect:
		return true
	case phaseTLS:
		return false
	default:
		return method == http.MethodGet
	}
}

func classifyFailure(err error, tracker *phaseTracker, ctx context.Context, forceRequest bool) transportFailure {
	gotConn, tlsStarted, dialErr, tlsErr := tracker.snapshot()
	if forceRequest || gotConn {
		kind := connErrorGeneric
		if isTLSError(err) {
			kind = connErrorTLS
		} else if isHostUnreachable(err) {
			kind = connErrorHostUnreachable
		} else if ctx.Err() == nil && isTimeoutError(err) {
			kind = connErrorReadTimeout
		}
		return transportFailure{phase: phaseRequest, kind: kind}
	}
	if tlsErr != nil || tlsStarted || isTLSError(err) {
		return transportFailure{phase: phaseTLS, kind: connErrorTLS}
	}
	if dialErr != nil || looksLikeDialError(err) {
		kind := connErrorGeneric
		if isHostUnreachable(err) {
			kind = connErrorHostUnreachable
		}
		return transportFailure{phase: phaseConnect, kind: kind}
	}
	kind := connErrorGeneric
	if isHostUnreachable(err) {
		kind = connErrorHostUnreachable
	} else if ctx.Err() == nil && isTimeoutError(err) {
		kind = connErrorReadTimeout
	}
	return transportFailure{phase: phaseRequest, kind: kind}
}

func looksLikeDialError(err error) bool {
	var opErr *net.OpError
	if errors.As(err, &opErr) && opErr.Op == "dial" {
		return true
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return true
	}
	return errors.Is(err, syscall.ECONNREFUSED)
}

func isTLSError(err error) bool {
	var certErr *tls.CertificateVerificationError
	var record tls.RecordHeaderError
	var alert tls.AlertError
	return errors.As(err, &certErr) || errors.As(err, &record) || errors.As(err, &alert)
}

func isTimeoutError(err error) bool {
	if err == nil {
		return false
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	return errors.Is(err, os.ErrDeadlineExceeded) || errors.Is(err, context.DeadlineExceeded)
}

func isHostUnreachable(err error) bool {
	return errors.Is(err, syscall.EHOSTUNREACH) || errors.Is(err, syscall.ENETUNREACH)
}

type connErrorKind int

const (
	connErrorGeneric connErrorKind = iota
	connErrorReadTimeout
	connErrorTLS
	connErrorHostUnreachable
)

func newConnectionError(kind connErrorKind, cause error) *ConnectionError {
	if cause == nil {
		cause = errors.New("connection failed")
	}
	// Keep the original error for errors.As, but omit user data from the URL in logs.
	detail := cause
	var requestErr *url.Error
	if errors.As(cause, &requestErr) && requestErr.Err != nil {
		detail = requestErr.Err
	}
	var message string
	switch kind {
	case connErrorReadTimeout:
		message = "read timeout: " + detail.Error()
	case connErrorTLS:
		message = "TLS error: " + detail.Error()
	case connErrorHostUnreachable:
		message = "host unreachable error: " + detail.Error()
	default:
		message = fmt.Sprintf("%T: %s", detail, detail.Error())
	}
	return &ConnectionError{Message: message, Cause: cause}
}

func retryableAPIError(method string, err error) bool {
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		return false
	}
	if apiErr.Status == 429 {
		return true
	}
	if method == http.MethodGet && (apiErr.Status == 502 || apiErr.Status == 503 || apiErr.Status == 504) {
		return true
	}
	return false
}

func backoffDelay(attempt int) time.Duration {
	const maxDelay = 10 * time.Second
	var base time.Duration
	if attempt >= 5 {
		base = maxDelay
	} else {
		base = time.Duration(float64(500*time.Millisecond) * math.Pow(2, float64(attempt)))
		if base > maxDelay {
			base = maxDelay
		}
	}
	jitter := rand.Float64() * 0.25
	delay := time.Duration(float64(base) * (1 + jitter))
	if delay > maxDelay {
		delay = maxDelay
	}
	return delay
}

func apiRetryDelay(err error, attempt int) time.Duration {
	var apiErr *APIError
	if errors.As(err, &apiErr) && apiErr.Status == 429 {
		return rateLimitDelay(err, attempt)
	}
	return backoffDelay(attempt)
}

func rateLimitDelay(err error, attempt int) time.Duration {
	const maxDelay = 10 * time.Second
	fallback := maxDelay
	if attempt < 4 {
		fallback = time.Duration(1<<uint(attempt)) * time.Second
	}
	var rateErr *RateLimitError
	if errors.As(err, &rateErr) && rateErr.ResetAt != nil {
		delay := time.Until(*rateErr.ResetAt)
		if delay > 0 {
			if delay > maxDelay {
				return maxDelay
			}
			return delay
		}
	}
	return fallback
}

func (t *Transport) wait(ctx context.Context, duration time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if t.pause != nil {
		t.pause(duration)
		return ctx.Err()
	}
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (t *Transport) decodeResponse(status int, headers map[string][]string, rawBody string, expect string) (*responseData, error) {
	if status < 200 || status > 299 {
		return nil, NewAPIErrorFromResponse(status, headers, []byte(rawBody))
	}
	body := scrubUTF8(rawBody)
	if strings.TrimSpace(body) == "" {
		return &responseData{status: status, headers: headers, body: body, data: nil}, nil
	}
	data, err := parseJSON(body)
	if err != nil {
		return nil, &APIError{
			Status:  status,
			Headers: headers,
			Body:    body,
			Errors:  make([]map[string]any, 0),
			Code:    nil,
			Message: fmt.Sprintf("Invalid JSON in response (HTTP %d)", status),
		}
	}
	if expect != "" && hasErrorBody(data, expect) {
		return nil, NewAPIErrorFromErrorBody(status, headers, []byte(body))
	}
	return &responseData{status: status, headers: headers, body: body, data: data}, nil
}

func hasErrorBody(data any, expect string) bool {
	if expect == "" {
		return false
	}
	obj, ok := data.(map[string]any)
	if !ok {
		return false
	}
	if _, exists := obj[expect]; exists {
		return false
	}
	rawErrors, exists := obj["errors"]
	if !exists {
		return false
	}
	switch value := rawErrors.(type) {
	case string:
		return strings.TrimSpace(value) != ""
	case []any:
		return len(value) > 0
	case map[string]any:
		return len(value) > 0
	default:
		return false
	}
}

func (t *Transport) objectRequest(ctx context.Context, spec requestSpec, marker string, unwrap bool) (map[string]any, error) {
	spec.expect = marker
	response, err := t.request(ctx, spec)
	if err != nil {
		return nil, err
	}
	result, err := unwrapObjectResponse(response, marker, unwrap)
	if err != nil {
		t.redactError(err)
	}
	return result, err
}

func unwrapObjectResponse(response *responseData, marker string, unwrap bool) (map[string]any, error) {
	if response.data == nil {
		return nil, nil
	}
	object, ok := response.data.(map[string]any)
	if !ok {
		return nil, unexpectedResponseError(response)
	}
	if unwrap {
		if value, exists := object[marker]; exists {
			if value == nil {
				return nil, nil
			}
			record, ok := value.(map[string]any)
			if !ok {
				return nil, unexpectedResponseError(response)
			}
			return record, nil
		}
	}
	return object, nil
}

func unexpectedResponseError(response *responseData) *APIError {
	return &APIError{
		Status:  response.status,
		Headers: response.headers,
		Body:    response.body,
		Errors:  make([]map[string]any, 0),
		Code:    nil,
		Message: fmt.Sprintf("Unexpected response body (HTTP %d)", response.status),
	}
}

func (t *Transport) listRequest(ctx context.Context, spec requestSpec, recordsKey string) (*Page, error) {
	spec.expect = recordsKey
	response, err := t.request(ctx, spec)
	if err != nil {
		return nil, err
	}
	return buildPage(t, response.data, recordsKey, spec.method, spec.bodyJSON, spec.hasBody), nil
}

func (t *Transport) resolveLink(link string) (string, error) {
	invalid := &Error{Message: "Invalid pagination link"}
	if link == "" || strings.Contains(link, "\\") || !hasValidPercentEscapes(link) {
		return "", invalid
	}
	for _, r := range link {
		if r < 0x20 || r == 0x7F || unicode.IsSpace(r) {
			return "", invalid
		}
	}
	parsed, err := url.Parse(link)
	if err != nil {
		return "", invalid
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "" && scheme != "http" && scheme != "https" {
		return "", invalid
	}
	if parsed.Opaque != "" {
		return "", invalid
	}
	if scheme != "" && parsed.Host == "" {
		return "", invalid
	}
	if parsed.Host != "" && !validAuthority(parsed.Host) {
		return "", invalid
	}
	path := parsed.EscapedPath()
	if t.basePath != "" {
		if path == t.basePath {
			path = "/"
		} else if strings.HasPrefix(path, t.basePath+"/") {
			path = strings.TrimPrefix(path, t.basePath)
		}
	}
	if path == "" {
		path = "/"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	if parsed.RawQuery != "" || parsed.ForceQuery {
		path += "?" + parsed.RawQuery
	}
	return path, nil
}

func (t *Transport) followLink(ctx context.Context, link, method string, bodyJSON []byte, hasBody bool, expect string) (*responseData, error) {
	path, err := t.resolveLink(link)
	if err != nil {
		return nil, err
	}
	if method == "" {
		method = http.MethodGet
	}
	spec := requestSpec{
		method:   method,
		path:     path,
		bodyJSON: bodyJSON,
		hasBody:  hasBody,
		expect:   expect,
	}
	return t.request(ctx, spec)
}

// writeObject encodes the payload once so safe retries reuse identical bytes.
func (r coreResource) writeObject(ctx context.Context, method, path string, body any, marker string, unwrap bool) (map[string]any, error) {
	data, err := json.Marshal(body)
	if err != nil {
		return nil, &ArgumentError{Message: "request body must be JSON serializable"}
	}
	return r.transport.objectRequest(ctx, requestSpec{method: method, path: path, bodyJSON: data, hasBody: true}, marker, unwrap)
}
