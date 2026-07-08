package videosdk

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
)

/* ------------------------------ response types ---------------------------- */

// Recording is a composited room recording.
type Recording struct {
	ID      string                  `json:"id"`
	RoomID  string                  `json:"roomId,omitempty"`
	File    *RecordingFile          `json:"file,omitempty"`
	Webhook *WebhookDeliverySummary `json:"webhook,omitempty"`
	Start   string                  `json:"start,omitempty"`
	End     *string                 `json:"end,omitempty"`
	Links   ResourceLinks           `json:"links,omitempty"`
}

// IndividualRecording is a participant recording (whole participant) or its track variant.
type IndividualRecording struct {
	ID              string                  `json:"id"`
	RoomID          string                  `json:"roomId,omitempty"`
	ParticipantName string                  `json:"participantName,omitempty"`
	Files           []RecordingFile         `json:"files,omitempty"`
	Webhook         *WebhookDeliverySummary `json:"webhook,omitempty"`
	Start           string                  `json:"start,omitempty"`
	End             *string                 `json:"end,omitempty"`
}

// CompositeRecording is a server-side composed recording.
type CompositeRecording struct {
	ID           string         `json:"id"`
	MeetingID    string         `json:"meetingId,omitempty"`
	RoomID       string         `json:"roomId,omitempty"`
	SessionID    string         `json:"sessionId,omitempty"`
	Participants []any          `json:"participants,omitempty"`
	FileFormat   string         `json:"fileFormat,omitempty"`
	Start        string         `json:"start,omitempty"`
	End          *string        `json:"end,omitempty"`
	FileID       string         `json:"fileId,omitempty"`
	File         *RecordingFile `json:"file,omitempty"`
}

// MergeChannel is a single channel entry on a merge recording.
type MergeChannel struct {
	RecordingID   string `json:"recordingId,omitempty"`
	ParticipantID string `json:"participantId,omitempty"`
}

// MergeRecording is a merged stereo-audio recording.
type MergeRecording struct {
	ID        string         `json:"id"`
	Channel1  []MergeChannel `json:"channel1,omitempty"`
	Channel2  []MergeChannel `json:"channel2,omitempty"`
	Start     string         `json:"start,omitempty"`
	End       *string        `json:"end,omitempty"`
	Status    string         `json:"status,omitempty"`
	MeetingID string         `json:"meetingId,omitempty"`
	SessionID string         `json:"sessionId,omitempty"`
	File      *RecordingFile `json:"file,omitempty"`
}

// MergeRecordingResult is the result of starting a merge job.
type MergeRecordingResult struct {
	Message   string         `json:"message"`
	Recording MergeRecording `json:"recording"`
}

/* ------------------------------ request types ----------------------------- */

// RecordingStartParams are the options for [RecordingsResource.Start] (room recording).
type RecordingStartParams struct {
	// Composition sets layout, quality, orientation, and theme.
	Composition *Composition
	// Transcription optionally transcribes/summarizes the recording.
	Transcription *TranscriptionConfig
	// OnFailure is the behavior if the composition fails.
	OnFailure *OnFailureConfig
	// FileFormat is "mp4" (default) or "webm".
	FileFormat RecordingFileFormat
	WebhookURL *string
	// DirPath is the storage path prefix for the output files.
	DirPath *string
	// ResourceID is a pre-acquired resource-pool unit id.
	ResourceID   *string
	PreSignedURL *string
}

type recordingStartWire struct {
	RoomID        string               `json:"roomId"`
	Config        *CompositionConfig   `json:"config,omitempty"`
	TemplateURL   string               `json:"templateUrl,omitempty"`
	AwsDirPath    *string              `json:"awsDirPath,omitempty"`
	Transcription *TranscriptionConfig `json:"transcription,omitempty"`
	OnFailure     *OnFailureConfig     `json:"onFailure,omitempty"`
	FileFormat    RecordingFileFormat  `json:"fileFormat,omitempty"`
	WebhookURL    *string              `json:"webhookUrl,omitempty"`
	ResourceID    *string              `json:"resourceId,omitempty"`
	PreSignedURL  *string              `json:"preSignedUrl,omitempty"`
}

// RecordingGetParams are the options for [RecordingsResource.Get].
type RecordingGetParams struct {
	// WithTranscription includes transcription data in the response.
	WithTranscription *bool
}

// ParticipantRecordingStartParams are the options for [RecordingParticipantResource.Start].
type ParticipantRecordingStartParams struct {
	// ParticipantID is the participant to record. Required.
	ParticipantID string
	// FileFormat defaults to "webm".
	FileFormat ParticipantFileFormat
	WebhookURL *string
	// DirPath is the storage path prefix for the output files.
	DirPath  *string
	Metadata map[string]any
}

type participantRecordingStartWire struct {
	RoomID        string                `json:"roomId"`
	ParticipantID string                `json:"participantId"`
	FileFormat    ParticipantFileFormat `json:"fileFormat,omitempty"`
	WebhookURL    *string               `json:"webhookUrl,omitempty"`
	BucketDirPath *string               `json:"bucketDirPath,omitempty"`
	Metadata      map[string]any        `json:"metadata,omitempty"`
}

// TrackRecordingStartParams are the options for [RecordingTrackResource.Start].
type TrackRecordingStartParams struct {
	// ParticipantID is the participant whose track to record. Required.
	ParticipantID string
	// Kind is the media kind to record. Required.
	Kind TrackKind
	// FileFormat defaults to "webm".
	FileFormat TrackFileFormat
	WebhookURL *string
	// DirPath is the storage path prefix for the output files.
	DirPath *string
}

type trackRecordingStartWire struct {
	RoomID        string          `json:"roomId"`
	ParticipantID string          `json:"participantId"`
	Kind          TrackKind       `json:"kind"`
	FileFormat    TrackFileFormat `json:"fileFormat,omitempty"`
	WebhookURL    *string         `json:"webhookUrl,omitempty"`
	BucketDirPath *string         `json:"bucketDirPath,omitempty"`
}

// CompositeParticipantSelector selects a participant (and optionally kinds) to compose.
type CompositeParticipantSelector struct {
	ParticipantID string `json:"participantId"`
	// Kind defaults to all four kinds when omitted.
	Kind []TrackKind `json:"kind,omitempty"`
}

// CompositeWatermark is a watermark applied to a composite recording.
type CompositeWatermark struct {
	// Type is "custom" or "pubsub".
	Type        string `json:"type"`
	ImageURL    string `json:"imageUrl,omitempty"`
	ImageBase64 string `json:"imageBase64,omitempty"`
	Text        string `json:"text,omitempty"`
	// Timezone is an IANA timezone (for the "custom" type).
	Timezone string `json:"timezone,omitempty"`
	// Topic is the pub/sub topic (for the "pubsub" type).
	Topic string `json:"topic,omitempty"`
}

// CompositeRecordingStartParams are the options for [RecordingCompositeResource.Start].
type CompositeRecordingStartParams struct {
	// Participants to compose. Empty/omitted lets the recorder auto-decide.
	Participants []CompositeParticipantSelector
	// Watermarks — up to 3.
	Watermarks []CompositeWatermark
	WebhookURL *string
	// DirPath is the storage path prefix for the output files.
	DirPath      *string
	PreSignedURL *string
	FileFormat   string
}

type compositeRecordingStartWire struct {
	RoomID        string                         `json:"roomId"`
	Participants  []CompositeParticipantSelector `json:"participants,omitempty"`
	Watermarks    []CompositeWatermark           `json:"watermarks,omitempty"`
	WebhookURL    *string                        `json:"webhookUrl,omitempty"`
	BucketDirPath *string                        `json:"bucketDirPath,omitempty"`
	PreSignedURL  *string                        `json:"preSignedURL,omitempty"`
	FileFormat    string                         `json:"fileFormat,omitempty"`
}

// MergeChannelEntry is one source in a merge channel.
type MergeChannelEntry struct {
	ParticipantID string `json:"participantId"`
	// RecordingID is resolved from the participant's recording when omitted.
	RecordingID string `json:"recordingId,omitempty"`
	// Type is "participant" or "track".
	Type string `json:"type,omitempty"`
}

// MergeRecordingCreateParams are the options for [MergeRecordingResource.Create].
type MergeRecordingCreateParams struct {
	// SessionID is the session whose participant audio to merge. Required.
	SessionID string `json:"sessionId"`
	// Channel1 is the left/first channel sources. Required, non-empty.
	Channel1 []MergeChannelEntry `json:"channel1"`
	// Channel2 is the right/second channel sources. Required, non-empty.
	Channel2 []MergeChannelEntry `json:"channel2"`
	// Type is a global override for each channel entry's type.
	Type       string  `json:"type,omitempty"`
	WebhookURL *string `json:"webhookUrl,omitempty"`
	DirPath    *string `json:"dirPath,omitempty"`
}

/* -------------------------------- list params ----------------------------- */

// RecordingListParams are the query parameters for [RecordingsResource.List].
type RecordingListParams struct {
	ListParams
	RoomID    *string
	SessionID *string
	// UserID scopes to a specific user (admin tokens only).
	UserID *string
	// Query is an exact/regex match on the room's meeting id.
	Query *string
	// WithTranscription includes transcription data in the response.
	WithTranscription *bool
}

// IndividualRecordingListParams are the query parameters for participant/track recording lists.
type IndividualRecordingListParams struct {
	ListParams
	RoomID        *string
	SessionID     *string
	ParticipantID *string
	// UserID scopes to a specific user (admin tokens only).
	UserID *string
}

// CompositeRecordingListParams are the query parameters for [RecordingCompositeResource.List].
type CompositeRecordingListParams struct {
	ListParams
	RoomID    *string
	SessionID *string
}

// MergeRecordingListParams are the query parameters for [MergeRecordingResource.List].
type MergeRecordingListParams struct {
	ListParams
	Status    *string
	RoomID    *string
	SessionID *string
	// ID filters by the muxer id.
	ID *string
}

/* ------------------------------ sub-resources ----------------------------- */

// RecordingParticipantResource records individual participants (vsdk.Recordings.Participant).
type RecordingParticipantResource struct{ client *Client }

// Start begins recording a participant and returns the server's confirmation message.
func (r *RecordingParticipantResource) Start(ctx context.Context, roomID string, params ParticipantRecordingStartParams, opts ...RequestOption) (string, error) {
	body := participantRecordingStartWire{
		RoomID:        roomID,
		ParticipantID: params.ParticipantID,
		FileFormat:    params.FileFormat,
		WebhookURL:    params.WebhookURL,
		BucketDirPath: params.DirPath,
		Metadata:      params.Metadata,
	}
	return doMessage(ctx, r.client, http.MethodPost, "/v2/recordings/participant/start", &callOptions{body: body}, opts...)
}

// Stop stops a participant recording (keyed by roomID + participantID).
func (r *RecordingParticipantResource) Stop(ctx context.Context, roomID, participantID string, opts ...RequestOption) (string, error) {
	body := map[string]string{"roomId": roomID, "participantId": participantID}
	return doMessage(ctx, r.client, http.MethodPost, "/v2/recordings/participant/stop", &callOptions{body: body}, opts...)
}

// List lists participant recordings (paginated).
func (r *RecordingParticipantResource) List(ctx context.Context, params IndividualRecordingListParams, opts ...RequestOption) (*Page[IndividualRecording], error) {
	return listIndividualRecordings(ctx, r.client, "/v2/recordings/participant", params, opts)
}

// ListAutoPaging lists participant recordings, transparently fetching every page.
func (r *RecordingParticipantResource) ListAutoPaging(ctx context.Context, params IndividualRecordingListParams, opts ...RequestOption) iter.Seq2[IndividualRecording, error] {
	return autoPage(ctx, func() (*Page[IndividualRecording], error) { return r.List(ctx, params, opts...) })
}

// Get fetches a participant recording by id.
func (r *RecordingParticipantResource) Get(ctx context.Context, id string, opts ...RequestOption) (*IndividualRecording, error) {
	return doJSONPtr[IndividualRecording](ctx, r.client, http.MethodGet, "/v2/recordings/participant/"+url.PathEscape(id), nil, opts...)
}

// Delete deletes a participant recording.
func (r *RecordingParticipantResource) Delete(ctx context.Context, id string, opts ...RequestOption) (string, error) {
	return doMessage(ctx, r.client, http.MethodDelete, "/v2/recordings/participant/"+url.PathEscape(id), nil, opts...)
}

// RecordingTrackResource records individual tracks (vsdk.Recordings.Track).
type RecordingTrackResource struct{ client *Client }

// Start begins recording an individual track and returns the server's confirmation message.
func (r *RecordingTrackResource) Start(ctx context.Context, roomID string, params TrackRecordingStartParams, opts ...RequestOption) (string, error) {
	body := trackRecordingStartWire{
		RoomID:        roomID,
		ParticipantID: params.ParticipantID,
		Kind:          params.Kind,
		FileFormat:    params.FileFormat,
		WebhookURL:    params.WebhookURL,
		BucketDirPath: params.DirPath,
	}
	return doMessage(ctx, r.client, http.MethodPost, "/v2/recordings/participant/track/start", &callOptions{body: body}, opts...)
}

// Stop stops a track recording. roomID, participantID, and kind are all required (they identify the track).
func (r *RecordingTrackResource) Stop(ctx context.Context, roomID, participantID string, kind TrackKind, opts ...RequestOption) (string, error) {
	body := map[string]any{"roomId": roomID, "participantId": participantID, "kind": kind}
	return doMessage(ctx, r.client, http.MethodPost, "/v2/recordings/participant/track/stop", &callOptions{body: body}, opts...)
}

// List lists track recordings (paginated).
func (r *RecordingTrackResource) List(ctx context.Context, params IndividualRecordingListParams, opts ...RequestOption) (*Page[IndividualRecording], error) {
	return listIndividualRecordings(ctx, r.client, "/v2/recordings/participant/track", params, opts)
}

// ListAutoPaging lists track recordings, transparently fetching every page.
func (r *RecordingTrackResource) ListAutoPaging(ctx context.Context, params IndividualRecordingListParams, opts ...RequestOption) iter.Seq2[IndividualRecording, error] {
	return autoPage(ctx, func() (*Page[IndividualRecording], error) { return r.List(ctx, params, opts...) })
}

// Get fetches a track recording by id.
func (r *RecordingTrackResource) Get(ctx context.Context, id string, opts ...RequestOption) (*IndividualRecording, error) {
	return doJSONPtr[IndividualRecording](ctx, r.client, http.MethodGet, "/v2/recordings/participant/track/"+url.PathEscape(id), nil, opts...)
}

// Delete deletes a track recording.
func (r *RecordingTrackResource) Delete(ctx context.Context, id string, opts ...RequestOption) (string, error) {
	return doMessage(ctx, r.client, http.MethodDelete, "/v2/recordings/participant/track/"+url.PathEscape(id), nil, opts...)
}

func listIndividualRecordings(ctx context.Context, c *Client, path string, params IndividualRecordingListParams, opts []RequestOption) (*Page[IndividualRecording], error) {
	return paginate[IndividualRecording](ctx, func(ctx context.Context, page, perPage *int) (json.RawMessage, error) {
		q := newQB().int("page", page).int("perPage", perPage).
			str("roomId", params.RoomID).str("sessionId", params.SessionID).
			str("participantId", params.ParticipantID).str("userId", params.UserID).values()
		return c.API.Get(ctx, path, &RawRequest{Query: q}, opts...)
	}, params.ListParams, "data", nil)
}

// RecordingCompositeResource records server-side composites (vsdk.Recordings.Composite).
type RecordingCompositeResource struct{ client *Client }

// Start begins a composite recording and returns an [EgressHandle] (its ID is the recordingId).
func (r *RecordingCompositeResource) Start(ctx context.Context, roomID string, params CompositeRecordingStartParams, opts ...RequestOption) (EgressHandle, error) {
	body := compositeRecordingStartWire{
		RoomID:        roomID,
		Participants:  params.Participants,
		Watermarks:    params.Watermarks,
		WebhookURL:    params.WebhookURL,
		BucketDirPath: params.DirPath,
		PreSignedURL:  params.PreSignedURL,
		FileFormat:    params.FileFormat,
	}
	raw, err := r.client.do(ctx, http.MethodPost, "/v2/recordings/composite/start", &callOptions{body: body}, opts)
	if err != nil {
		return EgressHandle{}, err
	}
	return toEgressHandle(EgressComposite, roomID, raw), nil
}

// Stop stops a composite recording. It requires the recordingId — pass the Start
// handle (whose ID carries it).
func (r *RecordingCompositeResource) Stop(ctx context.Context, target EgressHandle, opts ...RequestOption) (string, error) {
	if target.ID == "" {
		return "", newValidationError("recordings.Composite.Stop requires a recordingId (from the Start handle)")
	}
	body := map[string]string{"roomId": target.RoomID, "recordingId": target.ID}
	return doMessage(ctx, r.client, http.MethodPost, "/v2/recordings/composite/stop", &callOptions{body: body}, opts...)
}

// List lists composite recordings (paginated).
func (r *RecordingCompositeResource) List(ctx context.Context, params CompositeRecordingListParams, opts ...RequestOption) (*Page[CompositeRecording], error) {
	return paginate[CompositeRecording](ctx, func(ctx context.Context, page, perPage *int) (json.RawMessage, error) {
		q := newQB().int("page", page).int("perPage", perPage).
			str("roomId", params.RoomID).str("sessionId", params.SessionID).values()
		return r.client.API.Get(ctx, "/v2/recordings/composite", &RawRequest{Query: q}, opts...)
	}, params.ListParams, "data", nil)
}

// ListAutoPaging lists composite recordings, transparently fetching every page.
func (r *RecordingCompositeResource) ListAutoPaging(ctx context.Context, params CompositeRecordingListParams, opts ...RequestOption) iter.Seq2[CompositeRecording, error] {
	return autoPage(ctx, func() (*Page[CompositeRecording], error) { return r.List(ctx, params, opts...) })
}

// Get fetches a composite recording by id.
func (r *RecordingCompositeResource) Get(ctx context.Context, id string, opts ...RequestOption) (*CompositeRecording, error) {
	return doJSONPtr[CompositeRecording](ctx, r.client, http.MethodGet, "/v2/recordings/composite/"+url.PathEscape(id), nil, opts...)
}

// Delete deletes a composite recording.
func (r *RecordingCompositeResource) Delete(ctx context.Context, id string, opts ...RequestOption) (string, error) {
	return doMessage(ctx, r.client, http.MethodDelete, "/v2/recordings/composite/"+url.PathEscape(id), nil, opts...)
}

// MergeRecordingResource mixes individual recordings into stereo channels (vsdk.Recordings.Merge).
type MergeRecordingResource struct{ client *Client }

// Create starts a two-channel audio-merge job.
func (r *MergeRecordingResource) Create(ctx context.Context, params MergeRecordingCreateParams, opts ...RequestOption) (*MergeRecordingResult, error) {
	return doJSONPtr[MergeRecordingResult](ctx, r.client, http.MethodPost, "/v2/recordings/participant/merge", &callOptions{body: params}, opts...)
}

// List lists merge recordings (paginated).
func (r *MergeRecordingResource) List(ctx context.Context, params MergeRecordingListParams, opts ...RequestOption) (*Page[MergeRecording], error) {
	return paginate[MergeRecording](ctx, func(ctx context.Context, page, perPage *int) (json.RawMessage, error) {
		q := newQB().int("page", page).int("perPage", perPage).
			str("status", params.Status).str("roomId", params.RoomID).
			str("sessionId", params.SessionID).str("id", params.ID).values()
		return r.client.API.Get(ctx, "/v2/recordings/participant/merge", &RawRequest{Query: q}, opts...)
	}, params.ListParams, "recordings", nil)
}

// ListAutoPaging lists merge recordings, transparently fetching every page.
func (r *MergeRecordingResource) ListAutoPaging(ctx context.Context, params MergeRecordingListParams, opts ...RequestOption) iter.Seq2[MergeRecording, error] {
	return autoPage(ctx, func() (*Page[MergeRecording], error) { return r.List(ctx, params, opts...) })
}

// Get fetches a merge recording by its muxer id.
func (r *MergeRecordingResource) Get(ctx context.Context, muxerID string, opts ...RequestOption) (*MergeRecording, error) {
	return doJSONPtr[MergeRecording](ctx, r.client, http.MethodGet, "/v2/recordings/participant/merge/"+url.PathEscape(muxerID), nil, opts...)
}

/* --------------------------------- facade --------------------------------- */

// RecordingsResource is the recordings API. Its top-level methods drive room
// (composed) recording; per-type sub-resources cover the rest:
//
//   - Participant — per-participant capture
//   - Track — a single audio/video/screen track
//   - Composite — server-side composed mix
//   - Merge — mux individual recordings into channels
//
// Start and Stop require a live session. Room-recording Start returns an
// [EgressHandle]; stopping a room recording keys off its RoomID.
type RecordingsResource struct {
	client *Client

	// Participant records individual participants.
	Participant *RecordingParticipantResource
	// Track records individual audio/video/screen tracks.
	Track *RecordingTrackResource
	// Composite records a server-side composed mix.
	Composite *RecordingCompositeResource
	// Merge muxes individual recordings into stereo channels.
	Merge *MergeRecordingResource
}

func newRecordingsResource(c *Client) *RecordingsResource {
	return &RecordingsResource{
		client:      c,
		Participant: &RecordingParticipantResource{client: c},
		Track:       &RecordingTrackResource{client: c},
		Composite:   &RecordingCompositeResource{client: c},
		Merge:       &MergeRecordingResource{client: c},
	}
}

// Start begins a room (composed) recording. It requires a live session and returns an [EgressHandle].
func (r *RecordingsResource) Start(ctx context.Context, roomID string, params RecordingStartParams, opts ...RequestOption) (EgressHandle, error) {
	mapped := compositionToConfig(params.Composition, "")
	body := recordingStartWire{
		RoomID:        roomID,
		Config:        mapped.config,
		TemplateURL:   mapped.templateURL,
		AwsDirPath:    params.DirPath,
		Transcription: params.Transcription,
		OnFailure:     params.OnFailure,
		FileFormat:    params.FileFormat,
		WebhookURL:    params.WebhookURL,
		ResourceID:    params.ResourceID,
		PreSignedURL:  params.PreSignedURL,
	}
	raw, err := r.client.do(ctx, http.MethodPost, "/v2/recordings/start", &callOptions{body: body}, opts)
	if err != nil {
		return EgressHandle{}, err
	}
	return toEgressHandle(EgressRecording, roomID, raw), nil
}

// Stop stops a room recording. Pass the Start [EgressHandle] (or EgressHandle{RoomID: roomID}).
func (r *RecordingsResource) Stop(ctx context.Context, target EgressHandle, opts ...RequestOption) (string, error) {
	body := struct {
		RoomID string  `json:"roomId"`
		ID     *string `json:"id,omitempty"`
	}{target.RoomID, nilIfEmpty(target.ID)}
	return doMessage(ctx, r.client, http.MethodPost, "/v2/recordings/end", &callOptions{body: body}, opts...)
}

// List lists room recordings (paginated).
func (r *RecordingsResource) List(ctx context.Context, params RecordingListParams, opts ...RequestOption) (*Page[Recording], error) {
	return paginate[Recording](ctx, func(ctx context.Context, page, perPage *int) (json.RawMessage, error) {
		q := newQB().int("page", page).int("perPage", perPage).
			str("roomId", params.RoomID).str("sessionId", params.SessionID).
			str("userId", params.UserID).str("query", params.Query).
			bool("withTranscription", params.WithTranscription).values()
		return r.client.API.Get(ctx, "/v2/recordings", &RawRequest{Query: q}, opts...)
	}, params.ListParams, "data", nil)
}

// ListAutoPaging lists room recordings, transparently fetching every page.
func (r *RecordingsResource) ListAutoPaging(ctx context.Context, params RecordingListParams, opts ...RequestOption) iter.Seq2[Recording, error] {
	return autoPage(ctx, func() (*Page[Recording], error) { return r.List(ctx, params, opts...) })
}

// Get fetches a room recording by id.
func (r *RecordingsResource) Get(ctx context.Context, id string, params RecordingGetParams, opts ...RequestOption) (*Recording, error) {
	q := newQB().bool("withTranscription", params.WithTranscription).values()
	return doJSONPtr[Recording](ctx, r.client, http.MethodGet, "/v2/recordings/"+url.PathEscape(id), &callOptions{query: q}, opts...)
}

// Delete soft-deletes a room recording.
func (r *RecordingsResource) Delete(ctx context.Context, id string, opts ...RequestOption) (string, error) {
	return doMessage(ctx, r.client, http.MethodDelete, "/v2/recordings/"+url.PathEscape(id), nil, opts...)
}
