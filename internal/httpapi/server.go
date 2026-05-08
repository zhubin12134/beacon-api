package httpapi

import (
	"net/http"
	"time"

	"monitorhub/backend/internal/auth"
	"monitorhub/backend/internal/config"
	"monitorhub/backend/internal/model"
	"monitorhub/backend/internal/promclient"
	"monitorhub/backend/internal/service"
	"monitorhub/backend/internal/store"

	"github.com/gin-gonic/gin"
)

type Server struct {
	cfg       config.Config
	repo      *store.Repository
	dashboard *service.DashboardService
	router    *gin.Engine
}

func NewServer(cfg config.Config, repo *store.Repository, prom *promclient.Client) *Server {
	if cfg.AppEnv == "prod" {
		gin.SetMode(gin.ReleaseMode)
	}

	s := &Server{
		cfg:       cfg,
		repo:      repo,
		dashboard: service.NewDashboardService(repo, prom),
		router:    gin.New(),
	}

	s.router.Use(gin.Logger(), gin.Recovery(), cors())
	s.registerRoutes()
	return s
}

func (s *Server) Engine() *gin.Engine {
	return s.router
}

func (s *Server) registerRoutes() {
	s.router.GET("/healthz", s.healthz)
	s.router.GET("/readyz", s.readyz)
	s.router.GET("/api/dev-token", s.devToken)

	api := s.router.Group("/api")
	if s.cfg.EnableAuth {
		api.Use(s.jwtRequired())
	} else {
		api.Use(devTenant())
	}

	api.GET("/dashboard", s.getDashboard)
	api.POST("/custom-metrics", s.createCustomMetric)
	api.POST("/alerts/ack", s.ackAlerts)
	api.POST("/heartbeat", s.heartbeat)
	api.POST("/alerts/webhook", s.alertWebhook)
	api.GET("/notify/channels", s.listNotifyChannels)
	api.POST("/notify/channels", s.createNotifyChannel)
	api.GET("/notify/policies", s.listNotifyPolicies)
	api.POST("/notify/policies", s.createNotifyPolicy)
	api.POST("/notify/test", s.testNotify)
	api.GET("/notify/deliveries", s.listDeliveries)
	api.POST("/notify/deliveries/:id/retry", s.retryDelivery)
	api.POST("/alerts/silences", s.createSilence)
}

func (s *Server) healthz(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok", "time": time.Now().UTC().Format(time.RFC3339)})
}

func (s *Server) readyz(c *gin.Context) {
	dbState := "disabled"
	if s.repo.HasDB() {
		dbState = "up"
	}
	c.JSON(http.StatusOK, gin.H{
		"status":     "ready",
		"db":         dbState,
		"prometheus": s.cfg.EnableProm,
	})
}

func (s *Server) devToken(c *gin.Context) {
	token, err := auth.CreateDevToken(s.cfg.JWTSecret, s.cfg.JWTIssuer, "default", "admin")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token})
}

func (s *Server) getDashboard(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	payload, err := s.dashboard.BuildDashboard(c.Request.Context(), tenantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, payload)
}

func (s *Server) createCustomMetric(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	var req model.CreateMetricRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	created, err := s.repo.CreateMetric(c.Request.Context(), tenantID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, created)
}

func (s *Server) ackAlerts(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	var req model.AckAlertsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := s.repo.AckAlerts(c.Request.Context(), tenantID, req.AlertIDs); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.AckAlertsResponse{
		Acknowledged:   req.AlertIDs,
		AcknowledgedAt: time.Now().UTC().Format(time.RFC3339),
	})
}

func (s *Server) heartbeat(c *gin.Context) {
	var req model.HeartbeatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := s.repo.UpsertHeartbeat(c.Request.Context(), req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "accepted"})
}

func (s *Server) alertWebhook(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	var req model.AlertWebhookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	for _, item := range req.Alerts {
		alert := model.Alert{
			ID:     str(item.Labels["alert_id"]),
			Level:  str(item.Labels["severity"]),
			Site:   str(item.Labels["site"]),
			Title:  str(item.Annotations["summary"]),
			Detail: str(item.Annotations["description"]),
			Time:   item.StartsAt,
		}
		if alert.Level == "" {
			alert.Level = "warning"
		}
		if alert.Site == "" {
			alert.Site = "unknown"
		}
		if alert.Title == "" {
			alert.Title = "alert"
		}
		if alert.Detail == "" {
			alert.Detail = "alert received from Alertmanager"
		}
		if err := s.repo.SaveAlertWebhook(c.Request.Context(), tenantID, alert); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func str(v any) string {
	if x, ok := v.(string); ok {
		return x
	}
	return ""
}
