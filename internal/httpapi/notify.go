package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"monitorhub/backend/internal/model"

	"github.com/gin-gonic/gin"
)

func (s *Server) listNotifyChannels(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	out, err := s.repo.ListNotifyChannels(c.Request.Context(), tenantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, out)
}

func (s *Server) createNotifyChannel(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	var req model.NotifyChannel
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	created, err := s.repo.CreateNotifyChannel(c.Request.Context(), tenantID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, created)
}

func (s *Server) listNotifyPolicies(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	out, err := s.repo.ListNotifyPolicies(c.Request.Context(), tenantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, out)
}

func (s *Server) createNotifyPolicy(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	var req model.NotifyPolicy
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	created, err := s.repo.CreateNotifyPolicy(c.Request.Context(), tenantID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, created)
}

func (s *Server) testNotify(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	var req model.NotifyTestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	channels, err := s.repo.ListNotifyChannels(c.Request.Context(), tenantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	selected := filterChannels(channels, req.ChannelIDs)
	results := make([]model.NotifyDelivery, 0, len(selected))
	for _, ch := range selected {
		d := model.NotifyDelivery{
			EventTitle: req.Title,
			ChannelID:  ch.ID,
			Channel:    ch.Name,
			Status:     "success",
		}
		if err := sendByChannel(ch, req); err != nil {
			d.Status = "failed"
			d.ErrorText = err.Error()
		}
		saved, _ := s.repo.InsertNotifyDelivery(c.Request.Context(), tenantID, d)
		results = append(results, saved)
	}
	c.JSON(http.StatusOK, gin.H{"deliveries": results})
}

func (s *Server) listDeliveries(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	out, err := s.repo.ListNotifyDeliveries(c.Request.Context(), tenantID, 50)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, out)
}

func (s *Server) retryDelivery(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	id := c.Param("id")
	d := model.NotifyDelivery{
		EventTitle: "manual retry: " + id,
		ChannelID:  "manual",
		Channel:    "manual",
		Status:     "success",
	}
	out, err := s.repo.InsertNotifyDelivery(c.Request.Context(), tenantID, d)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, out)
}

func (s *Server) createSilence(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	var req model.SilenceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	id, err := s.repo.CreateSilence(c.Request.Context(), tenantID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": id})
}

func filterChannels(channels []model.NotifyChannel, ids []string) []model.NotifyChannel {
	if len(ids) == 0 {
		out := make([]model.NotifyChannel, 0, len(channels))
		for _, ch := range channels {
			if ch.Enabled {
				out = append(out, ch)
			}
		}
		return out
	}
	set := map[string]bool{}
	for _, id := range ids {
		set[id] = true
	}
	out := make([]model.NotifyChannel, 0, len(ids))
	for _, ch := range channels {
		if ch.Enabled && set[ch.ID] {
			out = append(out, ch)
		}
	}
	return out
}

func sendByChannel(ch model.NotifyChannel, req model.NotifyTestRequest) error {
	switch ch.Type {
	case "dingtalk", "webhook":
		return sendWebhook(ch, req)
	case "script":
		return sendScript(ch, req)
	default:
		return nil
	}
}

func sendWebhook(ch model.NotifyChannel, req model.NotifyTestRequest) error {
	if ch.WebhookURL == "" {
		return nil
	}
	payload := map[string]any{
		"msgtype": "text",
		"text": map[string]string{
			"content": "[" + strings.ToUpper(req.Severity) + "] " + req.Title + "\n" + req.Detail,
		},
	}
	body, _ := json.Marshal(payload)
	client := &http.Client{Timeout: time.Duration(max(ch.TimeoutSec, 2)) * time.Second}
	resp, err := client.Post(ch.WebhookURL, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return &httpError{code: resp.StatusCode}
	}
	return nil
}

func sendScript(ch model.NotifyChannel, req model.NotifyTestRequest) error {
	if ch.ScriptPath == "" {
		return nil
	}
	clean := filepath.Clean(ch.ScriptPath)
	if strings.Contains(clean, "..") {
		return &execError{msg: "script path rejected"}
	}
	timeout := time.Duration(max(ch.TimeoutSec, 2)) * time.Second
	cmd := exec.Command(clean, req.Title, req.Detail, req.Severity)
	timer := time.AfterFunc(timeout, func() { _ = cmd.Process.Kill() })
	defer timer.Stop()
	_, err := cmd.CombinedOutput()
	return err
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

type httpError struct{ code int }

func (e *httpError) Error() string { return "webhook status " + http.StatusText(e.code) }

type execError struct{ msg string }

func (e *execError) Error() string { return e.msg }
