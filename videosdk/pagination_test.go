package videosdk

import (
	"context"
	"testing"
)

// twoPageRooms responds with page 1 or page 2 based on the `page` query param.
func twoPageRooms(r *capturedRequest) mockResponse {
	if r.Query.Get("page") == "2" {
		return mockResponse{Body: map[string]any{
			"pageInfo": map[string]any{"currentPage": 2, "perPage": 1, "lastPage": 2, "total": 2},
			"data":     []any{map[string]any{"roomId": "r2"}},
		}}
	}
	return mockResponse{Body: map[string]any{
		"pageInfo": map[string]any{"currentPage": 1, "perPage": 1, "lastPage": 2, "total": 2},
		"data":     []any{map[string]any{"roomId": "r1"}},
	}}
}

func TestPageNextPage(t *testing.T) {
	c, _ := newHarness(t, twoPageRooms)
	first, err := c.Rooms.List(context.Background(), RoomListParams{ListParams: ListParams{PerPage: Int(1)}})
	mustNil(t, err)
	eq(t, first.Data[0].RoomID, "r1")
	if !first.HasNextPage() {
		t.Fatal("expected a next page")
	}
	second, err := first.NextPage(context.Background())
	mustNil(t, err)
	eq(t, second.Data[0].RoomID, "r2")
	if second.HasNextPage() {
		t.Fatal("second page should be the last")
	}
}

func TestListAutoPaging(t *testing.T) {
	c, _ := newHarness(t, twoPageRooms)
	var ids []string
	for room, err := range c.Rooms.ListAutoPaging(context.Background(), RoomListParams{ListParams: ListParams{PerPage: Int(1)}}) {
		mustNil(t, err)
		ids = append(ids, room.RoomID)
	}
	if len(ids) != 2 || ids[0] != "r1" || ids[1] != "r2" {
		t.Fatalf("expected [r1 r2] across pages, got %v", ids)
	}
}

func TestNormalizeBareArray(t *testing.T) {
	c, _ := newHarness(t, respond([]any{map[string]any{"roomId": "only"}}))
	page, err := c.Rooms.List(context.Background(), RoomListParams{})
	mustNil(t, err)
	eq(t, len(page.Data), 1)
	eq(t, page.Data[0].RoomID, "only")
	if page.HasNextPage() {
		t.Fatal("a bare array is a single complete page")
	}
}
