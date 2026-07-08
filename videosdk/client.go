package videosdk

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// DefaultBaseURL is the production API endpoint.
const DefaultBaseURL = "https://api.videosdk.live"

// Version is the SDK version, reported in the User-Agent header of every request.
const Version = "0.1.0"

// userAgent identifies the SDK (and Go runtime) to the API. Override per client
// with WithHeader("User-Agent", ...).
var userAgent = "videosdk-go/" + Version + " " + runtime.Version()

const (
	defaultTimeout     = 30 * time.Second
	defaultMaxRetries  = 2
	tokenRefreshBuffer = 60 * time.Second
	maxBackoff         = 8 * time.Second
)

// Client is the VideoSDK server SDK client. Construct it with [NewClient].
// Credentials fall back to the VIDEOSDK_API_KEY / VIDEOSDK_SECRET_KEY env vars.
//
// The client mints and attaches the API token for its own requests automatically —
// you never hand-roll a JWT or set the Authorization header. It is safe for
// concurrent use by multiple goroutines.
type Client struct {
	cfg        requestConfig
	baseURL    string
	canRefresh bool

	mu          sync.Mutex
	cachedToken string
	cachedExp   int64

	// API is the raw HTTP escape hatch (client.API.Get/Post/…) with auth + retries applied.
	API APIFacade

	// Rooms is the rooms (meetings) API.
	Rooms *RoomsResource
	// Sessions is the sessions & participants API.
	Sessions *SessionsResource
	// Participants is a room-scoped view of a room's live participants.
	Participants *ParticipantsResource
	// Recordings is the recordings API (room / participant / track / composite / merge).
	Recordings *RecordingsResource
	// HLS is the HLS API.
	HLS *HLSResource
	// RTMP is the RTMP-out (livestream) API.
	RTMP *RTMPResource
	// SIP is the SIP / telephony API (gateways, routing rules, phone numbers, calls, webhooks).
	SIP *SIPResource
	// Transcription is the transcription API (Transcription.Realtime for live transcription).
	Transcription *TranscriptionResource
	// WHIP is the WHIP ingress builder (WebRTC-HTTP publish into a room).
	WHIP *WhipResource
	// WHEP is the WHEP egress builder (WebRTC pull from a room).
	WHEP *WhepResource
	// SocketIngress streams media/data frames into a room over a single-use WebSocket.
	SocketIngress *SocketIngressResource
	// Agents is the AI Agents API — dispatch agents and manage cloud deployments.
	Agents *AgentsResource
	// BatchCalls is the batch-calls API — bulk outbound phone campaigns.
	BatchCalls *BatchCallsResource
	// Connectors is the telephony connectors API.
	Connectors *ConnectorsResource
	// ResourcePool is the resource-pool API — pre-acquire composition units (Enterprise).
	ResourcePool *ResourcePoolResource
	// Transcodings is the transcoding API — post-process recordings and HLS into files.
	Transcodings *TranscodingsResource
	// AlertRules is the alert-rules API (with Channels and Metrics).
	// AlertRules *AlertRulesResource
	// Incidents is the incidents API.
	// Incidents *IncidentsResource
	// Webhooks verifies inbound webhook signatures.
	// Webhooks *WebhooksResource
}

// NewClient constructs a client from the given options. It requires either a
// static token (via [WithToken]) or both an API key and secret (via [WithAPIKey]
// / [WithSecret] or the VIDEOSDK_API_KEY / VIDEOSDK_SECRET_KEY env vars).
func NewClient(opts ...RequestOption) (*Client, error) {
	cfg := requestConfig{
		maxRetries: defaultMaxRetries,
		timeout:    defaultTimeout,
		headers:    http.Header{},
	}
	for _, o := range opts {
		o(&cfg)
	}

	if cfg.apiKey == "" {
		cfg.apiKey = os.Getenv("VIDEOSDK_API_KEY")
	}
	if cfg.secret == "" {
		cfg.secret = os.Getenv("VIDEOSDK_SECRET_KEY")
	}
	if cfg.baseURL == "" {
		if b := os.Getenv("VIDEOSDK_API_ENDPOINT"); b != "" {
			cfg.baseURL = b
		} else {
			cfg.baseURL = DefaultBaseURL
		}
	}
	if cfg.httpClient == nil {
		cfg.httpClient = &http.Client{}
	}

	if cfg.staticToken == "" && (cfg.apiKey == "" || cfg.secret == "") {
		return nil, newConfigError(
			"NewClient requires either a token (WithToken), or both an API key and secret " +
				"(WithAPIKey/WithSecret, or the VIDEOSDK_API_KEY / VIDEOSDK_SECRET_KEY env vars)")
	}

	c := &Client{
		cfg:        cfg,
		baseURL:    strings.TrimRight(cfg.baseURL, "/"),
		canRefresh: cfg.apiKey != "" && cfg.secret != "",
	}
	if cfg.staticToken != "" {
		c.cachedToken = cfg.staticToken
		if claims, err := DecodeToken(cfg.staticToken); err == nil {
			c.cachedExp = claims.ExpiresAt
		}
	}
	c.API = APIFacade{c: c}
	c.Rooms = &RoomsResource{client: c}
	c.Sessions = &SessionsResource{client: c}
	c.Participants = &ParticipantsResource{client: c}
	c.Recordings = newRecordingsResource(c)
	c.HLS = &HLSResource{client: c}
	c.RTMP = &RTMPResource{client: c}
	c.SIP = newSIPResource(c)
	c.Transcription = &TranscriptionResource{Realtime: &RealtimeTranscriptionResource{client: c}}
	c.WHIP = &WhipResource{client: c}
	c.WHEP = &WhepResource{client: c}
	c.SocketIngress = &SocketIngressResource{client: c}
	c.Agents = &AgentsResource{client: c}
	c.BatchCalls = &BatchCallsResource{client: c}
	c.Connectors = &ConnectorsResource{client: c}
	c.ResourcePool = &ResourcePoolResource{client: c}
	c.Transcodings = &TranscodingsResource{client: c}
	// c.AlertRules = newAlertRulesResource(c)
	// c.Incidents = &IncidentsResource{client: c}
	// c.Webhooks = &WebhooksResource{client: c, pinnedKey: cfg.webhookPublicKey}
	return c, nil
}

// BaseURL returns the resolved API endpoint.
func (c *Client) BaseURL() string { return c.baseURL }

/* ------------------------------- tokens ------------------------------- */

// GenerateToken mints a fresh management token from the client's credentials,
// applying any configured token options.
func (c *Client) GenerateToken() (string, error) {
	if c.cfg.apiKey == "" || c.cfg.secret == "" {
		return "", newConfigError("GenerateToken requires the client to be constructed with an API key and secret")
	}
	to := c.cfg.tokenOptions
	return GenerateToken(GenerateTokenParams{
		APIKey:      c.cfg.apiKey,
		SecretKey:   c.cfg.secret,
		Permissions: to.Permissions,
		Roles:       to.Roles,
		Version:     to.Version,
		ExpiresIn:   to.ExpiresIn,
	})
}

// AccessToken starts building an access token (fluent). It defaults to a
// participant token (roles ["rtc"]); call [AccessTokenBuilder.ForAPI] for a
// management token.
func (c *Client) AccessToken() (*AccessTokenBuilder, error) {
	if c.cfg.apiKey == "" || c.cfg.secret == "" {
		return nil, newConfigError("AccessToken requires the client to be constructed with an API key and secret")
	}
	return &AccessTokenBuilder{
		apiKey: c.cfg.apiKey,
		secret: c.cfg.secret,
		roles:  []string{"rtc"},
		ttl:    c.cfg.tokenOptions.ExpiresIn,
	}, nil
}

// VerifyToken verifies a token against the client's secret and returns its claims.
func (c *Client) VerifyToken(token string) (*TokenClaims, error) {
	if c.cfg.secret == "" {
		return nil, newConfigError("VerifyToken requires the client to be constructed with a secret")
	}
	return VerifyToken(token, c.cfg.secret)
}

// mintAPIToken mints a short-lived API-scoped token (roles ["crawler"]), used to
// authorize WHIP/WHEP publish/play. A zero ttl defaults to 1h.
func (c *Client) mintAPIToken(ttl time.Duration) (string, error) {
	b, err := c.AccessToken()
	if err != nil {
		return "", err
	}
	if ttl <= 0 {
		ttl = time.Hour
	}
	return b.ForAPI().ExpiresIn(ttl).ToJWT()
}

func (c *Client) resolveToken() (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now().Unix()
	buffer := int64(tokenRefreshBuffer / time.Second)
	if c.cachedToken != "" && (c.cachedExp == 0 || c.cachedExp-buffer > now) {
		return c.cachedToken, nil
	}
	if !c.canRefresh {
		if c.cachedToken != "" {
			return c.cachedToken, nil // static token, possibly expired — let the API decide
		}
		return "", newConfigError("no token available and the client cannot generate one")
	}

	token, err := c.GenerateToken()
	if err != nil {
		return "", err
	}
	c.cachedToken = token
	if claims, err := DecodeToken(token); err == nil {
		c.cachedExp = claims.ExpiresAt
	}
	return token, nil
}

/* ------------------------------ execution ------------------------------ */

// callOptions describes one request the SDK issues internally.
type callOptions struct {
	query   url.Values
	body    any
	rawBody []byte
	headers map[string]string
	expect  string // "json" (default), "text", or "none"
}

func isIdempotent(method string) bool {
	switch strings.ToUpper(method) {
	case http.MethodGet, http.MethodPut, http.MethodDelete, http.MethodHead, http.MethodOptions:
		return true
	default:
		return false
	}
}

func shouldRetry(err error, idempotent bool) bool {
	e, ok := AsError(err)
	if !ok {
		return false
	}
	if e.HTTPStatus == 429 {
		return true // server rejected before processing — safe to retry any method
	}
	if !idempotent {
		return false // a timeout/5xx on a POST/PATCH may already have applied server-side
	}
	if e.HTTPStatus == 0 {
		return e.Kind == KindGeneric || e.Kind == KindTimeout // network / timeout
	}
	return e.HTTPStatus >= 500
}

// backoffFunc computes the retry delay for an attempt. It is a package var so
// tests can replace it with a no-op; production uses exponential backoff + jitter.
var backoffFunc = defaultBackoff

func defaultBackoff(attempt int) time.Duration {
	base := time.Duration(1<<attempt) * time.Second
	if base > maxBackoff {
		base = maxBackoff
	}
	return base + time.Duration(rand.Intn(250))*time.Millisecond
}

// do issues a request with retries and returns the raw response body (nil for a
// 204 / expect:"none"). 429 is always retried; network/5xx only for idempotent
// methods — retrying a POST/PATCH could duplicate a side effect.
func (c *Client) do(ctx context.Context, method, path string, o *callOptions, opts []RequestOption) ([]byte, error) {
	if o == nil {
		o = &callOptions{}
	}
	rc := c.cfg.clone()
	for _, opt := range opts {
		opt(&rc)
	}
	idempotent := isIdempotent(method)

	for attempt := 0; ; attempt++ {
		raw, err := c.attempt(ctx, method, path, o, &rc)
		if err == nil {
			return raw, nil
		}
		if !shouldRetry(err, idempotent) || attempt >= rc.maxRetries {
			return nil, err
		}
		// Honor the server's Retry-After cooldown on a 429; otherwise back off.
		delay := backoffFunc(attempt)
		if e, ok := AsError(err); ok && e.HTTPStatus == http.StatusTooManyRequests && e.RetryAfter > 0 {
			delay = e.RetryAfter
		}
		select {
		case <-time.After(delay):
		case <-ctx.Done():
			return nil, ctxError(ctx, method, path)
		}
	}
}

func (c *Client) attempt(ctx context.Context, method, path string, o *callOptions, rc *requestConfig) ([]byte, error) {
	token, err := c.resolveToken()
	if err != nil {
		return nil, err
	}

	u := c.baseURL + ensureLeadingSlash(path)
	if o.query != nil {
		if q := o.query.Encode(); q != "" {
			u += "?" + q
		}
	}

	var body []byte
	isJSONBody := false
	switch {
	case o.rawBody != nil:
		body = o.rawBody
	case o.body != nil:
		body, err = json.Marshal(o.body)
		if err != nil {
			return nil, &Error{Kind: KindGeneric, Message: "failed to encode request body: " + err.Error(), Method: method, Path: path, cause: err}
		}
		isJSONBody = true
	}

	reqCtx := ctx
	var cancel context.CancelFunc
	if rc.timeout > 0 {
		reqCtx, cancel = context.WithTimeout(ctx, rc.timeout)
		defer cancel()
	}

	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(reqCtx, method, u, reader)
	if err != nil {
		return nil, newNetworkError(method, path, err)
	}

	req.Header.Set("Authorization", token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)
	for k, vs := range rc.headers {
		for _, v := range vs {
			req.Header.Set(k, v)
		}
	}
	for k, v := range o.headers {
		req.Header.Set(k, v)
	}
	if isJSONBody && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := rc.httpClient.Do(req)
	if err != nil {
		// Caller cancellation/deadline surfaces as a context error.
		if ctx.Err() != nil {
			return nil, ctxError(ctx, method, path)
		}
		// Our own per-request timeout fired.
		if reqCtx.Err() != nil {
			return nil, newTimeoutError(method, path, err, int(rc.timeout/time.Millisecond))
		}
		return nil, newNetworkError(method, path, err)
	}
	defer resp.Body.Close()

	respBody, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		if reqCtx.Err() != nil && ctx.Err() == nil {
			return nil, newTimeoutError(method, path, readErr, int(rc.timeout/time.Millisecond))
		}
		return nil, newNetworkError(method, path, readErr)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		apiErr := normalizeAPIError(resp.StatusCode, parseMaybeJSON(respBody), method, path, readRequestID(resp))
		if resp.StatusCode == http.StatusTooManyRequests {
			apiErr.RetryAfter = parseRetryAfter(resp.Header.Get("Retry-After"))
		}
		return nil, apiErr
	}
	if o.expect == "none" || resp.StatusCode == http.StatusNoContent {
		return nil, nil
	}
	return respBody, nil
}

func ctxError(ctx context.Context, method, path string) error {
	err := ctx.Err()
	if errors.Is(err, context.DeadlineExceeded) {
		return &Error{Kind: KindTimeout, Message: "request deadline exceeded", Method: method, Path: path, cause: err}
	}
	return &Error{Kind: KindGeneric, Message: "request cancelled", Method: method, Path: path, cause: err}
}

func ensureLeadingSlash(path string) string {
	if strings.HasPrefix(path, "/") {
		return path
	}
	return "/" + path
}

// parseMaybeJSON parses body as JSON, falling back to the raw string for
// empty/non-JSON bodies (so the error normalizer can read a plain-text message).
func parseMaybeJSON(body []byte) any {
	if len(bytes.TrimSpace(body)) == 0 {
		return nil
	}
	var v any
	if err := json.Unmarshal(body, &v); err != nil {
		return string(body)
	}
	return v
}

// parseRetryAfter parses a Retry-After header value (delta-seconds or an
// HTTP-date) into a duration, or 0 if absent/unparseable.
func parseRetryAfter(v string) time.Duration {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0
	}
	if secs, err := strconv.Atoi(v); err == nil {
		if secs <= 0 {
			return 0
		}
		return time.Duration(secs) * time.Second
	}
	if t, err := http.ParseTime(v); err == nil {
		if d := time.Until(t); d > 0 {
			return d
		}
	}
	return 0
}

// putBinary uploads raw bytes to an absolute URL (e.g. an S3/GCS presigned URL)
// with PUT and the given Content-Type — and NO Authorization header, since the
// presigned URL carries its own signature. It retries idempotently on network/5xx.
func (c *Client) putBinary(ctx context.Context, rawURL string, body []byte, contentType string) error {
	for attempt := 0; ; attempt++ {
		err := c.attemptPut(ctx, rawURL, body, contentType)
		if err == nil {
			return nil
		}
		if !shouldRetry(err, true) || attempt >= c.cfg.maxRetries {
			return err
		}
		select {
		case <-time.After(backoffFunc(attempt)):
		case <-ctx.Done():
			return ctxError(ctx, http.MethodPut, safeURLPath(rawURL))
		}
	}
}

func (c *Client) attemptPut(ctx context.Context, rawURL string, body []byte, contentType string) error {
	path := safeURLPath(rawURL) // keep the presigned signature out of errors
	reqCtx := ctx
	var cancel context.CancelFunc
	if c.cfg.timeout > 0 {
		reqCtx, cancel = context.WithTimeout(ctx, c.cfg.timeout)
		defer cancel()
	}
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPut, rawURL, bytes.NewReader(body))
	if err != nil {
		return newNetworkError(http.MethodPut, path, err)
	}
	req.Header.Set("Content-Type", contentType)

	resp, err := c.cfg.httpClient.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctxError(ctx, http.MethodPut, path)
		}
		if reqCtx.Err() != nil {
			return newTimeoutError(http.MethodPut, path, err, int(c.cfg.timeout/time.Millisecond))
		}
		return newNetworkError(http.MethodPut, path, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return &Error{
			Kind:       kindForStatus(resp.StatusCode),
			Code:       "upload_failed",
			HTTPStatus: resp.StatusCode,
			Method:     http.MethodPut,
			Path:       path,
			Message:    fmt.Sprintf("uploading the file to storage failed (HTTP %d)", resp.StatusCode),
			Details:    parseMaybeJSON(respBody),
		}
	}
	return nil
}

// safeURLPath strips the query string (which carries the presigned signature).
func safeURLPath(rawURL string) string {
	if i := strings.IndexByte(rawURL, '?'); i >= 0 {
		return rawURL[:i]
	}
	return rawURL
}

func readRequestID(resp *http.Response) string {
	for _, name := range []string{"x-request-id", "request-id", "x-amzn-requestid", "x-amz-request-id"} {
		if v := resp.Header.Get(name); v != "" {
			return v
		}
	}
	return ""
}

/* ------------------- typed executors used by resources ------------------- */

// doJSON issues a request and decodes the JSON response into T.
func doJSON[T any](ctx context.Context, c *Client, method, path string, o *callOptions, opts ...RequestOption) (T, error) {
	var zero T
	raw, err := c.do(ctx, method, path, o, opts)
	if err != nil {
		return zero, err
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return zero, nil
	}
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		return zero, &Error{Kind: KindGeneric, Message: "failed to decode response: " + err.Error(), Method: method, Path: path, cause: err}
	}
	return v, nil
}

// doJSONPtr is like [doJSON] but returns a pointer to the decoded value (nil on error).
func doJSONPtr[T any](ctx context.Context, c *Client, method, path string, o *callOptions, opts ...RequestOption) (*T, error) {
	v, err := doJSON[T](ctx, c, method, path, o, opts...)
	if err != nil {
		return nil, err
	}
	return &v, nil
}

// doDataJSON issues a request and decodes the `data` field of a {data: T} envelope.
func doDataJSON[T any](ctx context.Context, c *Client, method, path string, o *callOptions, opts ...RequestOption) (*T, error) {
	raw, err := c.do(ctx, method, path, o, opts)
	if err != nil {
		return nil, err
	}
	var env struct {
		Data T `json:"data"`
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return &env.Data, nil
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, &Error{Kind: KindGeneric, Message: "failed to decode response: " + err.Error(), Method: method, Path: path, cause: err}
	}
	return &env.Data, nil
}

// doMessage issues a request and returns a string confirmation. It mirrors the
// server's message endpoints: a JSON-string body ("...") is unquoted; anything
// else is returned as raw text.
func doMessage(ctx context.Context, c *Client, method, path string, o *callOptions, opts ...RequestOption) (string, error) {
	raw, err := c.do(ctx, method, path, o, opts)
	if err != nil {
		return "", err
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return "", nil
	}
	if trimmed[0] == '"' {
		var s string
		if json.Unmarshal(trimmed, &s) == nil {
			return s, nil
		}
	}
	return string(trimmed), nil
}

// doWrappedJSON issues a request and decodes a single-key envelope {wrapKey: T}.
func doWrappedJSON[T any](ctx context.Context, c *Client, method, path, wrapKey string, o *callOptions, opts ...RequestOption) (*T, error) {
	raw, err := c.do(ctx, method, path, o, opts)
	if err != nil {
		return nil, err
	}
	var v T
	if len(bytes.TrimSpace(raw)) == 0 {
		return &v, nil
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, &Error{Kind: KindGeneric, Message: "failed to decode response: " + err.Error(), Method: method, Path: path, cause: err}
	}
	if inner, ok := m[wrapKey]; ok {
		if err := json.Unmarshal(inner, &v); err != nil {
			return nil, &Error{Kind: KindGeneric, Message: "failed to decode response: " + err.Error(), Method: method, Path: path, cause: err}
		}
	}
	return &v, nil
}

// doText issues a request and returns the raw response body as text (e.g. CSV).
func doText(ctx context.Context, c *Client, method, path string, o *callOptions, opts ...RequestOption) (string, error) {
	if o == nil {
		o = &callOptions{}
	}
	o.expect = "text"
	raw, err := c.do(ctx, method, path, o, opts)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// doNone issues a request that ignores the response body.
func doNone(ctx context.Context, c *Client, method, path string, o *callOptions, opts ...RequestOption) error {
	if o == nil {
		o = &callOptions{}
	}
	o.expect = "none"
	_, err := c.do(ctx, method, path, o, opts)
	return err
}

/* ---------------------------- raw escape hatch ---------------------------- */

// RawRequest configures a raw [APIFacade] call.
type RawRequest struct {
	Query   url.Values
	Body    any
	Headers map[string]string
	// Expect is "json" (default), "text", or "none".
	Expect string
}

// Request calls any endpoint with an arbitrary HTTP method (auth + retries
// applied), returning the undecoded JSON response. For the common verbs,
// client.API.{Get,Post,Put,Patch,Delete} reads better.
func (c *Client) Request(ctx context.Context, method, path string, p *RawRequest, opts ...RequestOption) (json.RawMessage, error) {
	return c.API.call(ctx, strings.ToUpper(method), path, p, opts)
}

// APIFacade is the raw HTTP escape hatch, reachable as client.API. Each method
// applies auth + retries and returns the undecoded JSON response.
type APIFacade struct{ c *Client }

func (a APIFacade) call(ctx context.Context, method, path string, p *RawRequest, opts []RequestOption) (json.RawMessage, error) {
	o := &callOptions{}
	if p != nil {
		o.query = p.Query
		o.body = p.Body
		o.headers = p.Headers
		o.expect = p.Expect
	}
	raw, err := a.c.do(ctx, method, path, o, opts)
	return json.RawMessage(raw), err
}

// Get issues a raw GET.
func (a APIFacade) Get(ctx context.Context, path string, p *RawRequest, opts ...RequestOption) (json.RawMessage, error) {
	return a.call(ctx, http.MethodGet, path, p, opts)
}

// Post issues a raw POST.
func (a APIFacade) Post(ctx context.Context, path string, p *RawRequest, opts ...RequestOption) (json.RawMessage, error) {
	return a.call(ctx, http.MethodPost, path, p, opts)
}

// Put issues a raw PUT.
func (a APIFacade) Put(ctx context.Context, path string, p *RawRequest, opts ...RequestOption) (json.RawMessage, error) {
	return a.call(ctx, http.MethodPut, path, p, opts)
}

// Patch issues a raw PATCH.
func (a APIFacade) Patch(ctx context.Context, path string, p *RawRequest, opts ...RequestOption) (json.RawMessage, error) {
	return a.call(ctx, http.MethodPatch, path, p, opts)
}

// Delete issues a raw DELETE.
func (a APIFacade) Delete(ctx context.Context, path string, p *RawRequest, opts ...RequestOption) (json.RawMessage, error) {
	return a.call(ctx, http.MethodDelete, path, p, opts)
}
