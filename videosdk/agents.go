package videosdk

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
	"strings"
	"time"
)

/* ------------------------------- dispatch -------------------------------- */

// AgentRoomOptions is per-dispatch room behavior.
type AgentRoomOptions struct {
	AutoEndSession        *bool `json:"autoEndSession,omitempty"`
	SessionTimeoutSeconds *int  `json:"sessionTimeoutSeconds,omitempty"`
	Playground            *bool `json:"playground,omitempty"`
	Vision                *bool `json:"vision,omitempty"`
	JoinMeeting           *bool `json:"joinMeeting,omitempty"`
}

// DispatchAgentParams are the options for [AgentsResource.Dispatch] / Connect.
type DispatchAgentParams struct {
	// AgentID is the deployed agent to dispatch. Required.
	AgentID string
	// MeetingID is the room/meeting to join. Provide MeetingID or RoomID (at least one).
	MeetingID   string
	RoomID      string
	RoomOptions *AgentRoomOptions
	// SIPOptions, when present, also places an outbound call as part of the dispatch.
	SIPOptions map[string]any
	Metadata   map[string]any
	// VersionID pins a specific deployment version (cloud / no-code).
	VersionID string
	// VersionTag resolves a no-code published version by tag.
	VersionTag string
	// Wait is forwarded to the registry if set.
	Wait any
}

// GeneralDispatchAgentParams are the options for a managed/low-code dispatch.
// Unlike Dispatch/Connect, this variant ignores VersionTag and Wait.
type GeneralDispatchAgentParams struct {
	AgentID     string
	MeetingID   string
	RoomID      string
	RoomOptions *AgentRoomOptions
	SIPOptions  map[string]any
	Metadata    map[string]any
	// VersionID is required.
	VersionID string
}

type dispatchWire struct {
	AgentID     string            `json:"agentId,omitempty"`
	RoomOptions *AgentRoomOptions `json:"roomOptions,omitempty"`
	SIPOptions  map[string]any    `json:"sipOptions,omitempty"`
	Metadata    map[string]any    `json:"metadata,omitempty"`
	VersionID   string            `json:"versionId,omitempty"`
	VersionTag  string            `json:"versionTag,omitempty"`
	Wait        any               `json:"wait,omitempty"`
	MeetingID   string            `json:"meetingId"`
	RoomID      string            `json:"roomId,omitempty"`
}

// DispatchResult is the result of dispatching an agent.
type DispatchResult struct {
	Success  *bool  `json:"success,omitempty"`
	JobID    string `json:"jobId,omitempty"`
	Status   string `json:"status,omitempty"`
	WorkerID string `json:"workerId,omitempty"`
	RoomID   string `json:"roomId,omitempty"`
	AgentID  string `json:"agentId,omitempty"`
	Cloud    any    `json:"cloud,omitempty"`
}

// AgentInitConfig is the registry configuration a worker uses to initialize.
type AgentInitConfig struct {
	RegistryURL string `json:"registryUrl"`
}

/* ------------------------------ deployments ------------------------------ */

// AgentDeployment is a cloud agent deployment.
type AgentDeployment struct {
	ID       string `json:"id"`
	AgentID  string `json:"agentId,omitempty"`
	Name     string `json:"name,omitempty"`
	Template string `json:"template,omitempty"`
	Status   string `json:"status,omitempty"`
	// EnvSecret is the attached secret id.
	EnvSecret string `json:"envSecret,omitempty"`
}

// AgentDeploymentVersion is a deployment version.
type AgentDeploymentVersion struct {
	ID           string `json:"id"`
	DeploymentID string `json:"deploymentId,omitempty"`
	AgentID      string `json:"agentId,omitempty"`
	Name         string `json:"name,omitempty"`
	Image        any    `json:"image,omitempty"`
	Region       string `json:"region,omitempty"`
	MinReplica   *int   `json:"minReplica,omitempty"`
	MaxReplica   *int   `json:"maxReplica,omitempty"`
	Status       string `json:"status,omitempty"`
	Active       *bool  `json:"active,omitempty"`
	VersionTag   string `json:"versionTag,omitempty"`
}

// AgentLogEntry is a single console-log entry.
type AgentLogEntry struct {
	Log       string         `json:"log"`
	Timestamp string         `json:"timestamp,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}

// AgentComputeProfile is the compute profile for a deployment version.
type AgentComputeProfile string

const (
	AgentProfileCPUSmall  AgentComputeProfile = "cpu-small"
	AgentProfileCPUMedium AgentComputeProfile = "cpu-medium"
	AgentProfileCPULarge  AgentComputeProfile = "cpu-large"
)

// DeployImage is a container image for a deployment version.
type DeployImage struct {
	// ImageURL is the full image ref, e.g. "registry.videosdk.live/acme/agent:1.4".
	ImageURL string `json:"imageUrl"`
	// ImageCR is the registry host. Parsed from ImageURL when omitted.
	ImageCR string `json:"imageCR,omitempty"`
	// ImageType is "public" (default), "private" (needs ImagePullSecret), or "managed".
	ImageType string `json:"imageType,omitempty"`
	// ImagePullSecret is the id of the pull secret for a private registry.
	ImagePullSecret string `json:"imagePullSecret,omitempty"`
}

// AgentScaling is the replica scaling for a deployment.
type AgentScaling struct {
	Min *int
	Max *int
}

// DeployAgentParams are the options for [AgentDeploymentResource.Create].
type DeployAgentParams struct {
	// Name is the deployment name. Required.
	Name string
	// Image is a container image reference (e.g. "registry.videosdk.live/acme/agent:1.4").
	Image string
	// ImageConfig is a full image object; when set it takes precedence over Image.
	ImageConfig *DeployImage
	// Env are environment variables for the agent, stored as a secret attached to the deployment.
	Env map[string]string
	// Scaling is the replica scaling. Max must be ≤ 50 and ≥ Min (rejected, not clamped).
	Scaling *AgentScaling
	// Profile defaults to cpu-small.
	Profile AgentComputeProfile
	// Region defaults to us002.
	Region string
	// AgentID attaches to an existing agent; a new one is generated when omitted.
	AgentID    string
	VersionTag string
	// Webhook is the session webhook. Its Events list is effectively required.
	Webhook *RoomWebhook
	// EnvSecretName names the generated env secret (auto-derived from Name when omitted).
	EnvSecretName string
}

// DeployedAgent is the result of [AgentDeploymentResource.Create]: the deployment, plus the
// created version and env secret id.
type DeployedAgent struct {
	AgentDeployment
	// Version is the version created (and auto-activated) for this deploy.
	Version *AgentDeploymentVersion `json:"version,omitempty"`
	// SecretID is the env secret id, when Env was provided.
	SecretID string `json:"secretId,omitempty"`
}

// ListDeploymentsParams are the query parameters for [AgentDeploymentResource.List].
type ListDeploymentsParams struct {
	ListParams
	AgentID *string
	// Name is a regex match on the deployment name.
	Name         *string
	Status       *string
	DeploymentID *string
}

// ListDeploymentLogsParams are the query parameters for [AgentDeploymentResource.Logs].
type ListDeploymentLogsParams struct {
	ListParams
	AgentID   *string
	VersionID *string
	SessionID *string
	UserID    *string
	RoomID    *string
	// Start/End bound the query window.
	Start *time.Time
	End   *time.Time
	// Sort order: "1" ascending, "-1" descending.
	Sort *string
}

func normalizeDeployImage(imageRef string, cfg *DeployImage) DeployImage {
	raw := DeployImage{ImageURL: imageRef}
	if cfg != nil {
		raw = *cfg
		if raw.ImageURL == "" {
			raw.ImageURL = imageRef
		}
	}
	if raw.ImageCR == "" {
		firstSeg := ""
		if slash := strings.Index(raw.ImageURL, "/"); slash != -1 {
			firstSeg = raw.ImageURL[:slash]
		}
		// A registry host has a "." or ":"; otherwise it's a Docker Hub short ref.
		if firstSeg != "" && strings.ContainsAny(firstSeg, ".:") {
			raw.ImageCR = firstSeg
		} else {
			raw.ImageCR = "docker.io"
		}
	}
	if raw.ImageType == "" {
		if raw.ImagePullSecret != "" {
			raw.ImageType = "private"
		} else {
			raw.ImageType = "public"
		}
	}
	return raw
}

// AgentsResource dispatches deployed agents into rooms (optionally placing an
// outbound SIP call). Manage cloud agent deployments via [AgentsResource.Deployment].
type AgentsResource struct {
	client *Client
	// Deployment manages cloud agent deployments.
	Deployment *AgentDeploymentResource
}

// newAgentsResource constructs an AgentsResource and wires its Deployment sub-resource.
func newAgentsResource(client *Client) *AgentsResource {
	return &AgentsResource{
		client:     client,
		Deployment: &AgentDeploymentResource{client: client},
	}
}

// Dispatch dispatches an agent into a room.
func (r *AgentsResource) Dispatch(ctx context.Context, params DispatchAgentParams, opts ...RequestOption) (*DispatchResult, error) {
	return r.send(ctx, "/v2/agent/dispatch", params, opts)
}

// Connect is an alias of [AgentsResource.Dispatch].
func (r *AgentsResource) Connect(ctx context.Context, params DispatchAgentParams, opts ...RequestOption) (*DispatchResult, error) {
	return r.send(ctx, "/v2/agent/connect", params, opts)
}

// GeneralDispatch dispatches a managed/low-code agent (requires VersionID).
func (r *AgentsResource) GeneralDispatch(ctx context.Context, params GeneralDispatchAgentParams, opts ...RequestOption) (*DispatchResult, error) {
	return r.send(ctx, "/v2/agent/general/dispatch", DispatchAgentParams{
		AgentID: params.AgentID, MeetingID: params.MeetingID, RoomID: params.RoomID,
		RoomOptions: params.RoomOptions, SIPOptions: params.SIPOptions, Metadata: params.Metadata,
		VersionID: params.VersionID,
	}, opts)
}

func (r *AgentsResource) send(ctx context.Context, path string, params DispatchAgentParams, opts []RequestOption) (*DispatchResult, error) {
	meetingID := params.MeetingID
	if meetingID == "" {
		meetingID = params.RoomID
	}
	if meetingID == "" {
		return nil, newValidationError("agents.Dispatch requires MeetingID (or RoomID)")
	}
	roomID := params.RoomID
	if roomID == "" {
		roomID = meetingID
	}
	body := dispatchWire{
		AgentID: params.AgentID, RoomOptions: params.RoomOptions, SIPOptions: params.SIPOptions,
		Metadata: params.Metadata, VersionID: params.VersionID, VersionTag: params.VersionTag,
		Wait: params.Wait, MeetingID: meetingID, RoomID: roomID,
	}
	return doDataJSON[DispatchResult](ctx, r.client, http.MethodPost, path, &callOptions{body: body}, opts...)
}

// InitConfig fetches the agent registry URL a worker uses to initialize.
func (r *AgentsResource) InitConfig(ctx context.Context, opts ...RequestOption) (*AgentInitConfig, error) {
	return doDataJSON[AgentInitConfig](ctx, r.client, http.MethodPost, "/v2/agent/init-config", nil, opts...)
}

// AgentDeploymentResource manages cloud agent deployments — client.Agents.Deployment.
type AgentDeploymentResource struct{ client *Client }

// List lists cloud agent deployments (paginated).
func (r *AgentDeploymentResource) List(ctx context.Context, params ListDeploymentsParams, opts ...RequestOption) (*Page[AgentDeployment], error) {
	return paginate[AgentDeployment](ctx, func(ctx context.Context, page, perPage *int) (json.RawMessage, error) {
		q := newQB().int("page", page).int("perPage", perPage).
			str("agentId", params.AgentID).str("name", params.Name).
			str("status", params.Status).str("deploymentId", params.DeploymentID).values()
		return r.client.API.Get(ctx, "/ai/v1/cloud/deployments", &RawRequest{Query: q}, opts...)
	}, params.ListParams, "deployments", nil)
}

// ListAutoPaging lists deployments, transparently fetching every page.
func (r *AgentDeploymentResource) ListAutoPaging(ctx context.Context, params ListDeploymentsParams, opts ...RequestOption) iter.Seq2[AgentDeployment, error] {
	return autoPage(ctx, func() (*Page[AgentDeployment], error) { return r.List(ctx, params, opts...) })
}

// Get fetches a single deployment by id (there is no get-by-id route, so
// it filters the list). Returns a not-found error when absent.
func (r *AgentDeploymentResource) Get(ctx context.Context, deploymentID string, opts ...RequestOption) (*AgentDeployment, error) {
	one := 1
	page, err := r.List(ctx, ListDeploymentsParams{DeploymentID: &deploymentID, ListParams: ListParams{PerPage: &one}}, opts...)
	if err != nil {
		return nil, err
	}
	for i := range page.Data {
		if page.Data[i].ID == deploymentID {
			return &page.Data[i], nil
		}
	}
	if len(page.Data) > 0 {
		return &page.Data[0], nil
	}
	return nil, &Error{Kind: KindNotFound, Message: "agent deployment " + deploymentID + " not found", Path: "/ai/v1/cloud/deployments"}
}

// GetLatestVersion fetches the latest version of a deployment.
func (r *AgentDeploymentResource) GetLatestVersion(ctx context.Context, deploymentID string, opts ...RequestOption) (*AgentDeploymentVersion, error) {
	return doJSONPtr[AgentDeploymentVersion](ctx, r.client, http.MethodGet, "/ai/v1/cloud/deployments/"+url.PathEscape(deploymentID)+"/latest", nil, opts...)
}

// Logs lists a deployment's console logs (paginated). This is a historical query
// (default: last 24h), not a live stream.
func (r *AgentDeploymentResource) Logs(ctx context.Context, deploymentID string, params ListDeploymentLogsParams, opts ...RequestOption) (*Page[AgentLogEntry], error) {
	toAPITime := func(t *time.Time) string {
		if t == nil {
			return ""
		}
		return t.UTC().Format(time.RFC3339)
	}
	return paginate[AgentLogEntry](ctx, func(ctx context.Context, page, perPage *int) (json.RawMessage, error) {
		q := newQB().int("page", page).int("perPage", perPage).
			str("agentId", params.AgentID).str("versionId", params.VersionID).
			str("sessionId", params.SessionID).str("userId", params.UserID).str("roomId", params.RoomID).
			strVal("start", toAPITime(params.Start)).strVal("end", toAPITime(params.End)).
			str("sort", params.Sort).values()
		return r.client.API.Get(ctx, "/ai/v1/cloud/deployments/"+url.PathEscape(deploymentID)+"/console-logs", &RawRequest{Query: q}, opts...)
	}, params.ListParams, "logs", nil)
}

// LogsAutoPaging lists a deployment's console logs, transparently fetching every page.
func (r *AgentDeploymentResource) LogsAutoPaging(ctx context.Context, deploymentID string, params ListDeploymentLogsParams, opts ...RequestOption) iter.Seq2[AgentLogEntry, error] {
	return autoPage(ctx, func() (*Page[AgentLogEntry], error) { return r.Logs(ctx, deploymentID, params, opts...) })
}

// Delete soft-deletes a deployment.
func (r *AgentDeploymentResource) Delete(ctx context.Context, deploymentID string, force bool, opts ...RequestOption) (*MessageResponse, error) {
	body := map[string]any{"force": force}
	return doJSONPtr[MessageResponse](ctx, r.client, http.MethodPost, "/ai/v1/cloud/deployments/"+url.PathEscape(deploymentID)+"/delete", &callOptions{body: body}, opts...)
}

// Create deploys a pre-built agent image. In a single call it creates the
// deployment and its (auto-activated) version, plus — when Env is set — a secret
// holding those environment variables. It returns the deployment enriched with
// the created Version and SecretID.
//
// If a later step fails, an earlier artifact (e.g. the deployment) may already
// exist — clean up with [AgentDeploymentResource.Delete].
func (r *AgentDeploymentResource) Create(ctx context.Context, params DeployAgentParams, opts ...RequestOption) (*DeployedAgent, error) {
	image := normalizeDeployImage(params.Image, params.ImageConfig)

	var secretID string
	if len(params.Env) > 0 {
		name := params.EnvSecretName
		if name == "" {
			name = slugifyName(params.Name) + "-env-" + randomUUID()[:8]
		}
		secret, err := doDataJSON[struct {
			ID string `json:"id"`
		}](ctx, r.client, http.MethodPost, "/ai/v1/cloud/secrets", &callOptions{
			body: map[string]any{"name": name, "keys": params.Env, "type": "NORMAL"},
		}, opts...)
		if err != nil {
			return nil, err
		}
		secretID = secret.ID
	}

	// Only send agentId/envSecret when set: the backend auto-generates an agentId
	// via `agentId ?? generateAgentId()`, which an explicit empty string would
	// defeat (and the schema requires a non-empty agentId).
	deployBody := map[string]any{"name": params.Name}
	if params.AgentID != "" {
		deployBody["agentId"] = params.AgentID
	}
	if secretID != "" {
		deployBody["envSecret"] = secretID
	}
	deployment, err := doJSONPtr[AgentDeployment](ctx, r.client, http.MethodPost, "/ai/v1/cloud/deployments", &callOptions{body: deployBody}, opts...)
	if err != nil {
		return nil, err
	}

	profile := params.Profile
	if profile == "" {
		profile = AgentProfileCPUSmall
	}
	var minReplica, maxReplica *int
	if params.Scaling != nil {
		minReplica, maxReplica = params.Scaling.Min, params.Scaling.Max
	}
	version, err := doJSONPtr[AgentDeploymentVersion](ctx, r.client, http.MethodPost, "/ai/v1/cloud/versions", &callOptions{
		body: struct {
			AgentID      string              `json:"agentId,omitempty"`
			DeploymentID string              `json:"deploymentId,omitempty"`
			Image        DeployImage         `json:"image"`
			Profile      AgentComputeProfile `json:"profile"`
			MinReplica   *int                `json:"minReplica,omitempty"`
			MaxReplica   *int                `json:"maxReplica,omitempty"`
			Region       string              `json:"region,omitempty"`
			VersionTag   string              `json:"versionTag,omitempty"`
			Webhook      *RoomWebhook        `json:"webhook,omitempty"`
		}{
			AgentID: deployment.AgentID, DeploymentID: deployment.ID, Image: image, Profile: profile,
			MinReplica: minReplica, MaxReplica: maxReplica, Region: params.Region,
			VersionTag: params.VersionTag, Webhook: params.Webhook,
		},
	}, opts...)
	if err != nil {
		return nil, err
	}

	return &DeployedAgent{AgentDeployment: *deployment, Version: version, SecretID: secretID}, nil
}

// SetVersionActive re-points a deployment at a version, or stops it. activate:true
// rolls onto versionID; activate:false stops the running version. (Not needed
// after Create, which already activates.)
func (r *AgentDeploymentResource) SetVersionActive(ctx context.Context, versionID string, activate, force bool, opts ...RequestOption) (*MessageResponse, error) {
	body := map[string]any{"activate": activate, "force": force}
	return doJSONPtr[MessageResponse](ctx, r.client, http.MethodPut, "/ai/v1/cloud/versions/"+url.PathEscape(versionID)+"/activate", &callOptions{body: body}, opts...)
}
