package store

import (
	"context"
	"encoding/json"
	"time"

	"monitorhub/backend/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func (r *Repository) ListNotifyChannels(ctx context.Context, tenantID string) ([]model.NotifyChannel, error) {
	if !r.HasDB() {
		return []model.NotifyChannel{}, nil
	}
	rows, err := r.pool.Query(ctx, `
select id, name, type, enabled, webhook_url, script_path, timeout_sec, created_at
from notify_channels
where tenant_id = $1
order by created_at desc`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.NotifyChannel, 0)
	for rows.Next() {
		var x model.NotifyChannel
		var createdAt time.Time
		if err := rows.Scan(&x.ID, &x.Name, &x.Type, &x.Enabled, &x.WebhookURL, &x.ScriptPath, &x.TimeoutSec, &createdAt); err != nil {
			return nil, err
		}
		x.CreatedAt = createdAt.UTC().Format(time.RFC3339)
		out = append(out, x)
	}
	return out, rows.Err()
}

func (r *Repository) CreateNotifyChannel(ctx context.Context, tenantID string, in model.NotifyChannel) (model.NotifyChannel, error) {
	out := in
	out.ID = "CH-" + uuid.NewString()[:8]
	out.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	if out.TimeoutSec <= 0 {
		out.TimeoutSec = 8
	}
	if !r.HasDB() {
		return out, nil
	}
	_, err := r.pool.Exec(ctx, `
insert into notify_channels(id, tenant_id, name, type, enabled, webhook_url, script_path, timeout_sec)
values ($1,$2,$3,$4,$5,$6,$7,$8)
`, out.ID, tenantID, out.Name, out.Type, out.Enabled, out.WebhookURL, out.ScriptPath, out.TimeoutSec)
	return out, err
}

func (r *Repository) ListNotifyPolicies(ctx context.Context, tenantID string) ([]model.NotifyPolicy, error) {
	if !r.HasDB() {
		return []model.NotifyPolicy{}, nil
	}
	rows, err := r.pool.Query(ctx, `
select id, name, enabled, severity, keyword, channel_ids, silence_mins, created_at
from notify_policies
where tenant_id = $1
order by created_at desc`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.NotifyPolicy, 0)
	for rows.Next() {
		var x model.NotifyPolicy
		var severityJSON []byte
		var channelJSON []byte
		var createdAt time.Time
		if err := rows.Scan(&x.ID, &x.Name, &x.Enabled, &severityJSON, &x.Keyword, &channelJSON, &x.SilenceMins, &createdAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(severityJSON, &x.Severity)
		_ = json.Unmarshal(channelJSON, &x.ChannelIDs)
		x.CreatedAt = createdAt.UTC().Format(time.RFC3339)
		out = append(out, x)
	}
	return out, rows.Err()
}

func (r *Repository) CreateNotifyPolicy(ctx context.Context, tenantID string, in model.NotifyPolicy) (model.NotifyPolicy, error) {
	out := in
	out.ID = "PL-" + uuid.NewString()[:8]
	out.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	if !r.HasDB() {
		return out, nil
	}
	sev, _ := json.Marshal(out.Severity)
	chs, _ := json.Marshal(out.ChannelIDs)
	_, err := r.pool.Exec(ctx, `
insert into notify_policies(id, tenant_id, name, enabled, severity, keyword, channel_ids, silence_mins)
values ($1,$2,$3,$4,$5,$6,$7,$8)
`, out.ID, tenantID, out.Name, out.Enabled, sev, out.Keyword, chs, out.SilenceMins)
	return out, err
}

func (r *Repository) InsertNotifyDelivery(ctx context.Context, tenantID string, d model.NotifyDelivery) (model.NotifyDelivery, error) {
	out := d
	out.ID = "DL-" + uuid.NewString()[:8]
	out.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	if !r.HasDB() {
		return out, nil
	}
	_, err := r.pool.Exec(ctx, `
insert into notify_deliveries(id, tenant_id, event_title, channel_id, channel_name, status, error_text)
values ($1,$2,$3,$4,$5,$6,$7)
`, out.ID, tenantID, out.EventTitle, out.ChannelID, out.Channel, out.Status, out.ErrorText)
	return out, err
}

func (r *Repository) ListNotifyDeliveries(ctx context.Context, tenantID string, limit int) ([]model.NotifyDelivery, error) {
	if !r.HasDB() {
		return []model.NotifyDelivery{}, nil
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := r.pool.Query(ctx, `
select id, event_title, channel_id, channel_name, status, error_text, created_at
from notify_deliveries
where tenant_id = $1
order by created_at desc
limit $2`, tenantID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.NotifyDelivery, 0)
	for rows.Next() {
		var x model.NotifyDelivery
		var createdAt time.Time
		if err := rows.Scan(&x.ID, &x.EventTitle, &x.ChannelID, &x.Channel, &x.Status, &x.ErrorText, &createdAt); err != nil {
			return nil, err
		}
		x.CreatedAt = createdAt.UTC().Format(time.RFC3339)
		out = append(out, x)
	}
	return out, rows.Err()
}

func (r *Repository) CreateSilence(ctx context.Context, tenantID string, in model.SilenceRequest) (string, error) {
	id := "SL-" + uuid.NewString()[:8]
	if !r.HasDB() {
		return id, nil
	}
	_, err := r.pool.Exec(ctx, `
insert into alert_silences(id, tenant_id, name, matcher_key, matcher_val, starts_at, ends_at)
values ($1,$2,$3,$4,$5,$6,$7)
`, id, tenantID, in.Name, in.MatcherKey, in.MatcherVal, in.StartsAt, in.EndsAt)
	return id, err
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) HasDB() bool {
	return r.pool != nil
}

func (r *Repository) ListSites(ctx context.Context, tenantID string) ([]model.Site, error) {
	if !r.HasDB() {
		return nil, nil
	}

	rows, err := r.pool.Query(ctx, `
select id, name, region, network, health, status, last_seen, chain_status, availability, components
from sites
where tenant_id = $1
order by name`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.Site
	for rows.Next() {
		var s model.Site
		var components []byte
		if err := rows.Scan(
			&s.ID,
			&s.Name,
			&s.Region,
			&s.Network,
			&s.Health,
			&s.Status,
			&s.LastSeen,
			&s.Chain,
			&s.Availability,
			&components,
		); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(components, &s.Components)
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *Repository) ListAlerts(ctx context.Context, tenantID string) ([]model.Alert, error) {
	if !r.HasDB() {
		return nil, nil
	}

	rows, err := r.pool.Query(ctx, `
select id, level, site_name, title, detail, event_time
from alert_events
where tenant_id = $1 and acknowledged = false
order by created_at desc
limit 200`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.Alert
	for rows.Next() {
		var a model.Alert
		if err := rows.Scan(&a.ID, &a.Level, &a.Site, &a.Title, &a.Detail, &a.Time); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *Repository) ListCustomMetrics(ctx context.Context, tenantID string) ([]model.CustomMetric, error) {
	if !r.HasDB() {
		return nil, nil
	}

	rows, err := r.pool.Query(ctx, `
select id, name, owner_name, value_text, trend, status, metric_type, query, threshold
from custom_metrics
where tenant_id = $1
order by created_at desc
limit 200`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.CustomMetric
	for rows.Next() {
		var m model.CustomMetric
		if err := rows.Scan(
			&m.ID,
			&m.Name,
			&m.Owner,
			&m.Value,
			&m.Trend,
			&m.Status,
			&m.Type,
			&m.Query,
			&m.Threshold,
		); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *Repository) CreateMetric(ctx context.Context, tenantID string, req model.CreateMetricRequest) (model.CustomMetric, error) {
	id := "CM-" + uuid.NewString()[:8]
	out := model.CustomMetric{
		ID:        id,
		Name:      req.Name,
		Owner:     "custom",
		Value:     "pending",
		Trend:     "new",
		Status:    "healthy",
		Type:      req.Type,
		Query:     req.Query,
		Threshold: req.Threshold,
	}

	if !r.HasDB() {
		return out, nil
	}

	_, err := r.pool.Exec(ctx, `
insert into custom_metrics(id, tenant_id, name, owner_name, value_text, trend, status, metric_type, query, threshold)
values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
`, out.ID, tenantID, out.Name, out.Owner, out.Value, out.Trend, out.Status, out.Type, out.Query, out.Threshold)
	return out, err
}

func (r *Repository) AckAlerts(ctx context.Context, tenantID string, alertIDs []string) error {
	if !r.HasDB() || len(alertIDs) == 0 {
		return nil
	}
	_, err := r.pool.Exec(ctx, `
update alert_events
set acknowledged = true
where tenant_id = $1 and id = any($2)
`, tenantID, alertIDs)
	return err
}

func (r *Repository) UpsertHeartbeat(ctx context.Context, hb model.HeartbeatRequest) error {
	if !r.HasDB() {
		return nil
	}
	observedAt := time.Now().UTC()
	if hb.ObservedAt != "" {
		if ts, err := time.Parse(time.RFC3339, hb.ObservedAt); err == nil {
			observedAt = ts.UTC()
		}
	}

	_, err := r.pool.Exec(ctx, `
insert into heartbeats(tenant_id, site_id, agent_id, status, ip, version, observed_at)
values ($1,$2,$3,$4,$5,$6,$7)
`, hb.TenantID, hb.SiteID, hb.AgentID, hb.Status, hb.IP, hb.Version, observedAt)
	return err
}

func (r *Repository) SaveAlertWebhook(ctx context.Context, tenantID string, alert model.Alert) error {
	if !r.HasDB() {
		return nil
	}
	if alert.ID == "" {
		alert.ID = "AL-" + uuid.NewString()[:8]
	}
	_, err := r.pool.Exec(ctx, `
insert into alert_events(id, tenant_id, site_name, level, title, detail, event_time, acknowledged)
values($1,$2,$3,$4,$5,$6,$7,false)
on conflict (id) do update set
  level = excluded.level,
  title = excluded.title,
  detail = excluded.detail,
  event_time = excluded.event_time
`, alert.ID, tenantID, alert.Site, alert.Level, alert.Title, alert.Detail, alert.Time)
	return err
}
