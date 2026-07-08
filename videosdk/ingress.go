package videosdk

import (
	"context"
	"net/url"
	"strings"
	"time"
)

// buildIngressURL builds "<base><path>?<query>", including only non-empty params.
func buildIngressURL(base, path string, params map[string]string) string {
	base = strings.TrimRight(base, "/")
	q := url.Values{}
	for k, v := range params {
		if v != "" {
			q.Set(k, v)
		}
	}
	if enc := q.Encode(); enc != "" {
		return base + path + "?" + enc
	}
	return base + path
}

func trueStr(b *bool) string {
	if b != nil && *b {
		return "true"
	}
	return ""
}

/* -------------------------------- WHIP ---------------------------------- */

// CreateWhipParams are the options for [WhipResource.Create].
type CreateWhipParams struct {
	// ParticipantID is the publisher's participant id. Auto-generated (whip-<uuid>) if empty.
	ParticipantID string
	// Name is the display name shown for the publisher.
	Name string
	// ExpiresIn is how long the publish credential stays valid. Defaults to 1h.
	ExpiresIn time.Duration
	// UseExistingPeer reuses an existing participant instead of creating a new one.
	UseExistingPeer *bool
}

// WhipIngress is a WHIP ingest credential. Create is a local builder (no network
// call): POST your SDP offer to URL (Content-Type application/sdp) with
// Authorization: Token; the server replies with the SDP answer.
type WhipIngress struct {
	// URL is the WHIP endpoint — POST the SDP offer here.
	URL string
	// Token authorizes the publish. Sensitive — short-lived; don't log.
	Token string
	// StreamKey is an alias for Token (some WHIP tools call it the bearer token / stream key).
	StreamKey     string
	RoomID        string
	ParticipantID string
	DisplayName   string
	// SessionID, if set, targets a specific session on Delete (e.g. from the publish Location header).
	SessionID string
}

// WhipResource is the WHIP ingress API — WebRTC-HTTP publish into a room.
type WhipResource struct{ client *Client }

// Create builds a WHIP publish credential (URL + token). Synchronous — no network call.
func (r *WhipResource) Create(roomID string, params CreateWhipParams) (*WhipIngress, error) {
	participantID := params.ParticipantID
	if participantID == "" {
		participantID = "whip-" + randomUUID()
	}
	token, err := r.client.mintAPIToken(params.ExpiresIn)
	if err != nil {
		return nil, err
	}
	u := buildIngressURL(r.client.baseURL, "/v2/whip", map[string]string{
		"roomId": roomID, "participantId": participantID,
		"displayName": params.Name, "useExistingPeer": trueStr(params.UseExistingPeer),
	})
	return &WhipIngress{
		URL: u, Token: token, StreamKey: token,
		RoomID: roomID, ParticipantID: participantID, DisplayName: params.Name,
	}, nil
}

// Delete tears down a WHIP publisher. Pass the WhipIngress from Create (its
// SessionID targets a specific session directly when set; otherwise the room's
// active session is resolved).
func (r *WhipResource) Delete(ctx context.Context, target WhipIngress, opts ...RequestOption) error {
	sessionID := target.SessionID
	if sessionID == "" {
		resolved, err := resolveActiveSessionID(ctx, r.client, target.RoomID)
		if err != nil {
			return err
		}
		sessionID = resolved
	}
	if sessionID == "" {
		return &Error{Kind: KindNotFound, Message: "no active session for room " + target.RoomID, Path: "/v2/whip/" + target.RoomID}
	}
	q := newQB().strVal("participantId", target.ParticipantID).strVal("displayName", target.DisplayName).values()
	_, err := r.client.API.Delete(ctx, "/v2/whip/sessions/"+url.PathEscape(sessionID), &RawRequest{Query: q}, opts...)
	return err
}

/* -------------------------------- WHEP ---------------------------------- */

// WhepSource selects the remote participant a WHEP subscriber pulls.
type WhepSource struct {
	ParticipantID string
}

// CreateWhepParams are the options for [WhepResource.Create].
type CreateWhepParams struct {
	// ParticipantID is the subscriber's own participant id. Auto-generated (whep-<uuid>) if empty.
	ParticipantID string
	// Source selects which remote participant to pull. Omit to let the server choose a default.
	Source *WhepSource
	// ExpiresIn is how long the playback credential stays valid. Defaults to 1h.
	ExpiresIn time.Duration
}

// WhepPlayback is a WHEP playback credential. Create is a local builder (no network
// call): POST your SDP offer to URL with Authorization: Token for the SDP answer.
type WhepPlayback struct {
	// URL is the WHEP endpoint — POST the SDP offer here.
	URL string
	// Token authorizes the pull. Sensitive — short-lived; don't log.
	Token         string
	RoomID        string
	ParticipantID string
	// RemotePeerID is the remote participant being pulled (when a Source was given).
	RemotePeerID string
	// SessionID, if set, targets a specific session on Delete.
	SessionID string
}

// WhepResource is the WHEP egress API — standards-based WebRTC pull from a room.
// It requires an already-active session in the room.
type WhepResource struct{ client *Client }

// Create builds a WHEP playback credential (URL + token). Synchronous — no network call.
func (r *WhepResource) Create(roomID string, params CreateWhepParams) (*WhepPlayback, error) {
	participantID := params.ParticipantID
	if participantID == "" {
		participantID = "whep-" + randomUUID()
	}
	remotePeerID := ""
	if params.Source != nil {
		remotePeerID = params.Source.ParticipantID
	}
	token, err := r.client.mintAPIToken(params.ExpiresIn)
	if err != nil {
		return nil, err
	}
	u := buildIngressURL(r.client.baseURL, "/v2/whep", map[string]string{
		"roomId": roomID, "participantId": participantID, "remotePeerId": remotePeerID,
	})
	return &WhepPlayback{URL: u, Token: token, RoomID: roomID, ParticipantID: participantID, RemotePeerID: remotePeerID}, nil
}

// Delete tears down a WHEP subscriber. Pass the WhepPlayback from Create.
func (r *WhepResource) Delete(ctx context.Context, target WhepPlayback, opts ...RequestOption) error {
	sessionID := target.SessionID
	if sessionID == "" {
		resolved, err := resolveActiveSessionID(ctx, r.client, target.RoomID)
		if err != nil {
			return err
		}
		sessionID = resolved
	}
	if sessionID == "" {
		return &Error{Kind: KindNotFound, Message: "no active session for room " + target.RoomID, Path: "/v2/whep/" + target.RoomID}
	}
	q := newQB().strVal("participantId", target.ParticipantID).strVal("remotePeerId", target.RemotePeerID).values()
	_, err := r.client.API.Delete(ctx, "/v2/whep/sessions/"+url.PathEscape(sessionID), &RawRequest{Query: q}, opts...)
	return err
}

/* ---------------------------- socket ingest ----------------------------- */

// SocketIngressAgent is agent metadata to associate with an ingest session.
type SocketIngressAgent struct {
	ID       string         `json:"id"`
	Type     string         `json:"type,omitempty"`
	Metadata map[string]any `json:"metadata,omitempty"`
}

// CreateSocketIngressParams are the options for [SocketIngressResource.Create].
type CreateSocketIngressParams struct {
	// ParticipantID is the streamed-in participant's id. Auto-generated if empty.
	ParticipantID string
	// Name is the display name for the participant.
	Name     string
	Metadata map[string]any
	Agent    *SocketIngressAgent
	// Region is where to run the ingest session.
	Region string
}

// SocketIngress is a socket-ingest session. Its single-use handle is the Ref embedded in WSURL.
type SocketIngress struct {
	// WSURL is the single-use WebSocket URL (valid ~90s). Connect and stream media/data frames.
	WSURL     string `json:"wsUrl"`
	RoomID    string `json:"roomId"`
	ExpiresIn int    `json:"expiresIn"`
	// Ref is the single-use handle parsed from WSURL.
	Ref string `json:"-"`
}

type socketIngressParticipant struct {
	ID       string         `json:"id,omitempty"`
	Name     string         `json:"name,omitempty"`
	Metadata map[string]any `json:"metadata,omitempty"`
}

type socketIngressWire struct {
	RoomID      string                    `json:"roomId"`
	Participant *socketIngressParticipant `json:"participant,omitempty"`
	Agent       *SocketIngressAgent       `json:"agent,omitempty"`
	Region      string                    `json:"region,omitempty"`
}

func extractWSRef(wsURL string) string {
	u, err := url.Parse(wsURL)
	if err != nil {
		return ""
	}
	return u.Query().Get("ref")
}

// SocketIngressResource streams media/data frames into a room over a single-use
// WebSocket URL. To tear down, close the socket (the URL also expires after ~90s).
type SocketIngressResource struct{ client *Client }

// Create creates a socket-ingest session for a room.
func (r *SocketIngressResource) Create(ctx context.Context, roomID string, params CreateSocketIngressParams, opts ...RequestOption) (*SocketIngress, error) {
	var participant *socketIngressParticipant
	if params.ParticipantID != "" || params.Name != "" || params.Metadata != nil {
		participant = &socketIngressParticipant{ID: params.ParticipantID, Name: params.Name, Metadata: params.Metadata}
	}
	body := socketIngressWire{RoomID: roomID, Participant: participant, Agent: params.Agent, Region: params.Region}
	res, err := doDataJSON[SocketIngress](ctx, r.client, "POST", "/v2/ingest/sessions", &callOptions{body: body}, opts...)
	if err != nil {
		return nil, err
	}
	res.Ref = extractWSRef(res.WSURL)
	return res, nil
}
