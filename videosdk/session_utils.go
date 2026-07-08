package videosdk

import (
	"context"
	"encoding/json"
)

// resolveActiveSessionID resolves a room's current (ongoing) session id, or ""
// if none is live. Shared by the room-keyed resources (participants, WHIP/WHEP
// teardown).
func resolveActiveSessionID(ctx context.Context, c *Client, roomID string) (string, error) {
	q := newQB().strVal("roomId", roomID).strVal("status", "ongoing").intVal("perPage", 1).values()
	raw, err := c.API.Get(ctx, "/v2/sessions", &RawRequest{Query: q})
	if err != nil {
		return "", err
	}
	var env struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return "", nil
	}
	if len(env.Data) > 0 {
		return env.Data[0].ID, nil
	}
	return "", nil
}

// reshapeSessionParticipants converts the session-shaped participants response
// ({pageInfo, data: Session|[Session]}) into the standard {pageInfo, data:[…]}
// envelope the paginator understands, where data is the session's participants.
func reshapeSessionParticipants(raw json.RawMessage) (json.RawMessage, error) {
	var env struct {
		PageInfo json.RawMessage `json:"pageInfo"`
		Data     json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}

	session := env.Data
	if len(session) > 0 && session[0] == '[' {
		var arr []json.RawMessage
		if err := json.Unmarshal(session, &arr); err == nil && len(arr) > 0 {
			session = arr[0]
		} else {
			session = nil
		}
	}

	participants := json.RawMessage("[]")
	if len(session) > 0 {
		var s struct {
			Participants json.RawMessage `json:"participants"`
		}
		if err := json.Unmarshal(session, &s); err == nil && len(s.Participants) > 0 {
			participants = s.Participants
		}
	}

	out := map[string]json.RawMessage{"data": participants}
	if len(env.PageInfo) > 0 {
		out["pageInfo"] = env.PageInfo
	}
	return json.Marshal(out)
}
