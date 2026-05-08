package store

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

func runMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	sql := `
create table if not exists tenants (
  id text primary key,
  name text not null,
  created_at timestamptz not null default now()
);

create table if not exists sites (
  id text primary key,
  tenant_id text not null references tenants(id),
  name text not null,
  region text not null default '',
  network text not null default 'online',
  health int not null default 100,
  status text not null default 'healthy',
  last_seen text not null default '',
  chain_status text not null default '',
  availability double precision not null default 100,
  components jsonb not null default '{}'::jsonb,
  updated_at timestamptz not null default now()
);

create table if not exists custom_metrics (
  id text primary key,
  tenant_id text not null references tenants(id),
  name text not null,
  owner_name text not null default 'custom',
  value_text text not null default 'pending',
  trend text not null default 'new',
  status text not null default 'healthy',
  metric_type text not null default 'promql',
  query text not null,
  threshold text not null default '',
  created_at timestamptz not null default now()
);

create table if not exists alert_events (
  id text primary key,
  tenant_id text not null references tenants(id),
  site_name text not null,
  level text not null,
  title text not null,
  detail text not null,
  event_time text not null,
  acknowledged bool not null default false,
  created_at timestamptz not null default now()
);

create table if not exists heartbeats (
  id bigserial primary key,
  tenant_id text not null references tenants(id),
  site_id text not null,
  agent_id text not null,
  status text not null,
  ip text not null default '',
  version text not null default '',
  observed_at timestamptz not null default now()
);

create table if not exists notify_channels (
  id text primary key,
  tenant_id text not null references tenants(id),
  name text not null,
  type text not null,
  enabled bool not null default true,
  webhook_url text not null default '',
  script_path text not null default '',
  timeout_sec int not null default 8,
  created_at timestamptz not null default now()
);

create table if not exists notify_policies (
  id text primary key,
  tenant_id text not null references tenants(id),
  name text not null,
  enabled bool not null default true,
  severity jsonb not null default '[]'::jsonb,
  keyword text not null default '',
  channel_ids jsonb not null default '[]'::jsonb,
  silence_mins int not null default 0,
  created_at timestamptz not null default now()
);

create table if not exists notify_deliveries (
  id text primary key,
  tenant_id text not null references tenants(id),
  event_title text not null,
  channel_id text not null,
  channel_name text not null,
  status text not null,
  error_text text not null default '',
  created_at timestamptz not null default now()
);

create table if not exists alert_silences (
  id text primary key,
  tenant_id text not null references tenants(id),
  name text not null,
  matcher_key text not null,
  matcher_val text not null,
  starts_at timestamptz not null,
  ends_at timestamptz not null,
  created_at timestamptz not null default now()
);

create index if not exists idx_sites_tenant on sites(tenant_id);
create index if not exists idx_alerts_tenant on alert_events(tenant_id, acknowledged);
create index if not exists idx_custom_metrics_tenant on custom_metrics(tenant_id);
create index if not exists idx_heartbeats_tenant_site on heartbeats(tenant_id, site_id, observed_at desc);
create index if not exists idx_notify_channels_tenant on notify_channels(tenant_id);
create index if not exists idx_notify_policies_tenant on notify_policies(tenant_id);
create index if not exists idx_notify_deliveries_tenant on notify_deliveries(tenant_id, created_at desc);

insert into tenants(id, name) values ('default', 'Default Tenant') on conflict do nothing;
`
	_, err := pool.Exec(ctx, sql)
	return err
}
