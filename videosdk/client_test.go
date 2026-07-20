package videosdk

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

func TestNewClientRequiresCredentials(t *testing.T) {
	t.Setenv("VIDEOSDK_API_KEY", "")
	t.Setenv("VIDEOSDK_SECRET", "")
	if _, err := NewClient(); err == nil {
		t.Fatal("expected a configuration error without credentials")
	} else if !kindIs(err, KindConfiguration) {
		t.Fatalf("expected a configuration error, got %v", err)
	}
}

func TestClientExposesResourceNamespaces(t *testing.T) {
	c, _ := newHarness(t, respond(map[string]any{}))
	if c.Rooms == nil || c.Sessions == nil || c.Participants == nil || c.Recordings == nil ||
		c.HLS == nil || c.RTMP == nil || c.Transcodings == nil || c.Transcription == nil ||
		c.WHIP == nil || c.WHEP == nil || c.SocketIngress == nil || c.SIP == nil ||
		c.Agents == nil || c.BatchCall == nil || c.Connectors == nil || c.ResourcePool == nil ||
		c.Webhooks == nil {
		t.Fatal("a top-level resource namespace is nil")
	}
	if c.Recordings.Participant == nil || c.Recordings.Track == nil ||
		c.Recordings.Composite == nil || c.Recordings.Merge == nil {
		t.Fatal("a recordings sub-resource is nil")
	}
	if c.SIP.Trunks.Inbound == nil || c.SIP.Trunks.Outbound == nil || c.SIP.Calls == nil ||
		c.SIP.RoutingRules == nil || c.SIP.PhoneNumbers == nil || c.SIP.Webhooks == nil {
		t.Fatal("a SIP sub-resource is nil")
	}
	if c.Agents.Deployment == nil || c.BatchCall.Records == nil {
		t.Fatal("a nested sub-resource is nil")
	}
}

func TestClientReusesCachedToken(t *testing.T) {
	c, reqs := newHarness(t, respond(map[string]any{"roomId": "r"}))
	_, err := c.Rooms.Get(context.Background(), "a")
	mustNil(t, err)
	_, err = c.Rooms.Get(context.Background(), "b")
	mustNil(t, err)
	s := *reqs
	eq(t, s[0].Header.Get("Authorization"), s[1].Header.Get("Authorization"))
}

func TestClientGenerateToken(t *testing.T) {
	c, _ := newHarness(t, respond(map[string]any{}))
	tok, err := c.GenerateToken()
	mustNil(t, err)
	if len(strings.Split(tok, ".")) != 3 {
		t.Fatal("GenerateToken should return a 3-part JWT")
	}
}

func TestClientUsesStaticTokenVerbatim(t *testing.T) {
	reqs := &[]*capturedRequest{}
	transport := &mockTransport{responder: respond(map[string]any{}), requests: reqs}
	c, err := NewClient(
		WithToken("aaa.bbb.ccc"),
		WithHTTPClient(&http.Client{Transport: transport}),
		WithMaxRetries(0),
	)
	mustNil(t, err)

	_, err = c.Rooms.Get(context.Background(), "x")
	mustNil(t, err)
	eq(t, lastReq(t, reqs).Header.Get("Authorization"), "aaa.bbb.ccc")

	if _, err := c.GenerateToken(); err == nil {
		t.Fatal("GenerateToken should fail without an API key and secret")
	}
}

func TestClientEscapeHatch(t *testing.T) {
	c, reqs := newHarness(t, respond(map[string]any{"regions": []any{}}))
	_, err := c.API.Get(context.Background(), "/v2/regions", nil)
	mustNil(t, err)
	eq(t, lastReq(t, reqs).Path, "/v2/regions")
	eq(t, lastReq(t, reqs).Method, "GET")
}
