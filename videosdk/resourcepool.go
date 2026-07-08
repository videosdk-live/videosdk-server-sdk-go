package videosdk

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
)

// ResourceStatus is a composition resource unit's status.
type ResourceStatus string

const (
	ResourcePending   ResourceStatus = "pending"
	ResourceIdle      ResourceStatus = "idle"
	ResourceComposing ResourceStatus = "composing"
	ResourceReleased  ResourceStatus = "released"
)

// ComposerType is the composer type used when acquiring units.
type ComposerType string

const (
	ComposerRecording ComposerType = "recording"
	ComposerHLS       ComposerType = "hls"
	ComposerRTMP      ComposerType = "rtmp"
)

// ResourceMode is the capture mode.
type ResourceMode string

const (
	ResourceModeVideoAndAudio ResourceMode = "video-and-audio"
	ResourceModeAudio         ResourceMode = "audio"
)

// ResourceQuality is the output quality.
type ResourceQuality string

const (
	ResourceQualityLow  ResourceQuality = "low"
	ResourceQualityMed  ResourceQuality = "med"
	ResourceQualityHigh ResourceQuality = "high"
)

// ResourceUnit is a pre-acquired composition resource unit (Enterprise).
type ResourceUnit struct {
	ID          string          `json:"id"`
	Status      ResourceStatus  `json:"status,omitempty"`
	Type        string          `json:"type,omitempty"`
	Mode        ResourceMode    `json:"mode,omitempty"`
	Quality     ResourceQuality `json:"quality,omitempty"`
	ComposerIDs []string        `json:"composerIds,omitempty"`
	WebhookURL  string          `json:"webhookUrl,omitempty"`
}

// ListResourcesParams are the query parameters for [ResourcePoolResource.List].
type ListResourcesParams struct {
	ListParams
	Status ResourceStatus
}

// AcquireResourceParams are the options for [ResourcePoolResource.Acquire].
type AcquireResourceParams struct {
	// Type is the composer type to pre-warm. Required.
	Type ComposerType `json:"type"`
	// WebhookURL is the webhook for unit events. Required.
	WebhookURL string `json:"webhookUrl"`
	// Units is the number of units (default 1).
	Units   *int            `json:"units,omitempty"`
	Mode    ResourceMode    `json:"mode,omitempty"`
	Quality ResourceQuality `json:"quality,omitempty"`
}

// ReleaseResourceResult is the outcome of releasing a single unit.
type ReleaseResourceResult struct {
	ID      string `json:"id"`
	Success bool   `json:"success"`
	Msg     string `json:"msg,omitempty"`
}

// ResourcePoolResource pre-acquires and releases composition units (Enterprise).
type ResourcePoolResource struct{ client *Client }

// List lists resource units (paginated).
func (r *ResourcePoolResource) List(ctx context.Context, params ListResourcesParams, opts ...RequestOption) (*Page[ResourceUnit], error) {
	return paginate[ResourceUnit](ctx, func(ctx context.Context, page, perPage *int) (json.RawMessage, error) {
		q := newQB().int("page", page).int("perPage", perPage).strVal("status", string(params.Status)).values()
		return r.client.API.Get(ctx, "/v2/resource", &RawRequest{Query: q}, opts...)
	}, params.ListParams, "data", nil)
}

// ListAutoPaging lists resource units, transparently fetching every page.
func (r *ResourcePoolResource) ListAutoPaging(ctx context.Context, params ListResourcesParams, opts ...RequestOption) iter.Seq2[ResourceUnit, error] {
	return autoPage(ctx, func() (*Page[ResourceUnit], error) { return r.List(ctx, params, opts...) })
}

// Get fetches a resource unit by id.
func (r *ResourcePoolResource) Get(ctx context.Context, id string, opts ...RequestOption) (*ResourceUnit, error) {
	return doDataJSON[ResourceUnit](ctx, r.client, http.MethodGet, "/v2/resource/"+url.PathEscape(id), nil, opts...)
}

// Acquire pre-acquires N composition units (Enterprise tier only).
func (r *ResourcePoolResource) Acquire(ctx context.Context, params AcquireResourceParams, opts ...RequestOption) ([]ResourceUnit, error) {
	res, err := doDataJSON[[]ResourceUnit](ctx, r.client, http.MethodPost, "/v2/resource/acquire", &callOptions{body: params}, opts...)
	if err != nil {
		return nil, err
	}
	return *res, nil
}

// Release releases units by id (only idle units are released).
func (r *ResourcePoolResource) Release(ctx context.Context, ids []string, opts ...RequestOption) ([]ReleaseResourceResult, error) {
	body := map[string]any{"ids": ids}
	res, err := doDataJSON[[]ReleaseResourceResult](ctx, r.client, http.MethodPost, "/v2/resource/release", &callOptions{body: body}, opts...)
	if err != nil {
		return nil, err
	}
	return *res, nil
}
