// Package videosdk is the Go server SDK for the VideoSDK v2 REST APIs.
//
// A single [Client] exposes every API domain as a nested resource — meeting
// rooms and sessions, recording and streaming (recordings, HLS, RTMP), media
// ingress (WHIP/WHEP/socket), telephony (SIP), AI agents, batch calling, and
// real-time transcription. The SDK mirrors the official TypeScript server SDK —
// the same resources and options, nothing the API does not support — and has no
// third-party dependencies.
//
// # Installation
//
//	go get github.com/videosdk-live/videosdk-server-sdk-go@latest
//
// # Quick start
//
//	package main
//
//	import (
//		"context"
//		"fmt"
//		"log"
//
//		"github.com/videosdk-live/videosdk-server-sdk-go/videosdk"
//	)
//
//	func main() {
//		client, err := videosdk.NewClient(
//			videosdk.WithAPIKey("YOUR_API_KEY"),
//			videosdk.WithSecret("YOUR_SECRET"),
//		)
//		if err != nil {
//			log.Fatal(err)
//		}
//
//		room, err := client.Rooms.Create(context.Background(), videosdk.RoomCreateParams{})
//		if err != nil {
//			log.Fatal(err)
//		}
//		fmt.Println("created room:", room.RoomID)
//	}
//
// # Authentication
//
// Get your API key and secret from the VideoSDK dashboard
// (https://app.videosdk.live). Pass them explicitly, or set the
// VIDEOSDK_API_KEY and VIDEOSDK_SECRET environment variables and call
// [NewClient] with no options:
//
//	client, err := videosdk.NewClient() // reads VIDEOSDK_API_KEY / VIDEOSDK_SECRET
//
// The client mints a short-lived HS256 JWT from your key and secret and attaches
// it to every request; the token is cached and refreshed automatically. Signing
// happens locally — nothing is sent anywhere to authenticate.
//
// # Client options
//
// [NewClient] (and every request method) accepts [RequestOption] values:
//
//	client, err := videosdk.NewClient(
//		videosdk.WithAPIKey("..."),
//		videosdk.WithSecret("..."),
//		videosdk.WithBaseURL("https://api.videosdk.live"), // default
//		videosdk.WithMaxRetries(3),                        // retry 429/5xx with backoff
//		videosdk.WithRequestTimeout(30*time.Second),       // per-request timeout
//		videosdk.WithHTTPClient(myHTTPClient),             // bring your own *http.Client
//	)
//
// # Request parameters
//
// Every network method takes a [context.Context] first and returns a typed value
// plus an error. Request bodies are params structs whose OPTIONAL fields are
// pointers — set them with the helpers so the SDK can tell "omit this field"
// from "send an explicit zero value":
//
//	videosdk.String("s")   videosdk.Int(3)      videosdk.Int64(1 << 40)
//	videosdk.Bool(true)    videosdk.Float64(1.5) videosdk.Ptr(anyValue)
//
//	room, err := client.Rooms.Create(ctx, videosdk.RoomCreateParams{
//		CustomRoomID: videosdk.String("order-4823"),
//	})
//
// # Resources
//
// Each API domain hangs off the client:
//
//	client.Rooms          create / list / get / validate / end meeting rooms
//	client.Sessions       inspect sessions, participants, and quality stats
//	client.Participants   list / get / remove live participants in a room
//	client.Recordings     room, participant, track, composite, and merge recordings
//	client.HLS            HLS playback streams and thumbnail capture
//	client.RTMP           RTMP-out livestreaming to YouTube, Facebook, and more
//	client.Transcodings   post-process recordings and HLS into downloadable files
//	client.Transcription  real-time transcription of a session
//	client.WHIP           WHIP publish ingress
//	client.WHEP           WHEP playback
//	client.SocketIngress  socket media ingest
//	client.SIP            telephony: trunks, routing rules, phone numbers, calls
//	client.Agents         dispatch AI agents and manage cloud deployments
//	client.BatchCall      bulk outbound calling campaigns
//	client.Connectors     telephony provider connectors (Twilio, Plivo, Telnyx)
//	client.ResourcePool   pre-acquire composition units (Enterprise)
//	client.AlertRules     alert rules, notification channels, and metrics
//	client.Incidents      incidents raised by alert rules
//	client.Webhooks       verify inbound webhook signatures
//
// # Access tokens
//
// Mint the JWTs your client apps and backend use with [Client.AccessToken] (a
// fluent builder) or [Client.GenerateToken]:
//
//	// A participant token for a client SDK to join a room:
//	b, err := client.AccessToken()
//	// ...handle err...
//	token, err := b.
//		SetParticipant("user-1").
//		Grant(videosdk.GrantAllowJoin, videosdk.GrantAllowMod).
//		ForRoom("abcd-efgh-ijkl").
//		ExpiresIn(2 * time.Hour).
//		ToJWT()
//
//	// A management token for server-side REST calls:
//	mgmt, err := client.GenerateToken()
//
// # Pagination
//
// List methods return one page of results. The matching ListAutoPaging methods
// return a Go 1.23 range-over-func iterator that transparently fetches each
// subsequent page as you go:
//
//	for room, err := range client.Rooms.ListAutoPaging(ctx, videosdk.RoomListParams{}) {
//		if err != nil {
//			return err
//		}
//		fmt.Println(room.RoomID)
//	}
//
// # Errors
//
// Every failed call returns a *[Error]. Match a category with the Is* helpers,
// or inspect the HTTP status and message with [errors.As]:
//
//	if videosdk.IsNotFound(err) {
//		// the resource does not exist (404)
//	}
//
//	var apiErr *videosdk.Error
//	if errors.As(err, &apiErr) {
//		log.Printf("videosdk: %d %s", apiErr.HTTPStatus, apiErr.Message)
//	}
//
// The category helpers are [IsNotFound], [IsAuthentication], [IsPermission],
// [IsValidation], [IsRateLimit], [IsConflict], and [IsTimeout].
package videosdk
