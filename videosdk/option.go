package videosdk

import (
	"net/http"
	"time"
)

// TokenOptions customizes the claims/expiry of the tokens the client mints for
// its own requests. The API key and secret come from the client credentials.
type TokenOptions struct {
	Permissions []string
	Roles       []string
	Version     *int
	ExpiresIn   time.Duration
}

// requestConfig holds every client-level and per-request setting. Client-level
// options are applied in [NewClient]; per-request options override a copy of them.
type requestConfig struct {
	apiKey           string
	secret           string
	baseURL          string
	staticToken      string
	httpClient       *http.Client
	maxRetries       int
	timeout          time.Duration
	headers          http.Header
	tokenOptions     TokenOptions
	webhookPublicKey string
}

func (c requestConfig) clone() requestConfig {
	cp := c
	cp.headers = c.headers.Clone()
	if cp.headers == nil {
		cp.headers = http.Header{}
	}
	return cp
}

// RequestOption configures the client (in [NewClient]) or an individual request.
type RequestOption func(*requestConfig)

// WithAPIKey sets the project API key. Falls back to the VIDEOSDK_API_KEY env var.
func WithAPIKey(apiKey string) RequestOption {
	return func(c *requestConfig) { c.apiKey = apiKey }
}

// WithSecret sets the project secret. Falls back to the VIDEOSDK_SECRET_KEY env var.
func WithSecret(secret string) RequestOption {
	return func(c *requestConfig) { c.secret = secret }
}

// WithBaseURL overrides the API endpoint (default https://api.videosdk.live).
// Falls back to the VIDEOSDK_API_ENDPOINT env var.
func WithBaseURL(baseURL string) RequestOption {
	return func(c *requestConfig) { c.baseURL = baseURL }
}

// WithToken supplies a pre-generated token used verbatim. When set, the client
// won't auto-refresh; supply an API key + secret instead for long-lived use.
func WithToken(token string) RequestOption {
	return func(c *requestConfig) { c.staticToken = token }
}

// WithHTTPClient sets a custom *http.Client (for proxies, transports, or tests).
func WithHTTPClient(hc *http.Client) RequestOption {
	return func(c *requestConfig) { c.httpClient = hc }
}

// WithMaxRetries sets the maximum retries for network errors / 429 / 5xx (default 2).
func WithMaxRetries(n int) RequestOption {
	return func(c *requestConfig) { c.maxRetries = n }
}

// WithRequestTimeout sets the per-request timeout (default 30s).
func WithRequestTimeout(d time.Duration) RequestOption {
	return func(c *requestConfig) { c.timeout = d }
}

// WithHeader adds (or replaces) a header sent on every request.
func WithHeader(key, value string) RequestOption {
	return func(c *requestConfig) {
		if c.headers == nil {
			c.headers = http.Header{}
		}
		c.headers.Set(key, value)
	}
}

// WithTokenOptions sets the claims/expiry used for auto-generated tokens.
func WithTokenOptions(opts TokenOptions) RequestOption {
	return func(c *requestConfig) { c.tokenOptions = opts }
}

// WithWebhookPublicKey pins the RSA public key (PEM) used by webhook verification,
// skipping the network fetch.
func WithWebhookPublicKey(pem string) RequestOption {
	return func(c *requestConfig) { c.webhookPublicKey = pem }
}
