package videosdk

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
)

// RealtimeSummaryConfig is a post-transcription summary config.
type RealtimeSummaryConfig struct {
	Enabled *bool   `json:"enabled,omitempty"`
	Prompt  *string `json:"prompt,omitempty"`
}

// StartRealtimeTranscriptionParams are the options for [RealtimeTranscriptionResource.Start].
type StartRealtimeTranscriptionParams struct {
	WebhookURL string `json:"webhookUrl,omitempty"`
	// ModelID is a provider-specific transcription model id.
	ModelID string `json:"modelId,omitempty"`
	// Language is a BCP-47 language hint.
	Language string `json:"language,omitempty"`
	// Summary is an optional post-session summary.
	Summary *RealtimeSummaryConfig `json:"summary,omitempty"`
}

type startTranscriptionWire struct {
	RoomID     string                 `json:"roomId"`
	WebhookURL string                 `json:"webhookUrl,omitempty"`
	ModelID    string                 `json:"modelId,omitempty"`
	Language   string                 `json:"language,omitempty"`
	Summary    *RealtimeSummaryConfig `json:"summary,omitempty"`
}

// RealtimeTranscriptionExtension is the extension sub-object on a realtime transcription.
type RealtimeTranscriptionExtension struct {
	Enabled         *bool  `json:"enabled,omitempty"`
	Provider        string `json:"provider,omitempty"`
	ExtensionConfig *struct {
		RoomID    string `json:"roomId,omitempty"`
		SessionID string `json:"sessionId,omitempty"`
	} `json:"extensionConfig,omitempty"`
}

// RealtimeTranscription is a realtime transcription job. Its ID is the transcriptionId.
type RealtimeTranscription struct {
	ID string `json:"id"`
	// RoomID is the room the transcription runs in. Populated from Start and (on
	// Get/List) from Extension.ExtensionConfig.RoomID.
	RoomID    string                          `json:"roomId,omitempty"`
	Status    string                          `json:"status,omitempty"`
	Extension *RealtimeTranscriptionExtension `json:"extension,omitempty"`
	// TranscriptionFilePaths are output file URLs keyed by format (e.g. "txt").
	TranscriptionFilePaths map[string]string `json:"transcriptionFilePaths,omitempty"`
	// SummarizedFilePaths are summary file URLs keyed by format (e.g. "txt").
	SummarizedFilePaths map[string]string `json:"summarizedFilePaths,omitempty"`
	Start               string            `json:"start,omitempty"`
	End                 *string           `json:"end,omitempty"`
}

func withTranscriptionRoomID(t *RealtimeTranscription, fallback string) *RealtimeTranscription {
	if t.RoomID != "" {
		return t
	}
	if t.Extension != nil && t.Extension.ExtensionConfig != nil && t.Extension.ExtensionConfig.RoomID != "" {
		t.RoomID = t.Extension.ExtensionConfig.RoomID
	} else if fallback != "" {
		t.RoomID = fallback
	}
	return t
}

// ListRealtimeTranscriptionsParams are the query parameters for [RealtimeTranscriptionResource.List].
//
// Listing does not support filtering by roomId (results don't carry one) — only
// Status and pagination.
type ListRealtimeTranscriptionsParams struct {
	ListParams
	Status string
}

// RealtimeTranscriptionResource runs live transcription against a room's active session.
type RealtimeTranscriptionResource struct{ client *Client }

// Start begins realtime transcription on a room's active session.
func (r *RealtimeTranscriptionResource) Start(ctx context.Context, roomID string, params StartRealtimeTranscriptionParams, opts ...RequestOption) (*RealtimeTranscription, error) {
	body := startTranscriptionWire{
		RoomID: roomID, WebhookURL: params.WebhookURL, ModelID: params.ModelID,
		Language: params.Language, Summary: params.Summary,
	}
	res, err := doJSONPtr[RealtimeTranscription](ctx, r.client, http.MethodPost, "/ai/v1/realtime-transcriptions/start", &callOptions{body: body}, opts...)
	if err != nil {
		return nil, err
	}
	return withTranscriptionRoomID(res, roomID), nil
}

// Stop stops realtime transcription, keyed by roomID (it stops the room's running
// transcription). Pass a roomID (e.g. from a started transcription's RoomID).
func (r *RealtimeTranscriptionResource) Stop(ctx context.Context, roomID string, opts ...RequestOption) (*RealtimeTranscription, error) {
	if roomID == "" {
		return nil, newValidationError("transcription.Realtime.Stop needs a roomID")
	}
	body := map[string]string{"roomId": roomID}
	return doJSONPtr[RealtimeTranscription](ctx, r.client, http.MethodPost, "/ai/v1/realtime-transcriptions/end", &callOptions{body: body}, opts...)
}

// Get fetches a realtime transcription by its transcriptionId.
func (r *RealtimeTranscriptionResource) Get(ctx context.Context, transcriptionID string, opts ...RequestOption) (*RealtimeTranscription, error) {
	res, err := doJSONPtr[RealtimeTranscription](ctx, r.client, http.MethodGet, "/ai/v1/realtime-transcriptions/"+url.PathEscape(transcriptionID), nil, opts...)
	if err != nil {
		return nil, err
	}
	return withTranscriptionRoomID(res, ""), nil
}

// List lists realtime transcriptions (paginated).
func (r *RealtimeTranscriptionResource) List(ctx context.Context, params ListRealtimeTranscriptionsParams, opts ...RequestOption) (*Page[RealtimeTranscription], error) {
	return paginate[RealtimeTranscription](ctx, func(ctx context.Context, page, perPage *int) (json.RawMessage, error) {
		q := newQB().int("page", page).int("perPage", perPage).strVal("status", params.Status).values()
		return r.client.API.Get(ctx, "/ai/v1/realtime-transcriptions", &RawRequest{Query: q}, opts...)
	}, params.ListParams, "transcriptions", func(raw json.RawMessage) (RealtimeTranscription, error) {
		var t RealtimeTranscription
		if err := json.Unmarshal(raw, &t); err != nil {
			return RealtimeTranscription{}, err
		}
		withTranscriptionRoomID(&t, "")
		return t, nil
	})
}

// ListAutoPaging lists realtime transcriptions, transparently fetching every page.
func (r *RealtimeTranscriptionResource) ListAutoPaging(ctx context.Context, params ListRealtimeTranscriptionsParams, opts ...RequestOption) iter.Seq2[RealtimeTranscription, error] {
	return autoPage(ctx, func() (*Page[RealtimeTranscription], error) { return r.List(ctx, params, opts...) })
}

// TranscriptionResource is the transcription API. Today it exposes realtime (live)
// transcription at Transcription.Realtime. (Post-recording transcription lives on
// the recording Start options.)
type TranscriptionResource struct {
	// Realtime is live transcription.
	Realtime *RealtimeTranscriptionResource
}
