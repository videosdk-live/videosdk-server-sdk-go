package videosdk

import (
	"context"
	"net/http"
	"net/url"
)

// ConnectorProvider is a telephony provider.
type ConnectorProvider string

const (
	ConnectorTwilio ConnectorProvider = "twilio"
	ConnectorPlivo  ConnectorProvider = "plivo"
	ConnectorTelnyx ConnectorProvider = "telnyx"
)

// Connector is a per-provider telephony webhook ingress that bridges calls into a room.
type Connector struct {
	ID       string            `json:"id"`
	Provider ConnectorProvider `json:"provider"`
	Name     string            `json:"name,omitempty"`
	// WebhookURL is the public webhook URL to configure at the provider.
	WebhookURL    string `json:"webhookUrl,omitempty"`
	DefaultRoomID string `json:"defaultRoomId,omitempty"`
	DefaultRuleID string `json:"defaultRuleId,omitempty"`
	Region        string `json:"region,omitempty"`
	CreatedAt     string `json:"createdAt,omitempty"`
}

// CreateConnectorParams are the options for [ConnectorsResource.Create].
type CreateConnectorParams struct {
	// Provider is the telephony provider. Required.
	Provider ConnectorProvider
	Name     string
	// RoomID is the fallback room when no routing rule resolves.
	RoomID string
	// DefaultRuleID is the routing rule to apply by default.
	DefaultRuleID string
	// Region pins call ingestion to a region.
	Region string
}

type connectorWire struct {
	Provider      ConnectorProvider `json:"provider"`
	Name          string            `json:"name,omitempty"`
	DefaultRoomID string            `json:"defaultRoomId,omitempty"`
	DefaultRuleID string            `json:"defaultRuleId,omitempty"`
	Region        string            `json:"region,omitempty"`
}

// ConnectorsResource manages telephony connectors — per-provider webhook ingress
// that bridges inbound calls into a room.
type ConnectorsResource struct{ client *Client }

// Create creates a connector.
func (r *ConnectorsResource) Create(ctx context.Context, params CreateConnectorParams, opts ...RequestOption) (*Connector, error) {
	body := connectorWire{
		Provider: params.Provider, Name: params.Name, DefaultRoomID: params.RoomID,
		DefaultRuleID: params.DefaultRuleID, Region: params.Region,
	}
	return doDataJSON[Connector](ctx, r.client, http.MethodPost, "/v2/connectors", &callOptions{body: body}, opts...)
}

// List lists connectors.
func (r *ConnectorsResource) List(ctx context.Context, opts ...RequestOption) (*Page[Connector], error) {
	res, err := doDataJSON[[]Connector](ctx, r.client, http.MethodGet, "/v2/connectors", nil, opts...)
	if err != nil {
		return nil, err
	}
	return staticPage(*res), nil
}

// Get fetches a connector by id.
func (r *ConnectorsResource) Get(ctx context.Context, connectorID string, opts ...RequestOption) (*Connector, error) {
	return doDataJSON[Connector](ctx, r.client, http.MethodGet, "/v2/connectors/"+url.PathEscape(connectorID), nil, opts...)
}

// RotateKey rotates the connector's webhook key (invalidates the old webhook URL).
func (r *ConnectorsResource) RotateKey(ctx context.Context, connectorID string, opts ...RequestOption) (*Connector, error) {
	return doDataJSON[Connector](ctx, r.client, http.MethodPost, "/v2/connectors/"+url.PathEscape(connectorID)+"/rotate-key", nil, opts...)
}

// Delete deletes a connector.
func (r *ConnectorsResource) Delete(ctx context.Context, connectorID string, opts ...RequestOption) (*MessageResponse, error) {
	return doJSONPtr[MessageResponse](ctx, r.client, http.MethodDelete, "/v2/connectors/"+url.PathEscape(connectorID), nil, opts...)
}
