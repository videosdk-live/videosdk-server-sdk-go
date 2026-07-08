package videosdk

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
)

// AutoCloseType controls what happens when a room's session ends.
type AutoCloseType string

const (
	// AutoCloseSessionEnds ends the session (the default).
	AutoCloseSessionEnds AutoCloseType = "session-ends"
	// AutoCloseSessionEndAndDeactivate ends the session and deactivates the room.
	AutoCloseSessionEndAndDeactivate AutoCloseType = "session-end-and-deactivate"
)

// RoomWebhook is a room-level webhook subscription (the wire shape carried on a room).
type RoomWebhook struct {
	// EndPoint is the HTTPS endpoint that receives room/session events (≤512 chars).
	EndPoint string `json:"endPoint"`
	// Events are the event names to subscribe to; wildcard patterns like "session*" are accepted.
	Events []string `json:"events"`
}

// AutoCloseConfig is the auto-close behavior for a room's session.
type AutoCloseConfig struct {
	Type AutoCloseType `json:"type,omitempty"`
	// Duration is the max session duration in seconds.
	Duration *int `json:"duration,omitempty"`
}

// MultiComposition independently starts multiple compositions of the same type.
type MultiComposition struct {
	Recording *bool `json:"recording,omitempty"`
	HLS       *bool `json:"hls,omitempty"`
	RTMP      *bool `json:"rtmp,omitempty"`
}

// AutoStartConfig configures compositions to start automatically when a session
// begins. Each entry mirrors the corresponding composition's start options and is
// passed through to the API as-is.
type AutoStartConfig struct {
	Recording map[string]any `json:"recording,omitempty"`
	HLS       map[string]any `json:"hls,omitempty"`
	Composite map[string]any `json:"composite,omitempty"`
}

// RoomWebhookInput subscribes a room to its session events.
type RoomWebhookInput struct {
	// URL is the HTTPS endpoint that receives room/session events (≤512 chars).
	URL string
	// Events are the event names to subscribe to; wildcard patterns like "session*" are accepted.
	Events []string
}

// AutoCloseConfigInput is the auto-close behavior for a room's session.
type AutoCloseConfigInput struct {
	// AfterInactiveSeconds automatically closes the session after this many seconds.
	AfterInactiveSeconds *int
	// Type is what happens when the session closes; defaults to AutoCloseSessionEnds.
	Type AutoCloseType
}

// RoomCreateParams are the options for [RoomsResource.Create].
type RoomCreateParams struct {
	// CustomRoomID is a caller-supplied stable id. Creation is idempotent on this value.
	CustomRoomID *string
	// GeoFence pins the room to a region; falls back to the API key's region.
	GeoFence *string
	// Webhook subscribes the room to its session events.
	Webhook *RoomWebhookInput
	// AutoCloseConfig sets the auto-close behavior when the session ends.
	AutoCloseConfig *AutoCloseConfigInput
	// AutoStartConfig starts compositions automatically when a session begins.
	AutoStartConfig *AutoStartConfig
	// MultiComposition independently starts multiple compositions of the same type.
	MultiComposition *MultiComposition
	// AllowedParticipantIDs restricts which participant ids may join.
	AllowedParticipantIDs []string
}

type roomCreateWire struct {
	CustomRoomID          *string           `json:"customRoomId,omitempty"`
	GeoFence              *string           `json:"geoFence,omitempty"`
	AutoStartConfig       *AutoStartConfig  `json:"autoStartConfig,omitempty"`
	MultiComposition      *MultiComposition `json:"multiComposition,omitempty"`
	AllowedParticipantIDs []string          `json:"allowedParticipantIds,omitempty"`
	Webhook               *RoomWebhook      `json:"webhook,omitempty"`
	AutoCloseConfig       *AutoCloseConfig  `json:"autoCloseConfig,omitempty"`
}

// Room is a room (a.k.a. "meeting"): a durable id that hosts live sessions.
type Room struct {
	ID                    string           `json:"id"`
	RoomID                string           `json:"roomId"`
	CustomRoomID          *string          `json:"customRoomId,omitempty"`
	APIKey                string           `json:"apiKey,omitempty"`
	GeoFence              *string          `json:"geoFence,omitempty"`
	Disabled              bool             `json:"disabled,omitempty"`
	Webhook               *RoomWebhook     `json:"webhook,omitempty"`
	AutoCloseConfig       *AutoCloseConfig `json:"autoCloseConfig,omitempty"`
	AutoStartConfig       json.RawMessage  `json:"autoStartConfig,omitempty"`
	MultiComposition      json.RawMessage  `json:"multiComposition,omitempty"`
	AllowedParticipantIDs []string         `json:"allowedParticipantIds,omitempty"`
	CreatedAt             string           `json:"createdAt,omitempty"`
	UpdatedAt             string           `json:"updatedAt,omitempty"`
	Links                 ResourceLinks    `json:"links,omitempty"`
}

// RoomValidation is the result of [RoomsResource.Validate].
type RoomValidation struct {
	// Valid reports whether the id belongs to the caller (matches a roomId or customRoomId).
	Valid bool
	// RoomID is the id that was validated (echoed back).
	RoomID string
	// Room is the resolved room, present only when Valid.
	Room *Room
}

// RoomListParams are the query parameters for [RoomsResource.List].
type RoomListParams struct {
	ListParams
	// Query is an exact match on roomId or customRoomId.
	Query *string
	// UserID scopes the listing to a specific user (admin tokens only).
	UserID *string
}

// RoomsResource is the rooms (meetings) API.
type RoomsResource struct{ client *Client }

// Create creates a room. It is idempotent when CustomRoomID is supplied.
func (r *RoomsResource) Create(ctx context.Context, params RoomCreateParams, opts ...RequestOption) (*Room, error) {
	body := roomCreateWire{
		CustomRoomID:          params.CustomRoomID,
		GeoFence:              params.GeoFence,
		AutoStartConfig:       params.AutoStartConfig,
		MultiComposition:      params.MultiComposition,
		AllowedParticipantIDs: params.AllowedParticipantIDs,
	}
	if params.Webhook != nil {
		body.Webhook = &RoomWebhook{EndPoint: params.Webhook.URL, Events: params.Webhook.Events}
	}
	if params.AutoCloseConfig != nil {
		t := params.AutoCloseConfig.Type
		if t == "" {
			t = AutoCloseSessionEnds
		}
		body.AutoCloseConfig = &AutoCloseConfig{Type: t, Duration: params.AutoCloseConfig.AfterInactiveSeconds}
	}
	return doJSONPtr[Room](ctx, r.client, http.MethodPost, "/v2/rooms", &callOptions{body: body}, opts...)
}

// List lists rooms (paginated).
func (r *RoomsResource) List(ctx context.Context, params RoomListParams, opts ...RequestOption) (*Page[Room], error) {
	return paginate[Room](ctx, func(ctx context.Context, page, perPage *int) (json.RawMessage, error) {
		q := newQB().int("page", page).int("perPage", perPage).
			str("query", params.Query).str("userId", params.UserID).values()
		return r.client.API.Get(ctx, "/v2/rooms", &RawRequest{Query: q}, opts...)
	}, params.ListParams, "data", nil)
}

// ListAutoPaging lists rooms, transparently fetching every page.
func (r *RoomsResource) ListAutoPaging(ctx context.Context, params RoomListParams, opts ...RequestOption) iter.Seq2[Room, error] {
	return autoPage(ctx, func() (*Page[Room], error) { return r.List(ctx, params, opts...) })
}

// Get fetches a room by id, roomId, or customRoomId.
func (r *RoomsResource) Get(ctx context.Context, roomID string, opts ...RequestOption) (*Room, error) {
	return doJSONPtr[Room](ctx, r.client, http.MethodGet, "/v2/rooms/"+url.PathEscape(roomID), nil, opts...)
}

// Validate reports whether a room id belongs to the caller. It returns
// {Valid, RoomID} (with the resolved Room when valid) instead of returning an
// error for an unknown id — the API answers those with 400/402/404.
func (r *RoomsResource) Validate(ctx context.Context, roomID string, opts ...RequestOption) (*RoomValidation, error) {
	room, err := doJSONPtr[Room](ctx, r.client, http.MethodGet, "/v2/rooms/validate/"+url.PathEscape(roomID), nil, opts...)
	if err != nil {
		if e, ok := AsError(err); ok && (e.HTTPStatus == 400 || e.HTTPStatus == 402 || e.HTTPStatus == 404) {
			return &RoomValidation{Valid: false, RoomID: roomID}, nil
		}
		return nil, err
	}
	resolved := room.RoomID
	if resolved == "" {
		resolved = roomID
	}
	return &RoomValidation{Valid: true, RoomID: resolved, Room: room}, nil
}

// End deactivates (disables) a room and returns the now-disabled room.
//
// Unlike Get/Validate, this resolves only the VideoSDK roomId — a customRoomId is
// rejected with 402.
func (r *RoomsResource) End(ctx context.Context, roomID string, opts ...RequestOption) (*Room, error) {
	body := map[string]string{"roomId": roomID}
	return doJSONPtr[Room](ctx, r.client, http.MethodPost, "/v2/rooms/deactivate", &callOptions{body: body}, opts...)
}
