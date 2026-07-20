package videosdk

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func rawString(t *testing.T, raw json.RawMessage) string {
	t.Helper()
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatalf("raw is not a JSON string: %s", raw)
	}
	return s
}

func TestHLSStartStopCapture(t *testing.T) {
	c, reqs := newHarness(t, routes(map[string]mockResponse{
		"POST /v2/hls/start":   {Body: map[string]any{"id": "hls1", "playbackHlsUrl": "https://cdn/x.m3u8"}},
		"POST /v2/hls/end":     {Body: "HLS ended successfully"},
		"POST /v2/hls/capture": {Body: map[string]any{"message": "captured", "roomId": "r1", "fileName": "x.png"}},
	}))
	handle, err := c.HLS.Start(context.Background(), "r1", HLSStartParams{Composition: &Composition{Layout: CompositionLayoutSpotlight}})
	mustNil(t, err)
	eq(t, handle.ID, "hls1")
	if !strings.Contains(string(handle.Raw), "playbackHlsUrl") {
		t.Fatal("handle.Raw should carry the start response")
	}

	msg, err := c.HLS.Stop(context.Background(), EgressHandle{RoomID: "r1"})
	mustNil(t, err)
	eq(t, msg, "HLS ended successfully")

	cap, err := c.HLS.Capture(context.Background(), HLSCaptureParams{RoomID: "r1", Format: HLSCapturePNG})
	mustNil(t, err)
	eq(t, cap.FileName, "x.png")
	eq(t, lastReq(t, reqs).Path, "/v2/hls/capture")
}

func TestHLSGetMapsMeetingID(t *testing.T) {
	c, reqs := newHarness(t, respond(map[string]any{"code": 200, "data": map[string]any{"id": "hls1", "meetingId": "room9"}}))
	active, err := c.HLS.Get(context.Background(), "room9")
	mustNil(t, err)
	eq(t, lastReq(t, reqs).Path, "/v2/hls/room9/active")
	eq(t, active.ID, "hls1")
	eq(t, active.RoomID, "room9")
}

func TestHLSListGetByIDDelete(t *testing.T) {
	c, reqs := newHarness(t, routes(map[string]mockResponse{
		"GET /v2/hls":         {Body: map[string]any{"pageInfo": map[string]any{"total": 4}, "data": []any{map[string]any{"id": "hls1"}}}},
		"GET /v2/hls/hls1":    {Body: map[string]any{"id": "hls1"}},
		"DELETE /v2/hls/hls1": {Body: "Room Hls Recording deleted successfully !"},
	}))
	page, err := c.HLS.List(context.Background(), HLSListParams{RoomID: String("r1")})
	mustNil(t, err)
	eq(t, page.Total(), 4)

	s, err := c.HLS.GetByID(context.Background(), "hls1")
	mustNil(t, err)
	eq(t, s.ID, "hls1")

	msg, err := c.HLS.Delete(context.Background(), "hls1")
	mustNil(t, err)
	if !strings.Contains(msg, "deleted") {
		t.Fatalf("expected a delete confirmation, got %q", msg)
	}
	eq(t, lastReq(t, reqs).Method, "DELETE")
}

func TestRTMPStartStop(t *testing.T) {
	c, reqs := newHarness(t, routes(map[string]mockResponse{
		"POST /v2/livestreams/start": {Body: "Livestream started successfully."},
		"POST /v2/livestreams/end":   {Body: "Livestream ended successfully"},
	}))
	handle, err := c.RTMP.Start(context.Background(), "r1", RTMPStartParams{
		Streams:     []RTMPStream{{URL: "rtmp://x", StreamKey: "k"}},
		Composition: &Composition{Layout: CompositionLayoutGrid},
	})
	mustNil(t, err)
	eq(t, rawString(t, handle.Raw), "Livestream started successfully.")
	outputs, ok := lastReq(t, reqs).Body["outputs"].([]any)
	if !ok || len(outputs) != 1 {
		t.Fatal("expected the request body to carry one output stream")
	}

	msg, err := c.RTMP.Stop(context.Background(), EgressHandle{RoomID: "r1"})
	mustNil(t, err)
	eq(t, msg, "Livestream ended successfully")
}

func TestRTMPListGet(t *testing.T) {
	c, _ := newHarness(t, routes(map[string]mockResponse{
		"GET /v2/livestreams":     {Body: map[string]any{"pageInfo": map[string]any{"total": 2}, "data": []any{map[string]any{"id": "ls1"}}}},
		"GET /v2/livestreams/ls1": {Body: map[string]any{"id": "ls1"}},
	}))
	page, err := c.RTMP.List(context.Background(), RTMPListParams{})
	mustNil(t, err)
	eq(t, page.Total(), 2)

	ls, err := c.RTMP.Get(context.Background(), "ls1")
	mustNil(t, err)
	eq(t, ls.ID, "ls1")
}
