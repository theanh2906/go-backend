package controllers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/theanh2906/go-backend/internal/services"
)

type SSEController struct {
	kafkaMonitor *services.KafkaMonitorService
	jenkins      *services.JenkinsService
}

const (
	sseEventMonitorReport     = "monitor-report"
	sseEventBuildLog          = "build-log"
	sseEventJenkinsMonitoring = "jenkins-monitoring"
	sseEventError             = "error"
)

func NewSSEController(kafkaMonitor *services.KafkaMonitorService, jenkins *services.JenkinsService) *SSEController {
	return &SSEController{
		kafkaMonitor: kafkaMonitor,
		jenkins:      jenkins,
	}
}

func (s *SSEController) MonitorReport(c *gin.Context) {
	// Setup SSE headers
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")

	if s.kafkaMonitor == nil {
		c.String(http.StatusServiceUnavailable, "event: %s\ndata: Kafka monitor not available\n\n", sseEventError)
		return
	}

	// Subscribe to monitor events
	eventChan := s.kafkaMonitor.Subscribe()
	defer s.kafkaMonitor.Unsubscribe(eventChan)

	// Stream events
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	c.Stream(func(w io.Writer) bool {
		select {
		case event, ok := <-eventChan:
			if !ok {
				return false
			}

			data, _ := json.Marshal(event)
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", sseEventMonitorReport, data)
			c.Writer.Flush()
			return true

		case <-ticker.C:
			// Keep-alive
			fmt.Fprintf(w, ": keep-alive\n\n")
			c.Writer.Flush()
			return true

		case <-c.Request.Context().Done():
			return false
		}
	})
}

func (s *SSEController) BuildLog(c *gin.Context) {
	// Setup SSE headers
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")

	jobName := c.Query("jobName")
	buildNumber := c.Query("buildNumber")

	// Placeholder - stream Jenkins build logs
	c.Stream(func(w io.Writer) bool {
		data := gin.H{
			"jobName":     jobName,
			"buildNumber": buildNumber,
			"log":         "Build log streaming...",
		}

		jsonData, _ := json.Marshal(data)
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", sseEventBuildLog, jsonData)
		c.Writer.Flush()

		time.Sleep(2 * time.Second)
		return false
	})
}

func (s *SSEController) JenkinsMonitoring(c *gin.Context) {
	// Setup SSE headers
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")

	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	c.Stream(func(w io.Writer) bool {
		select {
		case <-ticker.C:
			if s.jenkins != nil {
				jobs, err := s.jenkins.ListJobs()
				if err == nil {
					data, _ := json.Marshal(gin.H{
						"timestamp": time.Now(),
						"jobs":      jobs,
					})
					fmt.Fprintf(w, "event: %s\ndata: %s\n\n", sseEventJenkinsMonitoring, data)
					c.Writer.Flush()
				}
			}
			return true

		case <-c.Request.Context().Done():
			return false
		}
	})
}
