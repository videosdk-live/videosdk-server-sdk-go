package videosdk

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
)

// RTMPStream is an RTMP destination.
type RTMPStream struct {
	// URL is the RTMP ingest URL.
	URL string `json:"url"`
	// StreamKey is the RTMP stream key.
	StreamKey string `json:"streamKey"`
}

// Livestream is an RTMP-out livestream.
type Livestream struct {
	ID         string                  `json:"id"`
	ComposerID string                  `json:"composerId,omitempty"`
	RoomID     string                  `json:"roomId,omitempty"`
	SessionID  string                  `json:"sessionId,omitempty"`
	Outputs    []RTMPStream            `json:"outputs,omitempty"`
	Start      string                  `json:"start,omitempty"`
	End        *string                 `json:"end,omitempty"`
	Region     string                  `json:"region,omitempty"`
	Webhook    *WebhookDeliverySummary `json:"webhook,omitempty"`
	Links      ResourceLinks           `json:"links,omitempty"`
}

// RTMPStartParams are the options for [RTMPResource.Start].
type RTMPStartParams struct {
	// Streams are the RTMP destinations. Required, non-empty.
	Streams []RTMPStream
	// Composition sets layout, quality, and so on. A layout is required for RTMP.
	Composition   *Composition
	Transcription *TranscriptionConfig
	ResourceID    *string
}

type rtmpStartWire struct {
	RoomID        string               `json:"roomId"`
	Outputs       []RTMPStream         `json:"outputs"`
	Config        *CompositionConfig   `json:"config,omitempty"`
	TemplateURL   string               `json:"templateUrl,omitempty"`
	Transcription *TranscriptionConfig `json:"transcription,omitempty"`
	ResourceID    *string              `json:"resourceId,omitempty"`
}

// RTMPListParams are the query parameters for [RTMPResource.List].
type RTMPListParams struct {
	ListParams
	RoomID    *string
	SessionID *string
	// UserID scopes to a specific user (admin tokens only).
	UserID *string
	Query  *string
}

// RTMPResource is the RTMP-out API — push a room to RTMP destinations.
//
// Start(roomID, {Streams}) begins the livestream and returns an [EgressHandle];
// Stop(handle) ends it.
type RTMPResource struct{ client *Client }

// Start begins an RTMP livestream and returns an [EgressHandle].
func (r *RTMPResource) Start(ctx context.Context, roomID string, params RTMPStartParams, opts ...RequestOption) (EgressHandle, error) {
	if len(params.Streams) == 0 {
		return EgressHandle{}, newValidationError("rtmp.Start requires at least one destination in Streams")
	}
	mapped := compositionToConfig(params.Composition, LayoutPrioritySpeaker)
	body := rtmpStartWire{
		RoomID:        roomID,
		Outputs:       params.Streams,
		Config:        mapped.config,
		TemplateURL:   mapped.templateURL,
		Transcription: params.Transcription,
		ResourceID:    params.ResourceID,
	}
	raw, err := r.client.do(ctx, http.MethodPost, "/v2/livestreams/start", &callOptions{body: body}, opts)
	if err != nil {
		return EgressHandle{}, err
	}
	return toEgressHandle(EgressLivestream, roomID, raw), nil
}

// Stop stops an RTMP livestream. Pass the Start [EgressHandle] (or EgressHandle{RoomID: roomID}).
func (r *RTMPResource) Stop(ctx context.Context, target EgressHandle, opts ...RequestOption) (string, error) {
	body := struct {
		RoomID string  `json:"roomId"`
		ID     *string `json:"id,omitempty"`
	}{target.RoomID, nilIfEmpty(target.ID)}
	return doMessage(ctx, r.client, http.MethodPost, "/v2/livestreams/end", &callOptions{body: body}, opts...)
}

// List lists livestreams (paginated).
func (r *RTMPResource) List(ctx context.Context, params RTMPListParams, opts ...RequestOption) (*Page[Livestream], error) {
	return paginate[Livestream](ctx, func(ctx context.Context, page, perPage *int) (json.RawMessage, error) {
		q := newQB().int("page", page).int("perPage", perPage).
			str("roomId", params.RoomID).str("sessionId", params.SessionID).
			str("userId", params.UserID).str("query", params.Query).values()
		return r.client.API.Get(ctx, "/v2/livestreams", &RawRequest{Query: q}, opts...)
	}, params.ListParams, "data", nil)
}

// ListAutoPaging lists livestreams, transparently fetching every page.
func (r *RTMPResource) ListAutoPaging(ctx context.Context, params RTMPListParams, opts ...RequestOption) iter.Seq2[Livestream, error] {
	return autoPage(ctx, func() (*Page[Livestream], error) { return r.List(ctx, params, opts...) })
}

// Get fetches a livestream by id.
func (r *RTMPResource) Get(ctx context.Context, id string, opts ...RequestOption) (*Livestream, error) {
	return doJSONPtr[Livestream](ctx, r.client, http.MethodGet, "/v2/livestreams/"+url.PathEscape(id), nil, opts...)
}
