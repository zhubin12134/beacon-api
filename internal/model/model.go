package model

type DashboardResponse struct {
	ServerTime    string           `json:"serverTime"`
	Sites         []Site           `json:"sites"`
	Alerts        []Alert          `json:"alerts"`
	CustomMetrics []CustomMetric   `json:"customMetrics"`
	Topology      []TopologyNode   `json:"topology"`
	TopologyLinks [][2]string      `json:"topologyLinks"`
	TimeSeries    DashboardMetrics `json:"timeseries"`
}

type DashboardMetrics struct {
	Availability [][2]interface{} `json:"availability"`
	LatencyP95   [][2]interface{} `json:"latencyP95"`
}

type Site struct {
	ID           string            `json:"id"`
	Name         string            `json:"name"`
	Region       string            `json:"region"`
	Network      string            `json:"network"`
	Health       int               `json:"health"`
	Status       string            `json:"status"`
	LastSeen     string            `json:"lastSeen"`
	Chain        string            `json:"chain"`
	Availability float64           `json:"availability"`
	Components   map[string]string `json:"components"`
}

type Alert struct {
	ID     string `json:"id"`
	Level  string `json:"level"`
	Site   string `json:"site"`
	Title  string `json:"title"`
	Detail string `json:"detail"`
	Time   string `json:"time"`
}

type CustomMetric struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Owner     string `json:"owner"`
	Value     string `json:"value"`
	Trend     string `json:"trend"`
	Status    string `json:"status"`
	Type      string `json:"type"`
	Query     string `json:"query"`
	Threshold string `json:"threshold,omitempty"`
}

type TopologyNode struct {
	ID    string  `json:"id"`
	Label string  `json:"label"`
	Group string  `json:"group"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
}

type CreateMetricRequest struct {
	Name      string `json:"name" binding:"required"`
	Query     string `json:"query" binding:"required"`
	Type      string `json:"type" binding:"required"`
	Threshold string `json:"threshold"`
}

type AckAlertsRequest struct {
	AlertIDs []string `json:"alertIds" binding:"required"`
}

type AckAlertsResponse struct {
	Acknowledged   []string `json:"acknowledged"`
	AcknowledgedAt string   `json:"acknowledgedAt"`
}

type HeartbeatRequest struct {
	AgentID    string `json:"agentId" binding:"required"`
	TenantID   string `json:"tenantId" binding:"required"`
	SiteID     string `json:"siteId" binding:"required"`
	Status     string `json:"status" binding:"required"`
	IP         string `json:"ip"`
	Version    string `json:"version"`
	ObservedAt string `json:"observedAt"`
}

type AlertWebhookRequest struct {
	Version           string         `json:"version"`
	GroupKey          string         `json:"groupKey"`
	Status            string         `json:"status"`
	Receiver          string         `json:"receiver"`
	GroupLabels       map[string]any `json:"groupLabels"`
	CommonLabels      map[string]any `json:"commonLabels"`
	CommonAnnotations map[string]any `json:"commonAnnotations"`
	Alerts            []struct {
		Status      string         `json:"status"`
		Labels      map[string]any `json:"labels"`
		Annotations map[string]any `json:"annotations"`
		StartsAt    string         `json:"startsAt"`
		EndsAt      string         `json:"endsAt"`
	} `json:"alerts"`
}

type NotifyChannel struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Type       string `json:"type"`
	Enabled    bool   `json:"enabled"`
	WebhookURL string `json:"webhookUrl,omitempty"`
	ScriptPath string `json:"scriptPath,omitempty"`
	TimeoutSec int    `json:"timeoutSec"`
	CreatedAt  string `json:"createdAt,omitempty"`
}

type NotifyPolicy struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Enabled     bool     `json:"enabled"`
	Severity    []string `json:"severity"`
	Keyword     string   `json:"keyword"`
	ChannelIDs  []string `json:"channelIds"`
	SilenceMins int      `json:"silenceMins"`
	CreatedAt   string   `json:"createdAt,omitempty"`
}

type NotifyDelivery struct {
	ID         string `json:"id"`
	EventTitle string `json:"eventTitle"`
	ChannelID  string `json:"channelId"`
	Channel    string `json:"channel"`
	Status     string `json:"status"`
	ErrorText  string `json:"errorText,omitempty"`
	CreatedAt  string `json:"createdAt"`
}

type NotifyTestRequest struct {
	Title       string   `json:"title" binding:"required"`
	Detail      string   `json:"detail"`
	Severity    string   `json:"severity" binding:"required"`
	ChannelIDs  []string `json:"channelIds"`
	PolicyIDs   []string `json:"policyIds"`
}

type SilenceRequest struct {
	Name       string `json:"name" binding:"required"`
	MatcherKey string `json:"matcherKey" binding:"required"`
	MatcherVal string `json:"matcherVal" binding:"required"`
	StartsAt   string `json:"startsAt" binding:"required"`
	EndsAt     string `json:"endsAt" binding:"required"`
}
