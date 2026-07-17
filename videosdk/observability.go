package videosdk

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
)

/* ------------------------------ enums ------------------------------ */

// AlertSeverity is an alert rule / incident severity.
type AlertSeverity string

const (
	AlertInfo     AlertSeverity = "info"
	AlertWarning  AlertSeverity = "warning"
	AlertCritical AlertSeverity = "critical"
)

// AlertDomain scopes an alert rule / incident to a product domain. NOTE: the
// server defaults to AlertDomainRTC when omitted — pass AlertDomainAgent to see
// agent-domain rules/incidents.
type AlertDomain string

const (
	AlertDomainRTC   AlertDomain = "rtc"
	AlertDomainAgent AlertDomain = "agent"
)

// AlertRuleStatus is whether an alert rule is active or paused.
type AlertRuleStatus string

const (
	AlertRuleActive AlertRuleStatus = "active"
	AlertRulePaused AlertRuleStatus = "paused"
)

// NotificationChannelType is the delivery mechanism for a notification channel.
type NotificationChannelType string

const (
	ChannelWebhook   NotificationChannelType = "webhook"
	ChannelSlack     NotificationChannelType = "slack"
	ChannelEmail     NotificationChannelType = "email"
	ChannelPagerduty NotificationChannelType = "pagerduty"
	ChannelOnCall    NotificationChannelType = "on_call"
)

// AlertConditionOperator is the comparison operator in an alert rule condition.
type AlertConditionOperator string

const (
	AlertOperatorGreaterThan AlertConditionOperator = ">"
	AlertOperatorLessThan    AlertConditionOperator = "<"
	AlertOperatorEqual       AlertConditionOperator = "="
	AlertOperatorNotEqual    AlertConditionOperator = "!="
)

// AlertMatchType is how a condition must be met over the evaluation window.
type AlertMatchType string

const (
	AlertMatchAtLeastOnce AlertMatchType = "at_least_once"
	AlertMatchAllTheTime  AlertMatchType = "all_the_time"
	AlertMatchOnAverage   AlertMatchType = "on_average"
	AlertMatchInTotal     AlertMatchType = "in_total"
	AlertMatchLast        AlertMatchType = "last"
)

// AlertReduceTo collapses each series to a single value before the threshold check.
type AlertReduceTo string

const (
	AlertReduceLast AlertReduceTo = "last"
	AlertReduceSum  AlertReduceTo = "sum"
	AlertReduceAvg  AlertReduceTo = "avg"
	AlertReduceMin  AlertReduceTo = "min"
	AlertReduceMax  AlertReduceTo = "max"
)

// IncidentStatus is an incident's lifecycle state.
type IncidentStatus string

const (
	IncidentOpen         IncidentStatus = "open"
	IncidentAcknowledged IncidentStatus = "acknowledged"
	IncidentResolved     IncidentStatus = "resolved"
)

const (
	alertRulesBase          = "/v2/alertRules"
	notificationChannelBase = "/v2/alertRules/notification-channel"
	alertMetricsBase        = "/v2/alertRules/metrics"
	incidentsBase           = "/v2/incidents"
)

/* --------------------------- alert rules --------------------------- */

// AbsentDataAlert configures alerting when a metric stops reporting data.
type AbsentDataAlert struct {
	Enabled    bool `json:"enabled"`
	ForSeconds *int `json:"forSeconds,omitempty"`
}

// AlertRuleQuery selects and aggregates a metric to alert on. Metric is required
// and must be one of the server's supported metric names (e.g.
// "stat_consumer_video_bitrate").
type AlertRuleQuery struct {
	Metric string `json:"metric"`
	// MetricCategory is the metric's category (e.g. "bitrate", "packet_loss").
	MetricCategory *string `json:"metricCategory,omitempty"`
	// TimeAggregation reduces a series over time: latest, sum, avg, min, max, count,
	// count_distinct, rate, increase, or a percentile p05..p99.
	TimeAggregation *string `json:"timeAggregation,omitempty"`
	// SpaceAggregation reduces across series: sum, avg, min, max, count, or p50..p99.
	SpaceAggregation *string `json:"spaceAggregation,omitempty"`
	// DataType is the metric's value type: float64, int64, or string.
	DataType            *string `json:"dataType,omitempty"`
	StepIntervalSeconds *int    `json:"stepIntervalSeconds,omitempty"`
	// Filter narrows the query, e.g. {Category: "region", Condition: "in", Value: []string{"us002"}}.
	Filter  []AlertRuleFilter  `json:"filter,omitempty"`
	GroupBy []AlertRuleGroupBy `json:"groupBy,omitempty"`
	Having  []AlertRuleHaving  `json:"having,omitempty"`
}

// AlertRuleFilter narrows a metric query. Value is a string, number, or array of them.
type AlertRuleFilter struct {
	Category string `json:"category"`
	// Condition is a filter operator: =, !=, >, >=, <, <=, in, nin, contains,
	// ncontains, regex, nregex, like, nlike, exists, nexists.
	Condition string `json:"condition"`
	Value     any    `json:"value"`
}

// AlertRuleGroupBy groups a metric query by an attribute key.
type AlertRuleGroupBy struct {
	Key string `json:"key"`
	// DataType is the attribute type: string, int64, float64, or bool.
	DataType *string `json:"dataType,omitempty"`
	// KeyType is the attribute source: tag, resource, or scope.
	KeyType *string `json:"keyType,omitempty"`
}

// AlertRuleHaving filters on an aggregated column (operator is one of = != > >= < <=).
type AlertRuleHaving struct {
	ColumnName string  `json:"columnName"`
	Operator   string  `json:"operator"`
	Value      float64 `json:"value"`
}

// AlertRuleCondition compares the query's aggregated value against a threshold.
// Operator and Threshold are required.
type AlertRuleCondition struct {
	Operator  AlertConditionOperator `json:"operator"`
	Threshold float64                `json:"threshold"`
	// TimeAggregation / SpaceAggregation override the query's aggregation for the check.
	TimeAggregation  *string `json:"timeAggregation,omitempty"`
	SpaceAggregation *string `json:"spaceAggregation,omitempty"`
	// MinimumSessionGate requires at least this many sessions before the rule can fire.
	MinimumSessionGate *float64 `json:"minimumSessionGate,omitempty"`
	Unit               *string  `json:"unit,omitempty"`
	// MatchType is how the threshold must be met over the window (default at_least_once).
	MatchType         AlertMatchType `json:"matchType,omitempty"`
	RequireMinPoints  *bool          `json:"requireMinPoints,omitempty"`
	RequiredNumPoints *int           `json:"requiredNumPoints,omitempty"`
	// FrequencySeconds is how often the condition is evaluated (default 60).
	FrequencySeconds *int `json:"frequencySeconds,omitempty"`
}

// AlertRuleEvaluation controls how often and over what window the rule runs.
type AlertRuleEvaluation struct {
	FrequencySeconds *int `json:"frequencySeconds,omitempty"`
	WindowSeconds    *int `json:"windowSeconds,omitempty"`
}

// AlertRuleConfig is an alert rule's config, matching the server's schema: a
// metric Query and a threshold Condition (both required), plus optional
// evaluation, absent-data alerting, and a Formula over AdditionalQueries.
type AlertRuleConfig struct {
	Labels map[string]string `json:"labels,omitempty"`
	// Query selects and aggregates the metric to alert on. Required.
	Query AlertRuleQuery `json:"query"`
	// Condition compares the query result against a threshold. Required.
	Condition       AlertRuleCondition   `json:"condition"`
	Evaluation      *AlertRuleEvaluation `json:"evaluation,omitempty"`
	AbsentDataAlert *AbsentDataAlert     `json:"absentDataAlert,omitempty"`
	// AdditionalQueries are extra named queries (keys "B".."Z") referenced by Formula.
	AdditionalQueries map[string]AlertRuleQuery `json:"additionalQueries,omitempty"`
	Formula           *string                   `json:"formula,omitempty"`
	ReduceTo          *AlertReduceTo            `json:"reduceTo,omitempty"`
}

// AlertRule is a configured alert rule.
type AlertRule struct {
	ID                     string           `json:"id,omitempty"`
	AlertRuleID            string           `json:"alertRuleId"`
	UserID                 string           `json:"userId,omitempty"`
	Name                   string           `json:"name,omitempty"`
	Severity               AlertSeverity    `json:"severity,omitempty"`
	Description            string           `json:"description,omitempty"`
	Summary                string           `json:"summary,omitempty"`
	Domain                 AlertDomain      `json:"domain,omitempty"`
	RuleConfig             *AlertRuleConfig `json:"ruleConfig,omitempty"`
	NotificationChannelIDs []string         `json:"notificationChannelIds,omitempty"`
	Status                 AlertRuleStatus  `json:"status,omitempty"`
	Version                *int             `json:"version,omitempty"`
	// LastTriggered is the last time the rule fired (nullable).
	LastTriggered        *string `json:"lastTriggered,omitempty"`
	CreatedAt            string  `json:"createdAt,omitempty"`
	UpdatedAt            string  `json:"updatedAt,omitempty"`
	NotificationChannels []any   `json:"notificationChannels,omitempty"`
}

// CreateAlertRuleParams are the options for [AlertRulesResource.Create].
type CreateAlertRuleParams struct {
	Name        string          `json:"name"`
	Severity    AlertSeverity   `json:"severity"`
	RuleConfig  AlertRuleConfig `json:"ruleConfig"`
	Description *string         `json:"description,omitempty"`
	// Summary is applied to the underlying alert, but not stored on / returned by the rule record.
	Summary *string `json:"summary,omitempty"`
	// Enabled controls whether the alert is active. NOTE: surfaces as Status
	// ("active"/"paused"), not as a returned "enabled" field.
	Enabled *bool       `json:"enabled,omitempty"`
	Domain  AlertDomain `json:"domain,omitempty"`
	// TimeAggregation is used when building the alert query, but not persisted on the rule record.
	TimeAggregation        *string  `json:"timeAggregation,omitempty"`
	NotificationChannelIDs []string `json:"notificationChannelIds,omitempty"`
}

// UpdateAlertRuleParams are the options for [AlertRulesResource.Update]. Every
// field is optional; only the set fields are changed.
type UpdateAlertRuleParams struct {
	Name                   *string          `json:"name,omitempty"`
	Severity               AlertSeverity    `json:"severity,omitempty"`
	RuleConfig             *AlertRuleConfig `json:"ruleConfig,omitempty"`
	Description            *string          `json:"description,omitempty"`
	Summary                *string          `json:"summary,omitempty"`
	Enabled                *bool            `json:"enabled,omitempty"`
	Domain                 AlertDomain      `json:"domain,omitempty"`
	TimeAggregation        *string          `json:"timeAggregation,omitempty"`
	NotificationChannelIDs []string         `json:"notificationChannelIds,omitempty"`
}

// ListAlertRulesParams are the query parameters for [AlertRulesResource.List].
type ListAlertRulesParams struct {
	ListParams
	Region         *string
	Status         AlertRuleStatus
	MetricCategory *string
	// Domain filters by domain. NOTE: the server defaults to AlertDomainRTC when
	// omitted — pass AlertDomainAgent to see agent-domain rules.
	Domain AlertDomain
}

/* ----------------------- notification channels ----------------------- */

// NotificationChannel is a configured notification delivery channel.
type NotificationChannel struct {
	ID        string                  `json:"id,omitempty"`
	ChannelID string                  `json:"channelId"`
	UserID    string                  `json:"userId,omitempty"`
	Name      string                  `json:"name,omitempty"`
	Type      NotificationChannelType `json:"type,omitempty"`
	Config    map[string]any          `json:"config,omitempty"`
	CreatedAt string                  `json:"createdAt,omitempty"`
	UpdatedAt string                  `json:"updatedAt,omitempty"`
}

// CreateNotificationChannelParams are the options for [NotificationChannelsResource.Create].
type CreateNotificationChannelParams struct {
	Type NotificationChannelType `json:"type"`
	// Config is the per-type config (webhook endpoint, slack botToken/channelId, email to[], etc.).
	Config map[string]any `json:"config"`
	Name   *string        `json:"name,omitempty"`
}

// UpdateNotificationChannelParams are the options for [NotificationChannelsResource.Update].
// Every field is optional; only the set fields are changed.
type UpdateNotificationChannelParams struct {
	Type   NotificationChannelType `json:"type,omitempty"`
	Config map[string]any          `json:"config,omitempty"`
	Name   *string                 `json:"name,omitempty"`
}

// NotificationChannelsResource is the notification-channels API —
// /v2/alertRules/notification-channel.
type NotificationChannelsResource struct{ client *Client }

// Create creates a notification channel.
func (r *NotificationChannelsResource) Create(ctx context.Context, params CreateNotificationChannelParams, opts ...RequestOption) (*NotificationChannel, error) {
	return doWrappedJSON[NotificationChannel](ctx, r.client, http.MethodPost, notificationChannelBase, "channel", &callOptions{body: params}, opts...)
}

// Test fires a test notification through a channel config.
func (r *NotificationChannelsResource) Test(ctx context.Context, params CreateNotificationChannelParams, opts ...RequestOption) (json.RawMessage, error) {
	return r.client.API.Post(ctx, notificationChannelBase+"/test", &RawRequest{Body: params}, opts...)
}

// List lists notification channels (paginated).
func (r *NotificationChannelsResource) List(ctx context.Context, params ListParams, opts ...RequestOption) (*Page[NotificationChannel], error) {
	return paginate[NotificationChannel](ctx, func(ctx context.Context, page, perPage *int) (json.RawMessage, error) {
		q := newQB().int("page", page).int("perPage", perPage).values()
		return r.client.API.Get(ctx, notificationChannelBase, &RawRequest{Query: q}, opts...)
	}, params, "data", nil)
}

// ListAutoPaging lists notification channels, transparently fetching every page.
func (r *NotificationChannelsResource) ListAutoPaging(ctx context.Context, params ListParams, opts ...RequestOption) iter.Seq2[NotificationChannel, error] {
	return autoPage(ctx, func() (*Page[NotificationChannel], error) { return r.List(ctx, params, opts...) })
}

// Get fetches a notification channel by id.
func (r *NotificationChannelsResource) Get(ctx context.Context, channelID string, opts ...RequestOption) (*NotificationChannel, error) {
	return doWrappedJSON[NotificationChannel](ctx, r.client, http.MethodGet, notificationChannelBase+"/"+url.PathEscape(channelID), "channel", nil, opts...)
}

// Update updates a notification channel.
func (r *NotificationChannelsResource) Update(ctx context.Context, channelID string, params UpdateNotificationChannelParams, opts ...RequestOption) (*NotificationChannel, error) {
	return doWrappedJSON[NotificationChannel](ctx, r.client, http.MethodPut, notificationChannelBase+"/"+url.PathEscape(channelID), "channel", &callOptions{body: params}, opts...)
}

// Delete deletes a notification channel.
func (r *NotificationChannelsResource) Delete(ctx context.Context, channelID string, opts ...RequestOption) (*MessageResponse, error) {
	return doJSONPtr[MessageResponse](ctx, r.client, http.MethodDelete, notificationChannelBase+"/"+url.PathEscape(channelID), nil, opts...)
}

/* ---------------------------- alert metrics ---------------------------- */

// AlertMetricQueryParams are the parameters for [AlertMetricsResource.Query].
type AlertMetricQueryParams struct {
	Metric string
	Window *string
}

// ParticipantCountResult is the distinct participant count for a metric over the
// recent window, returned by [AlertMetricsResource.ParticipantCount].
type ParticipantCountResult struct {
	ParticipantCount int `json:"participantCount"`
}

// AlertMetricsResource is the alert metric catalog/query helpers —
// /v2/alertRules/metrics.
type AlertMetricsResource struct{ client *Client }

// Catalog returns the metric options grouped by category, for building alert
// queries. Pass an empty domain for the default.
func (r *AlertMetricsResource) Catalog(ctx context.Context, domain AlertDomain, opts ...RequestOption) (json.RawMessage, error) {
	q := newQB().strVal("domain", string(domain)).values()
	return r.client.API.Get(ctx, alertMetricsBase+"/catalog", &RawRequest{Query: q}, opts...)
}

// Models returns the model options for an agent-domain metric.
func (r *AlertMetricsResource) Models(ctx context.Context, metric string, opts ...RequestOption) (json.RawMessage, error) {
	q := newQB().strVal("metric", metric).values()
	return r.client.API.Get(ctx, alertMetricsBase+"/models", &RawRequest{Query: q}, opts...)
}

// Query runs a time-series query for a metric (raw metrics response).
func (r *AlertMetricsResource) Query(ctx context.Context, params AlertMetricQueryParams, opts ...RequestOption) (json.RawMessage, error) {
	q := newQB().strVal("metric", params.Metric).str("window", params.Window).values()
	return r.client.API.Get(ctx, alertMetricsBase, &RawRequest{Query: q}, opts...)
}

// ParticipantCount returns the distinct participant count for a metric over the
// recent window.
func (r *AlertMetricsResource) ParticipantCount(ctx context.Context, metric string, opts ...RequestOption) (*ParticipantCountResult, error) {
	q := newQB().strVal("metric", metric).values()
	raw, err := r.client.API.Get(ctx, alertMetricsBase+"/participantCount", &RawRequest{Query: q}, opts...)
	if err != nil {
		return nil, err
	}
	var v ParticipantCountResult
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, &Error{Kind: KindGeneric, Message: "failed to decode response: " + err.Error(), Method: http.MethodGet, Path: alertMetricsBase + "/participantCount", cause: err}
	}
	return &v, nil
}

/* ---------------------------- alert rules API ---------------------------- */

// AlertRulesResource is the alert-rules API — /v2/alertRules (plus the Channels
// and Metrics sub-resources).
type AlertRulesResource struct {
	client *Client
	// Channels manages notification channels.
	Channels *NotificationChannelsResource
	// Metrics is the metric catalog/query helpers used to build alert rules.
	Metrics *AlertMetricsResource
}

func newAlertRulesResource(c *Client) *AlertRulesResource {
	return &AlertRulesResource{
		client:   c,
		Channels: &NotificationChannelsResource{client: c},
		Metrics:  &AlertMetricsResource{client: c},
	}
}

// Create creates an alert rule.
func (r *AlertRulesResource) Create(ctx context.Context, params CreateAlertRuleParams, opts ...RequestOption) (*AlertRule, error) {
	return doWrappedJSON[AlertRule](ctx, r.client, http.MethodPost, alertRulesBase, "alertRule", &callOptions{body: params}, opts...)
}

// List lists alert rules (paginated).
func (r *AlertRulesResource) List(ctx context.Context, params ListAlertRulesParams, opts ...RequestOption) (*Page[AlertRule], error) {
	return paginate[AlertRule](ctx, func(ctx context.Context, page, perPage *int) (json.RawMessage, error) {
		q := newQB().int("page", page).int("perPage", perPage).
			str("region", params.Region).
			strVal("status", string(params.Status)).
			str("metricCategory", params.MetricCategory).
			strVal("domain", string(params.Domain)).values()
		return r.client.API.Get(ctx, alertRulesBase, &RawRequest{Query: q}, opts...)
	}, params.ListParams, "data", nil)
}

// ListAutoPaging lists alert rules, transparently fetching every page.
func (r *AlertRulesResource) ListAutoPaging(ctx context.Context, params ListAlertRulesParams, opts ...RequestOption) iter.Seq2[AlertRule, error] {
	return autoPage(ctx, func() (*Page[AlertRule], error) { return r.List(ctx, params, opts...) })
}

// Get fetches an alert rule by id.
func (r *AlertRulesResource) Get(ctx context.Context, alertRuleID string, opts ...RequestOption) (*AlertRule, error) {
	return doWrappedJSON[AlertRule](ctx, r.client, http.MethodGet, alertRulesBase+"/"+url.PathEscape(alertRuleID), "alertRule", nil, opts...)
}

// Update updates an alert rule.
func (r *AlertRulesResource) Update(ctx context.Context, alertRuleID string, params UpdateAlertRuleParams, opts ...RequestOption) (*AlertRule, error) {
	return doWrappedJSON[AlertRule](ctx, r.client, http.MethodPut, alertRulesBase+"/"+url.PathEscape(alertRuleID), "alertRule", &callOptions{body: params}, opts...)
}

// Delete deletes an alert rule.
func (r *AlertRulesResource) Delete(ctx context.Context, alertRuleID string, opts ...RequestOption) (*MessageResponse, error) {
	return doJSONPtr[MessageResponse](ctx, r.client, http.MethodDelete, alertRulesBase+"/"+url.PathEscape(alertRuleID), nil, opts...)
}

/* ------------------------------ incidents ------------------------------ */

// Incident is a fired alert incident (includes its event timeline when fetched).
type Incident struct {
	IncidentID     string         `json:"incidentId"`
	AlertRuleID    string         `json:"alertRuleId,omitempty"`
	Metric         string         `json:"metric,omitempty"`
	MetricCategory string         `json:"metricCategory,omitempty"`
	Domain         AlertDomain    `json:"domain,omitempty"`
	Status         IncidentStatus `json:"status,omitempty"`
	Severity       AlertSeverity  `json:"severity,omitempty"`
	AlertName      string         `json:"alertName,omitempty"`
	Summary        string         `json:"summary,omitempty"`
	Description    string         `json:"description,omitempty"`
	FiredAt        string         `json:"firedAt,omitempty"`
	AcknowledgedAt *string        `json:"acknowledgedAt,omitempty"`
	ResolvedAt     *string        `json:"resolvedAt,omitempty"`
	Events         []any          `json:"events,omitempty"`
	CreatedAt      string         `json:"createdAt,omitempty"`
	UpdatedAt      string         `json:"updatedAt,omitempty"`
}

// ListIncidentsParams are the query parameters for [IncidentsResource.List].
type ListIncidentsParams struct {
	ListParams
	Status         IncidentStatus
	Severity       AlertSeverity
	MetricCategory *string
	// Domain filters by domain. NOTE: the server defaults to AlertDomainRTC when
	// omitted — pass AlertDomainAgent to see agent-domain incidents.
	Domain AlertDomain
	// Query is a free-text search.
	Query *string
}

// IncidentsResource is the incidents API — /v2/incidents.
type IncidentsResource struct{ client *Client }

// List lists incidents (paginated).
func (r *IncidentsResource) List(ctx context.Context, params ListIncidentsParams, opts ...RequestOption) (*Page[Incident], error) {
	return paginate[Incident](ctx, func(ctx context.Context, page, perPage *int) (json.RawMessage, error) {
		q := newQB().int("page", page).int("perPage", perPage).
			strVal("status", string(params.Status)).
			strVal("severity", string(params.Severity)).
			str("metricCategory", params.MetricCategory).
			strVal("domain", string(params.Domain)).
			str("query", params.Query).values()
		return r.client.API.Get(ctx, incidentsBase, &RawRequest{Query: q}, opts...)
	}, params.ListParams, "data", nil)
}

// ListAutoPaging lists incidents, transparently fetching every page.
func (r *IncidentsResource) ListAutoPaging(ctx context.Context, params ListIncidentsParams, opts ...RequestOption) iter.Seq2[Incident, error] {
	return autoPage(ctx, func() (*Page[Incident], error) { return r.List(ctx, params, opts...) })
}

// Get fetches an incident (includes its event timeline).
func (r *IncidentsResource) Get(ctx context.Context, incidentID string, opts ...RequestOption) (*Incident, error) {
	return doJSONPtr[Incident](ctx, r.client, http.MethodGet, incidentsBase+"/"+url.PathEscape(incidentID), nil, opts...)
}

// Acknowledge acknowledges an open incident.
func (r *IncidentsResource) Acknowledge(ctx context.Context, incidentID string, opts ...RequestOption) (*Incident, error) {
	return doJSONPtr[Incident](ctx, r.client, http.MethodPut, incidentsBase+"/"+url.PathEscape(incidentID)+"/acknowledge", nil, opts...)
}

// Resolve resolves an incident.
func (r *IncidentsResource) Resolve(ctx context.Context, incidentID string, opts ...RequestOption) (*Incident, error) {
	return doJSONPtr[Incident](ctx, r.client, http.MethodPut, incidentsBase+"/"+url.PathEscape(incidentID)+"/resolve", nil, opts...)
}

// Delete deletes an incident.
func (r *IncidentsResource) Delete(ctx context.Context, incidentID string, opts ...RequestOption) (*MessageResponse, error) {
	return doJSONPtr[MessageResponse](ctx, r.client, http.MethodDelete, incidentsBase+"/"+url.PathEscape(incidentID), nil, opts...)
}
