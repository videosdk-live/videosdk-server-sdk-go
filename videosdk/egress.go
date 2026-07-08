package videosdk

import (
	"bytes"
	"encoding/json"
	"strings"
)

// CompositionLayoutName is a named composition layout.
type CompositionLayoutName string

const (
	CompositionLayoutGrid      CompositionLayoutName = "grid"
	CompositionLayoutSpotlight CompositionLayoutName = "spotlight"
	CompositionLayoutSidebar   CompositionLayoutName = "sidebar"
)

// CompositionQuality is a recorder quality tier.
type CompositionQuality string

const (
	CompositionQualityLow   CompositionQuality = "low"
	CompositionQualityMed   CompositionQuality = "med"
	CompositionQualityHigh  CompositionQuality = "high"
	CompositionQualityUltra CompositionQuality = "ultra"
)

// Composition holds the shared composition options for egress (recording, RTMP,
// and HLS): layout, priority, grid size, orientation, theme, and quality.
//
// Set either Layout (a named layout) or CustomTemplateURL (a custom template) —
// not both. If neither is set but Quality/Theme/Orientation are, the layout
// defaults to grid (the API requires a layout whenever any other composition
// option is present).
type Composition struct {
	// Layout is a named layout: grid, spotlight, or sidebar.
	Layout CompositionLayoutName
	// CustomTemplateURL renders a custom template instead of a named layout.
	CustomTemplateURL *string
	// Priority is the speaker priority. HLS/RTMP require it when a layout is present
	// (the SDK defaults it to SPEAKER for those).
	Priority *LayoutPriority
	// GridSize is the number of tiles in grid layout (0–25, default 25).
	GridSize    *int
	Orientation *Orientation
	Theme       *Theme
	Quality     *CompositionQuality
}

// mappedComposition is the request-body composition settings produced from a Composition.
type mappedComposition struct {
	config      *CompositionConfig
	templateURL string
}

func resolvePriority(p *LayoutPriority, def LayoutPriority) LayoutPriority {
	if p != nil {
		return *p
	}
	return def
}

// compositionToConfig converts a Composition into the request-body composition
// settings. defaultPriority is applied to a named layout that has no explicit
// priority (HLS and RTMP require a priority when a layout is present).
func compositionToConfig(comp *Composition, defaultPriority LayoutPriority) mappedComposition {
	if comp == nil {
		return mappedComposition{}
	}
	config := &CompositionConfig{}
	hasConfig := false
	templateURL := ""

	switch {
	case comp.CustomTemplateURL != nil:
		templateURL = *comp.CustomTemplateURL
	case comp.Layout != "":
		lc := LayoutConfig{Type: LayoutType(strings.ToUpper(string(comp.Layout)))}
		if p := resolvePriority(comp.Priority, defaultPriority); p != "" {
			lc.Priority = p
		}
		if comp.GridSize != nil {
			lc.GridSize = comp.GridSize
		}
		config.Layout = &lc
		hasConfig = true
	}

	if comp.Orientation != nil {
		config.Orientation = comp.Orientation
		hasConfig = true
	}
	if comp.Theme != nil {
		config.Theme = comp.Theme
		hasConfig = true
	}
	if comp.Quality != nil {
		config.Quality = comp.Quality
		hasConfig = true
	}

	// The API rejects (HTTP 406) any non-empty config that has no layout — even
	// with a templateUrl. If quality/theme/orientation were set without a named
	// layout, default the layout to GRID so the composition starts.
	if hasConfig && config.Layout == nil {
		lc := LayoutConfig{Type: LayoutTypeGrid}
		if p := resolvePriority(comp.Priority, defaultPriority); p != "" {
			lc.Priority = p
		}
		config.Layout = &lc
	}

	if !hasConfig {
		return mappedComposition{templateURL: templateURL}
	}
	return mappedComposition{config: config, templateURL: templateURL}
}

/* ------------------------------ egress handles ---------------------------- */

// EgressType is the kind of egress an [EgressHandle] refers to.
type EgressType string

const (
	EgressRecording  EgressType = "recording"
	EgressComposite  EgressType = "composite"
	EgressHLS        EgressType = "hls"
	EgressLivestream EgressType = "livestream"
)

// EgressHandle is a handle to a running egress. Start returns one; pass it (or a
// bare EgressHandle{RoomID: roomID}) to Stop.
//
// Recording, HLS, and RTMP stop by RoomID (ID is only an optional disambiguator);
// composite stop requires ID (its recordingId), which its Start response provides.
type EgressHandle struct {
	// Type is which egress this handle refers to.
	Type EgressType
	// RoomID is the room the egress runs in — the primary stop key.
	RoomID string
	// ID is the server id when the Start response provides one (composite recordingId, HLS id).
	ID string
	// SessionID is the session correlation id when the Start response provides one (composite).
	SessionID string
	// Raw is the raw Start response (a confirmation string, or an object).
	Raw json.RawMessage
}

// toEgressHandle builds an EgressHandle from a Start response (a string message or
// an id-bearing object).
func toEgressHandle(typ EgressType, roomID string, raw json.RawMessage) EgressHandle {
	h := EgressHandle{Type: typ, RoomID: roomID, Raw: raw}
	if trimmed := bytes.TrimSpace(raw); len(trimmed) > 0 && trimmed[0] == '{' {
		var obj struct {
			RecordingID string `json:"recordingId"`
			ID          string `json:"id"`
			UID         string `json:"_id"`
			SessionID   string `json:"sessionId"`
			RoomID      string `json:"roomId"`
		}
		if json.Unmarshal(raw, &obj) == nil {
			switch {
			case obj.RecordingID != "":
				h.ID = obj.RecordingID
			case obj.ID != "":
				h.ID = obj.ID
			case obj.UID != "":
				h.ID = obj.UID
			}
			if obj.SessionID != "" {
				h.SessionID = obj.SessionID
			}
			if obj.RoomID != "" {
				h.RoomID = obj.RoomID
			}
		}
	}
	return h
}
