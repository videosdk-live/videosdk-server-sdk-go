package videosdk

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
)

// HLSCaptureFormat is a thumbnail capture image format.
type HLSCaptureFormat string

const (
	HLSCapturePNG  HLSCaptureFormat = "png"
	HLSCaptureJPG  HLSCaptureFormat = "jpg"
	HLSCaptureWebP HLSCaptureFormat = "webp"
)

// HLSStream is an HLS stream/recording.
type HLSStream struct {
	ID             string                  `json:"id"`
	ComposerID     string                  `json:"composerId,omitempty"`
	RoomID         string                  `json:"roomId,omitempty"`
	SessionID      string                  `json:"sessionId,omitempty"`
	Mode           string                  `json:"mode,omitempty"`
	Start          string                  `json:"start,omitempty"`
	End            *string                 `json:"end,omitempty"`
	Quality        string                  `json:"quality,omitempty"`
	Orientation    string                  `json:"orientation,omitempty"`
	Duration       *float64                `json:"duration,omitempty"`
	Webhook        *WebhookDeliverySummary `json:"webhook,omitempty"`
	Links          ResourceLinks           `json:"links,omitempty"`
	DownstreamURL  string                  `json:"downstreamUrl,omitempty"`
	PlaybackHLSURL string                  `json:"playbackHlsUrl,omitempty"`
	LivestreamURL  string                  `json:"livestreamUrl,omitempty"`
}

// HLSStartParams are the options for [HLSResource.Start].
type HLSStartParams struct {
	// Composition sets layout, quality, and so on.
	Composition   *Composition
	Transcription *TranscriptionConfig
	WebhookURL    *string
	// Recording is a recording configuration to start alongside HLS.
	Recording map[string]any
	// TemplateURL is an advanced custom template URL (prefer Composition.CustomTemplateURL).
	TemplateURL *string
	ResourceID  *string
}

type hlsStartWire struct {
	RoomID        string               `json:"roomId"`
	Config        *CompositionConfig   `json:"config,omitempty"`
	TemplateURL   string               `json:"templateUrl,omitempty"`
	Transcription *TranscriptionConfig `json:"transcription,omitempty"`
	WebhookURL    *string              `json:"webhookUrl,omitempty"`
	Recording     map[string]any       `json:"recording,omitempty"`
	ResourceID    *string              `json:"resourceId,omitempty"`
}

// HLSCaptureParams are the options for [HLSResource.Capture].
type HLSCaptureParams struct {
	RoomID string           `json:"roomId"`
	Format HLSCaptureFormat `json:"format,omitempty"`
	Width  *int             `json:"width,omitempty"`
	Height *int             `json:"height,omitempty"`
	// Time captures the frame at that timestamp (seconds); omit for real-time capture.
	Time *int `json:"time,omitempty"`
}

// HLSCaptureResult is the result of [HLSResource.Capture].
type HLSCaptureResult struct {
	Message  string `json:"message"`
	RoomID   string `json:"roomId"`
	FilePath string `json:"filePath,omitempty"`
	FileSize *int64 `json:"fileSize,omitempty"`
	FileName string `json:"fileName,omitempty"`
}

// HLSListParams are the query parameters for [HLSResource.List].
type HLSListParams struct {
	ListParams
	RoomID    *string
	SessionID *string
	// UserID scopes to a specific user (admin tokens only).
	UserID *string
	Query  *string
}

// HLSResource is the HLS API.
//
// Start(roomID, params) begins HLS and returns an [EgressHandle]; Get(roomID)
// fetches the room's currently-active stream (with playback URLs); Stop(handle)
// ends it.
type HLSResource struct{ client *Client }

// Start begins HLS for a room and returns an [EgressHandle].
func (r *HLSResource) Start(ctx context.Context, roomID string, params HLSStartParams, opts ...RequestOption) (EgressHandle, error) {
	mapped := compositionToConfig(params.Composition, LayoutPrioritySpeaker)
	templateURL := ""
	if params.TemplateURL != nil {
		templateURL = *params.TemplateURL
	}
	if mapped.templateURL != "" {
		templateURL = mapped.templateURL // a custom composition layout overrides the explicit templateUrl
	}
	body := hlsStartWire{
		RoomID:        roomID,
		Config:        mapped.config,
		TemplateURL:   templateURL,
		Transcription: params.Transcription,
		WebhookURL:    params.WebhookURL,
		Recording:     params.Recording,
		ResourceID:    params.ResourceID,
	}
	raw, err := r.client.do(ctx, http.MethodPost, "/v2/hls/start", &callOptions{body: body}, opts)
	if err != nil {
		return EgressHandle{}, err
	}
	return toEgressHandle(EgressHLS, roomID, raw), nil
}

// Stop stops HLS. Pass the Start [EgressHandle] (or EgressHandle{RoomID: roomID}).
func (r *HLSResource) Stop(ctx context.Context, target EgressHandle, opts ...RequestOption) (string, error) {
	body := struct {
		RoomID string  `json:"roomId"`
		ID     *string `json:"id,omitempty"`
	}{target.RoomID, nilIfEmpty(target.ID)}
	return doMessage(ctx, r.client, http.MethodPost, "/v2/hls/end", &callOptions{body: body}, opts...)
}

// Get fetches the room's currently-active HLS stream (with playback URLs). It
// returns a not-found error if none is active.
func (r *HLSResource) Get(ctx context.Context, roomID string, opts ...RequestOption) (*HLSStream, error) {
	raw, err := r.client.do(ctx, http.MethodGet, "/v2/hls/"+url.PathEscape(roomID)+"/active", nil, opts)
	if err != nil {
		return nil, err
	}
	var env struct {
		Data *struct {
			HLSStream
			MeetingID string `json:"meetingId"`
		} `json:"data"`
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &env); err != nil {
			return nil, &Error{Kind: KindGeneric, Message: "failed to decode response: " + err.Error(), Method: http.MethodGet, Path: "/v2/hls/" + roomID + "/active", cause: err}
		}
	}
	if env.Data == nil {
		return nil, &Error{Kind: KindNotFound, Message: "no active HLS stream for room " + roomID, Path: "/v2/hls/" + roomID + "/active"}
	}
	s := env.Data.HLSStream
	if s.RoomID == "" {
		s.RoomID = env.Data.MeetingID
	}
	return &s, nil
}

// GetByID fetches an HLS stream by its id (as opposed to [HLSResource.Get] by room).
func (r *HLSResource) GetByID(ctx context.Context, id string, opts ...RequestOption) (*HLSStream, error) {
	return doJSONPtr[HLSStream](ctx, r.client, http.MethodGet, "/v2/hls/"+url.PathEscape(id), nil, opts...)
}

// Capture captures a thumbnail from the live HLS.
func (r *HLSResource) Capture(ctx context.Context, params HLSCaptureParams, opts ...RequestOption) (*HLSCaptureResult, error) {
	return doJSONPtr[HLSCaptureResult](ctx, r.client, http.MethodPost, "/v2/hls/capture", &callOptions{body: params}, opts...)
}

// List lists HLS streams (paginated).
func (r *HLSResource) List(ctx context.Context, params HLSListParams, opts ...RequestOption) (*Page[HLSStream], error) {
	return paginate[HLSStream](ctx, func(ctx context.Context, page, perPage *int) (json.RawMessage, error) {
		q := newQB().int("page", page).int("perPage", perPage).
			str("roomId", params.RoomID).str("sessionId", params.SessionID).
			str("userId", params.UserID).str("query", params.Query).values()
		return r.client.API.Get(ctx, "/v2/hls", &RawRequest{Query: q}, opts...)
	}, params.ListParams, "data", nil)
}

// ListAutoPaging lists HLS streams, transparently fetching every page.
func (r *HLSResource) ListAutoPaging(ctx context.Context, params HLSListParams, opts ...RequestOption) iter.Seq2[HLSStream, error] {
	return autoPage(ctx, func() (*Page[HLSStream], error) { return r.List(ctx, params, opts...) })
}

// Delete deletes a finished HLS recording.
func (r *HLSResource) Delete(ctx context.Context, id string, opts ...RequestOption) (string, error) {
	return doMessage(ctx, r.client, http.MethodDelete, "/v2/hls/"+url.PathEscape(id), nil, opts...)
}
