package videosdk

import (
	"context"
	"strings"
	"testing"
)

func TestSIPTrunks(t *testing.T) {
	c, reqs := newHarness(t, routes(map[string]mockResponse{
		"POST /v2/sip/inbound-gateways":      {Status: 201, Body: map[string]any{"id": "g1", "name": "in"}},
		"POST /v2/sip/outbound-gateways":     {Status: 201, Body: map[string]any{"id": "g2", "name": "out"}},
		"DELETE /v2/sip/inbound-gateways/g1": {Body: map[string]any{"message": "Gateway deleted successfully"}},
	}))
	in, err := c.SIP.Trunks.Inbound.Create(context.Background(), CreateInboundTrunkParams{Name: "in", Numbers: []string{"+1"}})
	mustNil(t, err)
	eq(t, in.ID, "g1")

	out, err := c.SIP.Trunks.Outbound.Create(context.Background(), CreateOutboundTrunkParams{Name: "out", Numbers: []string{"+1"}, Address: "sip.telnyx.com"})
	mustNil(t, err)
	eq(t, out.ID, "g2")
	eq(t, lastReq(t, reqs).Body["address"].(string), "sip.telnyx.com")

	del, err := c.SIP.Trunks.Inbound.Delete(context.Background(), "g1")
	mustNil(t, err)
	if !strings.Contains(del.Message, "deleted") {
		t.Fatalf("expected a delete confirmation, got %q", del.Message)
	}
}

func TestSIPRoutingRuleCreate(t *testing.T) {
	c, reqs := newHarness(t, respond(map[string]any{"id": "rr1", "type": "inbound"}))
	rule, err := c.SIP.RoutingRules.Create(context.Background(), CreateRoutingRuleParams{Name: "r", Type: SIPInbound, PhoneNumbers: []string{"+1"}})
	mustNil(t, err)
	eq(t, lastReq(t, reqs).Path, "/v2/sip/routing-rule")
	eq(t, rule.ID, "rr1")
}

func TestSIPPhoneNumbers(t *testing.T) {
	c, _ := newHarness(t, routes(map[string]mockResponse{
		"POST /v2/sip/phone-numbers": {Status: 201, Body: map[string]any{"message": "created"}},
		"GET /v2/sip/phone-numbers": {Body: map[string]any{
			"data":       []any{map[string]any{"phoneNumber": map[string]any{"e164": "+1", "phoneNumberId": "pn1"}, "inbound": nil, "outbound": nil}},
			"pagination": map[string]any{"page": 1, "perPage": 20, "total": 3, "totalPages": 1},
		}},
	}))
	created, err := c.SIP.PhoneNumbers.Create(context.Background(), CreatePhoneNumbersParams{
		Name:         "n",
		PhoneNumbers: []string{"+1"},
		Inbound:      PhoneNumberInboundConfig{SIPRegion: SIPRegionUS002},
		Outbound:     PhoneNumberOutboundConfig{Address: "sip.x", SIPRegion: SIPRegionUS002},
	})
	mustNil(t, err)
	eq(t, created.Message, "created")

	page, err := c.SIP.PhoneNumbers.List(context.Background(), PhoneNumberListParams{})
	mustNil(t, err)
	eq(t, page.Total(), 3)
	eq(t, page.Data[0].PhoneNumber.E164, "+1")
}

func TestSIPCalls(t *testing.T) {
	c, reqs := newHarness(t, routes(map[string]mockResponse{
		"POST /v2/sip/call":             {Body: map[string]any{"message": "ok", "data": map[string]any{"id": "c1", "status": "initiated"}}},
		"GET /v2/sip/call/c1":           {Body: map[string]any{"statusCode": 200, "data": map[string]any{"id": "c1", "status": "answered"}}},
		"POST /v2/sip/call/transfer":    {Body: map[string]any{"message": "ok", "data": map[string]any{"id": "c1", "status": "transferred"}}},
		"POST /v2/sip/call/end":         {Body: map[string]any{"message": "ok", "data": map[string]any{"id": "c1", "status": "ended"}}},
		"POST /v2/sip/call/switch-room": {Body: map[string]any{"message": "ok", "data": map[string]any{"id": "c1", "status": "switch-room-initiated"}}},
	}))
	created, err := c.SIP.Calls.Create(context.Background(), CreateSIPCallParams{CallTo: "+1", CallFrom: "+2"})
	mustNil(t, err)
	eq(t, created.ID, "c1")

	got, err := c.SIP.Calls.Get(context.Background(), "c1")
	mustNil(t, err)
	eq(t, string(got.Status), "answered")

	tr, err := c.SIP.Calls.Transfer(context.Background(), "c1", TransferSIPCallParams{To: "+3"})
	mustNil(t, err)
	eq(t, string(tr.Status), "transferred")

	end, err := c.SIP.Calls.End(context.Background(), "c1")
	mustNil(t, err)
	eq(t, string(end.Status), "ended")
	eq(t, lastReq(t, reqs).Body["callId"].(string), "c1")

	sw, err := c.SIP.Calls.SwitchRoom(context.Background(), "c1", SwitchRoomParams{RoomID: "r9"})
	mustNil(t, err)
	eq(t, string(sw.Status), "switch-room-initiated")
}

func TestSIPCallsListMapsCallID(t *testing.T) {
	c, _ := newHarness(t, respond(map[string]any{
		"statusCode": 200,
		"pageInfo":   map[string]any{"total": 1},
		"data":       []any{map[string]any{"callId": "c1", "status": "ended"}},
	}))
	page, err := c.SIP.Calls.List(context.Background(), SIPCallListParams{})
	mustNil(t, err)
	eq(t, page.Data[0].ID, "c1")
}

func TestSIPWebhooks(t *testing.T) {
	c, reqs := newHarness(t, routes(map[string]mockResponse{
		"GET /v2/sip/webhooks":  {Body: map[string]any{"pageInfo": map[string]any{"total": 1}, "data": []any{map[string]any{"webhookId": "w1", "url": "https://x"}}}},
		"POST /v2/sip/webhooks": {Status: 201, Body: map[string]any{"id": "w1", "url": "https://x"}},
	}))
	page, err := c.SIP.Webhooks.List(context.Background(), SIPWebhookListParams{})
	mustNil(t, err)
	eq(t, page.Data[0].ID, "w1")

	_, err = c.SIP.Webhooks.Create(context.Background(), CreateSIPWebhookParams{URL: "https://x", Events: []SIPWebhookEvent{"call-started", "call-hangup"}})
	mustNil(t, err)
	events, _ := lastReq(t, reqs).Body["events"].([]any)
	eq(t, len(events), 2)
}
