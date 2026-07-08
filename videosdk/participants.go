package videosdk

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
)

// ParticipantsResource is the room-keyed view over a room's live participants.
//
// It is a convenience over [SessionsResource]: these methods resolve the room's
// current (ongoing) session for you, so you work with a roomId instead of a
// sessionId. For historical sessions/participants, use Sessions directly.
type ParticipantsResource struct{ client *Client }

// List lists the active participants in a room's current session (paginated).
// It resolves to an empty page when the room has no live session.
func (r *ParticipantsResource) List(ctx context.Context, roomID string, params ListParams, opts ...RequestOption) (*Page[Participant], error) {
	sessionID, err := resolveActiveSessionID(ctx, r.client, roomID)
	if err != nil {
		return nil, err
	}
	if sessionID == "" {
		return staticPage([]Participant{}), nil
	}
	path := "/v2/sessions/" + url.PathEscape(sessionID) + "/participants/active"
	return paginate[Participant](ctx, func(ctx context.Context, page, perPage *int) (json.RawMessage, error) {
		q := newQB().int("page", page).int("perPage", perPage).values()
		raw, err := r.client.API.Get(ctx, path, &RawRequest{Query: q}, opts...)
		if err != nil {
			return nil, err
		}
		return reshapeSessionParticipants(raw)
	}, params, "data", nil)
}

// ListAutoPaging lists a room's active participants, transparently fetching every page.
func (r *ParticipantsResource) ListAutoPaging(ctx context.Context, roomID string, params ListParams, opts ...RequestOption) iter.Seq2[Participant, error] {
	return autoPage(ctx, func() (*Page[Participant], error) { return r.List(ctx, roomID, params, opts...) })
}

// Get fetches a single active participant in a room's current session. It returns
// a not-found error when the room has no live session.
func (r *ParticipantsResource) Get(ctx context.Context, roomID, participantID string, opts ...RequestOption) (*Participant, error) {
	sessionID, err := resolveActiveSessionID(ctx, r.client, roomID)
	if err != nil {
		return nil, err
	}
	if sessionID == "" {
		return nil, &Error{Kind: KindNotFound, Message: "no active session for room " + roomID, Path: "/v2/rooms/" + roomID}
	}
	path := "/v2/sessions/" + url.PathEscape(sessionID) + "/participants/" + url.PathEscape(participantID)
	return doJSONPtr[Participant](ctx, r.client, http.MethodGet, path, nil, opts...)
}

// Remove removes (kicks) a participant from a room's live session and returns the
// server's confirmation message. The active session is resolved from roomID.
func (r *ParticipantsResource) Remove(ctx context.Context, roomID, participantID string, opts ...RequestOption) (string, error) {
	body := struct {
		RoomID        string `json:"roomId"`
		ParticipantID string `json:"participantId"`
	}{roomID, participantID}
	return doMessage(ctx, r.client, http.MethodPost, "/v2/sessions/participants/remove", &callOptions{body: body}, opts...)
}
