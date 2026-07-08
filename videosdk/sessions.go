package videosdk

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
)

// SessionStatus is a session's lifecycle state.
type SessionStatus string

const (
	SessionOngoing SessionStatus = "ongoing"
	SessionEnded   SessionStatus = "ended"
)

// ParticipantTimelog is a single join/leave interval for a participant.
type ParticipantTimelog struct {
	Start string  `json:"start,omitempty"`
	End   *string `json:"end,omitempty"`
}

// Participant is a participant within a session.
type Participant struct {
	ParticipantID string               `json:"participantId"`
	Name          string               `json:"name,omitempty"`
	Timelog       []ParticipantTimelog `json:"timelog,omitempty"`
}

// Session is a single live occupancy of a room.
type Session struct {
	ID           string        `json:"id"`
	RoomID       string        `json:"roomId,omitempty"`
	CustomRoomID *string       `json:"customRoomId,omitempty"`
	Start        string        `json:"start,omitempty"`
	End          *string       `json:"end,omitempty"`
	Status       SessionStatus `json:"status,omitempty"`
	Participants []Participant `json:"participants,omitempty"`
	Region       string        `json:"region,omitempty"`
	Links        ResourceLinks `json:"links,omitempty"`
}

// QualityStats is a loosely-typed QoS statistics payload.
type QualityStats = map[string]any

// SessionListParams are the query parameters for [SessionsResource.List].
type SessionListParams struct {
	ListParams
	// Query is an exact match on the room's roomId/customRoomId.
	Query *string
	// RoomID filters by room id.
	RoomID *string
	// CustomRoomID filters by custom room id.
	CustomRoomID *string
	// UserID scopes to a specific user (admin tokens only).
	UserID *string
	// StartDate filters by session start (epoch milliseconds, start of range).
	StartDate *int64
	// EndDate filters by session start (epoch milliseconds, end of range).
	EndDate *int64
	// Status filters by lifecycle state.
	Status *SessionStatus
}

// SessionEndParams are the options for [SessionsResource.End].
type SessionEndParams struct {
	// RoomID is the room id. At least one of RoomID or MeetingID is required.
	RoomID *string
	// MeetingID is an alias for RoomID.
	MeetingID *string
	// SessionID restricts the action to a specific session.
	SessionID *string
	// Force force-kills the session.
	Force *bool
	// IgnoreClosed tolerates an already-closed session.
	IgnoreClosed *bool
}

type sessionEndWire struct {
	RoomID        string  `json:"roomId"`
	SessionID     *string `json:"sessionId,omitempty"`
	IgnoreClosed  *bool   `json:"ignoreClosed,omitempty"`
	VsdkForceKill *bool   `json:"vsdkForceKill,omitempty"`
}

// SessionRemoveParticipantParams are the options for [SessionsResource.RemoveParticipant].
type SessionRemoveParticipantParams struct {
	// ParticipantID is the participant to remove. Required.
	ParticipantID string
	// RoomID is the room id (one of RoomID/SessionID is required to locate the session).
	RoomID *string
	// SessionID restricts the action to a specific session.
	SessionID *string
}

// SessionsResource inspects and controls live and past sessions and their participants.
type SessionsResource struct{ client *Client }

// List lists sessions (paginated).
func (r *SessionsResource) List(ctx context.Context, params SessionListParams, opts ...RequestOption) (*Page[Session], error) {
	return paginate[Session](ctx, func(ctx context.Context, page, perPage *int) (json.RawMessage, error) {
		q := newQB().int("page", page).int("perPage", perPage).
			str("query", params.Query).str("roomId", params.RoomID).str("customRoomId", params.CustomRoomID).
			str("userId", params.UserID).int64("startDate", params.StartDate).int64("endDate", params.EndDate).
			strVal("status", derefEnum(params.Status)).values()
		return r.client.API.Get(ctx, "/v2/sessions", &RawRequest{Query: q}, opts...)
	}, params.ListParams, "data", nil)
}

// ListAutoPaging lists sessions, transparently fetching every page.
func (r *SessionsResource) ListAutoPaging(ctx context.Context, params SessionListParams, opts ...RequestOption) iter.Seq2[Session, error] {
	return autoPage(ctx, func() (*Page[Session], error) { return r.List(ctx, params, opts...) })
}

// Get fetches a session by id.
func (r *SessionsResource) Get(ctx context.Context, sessionID string, opts ...RequestOption) (*Session, error) {
	return doJSONPtr[Session](ctx, r.client, http.MethodGet, "/v2/sessions/"+url.PathEscape(sessionID), nil, opts...)
}

// ListParticipants lists a session's participants (paginated).
func (r *SessionsResource) ListParticipants(ctx context.Context, sessionID string, params ListParams, opts ...RequestOption) (*Page[Participant], error) {
	return r.listParticipants(ctx, "/v2/sessions/"+url.PathEscape(sessionID)+"/participants", params, opts)
}

// ListActiveParticipants lists a session's currently-active participants (paginated).
func (r *SessionsResource) ListActiveParticipants(ctx context.Context, sessionID string, params ListParams, opts ...RequestOption) (*Page[Participant], error) {
	return r.listParticipants(ctx, "/v2/sessions/"+url.PathEscape(sessionID)+"/participants/active", params, opts)
}

func (r *SessionsResource) listParticipants(ctx context.Context, path string, params ListParams, opts []RequestOption) (*Page[Participant], error) {
	return paginate[Participant](ctx, func(ctx context.Context, page, perPage *int) (json.RawMessage, error) {
		q := newQB().int("page", page).int("perPage", perPage).values()
		raw, err := r.client.API.Get(ctx, path, &RawRequest{Query: q}, opts...)
		if err != nil {
			return nil, err
		}
		return reshapeSessionParticipants(raw)
	}, params, "data", nil)
}

// GetParticipant fetches a single participant within a session.
func (r *SessionsResource) GetParticipant(ctx context.Context, sessionID, participantID string, opts ...RequestOption) (*Participant, error) {
	path := "/v2/sessions/" + url.PathEscape(sessionID) + "/participants/" + url.PathEscape(participantID)
	return doJSONPtr[Participant](ctx, r.client, http.MethodGet, path, nil, opts...)
}

// End ends a live session and returns the (now ended) session.
func (r *SessionsResource) End(ctx context.Context, params SessionEndParams, opts ...RequestOption) (*Session, error) {
	roomID := ""
	switch {
	case !strEmpty(params.RoomID):
		roomID = *params.RoomID
	case !strEmpty(params.MeetingID):
		roomID = *params.MeetingID
	default:
		return nil, newValidationError("sessions.End requires RoomID (or MeetingID)")
	}

	// The server only resolves the room via roomId; fold the meetingId alias into it.
	body := sessionEndWire{RoomID: roomID, SessionID: params.SessionID, IgnoreClosed: params.IgnoreClosed, VsdkForceKill: params.Force}
	raw, err := r.client.do(ctx, http.MethodPost, "/v2/sessions/end", &callOptions{body: body}, opts)
	if err != nil {
		return nil, err
	}

	// This endpoint returns the transformForUser shape (meetingId/userMeetingId,
	// no status/links); normalize it to the Session shape the others use.
	var rw struct {
		Session
		MeetingID     *string `json:"meetingId"`
		UserMeetingID *string `json:"userMeetingId"`
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &rw); err != nil {
			return nil, &Error{Kind: KindGeneric, Message: "failed to decode response: " + err.Error(), Method: http.MethodPost, Path: "/v2/sessions/end", cause: err}
		}
	}
	s := rw.Session
	if s.RoomID == "" && rw.MeetingID != nil {
		s.RoomID = *rw.MeetingID
	}
	if strEmpty(s.CustomRoomID) && rw.UserMeetingID != nil {
		s.CustomRoomID = rw.UserMeetingID
	}
	if s.Status == "" {
		if s.End == nil {
			s.Status = SessionOngoing
		} else {
			s.Status = SessionEnded
		}
	}
	return &s, nil
}

// RemoveParticipant removes (kicks) a participant from a live session and returns
// the server's confirmation message.
func (r *SessionsResource) RemoveParticipant(ctx context.Context, params SessionRemoveParticipantParams, opts ...RequestOption) (string, error) {
	if strEmpty(params.RoomID) && strEmpty(params.SessionID) {
		return "", newValidationError("sessions.RemoveParticipant requires RoomID or SessionID to locate the session")
	}
	body := struct {
		ParticipantID string  `json:"participantId"`
		RoomID        *string `json:"roomId,omitempty"`
		SessionID     *string `json:"sessionId,omitempty"`
	}{params.ParticipantID, params.RoomID, params.SessionID}
	return doMessage(ctx, r.client, http.MethodPost, "/v2/sessions/participants/remove", &callOptions{body: body}, opts...)
}

// GetStats fetches aggregated session-level quality stats.
func (r *SessionsResource) GetStats(ctx context.Context, sessionID string, opts ...RequestOption) (QualityStats, error) {
	return doJSON[QualityStats](ctx, r.client, http.MethodGet, "/v2/sessions/"+url.PathEscape(sessionID)+"/stats", nil, opts...)
}

// GetParticipantStats fetches per-participant quality stats, plus resolution usage.
func (r *SessionsResource) GetParticipantStats(ctx context.Context, sessionID, participantID string, opts ...RequestOption) (QualityStats, error) {
	path := "/v2/sessions/" + url.PathEscape(sessionID) + "/participant/" + url.PathEscape(participantID) + "/stats"
	return doJSON[QualityStats](ctx, r.client, http.MethodGet, path, nil, opts...)
}
