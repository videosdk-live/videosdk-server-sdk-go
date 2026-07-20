package videosdk

import (
	"context"
	"testing"
)

func TestConnectors(t *testing.T) {
	c, reqs := newHarness(t, routes(map[string]mockResponse{
		"POST /v2/connectors":                {Body: map[string]any{"message": "ok", "data": map[string]any{"id": "cn1", "provider": "twilio", "webhookUrl": "https://x/hook"}}},
		"GET /v2/connectors":                 {Body: map[string]any{"message": "ok", "data": []any{map[string]any{"id": "cn1"}, map[string]any{"id": "cn2"}}}},
		"POST /v2/connectors/cn1/rotate-key": {Body: map[string]any{"message": "rotated", "data": map[string]any{"id": "cn1", "webhookUrl": "https://x/new"}}},
	}))
	created, err := c.Connectors.Create(context.Background(), CreateConnectorParams{Provider: ConnectorTwilio})
	mustNil(t, err)
	eq(t, created.WebhookURL, "https://x/hook")

	page, err := c.Connectors.List(context.Background())
	mustNil(t, err)
	eq(t, len(page.Data), 2)

	rotated, err := c.Connectors.RotateKey(context.Background(), "cn1")
	mustNil(t, err)
	eq(t, rotated.WebhookURL, "https://x/new")
	eq(t, lastReq(t, reqs).Path, "/v2/connectors/cn1/rotate-key")
}

func TestSocketIngress(t *testing.T) {
	c, _ := newHarness(t, respond(map[string]any{"message": "ok", "data": map[string]any{"wsUrl": "wss://ingest/videosdk?ref=vs_1", "expiresIn": 90}}))
	s, err := c.SocketIngress.Create(context.Background(), "r1", CreateSocketIngressParams{})
	mustNil(t, err)
	if s.WSURL == "" {
		t.Fatal("expected a wsUrl")
	}
	eq(t, s.ExpiresIn, 90)
	eq(t, s.Ref, "vs_1")
}

func TestResourcePool(t *testing.T) {
	c, reqs := newHarness(t, routes(map[string]mockResponse{
		"GET /v2/resource":          {Body: map[string]any{"pageInfo": map[string]any{"total": 2}, "data": []any{map[string]any{"id": "u1", "status": "idle"}}}},
		"POST /v2/resource/acquire": {Body: map[string]any{"success": true, "data": []any{map[string]any{"id": "u9", "status": "pending"}}}},
		"POST /v2/resource/release": {Body: map[string]any{"success": true, "data": []any{map[string]any{"id": "u9", "success": true, "msg": "released"}}}},
	}))
	page, err := c.ResourcePool.List(context.Background(), ListResourcesParams{})
	mustNil(t, err)
	eq(t, page.Total(), 2)

	acq, err := c.ResourcePool.Acquire(context.Background(), AcquireResourceParams{Type: ComposerRecording, WebhookURL: "https://x"})
	mustNil(t, err)
	eq(t, acq[0].ID, "u9")
	// The acquire body carries the composer type verbatim.
	var acquireReq *capturedRequest
	for _, r := range *reqs {
		if r.Path == "/v2/resource/acquire" {
			acquireReq = r
		}
	}
	if acquireReq == nil {
		t.Fatal("acquire request not captured")
	}
	eq(t, acquireReq.Body["type"].(string), "recording")

	rel, err := c.ResourcePool.Release(context.Background(), []string{"u9"})
	mustNil(t, err)
	eq(t, rel[0].Success, true)
	ids, _ := lastReq(t, reqs).Body["ids"].([]any)
	eq(t, len(ids), 1)
}
