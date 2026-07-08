package videosdk

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
)

// TranscodingStatus is a transcoding job's lifecycle state.
type TranscodingStatus string

const (
	TranscodingPending    TranscodingStatus = "pending"
	TranscodingProcessing TranscodingStatus = "processing"
	TranscodingCompleted  TranscodingStatus = "completed"
	TranscodingFailed     TranscodingStatus = "failed"
	TranscodingCancelled  TranscodingStatus = "cancelled"
)

// TranscodingTask is a transcoding job kind.
type TranscodingTask string

const (
	TranscodingCompositeMerge        TranscodingTask = "composite-merge"
	TranscodingHLSToMP4              TranscodingTask = "hls-to-mp4"
	TranscodingMeetingRecordingMerge TranscodingTask = "meeting-recording-merge"
)

// TranscodingWatermark is a watermark for a merge transcoding.
type TranscodingWatermark struct {
	// Type is "image", "timestamp", or "lat_long".
	Type string `json:"type"`
	// Image is required when Type is "image".
	Image string `json:"image,omitempty"`
	// StartTime is required when Type is "timestamp".
	StartTime string `json:"startTime,omitempty"`
	// Lat/Long are required when Type is "lat_long".
	Lat  *float64 `json:"lat,omitempty"`
	Long *float64 `json:"long,omitempty"`
}

// TranscodingStorage is an output storage target for an HLS→MP4 transcoding.
type TranscodingStorage struct {
	// Type is "s3", "blob", or "gcp".
	Type      string `json:"type"`
	Bucket    string `json:"bucket,omitempty"`
	Container string `json:"container,omitempty"`
	DirPath   string `json:"dirPath,omitempty"`
}

// MergeTranscodingParams are the options for [TranscodingsResource.Merge].
type MergeTranscodingParams struct {
	// RecordingIDs are the individual recordings to composite-merge. Required, non-empty, no duplicates.
	RecordingIDs []string `json:"recordingIds"`
	// Task defaults to "composite-merge" (the only supported value).
	Task       string                `json:"task,omitempty"`
	WebhookURL string                `json:"webhookUrl,omitempty"`
	Watermark  *TranscodingWatermark `json:"watermark,omitempty"`
}

// HLSToMP4Params are the options for [TranscodingsResource.HLSToMP4].
type HLSToMP4Params struct {
	// One of RoomID / SessionID / HLSID is required.
	RoomID     string `json:"roomId,omitempty"`
	SessionID  string `json:"sessionId,omitempty"`
	HLSID      string `json:"hlsId,omitempty"`
	WebhookURL string `json:"webhookUrl,omitempty"`
	// Storage is the output target; its provider must match your configured storage credentials.
	Storage *TranscodingStorage `json:"storage,omitempty"`
}

// MeetingRecordingRef is a recording reference for a meeting-recording merge — an
// id, or an id with a presigned URL. It marshals as a bare string when only ID is set.
type MeetingRecordingRef struct {
	ID           string
	PresignedURL string
}

// MarshalJSON emits a bare id string, or {id, presignedUrl} when a URL is present.
func (m MeetingRecordingRef) MarshalJSON() ([]byte, error) {
	if m.PresignedURL == "" {
		return json.Marshal(m.ID)
	}
	return json.Marshal(struct {
		ID           string `json:"id"`
		PresignedURL string `json:"presignedUrl"`
	}{m.ID, m.PresignedURL})
}

// MeetingRecordingMergeParams are the options for [TranscodingsResource.MeetingRecordingMerge].
type MeetingRecordingMergeParams struct {
	// RecordingIDs are the meeting recordings to concatenate chronologically. Required, non-empty.
	RecordingIDs []MeetingRecordingRef `json:"recordingIds"`
	WebhookURL   string                `json:"webhookUrl,omitempty"`
	// PresignedOutputURL is the output destination URL; takes precedence over configured storage.
	PresignedOutputURL string `json:"presignedOutputUrl,omitempty"`
}

// ListTranscodingsParams are the query parameters for [TranscodingsResource.List].
type ListTranscodingsParams struct {
	ListParams
	RoomID    *string
	SessionID *string
	HLSID     *string
	Status    TranscodingStatus
}

// TranscodingFile is a transcoding job's output file.
type TranscodingFile struct {
	ID       string `json:"id,omitempty"`
	Type     string `json:"type,omitempty"`
	Size     *int64 `json:"size,omitempty"`
	Meta     any    `json:"meta,omitempty"`
	FilePath string `json:"filePath,omitempty"`
	FileURL  string `json:"fileUrl,omitempty"`
}

// Transcoding is a transcoding job.
type Transcoding struct {
	ID           string                  `json:"id"`
	RecordingIDs []string                `json:"recordingIds,omitempty"`
	RoomID       string                  `json:"roomId,omitempty"`
	SessionID    string                  `json:"sessionId,omitempty"`
	HLSID        string                  `json:"hlsId,omitempty"`
	Status       TranscodingStatus       `json:"status,omitempty"`
	Task         TranscodingTask         `json:"task,omitempty"`
	StartedAt    string                  `json:"startedAt,omitempty"`
	StoppedAt    *string                 `json:"stoppedAt,omitempty"`
	File         *TranscodingFile        `json:"file,omitempty"`
	Webhook      *WebhookDeliverySummary `json:"webhook,omitempty"`
}

// TranscodingsResource post-processes finished recordings and HLS streams into downloadable files.
type TranscodingsResource struct{ client *Client }

// Merge composite-merges multiple individual recordings into one MP4.
func (r *TranscodingsResource) Merge(ctx context.Context, params MergeTranscodingParams, opts ...RequestOption) (*Transcoding, error) {
	return doJSONPtr[Transcoding](ctx, r.client, http.MethodPost, "/v2/transcodings/merge", &callOptions{body: params}, opts...)
}

// HLSToMP4 converts a finished HLS stream to MP4 in your configured storage.
func (r *TranscodingsResource) HLSToMP4(ctx context.Context, params HLSToMP4Params, opts ...RequestOption) (*Transcoding, error) {
	return doJSONPtr[Transcoding](ctx, r.client, http.MethodPost, "/v2/transcodings/hls-to-mp4", &callOptions{body: params}, opts...)
}

// MeetingRecordingMerge concatenates multiple room recordings end-to-end (chronologically).
func (r *TranscodingsResource) MeetingRecordingMerge(ctx context.Context, params MeetingRecordingMergeParams, opts ...RequestOption) (*Transcoding, error) {
	return doJSONPtr[Transcoding](ctx, r.client, http.MethodPost, "/v2/transcodings/meeting-recording-merge", &callOptions{body: params}, opts...)
}

// List lists transcoding jobs (paginated).
func (r *TranscodingsResource) List(ctx context.Context, params ListTranscodingsParams, opts ...RequestOption) (*Page[Transcoding], error) {
	return paginate[Transcoding](ctx, func(ctx context.Context, page, perPage *int) (json.RawMessage, error) {
		q := newQB().int("page", page).int("perPage", perPage).
			str("roomId", params.RoomID).str("sessionId", params.SessionID).
			str("hlsId", params.HLSID).strVal("status", string(params.Status)).values()
		return r.client.API.Get(ctx, "/v2/transcodings", &RawRequest{Query: q}, opts...)
	}, params.ListParams, "data", nil)
}

// ListAutoPaging lists transcoding jobs, transparently fetching every page.
func (r *TranscodingsResource) ListAutoPaging(ctx context.Context, params ListTranscodingsParams, opts ...RequestOption) iter.Seq2[Transcoding, error] {
	return autoPage(ctx, func() (*Page[Transcoding], error) { return r.List(ctx, params, opts...) })
}

// Get fetches a transcoding job by id.
func (r *TranscodingsResource) Get(ctx context.Context, id string, opts ...RequestOption) (*Transcoding, error) {
	return doJSONPtr[Transcoding](ctx, r.client, http.MethodGet, "/v2/transcodings/"+url.PathEscape(id), nil, opts...)
}

// Cancel cancels a pending/processing transcoding job.
func (r *TranscodingsResource) Cancel(ctx context.Context, id string, opts ...RequestOption) (*Transcoding, error) {
	return doJSONPtr[Transcoding](ctx, r.client, http.MethodPost, "/v2/transcodings/"+url.PathEscape(id)+"/cancel", nil, opts...)
}
