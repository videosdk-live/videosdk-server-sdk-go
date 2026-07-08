package videosdk

import (
	"context"
	"encoding/json"
	"fmt"
	"iter"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

/* ------------------------------- enums ---------------------------------- */

// BatchCallTiming is when a batch runs.
type BatchCallTiming string

const (
	BatchCallImmediate BatchCallTiming = "immediate"
	BatchCallScheduled BatchCallTiming = "scheduled"
)

// BatchCallStatus is a batch's lifecycle state.
type BatchCallStatus string

const (
	BatchStatusUploaded    BatchCallStatus = "uploaded"
	BatchStatusParsing     BatchCallStatus = "parsing"
	BatchStatusParsed      BatchCallStatus = "parsed"
	BatchStatusParseFailed BatchCallStatus = "parse_failed"
	BatchStatusDraft       BatchCallStatus = "draft"
	BatchStatusScheduled   BatchCallStatus = "scheduled"
	BatchStatusRunning     BatchCallStatus = "running"
	BatchStatusCompleted   BatchCallStatus = "completed"
	BatchStatusCancelling  BatchCallStatus = "cancelling"
	BatchStatusCancelled   BatchCallStatus = "cancelled"
)

// BatchCallCancelMode is how a batch is cancelled.
type BatchCallCancelMode string

const (
	BatchCancelGraceful  BatchCallCancelMode = "graceful"
	BatchCancelImmediate BatchCallCancelMode = "immediate"
)

// BatchCallRetryStatus is a call status that can trigger a retry.
type BatchCallRetryStatus string

const (
	BatchRetryFailed      BatchCallRetryStatus = "failed"
	BatchRetryNotAnswered BatchCallRetryStatus = "not-answered"
	BatchRetryRejected    BatchCallRetryStatus = "rejected"
	BatchRetryMissed      BatchCallRetryStatus = "missed"
	BatchRetryAbandoned   BatchCallRetryStatus = "abandoned"
)

// BatchCallWebhookEvent is a batch-call webhook event name.
type BatchCallWebhookEvent string

const (
	BatchWebhookStarted   BatchCallWebhookEvent = "batchcall-started"
	BatchWebhookCompleted BatchCallWebhookEvent = "batchcall-completed"
)

/* ------------------------------ configs --------------------------------- */

// BatchCallRetryConfig configures retries for a batch.
type BatchCallRetryConfig struct {
	Enabled *bool                  `json:"enabled,omitempty"`
	RetryOn []BatchCallRetryStatus `json:"retryOn,omitempty"`
	// MaxAttempts is the maximum attempts (1–3).
	MaxAttempts *int `json:"maxAttempts,omitempty"`
}

// BatchCallWebhookConfig configures a batch's webhook.
type BatchCallWebhookConfig struct {
	Endpoint string                  `json:"endpoint"`
	Events   []BatchCallWebhookEvent `json:"events,omitempty"`
}

/* ----------------------------- responses -------------------------------- */

// BatchCall is a bulk outbound phone campaign.
type BatchCall struct {
	BatchID         string                `json:"batchId"`
	BatchName       string                `json:"batchName,omitempty"`
	Description     string                `json:"description,omitempty"`
	PhoneNumberID   string                `json:"phoneNumberId,omitempty"`
	PhoneNumber     string                `json:"phoneNumber,omitempty"`
	RoutingRuleID   string                `json:"routingRuleId,omitempty"`
	Timing          BatchCallTiming       `json:"timing,omitempty"`
	Timezone        string                `json:"timezone,omitempty"`
	ScheduledTime   string                `json:"scheduledTime,omitempty"`
	ScheduledDate   string                `json:"scheduledDate,omitempty"`
	AllowedFrom     string                `json:"allowedFrom,omitempty"`
	AllowedUntil    string                `json:"allowedUntil,omitempty"`
	DaysOfWeek      []int                 `json:"daysOfWeek,omitempty"`
	Retry           *BatchCallRetryConfig `json:"retry,omitempty"`
	Status          BatchCallStatus       `json:"status,omitempty"`
	CDNURL          string                `json:"cdnUrl,omitempty"`
	RecordsUploaded *int                  `json:"recordsUploaded,omitempty"`
	ParseError      string                `json:"parseError,omitempty"`
	Timestamp       *int64                `json:"timestamp,omitempty"`
	Progress        *float64              `json:"progress,omitempty"`
	CreatedAt       string                `json:"createdAt,omitempty"`
	UpdatedAt       string                `json:"updatedAt,omitempty"`
}

// BatchCallRecord is a single per-number record in a batch.
type BatchCallRecord struct {
	BatchID      string         `json:"batchId"`
	RecordID     string         `json:"recordId"`
	PhoneNumber  string         `json:"phoneNumber,omitempty"`
	Metadata     map[string]any `json:"metadata,omitempty"`
	Status       string         `json:"status,omitempty"`
	CallID       string         `json:"callId,omitempty"`
	Reason       string         `json:"reason,omitempty"`
	Attempts     *int           `json:"attempts,omitempty"`
	RecordingID  string         `json:"recordingId,omitempty"`
	Recording    any            `json:"recording,omitempty"`
	CallDuration *float64       `json:"callDuration,omitempty"`
	CreatedAt    string         `json:"createdAt,omitempty"`
	UpdatedAt    string         `json:"updatedAt,omitempty"`
}

// BatchCallStats is a status breakdown for a batch. Counts holds the per-status
// tallies keyed by their display labels (e.g. "scheduled", "running",
// "completed", "not connected", "cancelled") plus "total".
type BatchCallStats struct {
	BatchID string          `json:"batchId"`
	Status  BatchCallStatus `json:"status"`
	Total   *int            `json:"total,omitempty"`
	Counts  map[string]int  `json:"-"`
}

// UnmarshalJSON captures batchId/status/total and every remaining numeric field
// (the per-status breakdown) into Counts.
func (s *BatchCallStats) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	_ = json.Unmarshal(raw["batchId"], &s.BatchID)
	_ = json.Unmarshal(raw["status"], &s.Status)
	s.Counts = map[string]int{}
	for k, v := range raw {
		if k == "batchId" || k == "status" {
			continue
		}
		var n int
		if json.Unmarshal(v, &n) == nil {
			s.Counts[k] = n
			if k == "total" {
				total := n
				s.Total = &total
			}
		}
	}
	return nil
}

// batchPresignedUpload is the internal presigned-upload target the API returns for
// a recipients file (Upload handles the PUT for you).
type batchPresignedUpload struct {
	PresignedURL string `json:"presignedUrl"`
	FileKey      string `json:"fileKey"`
	FileName     string `json:"fileName"`
	BatchID      string `json:"batchId"`
}

// Maximum recipients-file size and the content types the upload endpoint signs.
const maxUploadBytes = 5 * 1024 * 1024

var uploadContentTypes = map[string]string{
	".csv":  "text/csv",
	".xls":  "application/vnd.ms-excel",
	".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
}

// DeleteRecordsResult is the result of a bulk record deletion.
type DeleteRecordsResult struct {
	Message      string `json:"message"`
	DeletedCount int    `json:"deletedCount"`
}

/* ------------------------------ options --------------------------------- */

// UploadBatchCallParams are the options for [BatchCallsResource.Upload].
type UploadBatchCallParams struct {
	// FilePath is the path to a .csv / .xls / .xlsx recipients file (max 5 MB). Required.
	FilePath string
	// BatchID replaces the file on an existing batch instead of creating a new one.
	BatchID string
	// WaitForParse waits until parsing finishes before returning (default true).
	// When false, Upload returns as soon as parsing starts (status "parsing").
	WaitForParse *bool
	// PollInterval is how often to poll while waiting for parsing (default 2s).
	PollInterval time.Duration
	// PollTimeout is how long to wait for parsing before timing out (default 2m).
	PollTimeout time.Duration
	// OnParsing, if set, is called once parsing has started (an optional progress hook;
	// the parsed batch is the return value of Upload).
	OnParsing func()
}

// CreateBatchCallParams are the options for [BatchCallsResource.Create].
type CreateBatchCallParams struct {
	// BatchName is the display name. Required.
	BatchName string `json:"batchName"`
	// PhoneNumberID is the outbound phone number id. Required.
	PhoneNumberID string `json:"phoneNumberId"`
	// RoutingRuleID is the outbound routing rule id (attached to the number). Required.
	RoutingRuleID string          `json:"routingRuleId"`
	Description   string          `json:"description,omitempty"`
	Timing        BatchCallTiming `json:"timing,omitempty"`
	// Timezone is an IANA timezone (default Asia/Calcutta).
	Timezone string `json:"timezone,omitempty"`
	// ScheduledTime is "HH:MM" — required when scheduled.
	ScheduledTime string `json:"scheduledTime,omitempty"`
	// ScheduledDate is "YYYY-MM-DD" — required when scheduled.
	ScheduledDate string `json:"scheduledDate,omitempty"`
	// AllowedFrom is a "HH:MM" allowed-window start (scheduled only; with AllowedUntil).
	AllowedFrom string `json:"allowedFrom,omitempty"`
	// AllowedUntil is a "HH:MM" allowed-window end.
	AllowedUntil string `json:"allowedUntil,omitempty"`
	// DaysOfWeek: 0=Sun … 6=Sat.
	DaysOfWeek []int                   `json:"daysOfWeek,omitempty"`
	Retry      *BatchCallRetryConfig   `json:"retry,omitempty"`
	Webhook    *BatchCallWebhookConfig `json:"webhook,omitempty"`
	// BatchID finalizes a previously-uploaded/parsed draft.
	BatchID string `json:"batchId,omitempty"`
	// SaveAsDraft saves as a draft instead of launching.
	SaveAsDraft *bool `json:"saveAsDraft,omitempty"`
}

// UpdateBatchCallParams are the editable fields of a batch (draft/scheduled/parsed).
type UpdateBatchCallParams struct {
	BatchName     *string               `json:"batchName,omitempty"`
	PhoneNumberID *string               `json:"phoneNumberId,omitempty"`
	RoutingRuleID *string               `json:"routingRuleId,omitempty"`
	Description   *string               `json:"description,omitempty"`
	Timing        BatchCallTiming       `json:"timing,omitempty"`
	Timezone      *string               `json:"timezone,omitempty"`
	ScheduledTime *string               `json:"scheduledTime,omitempty"`
	ScheduledDate *string               `json:"scheduledDate,omitempty"`
	AllowedFrom   *string               `json:"allowedFrom,omitempty"`
	AllowedUntil  *string               `json:"allowedUntil,omitempty"`
	DaysOfWeek    []int                 `json:"daysOfWeek,omitempty"`
	Retry         *BatchCallRetryConfig `json:"retry,omitempty"`
	SaveAsDraft   *bool                 `json:"saveAsDraft,omitempty"`
}

// ListBatchCallsParams are the query parameters for [BatchCallsResource.List].
type ListBatchCallsParams struct {
	ListParams
	Status BatchCallStatus
	// StartDate/EndDate are ISO 8601.
	StartDate string
	EndDate   string
	// MinValue/MaxValue bound the number of uploaded records.
	MinValue *int
	MaxValue *int
}

// ListBatchCallRecordsParams are the query parameters for [BatchCallRecordsResource.List].
type ListBatchCallRecordsParams struct {
	ListParams
	// Status is a comma-separated set of display labels (e.g. "scheduled,not connected").
	Status string
	// Search matches over recordId / phoneNumber / status / reason.
	Search string
}

// UpdateBatchCallRecordParams are the editable fields of a pending record.
type UpdateBatchCallRecordParams struct {
	PhoneNumber *string        `json:"phoneNumber,omitempty"`
	Metadata    map[string]any `json:"metadata,omitempty"`
}

// ExportBatchCallRecordsParams are the query parameters for [BatchCallRecordsResource.Export].
type ExportBatchCallRecordsParams struct {
	Status string
	Search string
}

// BatchCallsResource manages bulk outbound phone campaigns.
//
// Lifecycle: Upload a recipients file (it is uploaded and parsed in one call),
// then Create to launch or schedule the campaign. Track and manage it with
// List/Get/Update/Cancel, inspect per-number results via Records, and get a
// status breakdown with Stats.
type BatchCallsResource struct {
	client *Client

	// Records manages a batch's per-number records.
	Records *BatchCallRecordsResource
}

// newBatchCallsResource constructs the batch-calls resource and wires its
// Records sub-resource.
func newBatchCallsResource(client *Client) *BatchCallsResource {
	return &BatchCallsResource{
		client:  client,
		Records: &BatchCallRecordsResource{client: client},
	}
}

// Upload reads the recipients file at params.FilePath (.csv/.xls/.xlsx, max 5 MB),
// uploads it, starts parsing, and — unless WaitForParse is set to false — waits
// until the batch reaches "parsed", returning the ready-to-launch batch (pass its
// BatchID to Create).
//
// Pass params.BatchID to replace the file on an existing batch; cancel via ctx.
// Returns a validation error if the file type/size is rejected or the file can't
// be read, a "batchcall_parse_failed" error if parsing fails, or a timeout error
// if parsing doesn't finish within PollTimeout.
func (r *BatchCallsResource) Upload(ctx context.Context, params UploadBatchCallParams, opts ...RequestOption) (*BatchCall, error) {
	fileName := filepath.Base(params.FilePath)
	contentType, ok := uploadContentTypes[strings.ToLower(filepath.Ext(fileName))]
	if !ok {
		return nil, newValidationError("unsupported batch-call file %q; allowed types: .csv, .xls, .xlsx", fileName)
	}
	data, err := os.ReadFile(params.FilePath)
	if err != nil {
		return nil, newValidationError("could not read batch-call file %q: %v", params.FilePath, err)
	}
	if len(data) > maxUploadBytes {
		return nil, newValidationError("batch-call file exceeds the %d MB limit", maxUploadBytes/1024/1024)
	}

	uploadBody := map[string]any{"fileName": fileName, "fileSize": len(data)}
	if params.BatchID != "" {
		uploadBody["batchId"] = params.BatchID
	}
	presigned, err := doJSONPtr[batchPresignedUpload](ctx, r.client, http.MethodPost, "/v2/batch-calls/upload", &callOptions{body: uploadBody}, opts...)
	if err != nil {
		return nil, err
	}

	// PUT the file bytes straight to the presigned storage URL (no auth header).
	if err := r.client.putBinary(ctx, presigned.PresignedURL, data, contentType); err != nil {
		return nil, err
	}

	if _, err := r.client.do(ctx, http.MethodPost, "/v2/batch-calls/parse", &callOptions{body: map[string]string{"batchId": presigned.BatchID}}, opts); err != nil {
		return nil, err
	}
	if params.OnParsing != nil {
		params.OnParsing()
	}

	if params.WaitForParse != nil && !*params.WaitForParse {
		return r.Get(ctx, presigned.BatchID, opts...)
	}
	return r.pollUntilParsed(ctx, presigned.BatchID, params.PollInterval, params.PollTimeout, opts)
}

// pollUntilParsed polls the batch until it reaches "parsed" (returns it),
// "parse_failed" (errors), or the timeout elapses.
func (r *BatchCallsResource) pollUntilParsed(ctx context.Context, batchID string, interval, timeout time.Duration, opts []RequestOption) (*BatchCall, error) {
	if interval <= 0 {
		interval = 2 * time.Second
	}
	if timeout <= 0 {
		timeout = 2 * time.Minute
	}
	deadline := time.Now().Add(timeout)
	for {
		batch, err := r.Get(ctx, batchID, opts...)
		if err != nil {
			return nil, err
		}
		switch batch.Status {
		case BatchStatusParsed:
			return batch, nil
		case BatchStatusParseFailed:
			msg := "parsing the batch-call file failed"
			if batch.ParseError != "" {
				msg += ": " + batch.ParseError
			}
			return nil, &Error{Kind: KindGeneric, Code: "batchcall_parse_failed", Message: msg, Path: "/v2/batch-calls/" + batchID, Details: batch.ParseError}
		}
		if time.Now().After(deadline) {
			return nil, &Error{
				Kind: KindTimeout, Code: "batchcall_parse_timeout", Path: "/v2/batch-calls/" + batchID,
				Message: fmt.Sprintf("timed out after %s waiting for batch %q to finish parsing (last status: %s)", timeout, batchID, batch.Status),
			}
		}
		select {
		case <-time.After(interval):
		case <-ctx.Done():
			return nil, ctxError(ctx, http.MethodGet, "/v2/batch-calls/"+batchID)
		}
	}
}

// Create launches or schedules a batch from a parsed batchId, or saves a new draft.
func (r *BatchCallsResource) Create(ctx context.Context, params CreateBatchCallParams, opts ...RequestOption) (*BatchCall, error) {
	return doJSONPtr[BatchCall](ctx, r.client, http.MethodPost, "/v2/batch-calls", &callOptions{body: params}, opts...)
}

// List lists batches (paginated).
func (r *BatchCallsResource) List(ctx context.Context, params ListBatchCallsParams, opts ...RequestOption) (*Page[BatchCall], error) {
	return paginate[BatchCall](ctx, func(ctx context.Context, page, perPage *int) (json.RawMessage, error) {
		q := newQB().int("page", page).int("perPage", perPage).
			strVal("status", string(params.Status)).strVal("startDate", params.StartDate).strVal("endDate", params.EndDate).
			int("minValue", params.MinValue).int("maxValue", params.MaxValue).values()
		return r.client.API.Get(ctx, "/v2/batch-calls", &RawRequest{Query: q}, opts...)
	}, params.ListParams, "batchCalls", nil)
}

// ListAutoPaging lists batches, transparently fetching every page.
func (r *BatchCallsResource) ListAutoPaging(ctx context.Context, params ListBatchCallsParams, opts ...RequestOption) iter.Seq2[BatchCall, error] {
	return autoPage(ctx, func() (*Page[BatchCall], error) { return r.List(ctx, params, opts...) })
}

// Get fetches a batch by id.
func (r *BatchCallsResource) Get(ctx context.Context, batchID string, opts ...RequestOption) (*BatchCall, error) {
	return doJSONPtr[BatchCall](ctx, r.client, http.MethodGet, "/v2/batch-calls/"+url.PathEscape(batchID), nil, opts...)
}

// Update updates an editable batch (draft/scheduled/parsed).
func (r *BatchCallsResource) Update(ctx context.Context, batchID string, params UpdateBatchCallParams, opts ...RequestOption) (*BatchCall, error) {
	return doJSONPtr[BatchCall](ctx, r.client, http.MethodPut, "/v2/batch-calls/"+url.PathEscape(batchID), &callOptions{body: params}, opts...)
}

// Delete soft-deletes a batch and its records.
func (r *BatchCallsResource) Delete(ctx context.Context, batchID string, opts ...RequestOption) (*MessageResponse, error) {
	return doJSONPtr[MessageResponse](ctx, r.client, http.MethodDelete, "/v2/batch-calls/"+url.PathEscape(batchID), nil, opts...)
}

// Cancel cancels a running/scheduled batch.
func (r *BatchCallsResource) Cancel(ctx context.Context, batchID string, mode BatchCallCancelMode, opts ...RequestOption) (*BatchCall, error) {
	body := map[string]any{"mode": mode}
	return doJSONPtr[BatchCall](ctx, r.client, http.MethodPost, "/v2/batch-calls/"+url.PathEscape(batchID)+"/cancel", &callOptions{body: body}, opts...)
}

// Stats returns a status breakdown for a batch.
func (r *BatchCallsResource) Stats(ctx context.Context, batchID string, opts ...RequestOption) (*BatchCallStats, error) {
	return doJSONPtr[BatchCallStats](ctx, r.client, http.MethodGet, "/v2/batch-calls/"+url.PathEscape(batchID)+"/stats", nil, opts...)
}

// BatchCallRecordsResource manages a batch's per-number records — the Records
// sub-resource of [BatchCallsResource].
type BatchCallRecordsResource struct{ client *Client }

// List lists a batch's per-number records (paginated).
func (r *BatchCallRecordsResource) List(ctx context.Context, batchID string, params ListBatchCallRecordsParams, opts ...RequestOption) (*Page[BatchCallRecord], error) {
	return paginate[BatchCallRecord](ctx, func(ctx context.Context, page, perPage *int) (json.RawMessage, error) {
		// The records endpoint's search param is named `query`.
		q := newQB().int("page", page).int("perPage", perPage).
			strVal("status", params.Status).strVal("query", params.Search).values()
		return r.client.API.Get(ctx, "/v2/batch-calls/"+url.PathEscape(batchID)+"/records", &RawRequest{Query: q}, opts...)
	}, params.ListParams, "records", nil)
}

// ListAutoPaging lists a batch's records, transparently fetching every page.
func (r *BatchCallRecordsResource) ListAutoPaging(ctx context.Context, batchID string, params ListBatchCallRecordsParams, opts ...RequestOption) iter.Seq2[BatchCallRecord, error] {
	return autoPage(ctx, func() (*Page[BatchCallRecord], error) { return r.List(ctx, batchID, params, opts...) })
}

// Update edits a single pending record before it runs.
func (r *BatchCallRecordsResource) Update(ctx context.Context, batchID, recordID string, params UpdateBatchCallRecordParams, opts ...RequestOption) (*BatchCallRecord, error) {
	path := "/v2/batch-calls/" + url.PathEscape(batchID) + "/records/" + url.PathEscape(recordID)
	return doJSONPtr[BatchCallRecord](ctx, r.client, http.MethodPut, path, &callOptions{body: params}, opts...)
}

// Delete bulk soft-deletes records.
func (r *BatchCallRecordsResource) Delete(ctx context.Context, batchID string, recordIDs []string, opts ...RequestOption) (*DeleteRecordsResult, error) {
	body := map[string]any{"recordIds": recordIDs}
	return doJSONPtr[DeleteRecordsResult](ctx, r.client, http.MethodDelete, "/v2/batch-calls/"+url.PathEscape(batchID)+"/records", &callOptions{body: body}, opts...)
}

// Export exports records as CSV (returns the CSV text).
func (r *BatchCallRecordsResource) Export(ctx context.Context, batchID string, params ExportBatchCallRecordsParams, opts ...RequestOption) (string, error) {
	q := newQB().strVal("status", params.Status).strVal("search", params.Search).values()
	return doText(ctx, r.client, http.MethodGet, "/v2/batch-calls/"+url.PathEscape(batchID)+"/records/export", &callOptions{query: q}, opts...)
}
