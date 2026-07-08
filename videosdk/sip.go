package videosdk

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
)

/* ================================ enums ================================ */

// SIPTransport is a SIP transport protocol.
type SIPTransport string

const (
	SIPTransportUDP SIPTransport = "udp"
	SIPTransportTCP SIPTransport = "tcp"
	SIPTransportTLS SIPTransport = "tls"
)

// SIPMediaEncryption toggles media encryption.
type SIPMediaEncryption string

const (
	SIPMediaEncryptionEnable  SIPMediaEncryption = "enable"
	SIPMediaEncryptionDisable SIPMediaEncryption = "disable"
)

// SIPIncludeHeaders selects which SIP headers to forward.
type SIPIncludeHeaders string

const (
	SIPIncludeHeadersAll   SIPIncludeHeaders = "ALL"
	SIPIncludeHeadersXOnly SIPIncludeHeaders = "SIP_X_HEADERS"
	SIPIncludeHeadersNone  SIPIncludeHeaders = "NONE"
)

// SIPDirection is a routing-rule / call direction.
type SIPDirection string

const (
	SIPInbound  SIPDirection = "inbound"
	SIPOutbound SIPDirection = "outbound"
)

// SIPRoomType is a destination-room allocation strategy.
type SIPRoomType string

const (
	SIPRoomStatic  SIPRoomType = "static"
	SIPRoomDynamic SIPRoomType = "dynamic"
)

// SIPRoomPrefix is a generated-room id prefix strategy.
type SIPRoomPrefix string

const (
	SIPRoomPrefixBlank             SIPRoomPrefix = "blank"
	SIPRoomPrefixParticipantNumber SIPRoomPrefix = "participantNumber"
	SIPRoomPrefixSIPNumber         SIPRoomPrefix = "sipNumber"
	SIPRoomPrefixRandom            SIPRoomPrefix = "random"
)

// SIPRegion is a SIP-capable region.
type SIPRegion string

const (
	SIPRegionAuto  SIPRegion = "auto"
	SIPRegionUS002 SIPRegion = "us002"
	SIPRegionIN002 SIPRegion = "in002"
)

// SIPCallStatus is a call's lifecycle status.
type SIPCallStatus string

const (
	SIPCallInitiated           SIPCallStatus = "initiated"
	SIPCallRinging             SIPCallStatus = "ringing"
	SIPCallMissed              SIPCallStatus = "missed"
	SIPCallNotAnswered         SIPCallStatus = "not-answered"
	SIPCallFailed              SIPCallStatus = "failed"
	SIPCallIncoming            SIPCallStatus = "incoming"
	SIPCallVerified            SIPCallStatus = "verified"
	SIPCallRejected            SIPCallStatus = "rejected"
	SIPCallAbandoned           SIPCallStatus = "abandoned"
	SIPCallAnswered            SIPCallStatus = "answered"
	SIPCallEnded               SIPCallStatus = "ended"
	SIPCallTransferInitiated   SIPCallStatus = "transfer-initiated"
	SIPCallTransferAccepted    SIPCallStatus = "transfer-accepted"
	SIPCallTransferring        SIPCallStatus = "transferring"
	SIPCallTransferRinging     SIPCallStatus = "transfer-ringing"
	SIPCallTransferred         SIPCallStatus = "transferred"
	SIPCallTransferFailed      SIPCallStatus = "transfer-failed"
	SIPCallSwitchRoomInitiated SIPCallStatus = "switch-room-initiated"
	SIPCallSwitchRoomCompleted SIPCallStatus = "switch-room-completed"
	SIPCallSwitchRoomFailed    SIPCallStatus = "switch-room-failed"
)

// SIPWebhookEvent is a SIP call-lifecycle webhook event name.
type SIPWebhookEvent string

const (
	SIPWebhookCallStarted           SIPWebhookEvent = "call-started"
	SIPWebhookCallAnswered          SIPWebhookEvent = "call-answered"
	SIPWebhookCallHangup            SIPWebhookEvent = "call-hangup"
	SIPWebhookCallTransferred       SIPWebhookEvent = "call-transferred"
	SIPWebhookCallMissed            SIPWebhookEvent = "call-missed"
	SIPWebhookCallUpdate            SIPWebhookEvent = "call-update"
	SIPWebhookCallRinging           SIPWebhookEvent = "call-ringing"
	SIPWebhookCallTransferInitiated SIPWebhookEvent = "call-transfer-initiated"
	SIPWebhookCallTransferAccepted  SIPWebhookEvent = "call-transfer-accepted"
	SIPWebhookCallTransferring      SIPWebhookEvent = "call-transferring"
	SIPWebhookCallTransferRinging   SIPWebhookEvent = "call-transfer-ringing"
	SIPWebhookCallTransferFailed    SIPWebhookEvent = "call-transfer-failed"
	SIPWebhookSwitchRoomInitiated   SIPWebhookEvent = "switch-room-initiated"
	SIPWebhookSwitchRoomCompleted   SIPWebhookEvent = "switch-room-completed"
	SIPWebhookSwitchRoomFailed      SIPWebhookEvent = "switch-room-failed"
)

// SIPAuth is SIP credentials.
type SIPAuth struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

/* ============================== gateways ============================== */

// SIPGateway is an inbound or outbound SIP gateway.
type SIPGateway struct {
	ID                string             `json:"id"`
	Name              string             `json:"name,omitempty"`
	Address           string             `json:"address,omitempty"`
	Numbers           []string           `json:"numbers,omitempty"`
	AllowedAddresses  []string           `json:"allowedAddresses,omitempty"`
	AllowedNumbers    []string           `json:"allowedNumbers,omitempty"`
	MediaEncryption   SIPMediaEncryption `json:"mediaEncryption,omitempty"`
	Transport         SIPTransport       `json:"transport,omitempty"`
	Record            *bool              `json:"record,omitempty"`
	Tags              []string           `json:"tags,omitempty"`
	Auth              *SIPAuth           `json:"auth,omitempty"`
	GeoRegion         string             `json:"geoRegion,omitempty"`
	Metadata          map[string]string  `json:"metadata,omitempty"`
	NoiseCancellation *bool              `json:"noiseCancellation,omitempty"`
	EnableDtmf        *bool              `json:"enableDtmf,omitempty"`
}

// CreateInboundGatewayParams are the options for creating an inbound gateway.
type CreateInboundGatewayParams struct {
	// Name is the display name. Required.
	Name string `json:"name"`
	// Numbers are the E.164 numbers handled by this gateway. Required, non-empty.
	Numbers []string `json:"numbers"`
	Auth    *SIPAuth `json:"auth,omitempty"`
	// AllowedAddresses are allowed source IPs/CIDRs.
	AllowedAddresses []string `json:"allowedAddresses,omitempty"`
	// AllowedNumbers are allowed caller-number patterns (e.g. "+91*").
	AllowedNumbers    []string           `json:"allowedNumbers,omitempty"`
	MediaEncryption   SIPMediaEncryption `json:"mediaEncryption,omitempty"`
	Record            *bool              `json:"record,omitempty"`
	NoiseCancellation *bool              `json:"noiseCancellation,omitempty"`
	EnableDtmf        *bool              `json:"enableDtmf,omitempty"`
	Metadata          map[string]string  `json:"metadata,omitempty"`
	Tags              []string           `json:"tags,omitempty"`
	// GeoRegion is the SIP region.
	GeoRegion SIPRegion `json:"geoRegion,omitempty"`
}

// UpdateInboundGatewayParams are the options for updating an inbound gateway.
type UpdateInboundGatewayParams struct {
	Name              *string            `json:"name,omitempty"`
	Numbers           []string           `json:"numbers,omitempty"`
	Auth              *SIPAuth           `json:"auth,omitempty"`
	AllowedAddresses  []string           `json:"allowedAddresses,omitempty"`
	AllowedNumbers    []string           `json:"allowedNumbers,omitempty"`
	MediaEncryption   SIPMediaEncryption `json:"mediaEncryption,omitempty"`
	Record            *bool              `json:"record,omitempty"`
	NoiseCancellation *bool              `json:"noiseCancellation,omitempty"`
	EnableDtmf        *bool              `json:"enableDtmf,omitempty"`
	Metadata          map[string]string  `json:"metadata,omitempty"`
	Tags              []string           `json:"tags,omitempty"`
	GeoRegion         SIPRegion          `json:"geoRegion,omitempty"`
}

// CreateOutboundGatewayParams are the options for creating an outbound gateway.
type CreateOutboundGatewayParams struct {
	// Name is the display name. Required.
	Name string `json:"name"`
	// Numbers are the E.164 numbers for this gateway. Required, non-empty (the server rejects an outbound gateway without numbers).
	Numbers []string `json:"numbers,omitempty"`
	// Address is the SIP host (e.g. "sip.telnyx.com:5061"). Required for outbound.
	Address string `json:"address"`
	// Transport is the SIP transport (default tls).
	Transport         SIPTransport       `json:"transport,omitempty"`
	Auth              *SIPAuth           `json:"auth,omitempty"`
	MediaEncryption   SIPMediaEncryption `json:"mediaEncryption,omitempty"`
	Record            *bool              `json:"record,omitempty"`
	NoiseCancellation *bool              `json:"noiseCancellation,omitempty"`
	EnableDtmf        *bool              `json:"enableDtmf,omitempty"`
	Metadata          map[string]string  `json:"metadata,omitempty"`
	Tags              []string           `json:"tags,omitempty"`
	GeoRegion         SIPRegion          `json:"geoRegion,omitempty"`
}

// UpdateOutboundGatewayParams are the options for updating an outbound gateway.
type UpdateOutboundGatewayParams struct {
	Name              *string            `json:"name,omitempty"`
	Numbers           []string           `json:"numbers,omitempty"`
	Address           *string            `json:"address,omitempty"`
	Transport         SIPTransport       `json:"transport,omitempty"`
	Auth              *SIPAuth           `json:"auth,omitempty"`
	MediaEncryption   SIPMediaEncryption `json:"mediaEncryption,omitempty"`
	Record            *bool              `json:"record,omitempty"`
	NoiseCancellation *bool              `json:"noiseCancellation,omitempty"`
	EnableDtmf        *bool              `json:"enableDtmf,omitempty"`
	Metadata          map[string]string  `json:"metadata,omitempty"`
	Tags              []string           `json:"tags,omitempty"`
	GeoRegion         SIPRegion          `json:"geoRegion,omitempty"`
	// AllowedNumbers are allowed caller-number patterns (applied on update).
	AllowedNumbers []string `json:"allowedNumbers,omitempty"`
}

// SIPGatewayListParams are the query parameters for listing gateways.
type SIPGatewayListParams struct {
	ListParams
	// ID filters by gateway id.
	ID *string
	// Search is a case-insensitive search on name.
	Search *string
}

func gatewayListQuery(params SIPGatewayListParams, page, perPage *int) url.Values {
	return newQB().int("page", page).int("perPage", perPage).
		str("id", params.ID).str("search", params.Search).values()
}

// InboundGatewaysResource manages inbound SIP gateways (endpoints that receive calls for a set of numbers).
type InboundGatewaysResource struct{ client *Client }

func (r *InboundGatewaysResource) Create(ctx context.Context, params CreateInboundGatewayParams, opts ...RequestOption) (*SIPGateway, error) {
	return doJSONPtr[SIPGateway](ctx, r.client, http.MethodPost, "/v2/sip/inbound-gateways", &callOptions{body: params}, opts...)
}

func (r *InboundGatewaysResource) List(ctx context.Context, params SIPGatewayListParams, opts ...RequestOption) (*Page[SIPGateway], error) {
	return paginate[SIPGateway](ctx, func(ctx context.Context, page, perPage *int) (json.RawMessage, error) {
		return r.client.API.Get(ctx, "/v2/sip/inbound-gateways", &RawRequest{Query: gatewayListQuery(params, page, perPage)}, opts...)
	}, params.ListParams, "data", nil)
}

func (r *InboundGatewaysResource) ListAutoPaging(ctx context.Context, params SIPGatewayListParams, opts ...RequestOption) iter.Seq2[SIPGateway, error] {
	return autoPage(ctx, func() (*Page[SIPGateway], error) { return r.List(ctx, params, opts...) })
}

func (r *InboundGatewaysResource) Get(ctx context.Context, gatewayID string, opts ...RequestOption) (*SIPGateway, error) {
	return doJSONPtr[SIPGateway](ctx, r.client, http.MethodGet, "/v2/sip/inbound-gateways/"+url.PathEscape(gatewayID), nil, opts...)
}

// Update partially updates an inbound gateway. Omitted fields keep their current
// value, EXCEPT record, noiseCancellation, and enableDtmf, which reset to false
// when omitted, and geoRegion, which is cleared — send the complete desired state.
func (r *InboundGatewaysResource) Update(ctx context.Context, gatewayID string, params UpdateInboundGatewayParams, opts ...RequestOption) (*SIPGateway, error) {
	return doJSONPtr[SIPGateway](ctx, r.client, http.MethodPatch, "/v2/sip/inbound-gateways/"+url.PathEscape(gatewayID), &callOptions{body: params}, opts...)
}

func (r *InboundGatewaysResource) Delete(ctx context.Context, gatewayID string, opts ...RequestOption) (*MessageResponse, error) {
	return doJSONPtr[MessageResponse](ctx, r.client, http.MethodDelete, "/v2/sip/inbound-gateways/"+url.PathEscape(gatewayID), nil, opts...)
}

// OutboundGatewaysResource manages outbound SIP gateways (endpoints used to place calls to a SIP host).
type OutboundGatewaysResource struct{ client *Client }

func (r *OutboundGatewaysResource) Create(ctx context.Context, params CreateOutboundGatewayParams, opts ...RequestOption) (*SIPGateway, error) {
	return doJSONPtr[SIPGateway](ctx, r.client, http.MethodPost, "/v2/sip/outbound-gateways", &callOptions{body: params}, opts...)
}

func (r *OutboundGatewaysResource) List(ctx context.Context, params SIPGatewayListParams, opts ...RequestOption) (*Page[SIPGateway], error) {
	return paginate[SIPGateway](ctx, func(ctx context.Context, page, perPage *int) (json.RawMessage, error) {
		return r.client.API.Get(ctx, "/v2/sip/outbound-gateways", &RawRequest{Query: gatewayListQuery(params, page, perPage)}, opts...)
	}, params.ListParams, "data", nil)
}

func (r *OutboundGatewaysResource) ListAutoPaging(ctx context.Context, params SIPGatewayListParams, opts ...RequestOption) iter.Seq2[SIPGateway, error] {
	return autoPage(ctx, func() (*Page[SIPGateway], error) { return r.List(ctx, params, opts...) })
}

func (r *OutboundGatewaysResource) Get(ctx context.Context, gatewayID string, opts ...RequestOption) (*SIPGateway, error) {
	return doJSONPtr[SIPGateway](ctx, r.client, http.MethodGet, "/v2/sip/outbound-gateways/"+url.PathEscape(gatewayID), nil, opts...)
}

// Update partially updates an outbound gateway (same reset semantics as the inbound update).
func (r *OutboundGatewaysResource) Update(ctx context.Context, gatewayID string, params UpdateOutboundGatewayParams, opts ...RequestOption) (*SIPGateway, error) {
	return doJSONPtr[SIPGateway](ctx, r.client, http.MethodPatch, "/v2/sip/outbound-gateways/"+url.PathEscape(gatewayID), &callOptions{body: params}, opts...)
}

func (r *OutboundGatewaysResource) Delete(ctx context.Context, gatewayID string, opts ...RequestOption) (*MessageResponse, error) {
	return doJSONPtr[MessageResponse](ctx, r.client, http.MethodDelete, "/v2/sip/outbound-gateways/"+url.PathEscape(gatewayID), nil, opts...)
}

/* ============================ routing rules =========================== */

// SIPRoomConfig is the destination-room configuration of a routing rule.
type SIPRoomConfig struct {
	Type   SIPRoomType   `json:"type,omitempty"`
	Prefix SIPRoomPrefix `json:"prefix,omitempty"`
	// ID is the static room id (when Type is static).
	ID  string `json:"id,omitempty"`
	Pin string `json:"pin,omitempty"`
}

// RoutingRuleType is the friendly target kind for a routing rule.
type RoutingRuleType string

const (
	// RoutingRuleDirect places every call into one fixed room.
	RoutingRuleDirect RoutingRuleType = "direct"
	// RoutingRuleIndividual creates a fresh room for each call.
	RoutingRuleIndividual RoutingRuleType = "individual"
)

// RoutingRuleTarget is where a routing rule sends the caller.
type RoutingRuleTarget struct {
	Type RoutingRuleType
	// RoomID is the fixed room id (for RoutingRuleDirect).
	RoomID string
	// RoomPrefix is how the per-call room id is generated (for RoutingRuleIndividual) —
	// a strategy, not a literal prefix string.
	RoomPrefix SIPRoomPrefix
	// Pin is an optional room PIN.
	Pin string
}

func ruleTargetToRoom(rule RoutingRuleTarget) *SIPRoomConfig {
	if rule.Type == RoutingRuleDirect {
		return &SIPRoomConfig{Type: SIPRoomStatic, ID: rule.RoomID, Pin: rule.Pin}
	}
	prefix := rule.RoomPrefix
	if prefix == "" {
		prefix = SIPRoomPrefixBlank
	}
	return &SIPRoomConfig{Type: SIPRoomDynamic, Prefix: prefix, Pin: rule.Pin}
}

// SIPRoutingRule binds provisioned phone numbers to a dispatch target (room/agent).
type SIPRoutingRule struct {
	ID                  string            `json:"id"`
	Name                string            `json:"name,omitempty"`
	Type                SIPDirection      `json:"type,omitempty"`
	Numbers             []string          `json:"numbers,omitempty"`
	Room                *SIPRoomConfig    `json:"room,omitempty"`
	AgentID             string            `json:"agentId,omitempty"`
	AgentMetadata       map[string]any    `json:"agentMetadata,omitempty"`
	HidePhoneNumber     *bool             `json:"hidePhoneNumber,omitempty"`
	Tags                []string          `json:"tags,omitempty"`
	APIKey              string            `json:"apiKey,omitempty"`
	Recording           *bool             `json:"recording,omitempty"`
	Dtmf                *bool             `json:"dtmf,omitempty"`
	NoiseCancellation   *bool             `json:"noiseCancellation,omitempty"`
	AllowedNumbers      []string          `json:"allowedNumbers,omitempty"`
	AllowedIPAddresses  []string          `json:"allowedIpAddresses,omitempty"`
	IncludeHeaders      SIPIncludeHeaders `json:"includeHeaders,omitempty"`
	Headers             map[string]string `json:"headers,omitempty"`
	HeadersToAttributes map[string]string `json:"headersToAttributes,omitempty"`
	CreatedAt           string            `json:"createdAt,omitempty"`
	UpdatedAt           string            `json:"updatedAt,omitempty"`
}

// CreateRoutingRuleParams are the options for [SIPRoutingRulesResource.Create].
type CreateRoutingRuleParams struct {
	// Name is the display name. Required.
	Name string
	// Type is the direction. Required.
	Type SIPDirection
	// PhoneNumbers are provisioned phone numbers to bind (see [PhoneNumbersResource]).
	PhoneNumbers []string
	// Rule is where to route matching calls (friendly sugar).
	Rule *RoutingRuleTarget
	// Room is an explicit room configuration (advanced); used only when Rule is omitted.
	Room    *SIPRoomConfig
	AgentID string
	// AgentMetadata is applied on create only when AgentID is also set.
	AgentMetadata  map[string]any
	IncludeHeaders SIPIncludeHeaders
	// Headers applies to OUTBOUND rules only (the server rejects it on an inbound rule).
	Headers map[string]string
	// HeadersToAttributes applies to INBOUND rules only (rejected on an outbound rule).
	HeadersToAttributes map[string]string
	AllowedNumbers      []string
	AllowedIPAddresses  []string
	Tags                []string
	Recording           *bool
	Dtmf                *bool
	NoiseCancellation   *bool
	HidePhoneNumber     *bool
	APIKey              string
}

// UpdateRoutingRuleParams are the fields a routing-rule update can change (direction is fixed).
type UpdateRoutingRuleParams struct {
	Name                *string
	PhoneNumbers        []string
	Rule                *RoutingRuleTarget
	Room                *SIPRoomConfig
	AgentID             string
	AgentMetadata       map[string]any
	IncludeHeaders      SIPIncludeHeaders
	Headers             map[string]string
	HeadersToAttributes map[string]string
	AllowedNumbers      []string
	AllowedIPAddresses  []string
	Tags                []string
	Recording           *bool
	Dtmf                *bool
	NoiseCancellation   *bool
	HidePhoneNumber     *bool
	APIKey              string
}

type routingRuleWire struct {
	Name                string            `json:"name,omitempty"`
	Type                SIPDirection      `json:"type,omitempty"`
	PhoneNumbers        []string          `json:"phoneNumbers,omitempty"`
	Room                *SIPRoomConfig    `json:"room,omitempty"`
	AgentID             string            `json:"agentId,omitempty"`
	AgentMetadata       map[string]any    `json:"agentMetadata,omitempty"`
	IncludeHeaders      SIPIncludeHeaders `json:"includeHeaders,omitempty"`
	Headers             map[string]string `json:"headers,omitempty"`
	HeadersToAttributes map[string]string `json:"headersToAttributes,omitempty"`
	AllowedNumbers      []string          `json:"allowedNumbers,omitempty"`
	AllowedIPAddresses  []string          `json:"allowedIpAddresses,omitempty"`
	Tags                []string          `json:"tags,omitempty"`
	Recording           *bool             `json:"recording,omitempty"`
	Dtmf                *bool             `json:"dtmf,omitempty"`
	NoiseCancellation   *bool             `json:"noiseCancellation,omitempty"`
	HidePhoneNumber     *bool             `json:"hidePhoneNumber,omitempty"`
	APIKey              string            `json:"apiKey,omitempty"`
}

// SIPRoutingRuleListParams are the query parameters for [SIPRoutingRulesResource.List].
type SIPRoutingRuleListParams struct {
	ListParams
	// Search matches on name or numbers.
	Search *string
	Type   *SIPDirection
	// RuleIDs filters to specific rule ids.
	RuleIDs []string
	// RoomType filters by destination room type.
	RoomType []SIPRoomType
}

// SIPRoutingRulesResource manages SIP routing rules. A rule binds provisioned
// phone numbers (see [PhoneNumbersResource]) to a dispatch target (a room or agent).
type SIPRoutingRulesResource struct{ client *Client }

func (r *SIPRoutingRulesResource) Create(ctx context.Context, params CreateRoutingRuleParams, opts ...RequestOption) (*SIPRoutingRule, error) {
	room := params.Room
	if room == nil && params.Rule != nil {
		room = ruleTargetToRoom(*params.Rule)
	}
	body := routingRuleWire{
		Name: params.Name, Type: params.Type, PhoneNumbers: params.PhoneNumbers, Room: room,
		AgentID: params.AgentID, AgentMetadata: params.AgentMetadata, IncludeHeaders: params.IncludeHeaders,
		Headers: params.Headers, HeadersToAttributes: params.HeadersToAttributes,
		AllowedNumbers: params.AllowedNumbers, AllowedIPAddresses: params.AllowedIPAddresses, Tags: params.Tags,
		Recording: params.Recording, Dtmf: params.Dtmf, NoiseCancellation: params.NoiseCancellation,
		HidePhoneNumber: params.HidePhoneNumber, APIKey: params.APIKey,
	}
	return doJSONPtr[SIPRoutingRule](ctx, r.client, http.MethodPost, "/v2/sip/routing-rule", &callOptions{body: body}, opts...)
}

func (r *SIPRoutingRulesResource) List(ctx context.Context, params SIPRoutingRuleListParams, opts ...RequestOption) (*Page[SIPRoutingRule], error) {
	return paginate[SIPRoutingRule](ctx, func(ctx context.Context, page, perPage *int) (json.RawMessage, error) {
		q := newQB().int("page", page).int("perPage", perPage).
			str("search", params.Search).strVal("type", derefEnum(params.Type)).
			strs("ruleIds", params.RuleIDs).strs("roomType", enumSlice(params.RoomType)).values()
		return r.client.API.Get(ctx, "/v2/sip/routing-rule", &RawRequest{Query: q}, opts...)
	}, params.ListParams, "data", nil)
}

func (r *SIPRoutingRulesResource) ListAutoPaging(ctx context.Context, params SIPRoutingRuleListParams, opts ...RequestOption) iter.Seq2[SIPRoutingRule, error] {
	return autoPage(ctx, func() (*Page[SIPRoutingRule], error) { return r.List(ctx, params, opts...) })
}

func (r *SIPRoutingRulesResource) Get(ctx context.Context, ruleID string, opts ...RequestOption) (*SIPRoutingRule, error) {
	return doJSONPtr[SIPRoutingRule](ctx, r.client, http.MethodGet, "/v2/sip/routing-rule/"+url.PathEscape(ruleID), nil, opts...)
}

func (r *SIPRoutingRulesResource) Update(ctx context.Context, ruleID string, params UpdateRoutingRuleParams, opts ...RequestOption) (*SIPRoutingRule, error) {
	room := params.Room
	if room == nil && params.Rule != nil {
		room = ruleTargetToRoom(*params.Rule)
	}
	name := ""
	if params.Name != nil {
		name = *params.Name
	}
	body := routingRuleWire{
		Name: name, PhoneNumbers: params.PhoneNumbers, Room: room,
		AgentID: params.AgentID, AgentMetadata: params.AgentMetadata, IncludeHeaders: params.IncludeHeaders,
		Headers: params.Headers, HeadersToAttributes: params.HeadersToAttributes,
		AllowedNumbers: params.AllowedNumbers, AllowedIPAddresses: params.AllowedIPAddresses, Tags: params.Tags,
		Recording: params.Recording, Dtmf: params.Dtmf, NoiseCancellation: params.NoiseCancellation,
		HidePhoneNumber: params.HidePhoneNumber, APIKey: params.APIKey,
	}
	return doJSONPtr[SIPRoutingRule](ctx, r.client, http.MethodPatch, "/v2/sip/routing-rule/"+url.PathEscape(ruleID), &callOptions{body: body}, opts...)
}

func (r *SIPRoutingRulesResource) Delete(ctx context.Context, ruleID string, opts ...RequestOption) (*MessageResponse, error) {
	return doJSONPtr[MessageResponse](ctx, r.client, http.MethodDelete, "/v2/sip/routing-rule/"+url.PathEscape(ruleID), nil, opts...)
}

/* ============================ phone numbers =========================== */

// PhoneNumberInfo describes a provisioned phone number.
type PhoneNumberInfo struct {
	PhoneNumberID string `json:"phoneNumberId"`
	E164          string `json:"e164"`
	CountryCode   string `json:"countryCode,omitempty"`
	Provider      string `json:"provider,omitempty"`
	Origin        string `json:"origin,omitempty"`
	Status        string `json:"status,omitempty"`
	Name          string `json:"name,omitempty"`
	CreatedAt     string `json:"createdAt,omitempty"`
	UpdatedAt     string `json:"updatedAt,omitempty"`
}

// PhoneNumberWithGateways is a phone number plus its attached inbound/outbound gateways.
type PhoneNumberWithGateways struct {
	PhoneNumber PhoneNumberInfo `json:"phoneNumber"`
	Inbound     *SIPGateway     `json:"inbound"`
	Outbound    *SIPGateway     `json:"outbound"`
}

// PhoneNumberInboundConfig configures a phone number's inbound gateway.
type PhoneNumberInboundConfig struct {
	// SIPRegion is the SIP region. Required.
	SIPRegion SIPRegion `json:"sipRegion"`
}

// PhoneNumberOutboundConfig configures a phone number's outbound gateway.
type PhoneNumberOutboundConfig struct {
	// Address is the SIP host. Required.
	Address string `json:"address"`
	// SIPRegion is the SIP region. Required.
	SIPRegion SIPRegion `json:"sipRegion"`
	Auth      *SIPAuth  `json:"auth,omitempty"`
	// Transport is the SIP transport (default tls).
	Transport SIPTransport `json:"transport,omitempty"`
}

// CreatePhoneNumbersParams are the options for [PhoneNumbersResource.Create].
type CreatePhoneNumbersParams struct {
	// Name is the display name. Required.
	Name string `json:"name"`
	// PhoneNumbers are the E.164 numbers to provision. Required, non-empty.
	PhoneNumbers []string `json:"phoneNumbers"`
	// IsShared shares one gateway pair across all numbers (default true) vs a pair per number.
	IsShared        *bool              `json:"isShared,omitempty"`
	MediaEncryption SIPMediaEncryption `json:"mediaEncryption,omitempty"`
	// Inbound is the inbound gateway config. Required.
	Inbound PhoneNumberInboundConfig `json:"inbound"`
	// Outbound is the outbound gateway config. Required.
	Outbound PhoneNumberOutboundConfig `json:"outbound"`
}

// UpdatePhoneNumberGatewayParams are the options for [PhoneNumbersResource.UpdateGateway].
type UpdatePhoneNumberGatewayParams struct {
	Name            *string            `json:"name,omitempty"`
	MediaEncryption SIPMediaEncryption `json:"mediaEncryption,omitempty"`
	SIPRegion       SIPRegion          `json:"sipRegion,omitempty"`
	// Address applies to outbound gateways only.
	Address *string `json:"address,omitempty"`
	// Auth applies to outbound gateways only.
	Auth *SIPAuth `json:"auth,omitempty"`
	// Transport applies to outbound gateways only.
	Transport SIPTransport `json:"transport,omitempty"`
}

// PhoneNumberListParams are the query parameters for [PhoneNumbersResource.List].
type PhoneNumberListParams struct {
	ListParams
	// Search matches on name or e164.
	Search *string
}

// PhoneNumbersResource manages provisioned phone numbers and the gateways attached to them.
type PhoneNumbersResource struct{ client *Client }

// Create provisions numbers and attaches inbound + outbound gateways.
func (r *PhoneNumbersResource) Create(ctx context.Context, params CreatePhoneNumbersParams, opts ...RequestOption) (*MessageResponse, error) {
	return doJSONPtr[MessageResponse](ctx, r.client, http.MethodPost, "/v2/sip/phone-numbers", &callOptions{body: params}, opts...)
}

func (r *PhoneNumbersResource) List(ctx context.Context, params PhoneNumberListParams, opts ...RequestOption) (*Page[PhoneNumberWithGateways], error) {
	return paginate[PhoneNumberWithGateways](ctx, func(ctx context.Context, page, perPage *int) (json.RawMessage, error) {
		q := newQB().int("page", page).int("perPage", perPage).str("search", params.Search).values()
		return r.client.API.Get(ctx, "/v2/sip/phone-numbers", &RawRequest{Query: q}, opts...)
	}, params.ListParams, "data", nil)
}

func (r *PhoneNumbersResource) ListAutoPaging(ctx context.Context, params PhoneNumberListParams, opts ...RequestOption) iter.Seq2[PhoneNumberWithGateways, error] {
	return autoPage(ctx, func() (*Page[PhoneNumberWithGateways], error) { return r.List(ctx, params, opts...) })
}

// Get fetches a single number (by E.164) with its gateways.
func (r *PhoneNumbersResource) Get(ctx context.Context, number string, opts ...RequestOption) (*PhoneNumberWithGateways, error) {
	return doJSONPtr[PhoneNumberWithGateways](ctx, r.client, http.MethodGet, "/v2/sip/phone-numbers/"+url.PathEscape(number), nil, opts...)
}

// Detach detaches a number from its gateways.
func (r *PhoneNumbersResource) Detach(ctx context.Context, phoneNumber string, opts ...RequestOption) (*MessageResponse, error) {
	body := map[string]string{"phoneNumber": phoneNumber}
	return doJSONPtr[MessageResponse](ctx, r.client, http.MethodPost, "/v2/sip/phone-numbers/detach", &callOptions{body: body}, opts...)
}

// UpdateGateway updates a phone number's gateway.
func (r *PhoneNumbersResource) UpdateGateway(ctx context.Context, gatewayID string, params UpdatePhoneNumberGatewayParams, opts ...RequestOption) (*MessageResponse, error) {
	return doJSONPtr[MessageResponse](ctx, r.client, http.MethodPatch, "/v2/sip/phone-numbers/gateways/"+url.PathEscape(gatewayID), &callOptions{body: params}, opts...)
}

// Release releases a phone number (provider + billing side effects).
func (r *PhoneNumbersResource) Release(ctx context.Context, phoneNumberID string, opts ...RequestOption) (*MessageResponse, error) {
	return doJSONPtr[MessageResponse](ctx, r.client, http.MethodPost, "/v2/sip/phone-numbers/"+url.PathEscape(phoneNumberID)+"/release", nil, opts...)
}

/* =============================== calls ================================ */

// SIPCall is a SIP call.
type SIPCall struct {
	ID                string         `json:"id"`
	Type              SIPDirection   `json:"type,omitempty"`
	Transport         string         `json:"transport,omitempty"`
	Provider          string         `json:"provider,omitempty"`
	GatewayID         string         `json:"gatewayId,omitempty"`
	RuleID            string         `json:"ruleId,omitempty"`
	RoomID            string         `json:"roomId,omitempty"`
	To                string         `json:"to,omitempty"`
	From              string         `json:"from,omitempty"`
	Transfer          any            `json:"transfer,omitempty"`
	SessionID         string         `json:"sessionId,omitempty"`
	Status            SIPCallStatus  `json:"status,omitempty"`
	Metadata          map[string]any `json:"metadata,omitempty"`
	Start             string         `json:"start,omitempty"`
	End               *string        `json:"end,omitempty"`
	Timelog           []any          `json:"timelog,omitempty"`
	Region            string         `json:"region,omitempty"`
	AdditionalDetails any            `json:"additionalDetails,omitempty"`
}

// CreateSIPCallParams are the options for [SIPCallsResource.Create].
//
// When the call originates from a provisioned phone number (CallFrom is a
// provisioned number, typically with RoutingRuleID), RecordAudio, Dtmf,
// HidePhoneNumber, Headers, IncludeHeaders, and MediaEncryption are taken from
// the matching routing rule and gateway, so the per-call values here are ignored.
// When the call is placed directly through an outbound gateway (GatewayID), these
// per-call values apply.
type CreateSIPCallParams struct {
	// CallTo is the destination number. Required.
	CallTo string
	// CallFrom is the source number. Required unless derivable from GatewayID.
	CallFrom string
	// RoomID is the destination room.
	RoomID string
	// ParticipantID is the id to assign the call's participant in the destination room.
	ParticipantID string
	// GatewayID is the outbound gateway to place the call through.
	GatewayID string
	// RoutingRuleID is the outbound routing rule to place the call through.
	RoutingRuleID     string
	Participant       map[string]any
	Metadata          map[string]any
	RecordAudio       *bool
	WaitUntilAnswered *bool
	RingingTimeout    *int
	Dtmf              *bool
	MaxCallDuration   *int
	MediaEncryption   SIPMediaEncryption
	HidePhoneNumber   *bool
	Headers           map[string]string
	IncludeHeaders    SIPIncludeHeaders
}

type createSIPCallWire struct {
	SIPCallTo         string             `json:"sipCallTo"`
	SIPCallFrom       string             `json:"sipCallFrom,omitempty"`
	DestinationRoomID string             `json:"destinationRoomId,omitempty"`
	Participant       map[string]any     `json:"participant,omitempty"`
	GatewayID         string             `json:"gatewayId,omitempty"`
	RoutingRuleID     string             `json:"routingRuleId,omitempty"`
	Metadata          map[string]any     `json:"metadata,omitempty"`
	RecordAudio       *bool              `json:"recordAudio,omitempty"`
	WaitUntilAnswered *bool              `json:"waitUntilAnswered,omitempty"`
	RingingTimeout    *int               `json:"ringingTimeout,omitempty"`
	Dtmf              *bool              `json:"dtmf,omitempty"`
	MaxCallDuration   *int               `json:"maxCallDuration,omitempty"`
	MediaEncryption   SIPMediaEncryption `json:"mediaEncryption,omitempty"`
	HidePhoneNumber   *bool              `json:"hidePhoneNumber,omitempty"`
	Headers           map[string]string  `json:"headers,omitempty"`
	IncludeHeaders    SIPIncludeHeaders  `json:"includeHeaders,omitempty"`
}

// TransferSIPCallParams are the options for [SIPCallsResource.Transfer].
type TransferSIPCallParams struct {
	// To is the destination to transfer to.
	To           string
	Participant  map[string]any
	PlayDialtone *bool
}

// SwitchRoomParams are the options for [SIPCallsResource.SwitchRoom].
type SwitchRoomParams struct {
	// RoomID is the destination room. Required.
	RoomID        string
	ParticipantID string
	Token         string
}

// SIPCallListParams are the query parameters for [SIPCallsResource.List].
type SIPCallListParams struct {
	ListParams
	RoomID    *string
	SessionID *string
	// ID filters by call id.
	ID        *string
	GatewayID *string
	RuleID    *string
	Type      *SIPDirection
	// Search matches on to/from/roomId.
	Search *string
	// StartDate/EndDate are epoch milliseconds.
	StartDate *int64
	EndDate   *int64
}

// SIPCallsResource places and manages SIP calls.
type SIPCallsResource struct{ client *Client }

// Create places an outbound call.
func (r *SIPCallsResource) Create(ctx context.Context, params CreateSIPCallParams, opts ...RequestOption) (*SIPCall, error) {
	if params.CallTo == "" {
		return nil, newValidationError("sip.Calls.Create requires CallTo (the destination number)")
	}
	participant := params.Participant
	if participant == nil && params.ParticipantID != "" {
		participant = map[string]any{"id": params.ParticipantID}
	}
	body := createSIPCallWire{
		SIPCallTo: params.CallTo, SIPCallFrom: params.CallFrom, DestinationRoomID: params.RoomID,
		Participant: participant, GatewayID: params.GatewayID, RoutingRuleID: params.RoutingRuleID,
		Metadata: params.Metadata, RecordAudio: params.RecordAudio, WaitUntilAnswered: params.WaitUntilAnswered,
		RingingTimeout: params.RingingTimeout, Dtmf: params.Dtmf, MaxCallDuration: params.MaxCallDuration,
		MediaEncryption: params.MediaEncryption, HidePhoneNumber: params.HidePhoneNumber,
		Headers: params.Headers, IncludeHeaders: params.IncludeHeaders,
	}
	return doDataJSON[SIPCall](ctx, r.client, http.MethodPost, "/v2/sip/call", &callOptions{body: body}, opts...)
}

func (r *SIPCallsResource) List(ctx context.Context, params SIPCallListParams, opts ...RequestOption) (*Page[SIPCall], error) {
	return paginate[SIPCall](ctx, func(ctx context.Context, page, perPage *int) (json.RawMessage, error) {
		q := newQB().int("page", page).int("perPage", perPage).
			str("roomId", params.RoomID).str("sessionId", params.SessionID).str("id", params.ID).
			str("gatewayId", params.GatewayID).str("ruleId", params.RuleID).strVal("type", derefEnum(params.Type)).
			str("search", params.Search).int64("startDate", params.StartDate).int64("endDate", params.EndDate).values()
		return r.client.API.Get(ctx, "/v2/sip/call", &RawRequest{Query: q}, opts...)
	}, params.ListParams, "data", sipCallItemMapper)
}

func (r *SIPCallsResource) ListAutoPaging(ctx context.Context, params SIPCallListParams, opts ...RequestOption) iter.Seq2[SIPCall, error] {
	return autoPage(ctx, func() (*Page[SIPCall], error) { return r.List(ctx, params, opts...) })
}

// The list aggregation exposes the id as callId; surface it as ID to match Get().
func sipCallItemMapper(raw json.RawMessage) (SIPCall, error) {
	var item struct {
		SIPCall
		CallID string `json:"callId"`
	}
	if err := json.Unmarshal(raw, &item); err != nil {
		return SIPCall{}, err
	}
	call := item.SIPCall
	if call.ID == "" {
		call.ID = item.CallID
	}
	return call, nil
}

// Get fetches a call by id.
func (r *SIPCallsResource) Get(ctx context.Context, callID string, opts ...RequestOption) (*SIPCall, error) {
	return doDataJSON[SIPCall](ctx, r.client, http.MethodGet, "/v2/sip/call/"+url.PathEscape(callID), nil, opts...)
}

// Transfer cold-transfers an answered call.
func (r *SIPCallsResource) Transfer(ctx context.Context, callID string, params TransferSIPCallParams, opts ...RequestOption) (*SIPCall, error) {
	body := struct {
		CallID       string         `json:"callId"`
		TransferTo   string         `json:"transferTo,omitempty"`
		Participant  map[string]any `json:"participant,omitempty"`
		PlayDialtone *bool          `json:"playDialtone,omitempty"`
	}{callID, params.To, params.Participant, params.PlayDialtone}
	return doDataJSON[SIPCall](ctx, r.client, http.MethodPost, "/v2/sip/call/transfer", &callOptions{body: body}, opts...)
}

// End hangs up a call.
func (r *SIPCallsResource) End(ctx context.Context, callID string, opts ...RequestOption) (*SIPCall, error) {
	body := map[string]string{"callId": callID}
	return doDataJSON[SIPCall](ctx, r.client, http.MethodPost, "/v2/sip/call/end", &callOptions{body: body}, opts...)
}

// SwitchRoom moves an active SIP leg to another room.
func (r *SIPCallsResource) SwitchRoom(ctx context.Context, callID string, params SwitchRoomParams, opts ...RequestOption) (*SIPCall, error) {
	body := struct {
		CallID        string `json:"callId"`
		RoomID        string `json:"roomId"`
		ParticipantID string `json:"participantId,omitempty"`
		Token         string `json:"token,omitempty"`
	}{callID, params.RoomID, params.ParticipantID, params.Token}
	return doDataJSON[SIPCall](ctx, r.client, http.MethodPost, "/v2/sip/call/switch-room", &callOptions{body: body}, opts...)
}

/* ============================== webhooks ============================== */

// SIPWebhook delivers SIP call-event notifications.
type SIPWebhook struct {
	ID        string            `json:"id"`
	URL       string            `json:"url,omitempty"`
	Events    []SIPWebhookEvent `json:"events,omitempty"`
	CreatedAt string            `json:"createdAt,omitempty"`
	UpdatedAt string            `json:"updatedAt,omitempty"`
}

// CreateSIPWebhookParams are the options for creating/updating a SIP webhook.
type CreateSIPWebhookParams struct {
	URL    string            `json:"url"`
	Events []SIPWebhookEvent `json:"events"`
}

// SIPWebhookListParams are the query parameters for [SIPWebhooksResource.List].
type SIPWebhookListParams struct {
	ListParams
	// Search matches on url.
	Search *string
}

// SIPWebhooksResource manages webhooks that deliver SIP call-event notifications.
type SIPWebhooksResource struct{ client *Client }

func (r *SIPWebhooksResource) Create(ctx context.Context, params CreateSIPWebhookParams, opts ...RequestOption) (*SIPWebhook, error) {
	return doJSONPtr[SIPWebhook](ctx, r.client, http.MethodPost, "/v2/sip/webhooks", &callOptions{body: params}, opts...)
}

func (r *SIPWebhooksResource) List(ctx context.Context, params SIPWebhookListParams, opts ...RequestOption) (*Page[SIPWebhook], error) {
	return paginate[SIPWebhook](ctx, func(ctx context.Context, page, perPage *int) (json.RawMessage, error) {
		q := newQB().int("page", page).int("perPage", perPage).str("search", params.Search).values()
		return r.client.API.Get(ctx, "/v2/sip/webhooks", &RawRequest{Query: q}, opts...)
	}, params.ListParams, "data", sipWebhookItemMapper)
}

func (r *SIPWebhooksResource) ListAutoPaging(ctx context.Context, params SIPWebhookListParams, opts ...RequestOption) iter.Seq2[SIPWebhook, error] {
	return autoPage(ctx, func() (*Page[SIPWebhook], error) { return r.List(ctx, params, opts...) })
}

// The list returns raw docs; surface ID from webhookId to match Get().
func sipWebhookItemMapper(raw json.RawMessage) (SIPWebhook, error) {
	var item struct {
		SIPWebhook
		WebhookID string `json:"webhookId"`
	}
	if err := json.Unmarshal(raw, &item); err != nil {
		return SIPWebhook{}, err
	}
	wh := item.SIPWebhook
	if wh.ID == "" {
		wh.ID = item.WebhookID
	}
	return wh, nil
}

func (r *SIPWebhooksResource) Get(ctx context.Context, webhookID string, opts ...RequestOption) (*SIPWebhook, error) {
	return doJSONPtr[SIPWebhook](ctx, r.client, http.MethodGet, "/v2/sip/webhooks/"+url.PathEscape(webhookID), nil, opts...)
}

func (r *SIPWebhooksResource) Update(ctx context.Context, webhookID string, params CreateSIPWebhookParams, opts ...RequestOption) (*SIPWebhook, error) {
	return doJSONPtr[SIPWebhook](ctx, r.client, http.MethodPatch, "/v2/sip/webhooks/"+url.PathEscape(webhookID), &callOptions{body: params}, opts...)
}

func (r *SIPWebhooksResource) Delete(ctx context.Context, webhookID string, opts ...RequestOption) (*MessageResponse, error) {
	return doJSONPtr[MessageResponse](ctx, r.client, http.MethodDelete, "/v2/sip/webhooks/"+url.PathEscape(webhookID), nil, opts...)
}

/* =============================== trunks =============================== */

// SIPTrunk is a single directional gateway. Direction indicates whether it is inbound or outbound.
type SIPTrunk struct {
	SIPGateway
	Direction SIPDirection `json:"direction,omitempty"`
}

// SIPTrunksResource is a convenience wrapper over the directional gateways: a
// trunk is a single inbound or outbound gateway. To route inbound calls to a
// room, provision numbers via [PhoneNumbersResource] and bind them with
// SIP.RoutingRules.Create({PhoneNumbers, Type, Rule}).
type SIPTrunksResource struct {
	inbound  *InboundGatewaysResource
	outbound *OutboundGatewaysResource
}

// CreateInbound creates an inbound trunk (an inbound gateway). Name is auto-derived from the numbers when empty.
func (r *SIPTrunksResource) CreateInbound(ctx context.Context, params CreateInboundGatewayParams, opts ...RequestOption) (*SIPTrunk, error) {
	if params.Name == "" {
		n := "sip"
		if len(params.Numbers) > 0 {
			n = params.Numbers[0]
		}
		params.Name = "Inbound trunk (" + n + ")"
	}
	gw, err := r.inbound.Create(ctx, params, opts...)
	if err != nil {
		return nil, err
	}
	return &SIPTrunk{SIPGateway: *gw, Direction: SIPInbound}, nil
}

// CreateOutbound creates an outbound trunk (an outbound gateway). Name is auto-derived from the address when empty.
func (r *SIPTrunksResource) CreateOutbound(ctx context.Context, params CreateOutboundGatewayParams, opts ...RequestOption) (*SIPTrunk, error) {
	if params.Name == "" {
		params.Name = "Outbound trunk (" + params.Address + ")"
	}
	gw, err := r.outbound.Create(ctx, params, opts...)
	if err != nil {
		return nil, err
	}
	return &SIPTrunk{SIPGateway: *gw, Direction: SIPOutbound}, nil
}

// List lists all trunks (inbound + outbound gateways), each tagged with its
// direction. It drains all pages of both gateway listings (the returned Page is
// complete — no next page).
func (r *SIPTrunksResource) List(ctx context.Context, opts ...RequestOption) (*Page[SIPTrunk], error) {
	var trunks []SIPTrunk
	drain := func(page *Page[SIPGateway], dir SIPDirection) error {
		for gw, err := range page.All(ctx) {
			if err != nil {
				return err
			}
			trunks = append(trunks, SIPTrunk{SIPGateway: gw, Direction: dir})
		}
		return nil
	}

	inbound, err := r.inbound.List(ctx, SIPGatewayListParams{}, opts...)
	if err != nil {
		return nil, err
	}
	if err := drain(inbound, SIPInbound); err != nil {
		return nil, err
	}
	outbound, err := r.outbound.List(ctx, SIPGatewayListParams{}, opts...)
	if err != nil {
		return nil, err
	}
	if err := drain(outbound, SIPOutbound); err != nil {
		return nil, err
	}
	return staticPage(trunks), nil
}

// Delete deletes a trunk. Pass the SIPTrunk from CreateInbound/CreateOutbound
// (its Direction is used), or a gateway id + an explicit direction.
func (r *SIPTrunksResource) Delete(ctx context.Context, id string, direction SIPDirection, opts ...RequestOption) (*MessageResponse, error) {
	switch direction {
	case SIPInbound:
		return r.inbound.Delete(ctx, id, opts...)
	case SIPOutbound:
		return r.outbound.Delete(ctx, id, opts...)
	default:
		return nil, newValidationError(`sip.Trunks.Delete needs a direction — pass videosdk.SIPInbound or videosdk.SIPOutbound`)
	}
}

/* =============================== facade =============================== */

// SIPResource is the SIP / telephony API.
type SIPResource struct {
	// Trunks is a convenience wrapper over the directional gateways.
	Trunks *SIPTrunksResource
	// InboundGateways manages inbound SIP gateways.
	InboundGateways *InboundGatewaysResource
	// OutboundGateways manages outbound SIP gateways.
	OutboundGateways *OutboundGatewaysResource
	// RoutingRules manages SIP routing rules.
	RoutingRules *SIPRoutingRulesResource
	// PhoneNumbers manages provisioned phone numbers.
	PhoneNumbers *PhoneNumbersResource
	// Calls places and manages SIP calls.
	Calls *SIPCallsResource
	// Webhooks manages SIP call-event webhooks.
	Webhooks *SIPWebhooksResource
}

func newSIPResource(c *Client) *SIPResource {
	inbound := &InboundGatewaysResource{client: c}
	outbound := &OutboundGatewaysResource{client: c}
	return &SIPResource{
		Trunks:           &SIPTrunksResource{inbound: inbound, outbound: outbound},
		InboundGateways:  inbound,
		OutboundGateways: outbound,
		RoutingRules:     &SIPRoutingRulesResource{client: c},
		PhoneNumbers:     &PhoneNumbersResource{client: c},
		Calls:            &SIPCallsResource{client: c},
		Webhooks:         &SIPWebhooksResource{client: c},
	}
}
