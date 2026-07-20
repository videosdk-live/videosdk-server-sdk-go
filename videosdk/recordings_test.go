package videosdk

import (
	"context"
	"testing"
)

func TestRecordingsRoomStartStop(t *testing.T) {
	c, reqs := newHarness(t, routes(map[string]mockResponse{
		"POST /v2/recordings/start": {Body: "Recording started successfully"},
		"POST /v2/recordings/end":   {Body: "Recording ended successfully"},
	}))
	handle, err := c.Recordings.Start(context.Background(), "r1", RecordingStartParams{Composition: &Composition{Layout: CompositionLayoutGrid}})
	mustNil(t, err)
	eq(t, rawString(t, handle.Raw), "Recording started successfully")
	eq(t, lastReq(t, reqs).Body["roomId"].(string), "r1")

	msg, err := c.Recordings.Stop(context.Background(), EgressHandle{RoomID: "r1"})
	mustNil(t, err)
	eq(t, msg, "Recording ended successfully")
	eq(t, lastReq(t, reqs).Path, "/v2/recordings/end")
}

func TestRecordingsListGetDelete(t *testing.T) {
	c, reqs := newHarness(t, routes(map[string]mockResponse{
		"GET /v2/recordings":         {Body: map[string]any{"pageInfo": map[string]any{"total": 2}, "data": []any{map[string]any{"id": "rec1"}}}},
		"GET /v2/recordings/rec1":    {Body: map[string]any{"id": "rec1"}},
		"DELETE /v2/recordings/rec1": {Body: "Room Recording deleted successfully."},
	}))
	page, err := c.Recordings.List(context.Background(), RecordingListParams{RoomID: String("r1")})
	mustNil(t, err)
	eq(t, page.Total(), 2)

	rec, err := c.Recordings.Get(context.Background(), "rec1", RecordingGetParams{})
	mustNil(t, err)
	eq(t, rec.ID, "rec1")

	_, err = c.Recordings.Delete(context.Background(), "rec1")
	mustNil(t, err)
	eq(t, lastReq(t, reqs).Method, "DELETE")
}

func TestRecordingsParticipantAndTrack(t *testing.T) {
	c, reqs := newHarness(t, routes(map[string]mockResponse{
		"POST /v2/recordings/participant/start":       {Body: "participant recording started."},
		"POST /v2/recordings/participant/track/start": {Body: "track recording started."},
	}))
	_, err := c.Recordings.Participant.Start(context.Background(), "r1", ParticipantRecordingStartParams{ParticipantID: "p1"})
	mustNil(t, err)
	req := lastReq(t, reqs)
	eq(t, req.Path, "/v2/recordings/participant/start")
	eq(t, req.Body["roomId"].(string), "r1")
	eq(t, req.Body["participantId"].(string), "p1")

	_, err = c.Recordings.Track.Start(context.Background(), "r1", TrackRecordingStartParams{ParticipantID: "p1", Kind: TrackKindVideo})
	mustNil(t, err)
	req = lastReq(t, reqs)
	eq(t, req.Path, "/v2/recordings/participant/track/start")
	eq(t, req.Body["kind"].(string), "video")
}

func TestRecordingsCompositeStart(t *testing.T) {
	c, _ := newHarness(t, respond(map[string]any{
		"message": "Composite recording started", "recordingId": "cr1", "roomId": "r1", "sessionId": "s1",
	}))
	handle, err := c.Recordings.Composite.Start(context.Background(), "r1", CompositeRecordingStartParams{})
	mustNil(t, err)
	eq(t, handle.ID, "cr1")
	eq(t, handle.SessionID, "s1")
}

func TestRecordingsMerge(t *testing.T) {
	c, reqs := newHarness(t, routes(map[string]mockResponse{
		"POST /v2/recordings/participant/merge": {Status: 201, Body: map[string]any{"message": "ok", "recording": map[string]any{"id": "mux1"}}},
		"GET /v2/recordings/participant/merge":  {Body: map[string]any{"pageInfo": map[string]any{"total": 5}, "recordings": []any{map[string]any{"id": "mux1"}}}},
	}))
	created, err := c.Recordings.Merge.Create(context.Background(), MergeRecordingCreateParams{
		SessionID: "s1",
		Channel1:  []MergeChannelEntry{{ParticipantID: "a"}},
		Channel2:  []MergeChannelEntry{{ParticipantID: "b"}},
	})
	mustNil(t, err)
	eq(t, created.Recording.ID, "mux1")
	ch1, _ := lastReq(t, reqs).Body["channel1"].([]any)
	if len(ch1) != 1 {
		t.Fatal("expected channel1 in the request body")
	}

	page, err := c.Recordings.Merge.List(context.Background(), MergeRecordingListParams{})
	mustNil(t, err)
	eq(t, page.Total(), 5)
	eq(t, page.Data[0].ID, "mux1")
}

func TestTranscodings(t *testing.T) {
	c, reqs := newHarness(t, routes(map[string]mockResponse{
		"POST /v2/transcodings/merge":                   {Body: map[string]any{"id": "t1", "status": "processing"}},
		"POST /v2/transcodings/hls-to-mp4":              {Body: map[string]any{"id": "t2", "status": "processing"}},
		"POST /v2/transcodings/meeting-recording-merge": {Body: map[string]any{"id": "t3", "status": "processing"}},
		"GET /v2/transcodings":                          {Body: map[string]any{"pageInfo": map[string]any{"total": 1}, "data": []any{map[string]any{"id": "t1"}}}},
		"GET /v2/transcodings/t1":                       {Body: map[string]any{"id": "t1", "status": "completed"}},
		"POST /v2/transcodings/t1/cancel":               {Body: map[string]any{"id": "t1", "status": "cancelled"}},
	}))
	m, err := c.Transcodings.Merge(context.Background(), MergeTranscodingParams{RecordingIDs: []string{"a", "b"}})
	mustNil(t, err)
	eq(t, m.ID, "t1")

	h, err := c.Transcodings.HLSToMP4(context.Background(), HLSToMP4Params{HLSID: "h1"})
	mustNil(t, err)
	eq(t, h.ID, "t2")

	mr, err := c.Transcodings.MeetingRecordingMerge(context.Background(), MeetingRecordingMergeParams{RecordingIDs: []MeetingRecordingRef{{ID: "x"}}})
	mustNil(t, err)
	eq(t, mr.ID, "t3")

	page, err := c.Transcodings.List(context.Background(), ListTranscodingsParams{})
	mustNil(t, err)
	eq(t, page.Total(), 1)

	g, err := c.Transcodings.Get(context.Background(), "t1")
	mustNil(t, err)
	eq(t, string(g.Status), "completed")

	cancel, err := c.Transcodings.Cancel(context.Background(), "t1")
	mustNil(t, err)
	eq(t, string(cancel.Status), "cancelled")
	eq(t, lastReq(t, reqs).Path, "/v2/transcodings/t1/cancel")
}
