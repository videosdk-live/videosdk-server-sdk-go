package videosdk

// Pointer helpers for optional request-body / query fields.
//
// Request params use pointer fields so the SDK can distinguish "omit this field"
// (nil) from "send an explicit zero value" (e.g. a pointer to false, 0, or "").
// That distinction is load-bearing for some endpoints — for example, SIP gateway
// updates reset booleans that are omitted, and an alert rule's `enabled: false`
// must be sent, not dropped. Use these to set optionals inline:
//
//	room, err := client.Rooms.Create(ctx, videosdk.RoomCreateParams{
//	    GeoFence: videosdk.String("sg001"),
//	})

// Ptr returns a pointer to v. It is the generic form of the typed helpers below.
func Ptr[T any](v T) *T { return &v }

// String returns a pointer to v.
func String(v string) *string { return &v }

// Int returns a pointer to v.
func Int(v int) *int { return &v }

// Int64 returns a pointer to v.
func Int64(v int64) *int64 { return &v }

// Float64 returns a pointer to v.
func Float64(v float64) *float64 { return &v }

// Bool returns a pointer to v.
func Bool(v bool) *bool { return &v }
