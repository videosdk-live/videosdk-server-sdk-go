package videosdk

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

// TestMain disables retry backoff so retry tests run instantly.
func TestMain(m *testing.M) {
	backoffFunc = func(int) time.Duration { return 0 }
	os.Exit(m.Run())
}

// capturedRequest is one request seen by the mock transport.
type capturedRequest struct {
	Method  string
	URL     string
	Path    string
	Query   url.Values
	Header  http.Header
	RawBody []byte
	// Body is the JSON-decoded request body when it is a JSON object.
	Body map[string]any
}

// mockResponse is what the mock transport returns for a request.
type mockResponse struct {
	Status int
	Body   any    // JSON-encoded into the response
	Text   string // raw text body; takes precedence over Body when non-empty
}

type responder func(*capturedRequest) mockResponse

type mockTransport struct {
	responder responder
	requests  *[]*capturedRequest
}

func (t *mockTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	var raw []byte
	if req.Body != nil {
		raw, _ = io.ReadAll(req.Body)
	}
	cr := &capturedRequest{
		Method:  req.Method,
		URL:     req.URL.String(),
		Path:    req.URL.Path,
		Query:   req.URL.Query(),
		Header:  req.Header.Clone(),
		RawBody: raw,
	}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &cr.Body)
	}
	*t.requests = append(*t.requests, cr)

	resp := t.responder(cr)
	status := resp.Status
	if status == 0 {
		status = 200
	}
	var payload string
	switch {
	case resp.Text != "":
		payload = resp.Text
	case resp.Body != nil:
		b, _ := json.Marshal(resp.Body)
		payload = string(b)
	}
	return &http.Response{
		StatusCode: status,
		Body:       io.NopCloser(strings.NewReader(payload)),
		Header:     make(http.Header),
	}, nil
}

// newHarness builds a client backed by a mock transport and returns it plus the
// captured-request slice (newest last). Retries are off by default.
func newHarness(t *testing.T, r responder, opts ...RequestOption) (*Client, *[]*capturedRequest) {
	t.Helper()
	reqs := &[]*capturedRequest{}
	transport := &mockTransport{responder: r, requests: reqs}
	base := []RequestOption{
		WithAPIKey("AK"),
		WithSecret("SK"),
		WithHTTPClient(&http.Client{Transport: transport}),
		WithMaxRetries(0),
	}
	c, err := NewClient(append(base, opts...)...)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c, reqs
}

// routes builds a responder that dispatches on "METHOD /path" (or "/path"),
// 404-ing anything unmatched.
func routes(m map[string]mockResponse) responder {
	return func(r *capturedRequest) mockResponse {
		if resp, ok := m[r.Method+" "+r.Path]; ok {
			return resp
		}
		if resp, ok := m[r.Path]; ok {
			return resp
		}
		return mockResponse{Status: 404, Body: map[string]any{"message": "no mock route for " + r.Method + " " + r.Path}}
	}
}

// respond builds a responder that returns the same JSON body for every request.
func respond(body any) responder {
	return func(*capturedRequest) mockResponse { return mockResponse{Body: body} }
}

func lastReq(t *testing.T, reqs *[]*capturedRequest) *capturedRequest {
	t.Helper()
	s := *reqs
	if len(s) == 0 {
		t.Fatal("no request captured")
	}
	return s[len(s)-1]
}

func eq[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func mustNil(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
