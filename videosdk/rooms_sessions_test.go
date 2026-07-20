package videosdk

import (
	"context"
	"testing"
)

func TestRoomsCreate(t *testing.T) {
	c, reqs := newHarness(t, respond(map[string]any{"roomId": "abcd-efgh-ijkl", "customRoomId": "x"}))
	room, err := c.Rooms.Create(context.Background(), RoomCreateParams{CustomRoomID: String("x"), GeoFence: String("sg001")})
	mustNil(t, err)
	req := lastReq(t, reqs)
	eq(t, req.Method, "POST")
	eq(t, req.Path, "/v2/rooms")
	eq(t, req.Body["customRoomId"].(string), "x")
	eq(t, req.Body["geoFence"].(string), "sg001")
	eq(t, room.RoomID, "abcd-efgh-ijkl")
}

func TestRoomsListPagination(t *testing.T) {
	c, reqs := newHarness(t, respond(map[string]any{
		"pageInfo": map[string]any{"currentPage": 1, "perPage": 20, "lastPage": 5, "total": 100},
		"data":     []any{map[string]any{"roomId": "r"}},
	}))
	page, err := c.Rooms.List(context.Background(), RoomListParams{ListParams: ListParams{PerPage: Int(20)}, Query: String("abc")})
	mustNil(t, err)
	eq(t, lastReq(t, reqs).Path, "/v2/rooms")
	eq(t, lastReq(t, reqs).Query.Get("query"), "abc")
	eq(t, page.Total(), 100)
	eq(t, len(page.Data), 1)
}

func TestRoomsGetValidateEnd(t *testing.T) {
	c, reqs := newHarness(t, respond(map[string]any{"roomId": "r1"}))
	_, err := c.Rooms.Get(context.Background(), "r1")
	mustNil(t, err)
	eq(t, lastReq(t, reqs).Path, "/v2/rooms/r1")

	_, err = c.Rooms.Validate(context.Background(), "r1")
	mustNil(t, err)
	eq(t, lastReq(t, reqs).Path, "/v2/rooms/validate/r1")

	_, err = c.Rooms.End(context.Background(), "r1")
	mustNil(t, err)
	end := lastReq(t, reqs)
	eq(t, end.Method, "POST")
	eq(t, end.Path, "/v2/rooms/deactivate")
	eq(t, end.Body["roomId"].(string), "r1")
}

func TestSessionsListFilters(t *testing.T) {
	c, reqs := newHarness(t, respond(map[string]any{
		"pageInfo": map[string]any{"total": 3},
		"data":     []any{map[string]any{"id": "s1"}},
	}))
	page, err := c.Sessions.List(context.Background(), SessionListParams{
		ListParams: ListParams{Page: Int(2)},
		RoomID:     String("r1"),
		Status:     Ptr(SessionOngoing),
	})
	mustNil(t, err)
	q := lastReq(t, reqs).Query
	eq(t, q.Get("roomId"), "r1")
	eq(t, q.Get("status"), "ongoing")
	eq(t, q.Get("page"), "2")
	eq(t, page.Total(), 3)
}

func TestSessionsListParticipantsFlatten(t *testing.T) {
	c, _ := newHarness(t, respond(map[string]any{
		"pageInfo": map[string]any{"currentPage": 1, "perPage": 20, "lastPage": 1, "total": 2},
		"data":     map[string]any{"participants": []any{map[string]any{"participantId": "p1"}, map[string]any{"participantId": "p2"}}},
	}))
	page, err := c.Sessions.ListParticipants(context.Background(), "s1", ListParams{})
	mustNil(t, err)
	eq(t, len(page.Data), 2)
	eq(t, page.Data[0].ParticipantID, "p1")
	eq(t, page.Data[1].ParticipantID, "p2")
}

func TestSessionsEndFoldsAliases(t *testing.T) {
	c, reqs := newHarness(t, respond(map[string]any{"id": "s1", "status": "ended"}))
	_, err := c.Sessions.End(context.Background(), SessionEndParams{MeetingID: String("m1"), SessionID: String("s1"), Force: Bool(true)})
	mustNil(t, err)
	req := lastReq(t, reqs)
	eq(t, req.Path, "/v2/sessions/end")
	eq(t, req.Body["roomId"].(string), "m1")
	eq(t, req.Body["vsdkForceKill"].(bool), true)
	if _, ok := req.Body["meetingId"]; ok {
		t.Fatal("meetingId should be folded into roomId, not sent")
	}
}

func TestSessionsRemoveParticipant(t *testing.T) {
	c, _ := newHarness(t, respond("Participant p1 removed successfully."))
	msg, err := c.Sessions.RemoveParticipant(context.Background(), SessionRemoveParticipantParams{ParticipantID: "p1", RoomID: String("r1")})
	mustNil(t, err)
	eq(t, msg, "Participant p1 removed successfully.")
}
