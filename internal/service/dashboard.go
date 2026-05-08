package service

import (
	"context"
	"time"

	"monitorhub/backend/internal/model"
	"monitorhub/backend/internal/promclient"
	"monitorhub/backend/internal/store"
)

type DashboardService struct {
	repo *store.Repository
	prom *promclient.Client
}

func NewDashboardService(repo *store.Repository, prom *promclient.Client) *DashboardService {
	return &DashboardService{repo: repo, prom: prom}
}

func (s *DashboardService) BuildDashboard(ctx context.Context, tenantID string) (model.DashboardResponse, error) {
	resp := fallbackDashboard()
	resp.ServerTime = time.Now().UTC().Format(time.RFC3339)

	sites, err := s.repo.ListSites(ctx, tenantID)
	if err != nil {
		return resp, err
	}
	alerts, err := s.repo.ListAlerts(ctx, tenantID)
	if err != nil {
		return resp, err
	}
	metrics, err := s.repo.ListCustomMetrics(ctx, tenantID)
	if err != nil {
		return resp, err
	}

	if len(sites) > 0 {
		resp.Sites = sites
	}
	if len(alerts) > 0 {
		resp.Alerts = alerts
	}
	if len(metrics) > 0 {
		resp.CustomMetrics = metrics
	}

	availability, err := s.prom.QueryInstant(ctx, `avg(up) * 100`)
	if err == nil && availability > 0 {
		resp.TimeSeries.Availability = append(resp.TimeSeries.Availability, [2]interface{}{"now", availability})
	}

	return resp, nil
}

func fallbackDashboard() model.DashboardResponse {
	return model.DashboardResponse{
		Sites: []model.Site{
			{
				ID:           "seed-east",
				Name:         "Seed Tenant Site",
				Region:       "hz",
				Network:      "online",
				Health:       98,
				Status:       "healthy",
				LastSeen:     "10s ago",
				Chain:        "login/course/quiz ok",
				Availability: 99.9,
				Components: map[string]string{
					"nginx":        "healthy",
					"tomcat":       "healthy",
					"spring":       "healthy",
					"redis":        "healthy",
					"rocketmq":     "healthy",
					"nacos":        "healthy",
					"zookeeper":    "healthy",
					"xxl-job":      "healthy",
					"elasticsearch": "healthy",
					"prometheus":   "healthy",
					"alertmanager": "healthy",
					"loki":         "healthy",
					"postgres":     "healthy",
				},
			},
		},
		Alerts: []model.Alert{
			{
				ID:     "AL-seed-1",
				Level:  "warning",
				Site:   "Seed Tenant Site",
				Title:  "queue lag high",
				Detail: "rocketmq lag > threshold",
				Time:   "09:30",
			},
		},
		CustomMetrics: []model.CustomMetric{
			{
				ID:     "CM-seed-1",
				Name:   "course_play_success_rate",
				Owner:  "business",
				Value:  "99.7%",
				Trend:  "+0.1%",
				Status: "healthy",
				Type:   "promql",
				Query:  "sum(rate(course_play_success_total[5m])) / sum(rate(course_play_total[5m]))",
			},
		},
		Topology: []model.TopologyNode{
			{ID: "nginx", Label: "Nginx", Group: "edge", X: 8, Y: 40},
			{ID: "app", Label: "Tomcat/Spring", Group: "app", X: 28, Y: 40},
			{ID: "mq", Label: "MQ", Group: "message", X: 50, Y: 28},
			{ID: "job", Label: "XXL-JOB", Group: "job", X: 66, Y: 44},
			{ID: "observe", Label: "Prom/Loki", Group: "observe", X: 66, Y: 68},
			{ID: "db", Label: "PostgreSQL", Group: "db", X: 88, Y: 48},
		},
		TopologyLinks: [][2]string{
			{"nginx", "app"},
			{"app", "mq"},
			{"app", "job"},
			{"app", "observe"},
			{"job", "db"},
			{"observe", "db"},
		},
		TimeSeries: model.DashboardMetrics{
			Availability: [][2]interface{}{
				{"00:00", 99.91},
				{"04:00", 99.93},
				{"08:00", 99.89},
				{"12:00", 99.82},
				{"16:00", 99.88},
				{"20:00", 99.9},
			},
			LatencyP95: [][2]interface{}{
				{"00:00", 420},
				{"04:00", 460},
				{"08:00", 530},
				{"12:00", 760},
				{"16:00", 610},
				{"20:00", 500},
			},
		},
	}
}
