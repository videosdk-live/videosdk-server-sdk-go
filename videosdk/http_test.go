package videosdk

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestSendsRawAuthorizationHeader(t *testing.T) {
	c, reqs := newHarness(t, respond(map[string]any{"roomId": "r"}))
	_, err := c.Rooms.Create(context.Background(), RoomCreateParams{})
	mustNil(t, err)
	auth := lastReq(t, reqs).Header.Get("Authorization")
	if len(strings.Split(auth, ".")) != 3 {
		t.Fatalf("authorization should be a raw JWT, got %q", auth)
	}
	if strings.HasPrefix(auth, "Bearer ") {
		t.Fatal("authorization should not carry a Bearer prefix")
	}
}

func TestDefaultAndOverriddenBaseURL(t *testing.T) {
	c, reqs := newHarness(t, respond(map[string]any{"roomId": "r"}))
	_, err := c.Rooms.Get(context.Background(), "r1")
	mustNil(t, err)
	eq(t, lastReq(t, reqs).URL, "https://api.videosdk.live/v2/rooms/r1")

	c2, reqs2 := newHarness(t, respond(map[string]any{"roomId": "r"}), WithBaseURL("https://dev-api.videosdk.live"))
	_, err = c2.Rooms.Get(context.Background(), "r1")
	mustNil(t, err)
	eq(t, lastReq(t, reqs2).URL, "https://dev-api.videosdk.live/v2/rooms/r1")
}

func TestJSONBodyAndContentType(t *testing.T) {
	c, reqs := newHarness(t, respond(map[string]any{"roomId": "r"}))
	_, err := c.Rooms.Create(context.Background(), RoomCreateParams{CustomRoomID: String("x")})
	mustNil(t, err)
	req := lastReq(t, reqs)
	eq(t, req.Header.Get("Content-Type"), "application/json")
	eq(t, req.Body["customRoomId"].(string), "x")
}

func TestQueryStringBuilding(t *testing.T) {
	c, reqs := newHarness(t, respond(map[string]any{"pageInfo": map[string]any{}, "data": []any{}}))
	_, err := c.SIP.RoutingRules.List(context.Background(), SIPRoutingRuleListParams{
		ListParams: ListParams{Page: Int(2), PerPage: Int(5)},
		RuleIDs:    []string{"a", "b"},
		Type:       Ptr(SIPInbound),
	})
	mustNil(t, err)
	q := lastReq(t, reqs).Query
	eq(t, q.Get("page"), "2")
	eq(t, q.Get("perPage"), "5")
	eq(t, q.Get("ruleIds"), "a,b")
	eq(t, q.Get("type"), "inbound")
	if q.Has("search") {
		t.Fatal("unset filters should be omitted from the query string")
	}

	c2, reqs2 := newHarness(t, respond(map[string]any{"pageInfo": map[string]any{}, "data": []any{}}))
	_, err = c2.Recordings.List(context.Background(), RecordingListParams{WithTranscription: Bool(true)})
	mustNil(t, err)
	eq(t, lastReq(t, reqs2).Query.Get("withTranscription"), "true")
}

func TestTextResponse(t *testing.T) {
	c, _ := newHarness(t, func(*capturedRequest) mockResponse {
		return mockResponse{Text: "phone,status\n+1,done\n"}
	})
	csv, err := c.BatchCall.Records.Export(context.Background(), "b1", ExportBatchCallRecordsParams{})
	mustNil(t, err)
	eq(t, csv, "phone,status\n+1,done\n")
}

func TestNon2xxNormalizedError(t *testing.T) {
	c, _ := newHarness(t, func(*capturedRequest) mockResponse {
		return mockResponse{Status: 402, Body: map[string]any{"code": 402, "message": "Room not found."}}
	})
	_, err := c.Rooms.Get(context.Background(), "missing")
	if err == nil {
		t.Fatal("expected an error")
	}
	e, ok := AsError(err)
	if !ok {
		t.Fatalf("expected *Error, got %T", err)
	}
	eq(t, e.HTTPStatus, 402)
	eq(t, e.Message, "Room not found.")
}

func TestRetryPolicy(t *testing.T) {
	t.Run("GET retries on 5xx", func(t *testing.T) {
		c, reqs := newHarness(t, func(*capturedRequest) mockResponse {
			return mockResponse{Status: 500, Body: map[string]any{"message": "boom"}}
		}, WithMaxRetries(2))
		_, err := c.API.Get(context.Background(), "/x", nil)
		if err == nil {
			t.Fatal("expected an error after retries")
		}
		n := 0
		for _, r := range *reqs {
			if r.Path == "/x" {
				n++
			}
		}
		eq(t, n, 3)
	})

	t.Run("POST does not retry on 5xx", func(t *testing.T) {
		c, reqs := newHarness(t, func(*capturedRequest) mockResponse {
			return mockResponse{Status: 500, Body: map[string]any{}}
		}, WithMaxRetries(2))
		_, err := c.API.Post(context.Background(), "/x", nil)
		if err == nil {
			t.Fatal("expected an error")
		}
		eq(t, len(*reqs), 1)
	})

	t.Run("POST retries on 429", func(t *testing.T) {
		c, reqs := newHarness(t, func(*capturedRequest) mockResponse {
			return mockResponse{Status: 429, Body: map[string]any{}}
		}, WithMaxRetries(2))
		_, _ = c.API.Post(context.Background(), "/x", nil)
		eq(t, len(*reqs), 3)
	})

	t.Run("DELETE stops after success", func(t *testing.T) {
		n := 0
		c, reqs := newHarness(t, func(*capturedRequest) mockResponse {
			n++
			if n == 1 {
				return mockResponse{Status: 503, Body: map[string]any{}}
			}
			return mockResponse{Status: 200, Body: map[string]any{"message": "ok"}}
		}, WithMaxRetries(2))
		_, err := c.API.Delete(context.Background(), "/x", nil)
		mustNil(t, err)
		eq(t, len(*reqs), 2)
	})
}

func TestTimeout(t *testing.T) {
	blocking := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		<-req.Context().Done()
		return nil, req.Context().Err()
	})}
	c, err := NewClient(WithAPIKey("AK"), WithSecret("SK"), WithHTTPClient(blocking), WithRequestTimeout(50*time.Millisecond), WithMaxRetries(0))
	mustNil(t, err)
	_, err = c.API.Get(context.Background(), "/slow", nil)
	if !IsTimeout(err) {
		t.Fatalf("expected a timeout error, got %v", err)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
