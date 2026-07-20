package videosdk

import (
	"context"
	"testing"
)

func TestRealtimeTranscription(t *testing.T) {
	c, reqs := newHarness(t, routes(map[string]mockResponse{
		"POST /ai/v1/realtime-transcriptions/start": {Body: map[string]any{"id": "rt1", "status": "videosdk"}},
		"POST /ai/v1/realtime-transcriptions/end":   {Body: map[string]any{"id": "rt1", "status": "ended"}},
		"GET /ai/v1/realtime-transcriptions/rt1":    {Body: map[string]any{"id": "rt1"}},
		"GET /ai/v1/realtime-transcriptions":        {Body: map[string]any{"pageInfo": map[string]any{"total": 1}, "transcriptions": []any{map[string]any{"id": "rt1"}}}},
	}))
	started, err := c.Transcription.Realtime.Start(context.Background(), "r1", StartRealtimeTranscriptionParams{})
	mustNil(t, err)
	eq(t, started.ID, "rt1")
	eq(t, started.RoomID, "r1") // populated from the roomID argument
	eq(t, lastReq(t, reqs).Body["roomId"].(string), "r1")

	got, err := c.Transcription.Realtime.Get(context.Background(), "rt1")
	mustNil(t, err)
	eq(t, got.ID, "rt1")

	_, err = c.Transcription.Realtime.Stop(context.Background(), "r1")
	mustNil(t, err)
	eq(t, lastReq(t, reqs).Path, "/ai/v1/realtime-transcriptions/end")

	page, err := c.Transcription.Realtime.List(context.Background(), ListRealtimeTranscriptionsParams{})
	mustNil(t, err)
	eq(t, page.Total(), 1)
}
