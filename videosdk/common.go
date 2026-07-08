package videosdk

// Region is a VideoSDK region code, accepted as a room's geo-fence. Any region
// string is accepted; these constants enumerate the currently known ones.
type Region = string

const (
	RegionUS001  Region = "us001"
	RegionUK001  Region = "uk001"
	RegionSG001  Region = "sg001"
	RegionEU001  Region = "eu001"
	RegionUAE001 Region = "uae001"
	RegionIN001  Region = "in001"
	RegionIN002  Region = "in002"
	RegionIN003  Region = "in003"
	RegionSG002  Region = "sg002"
	RegionUS002  Region = "us002"
	RegionAUS001 Region = "aus001"
	RegionDev1   Region = "dev1"
)

// ResourceLinks are HATEOAS-style links returned on many resources.
type ResourceLinks = map[string]string

// MessageResponse is the plain {message} body returned by many action and delete
// endpoints.
type MessageResponse struct {
	Message string `json:"message"`
}

/* --------------------------- composition layout --------------------------- */

// LayoutType is a composition layout style.
type LayoutType string

const (
	LayoutTypeSpotlight LayoutType = "SPOTLIGHT"
	LayoutTypeSidebar   LayoutType = "SIDEBAR"
	LayoutTypeGrid      LayoutType = "GRID"
)

// LayoutPriority is which participant a layout prioritizes.
type LayoutPriority string

const (
	LayoutPrioritySpeaker LayoutPriority = "SPEAKER"
	LayoutPriorityPin     LayoutPriority = "PIN"
)

// Orientation is a composition orientation.
type Orientation string

const (
	OrientationPortrait  Orientation = "portrait"
	OrientationLandscape Orientation = "landscape"
)

// Theme is a composition theme.
type Theme string

const (
	ThemeDark    Theme = "DARK"
	ThemeLight   Theme = "LIGHT"
	ThemeDefault Theme = "DEFAULT"
)

// LayoutConfig is the wire layout configuration for a composition.
type LayoutConfig struct {
	Type     LayoutType     `json:"type,omitempty"`
	Priority LayoutPriority `json:"priority,omitempty"`
	// GridSize is the number of tiles in GRID layout, 0–25 (default 25).
	GridSize *int `json:"gridSize,omitempty"`
}

// CompositionConfig is the wire composition configuration shared by recording,
// HLS, and livestream compositions.
type CompositionConfig struct {
	Layout      *LayoutConfig       `json:"layout,omitempty"`
	Orientation *Orientation        `json:"orientation,omitempty"`
	Theme       *Theme              `json:"theme,omitempty"`
	Quality     *CompositionQuality `json:"quality,omitempty"`
}

/* ----------------------------- transcription ------------------------------ */

// SummaryConfig is a post-call AI summary config (requires transcription enabled).
type SummaryConfig struct {
	Enabled *bool   `json:"enabled,omitempty"`
	Prompt  *string `json:"prompt,omitempty"`
}

// TranscriptionConfig is a real-time transcription config.
type TranscriptionConfig struct {
	Enabled *bool          `json:"enabled,omitempty"`
	Summary *SummaryConfig `json:"summary,omitempty"`
}

// OnFailureConfig is the behavior applied when a composition fails.
type OnFailureConfig struct {
	// Action is the action to take; currently only "close-room".
	Action string `json:"action"`
	// WaitTime is the seconds to wait before applying the action (capped at 150, default 150).
	WaitTime *int `json:"waitTime,omitempty"`
}

/* ------------------------------ file formats ------------------------------ */

// RecordingFileFormat is the file format for room/composite recordings.
type RecordingFileFormat string

const (
	RecordingFormatMP4  RecordingFileFormat = "mp4"
	RecordingFormatWebM RecordingFileFormat = "webm"
)

// ParticipantFileFormat is the file format for participant recordings.
type ParticipantFileFormat string

const (
	ParticipantFormatMP4  ParticipantFileFormat = "mp4"
	ParticipantFormatWebM ParticipantFileFormat = "webm"
	ParticipantFormatM3U8 ParticipantFileFormat = "m3u8"
)

// TrackFileFormat is the file format for track recordings.
type TrackFileFormat string

const (
	TrackFormatMP4  TrackFileFormat = "mp4"
	TrackFormatWebM TrackFileFormat = "webm"
	TrackFormatM3U8 TrackFileFormat = "m3u8"
	TrackFormatMP3  TrackFileFormat = "mp3"
)

// TrackKind is the media kind for track recordings.
type TrackKind string

const (
	TrackKindAudio       TrackKind = "audio"
	TrackKindVideo       TrackKind = "video"
	TrackKindScreenAudio TrackKind = "screen_audio"
	TrackKindScreenVideo TrackKind = "screen_video"
)

// RecordingFile is a produced recording/output file.
type RecordingFile struct {
	FileURL string `json:"fileUrl,omitempty"`
}

// WebhookDeliverySummary summarizes a resource's webhook delivery attempts.
type WebhookDeliverySummary struct {
	TotalCount   int `json:"totalCount"`
	SuccessCount int `json:"successCount"`
	Data         []struct {
		Type    string `json:"type"`
		Success bool   `json:"success"`
	} `json:"data"`
}
