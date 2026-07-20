package videosdk

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAgentsDispatch(t *testing.T) {
	c, reqs := newHarness(t, respond(map[string]any{"message": "ok", "data": map[string]any{"jobId": "j1", "status": "queued", "roomId": "r9", "agentId": "a1"}}))
	res, err := c.Agents.Dispatch(context.Background(), DispatchAgentParams{AgentID: "a1", RoomID: "r9"})
	mustNil(t, err)
	req := lastReq(t, reqs)
	eq(t, req.Path, "/v2/agent/dispatch")
	eq(t, req.Body["meetingId"].(string), "r9")
	eq(t, req.Body["roomId"].(string), "r9")
	eq(t, res.JobID, "j1")
}

func TestAgentsConnectAndGeneralDispatch(t *testing.T) {
	c, reqs := newHarness(t, routes(map[string]mockResponse{
		"POST /v2/agent/connect":          {Body: map[string]any{"data": map[string]any{"jobId": "j2"}}},
		"POST /v2/agent/general/dispatch": {Body: map[string]any{"data": map[string]any{"jobId": "j3"}}},
	}))
	connect, err := c.Agents.Connect(context.Background(), DispatchAgentParams{AgentID: "a1", MeetingID: "m1"})
	mustNil(t, err)
	eq(t, connect.JobID, "j2")

	gen, err := c.Agents.GeneralDispatch(context.Background(), GeneralDispatchAgentParams{AgentID: "a1", MeetingID: "m1", VersionID: "v1"})
	mustNil(t, err)
	eq(t, gen.JobID, "j3")
	eq(t, lastReq(t, reqs).Path, "/v2/agent/general/dispatch")
}

func TestBatchCallUpload(t *testing.T) {
	file := filepath.Join(t.TempDir(), "leads.csv")
	if err := os.WriteFile(file, []byte("phone_number\n+14155550100\n"), 0o600); err != nil {
		t.Fatalf("write temp file: %v", err)
	}
	c, reqs := newHarness(t, routes(map[string]mockResponse{
		"POST /v2/batch-calls/upload": {Body: map[string]any{"presignedUrl": "https://s3/put", "fileKey": "k", "fileName": "leads.csv", "batchId": "b1"}},
		"PUT /put":                    {Status: 200, Body: map[string]any{}},
		"POST /v2/batch-calls/parse":  {Body: map[string]any{"status": "success"}},
		"GET /v2/batch-calls/b1":      {Body: map[string]any{"batchId": "b1", "status": "parsed"}},
		"POST /v2/batch-calls":        {Status: 201, Body: map[string]any{"batchId": "b1", "status": "running"}},
	}))
	batch, err := c.BatchCall.Upload(context.Background(), UploadBatchCallParams{FilePath: file, PollInterval: time.Millisecond})
	mustNil(t, err)
	eq(t, batch.BatchID, "b1")

	sawParse := false
	for _, r := range *reqs {
		if r.Path == "/v2/batch-calls/parse" && r.Body["batchId"] == "b1" {
			sawParse = true
		}
	}
	if !sawParse {
		t.Fatal("expected a parse request for batch b1")
	}

	created, err := c.BatchCall.Create(context.Background(), CreateBatchCallParams{BatchName: "c", PhoneNumberID: "pn1", RoutingRuleID: "rr1"})
	mustNil(t, err)
	eq(t, string(created.Status), "running")
}

func TestBatchCallListAndRecords(t *testing.T) {
	c, _ := newHarness(t, routes(map[string]mockResponse{
		"GET /v2/batch-calls":            {Body: map[string]any{"pageInfo": map[string]any{"total": 4}, "batchCalls": []any{map[string]any{"batchId": "b1", "progress": 50}}}},
		"GET /v2/batch-calls/b1/records": {Body: map[string]any{"pageInfo": map[string]any{"total": 2}, "records": []any{map[string]any{"recordId": "r1"}}}},
	}))
	list, err := c.BatchCall.List(context.Background(), ListBatchCallsParams{})
	mustNil(t, err)
	eq(t, list.Data[0].BatchID, "b1")

	recs, err := c.BatchCall.Records.List(context.Background(), "b1", ListBatchCallRecordsParams{})
	mustNil(t, err)
	eq(t, recs.Data[0].RecordID, "r1")
	eq(t, recs.Total(), 2)
}

func TestBatchCallCancelAndStats(t *testing.T) {
	c, reqs := newHarness(t, routes(map[string]mockResponse{
		"POST /v2/batch-calls/b1/cancel": {Body: map[string]any{"batchId": "b1", "status": "cancelling"}},
		"GET /v2/batch-calls/b1/stats":   {Body: map[string]any{"batchId": "b1", "status": "running", "total": 10}},
	}))
	cancelled, err := c.BatchCall.Cancel(context.Background(), "b1", BatchCancelGraceful)
	mustNil(t, err)
	eq(t, string(cancelled.Status), "cancelling")
	eq(t, lastReq(t, reqs).Body["mode"].(string), "graceful")

	stats, err := c.BatchCall.Stats(context.Background(), "b1")
	mustNil(t, err)
	if stats.Total == nil || *stats.Total != 10 {
		t.Fatalf("expected total 10, got %v", stats.Total)
	}
}
