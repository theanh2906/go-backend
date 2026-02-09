package controllers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/theanh2906/go-backend/internal/services"
)

type KafkaMonitorController struct {
	monitor *services.KafkaMonitorService
}

func NewKafkaMonitorController(monitor *services.KafkaMonitorService) *KafkaMonitorController {
	return &KafkaMonitorController{monitor: monitor}
}

func (k *KafkaMonitorController) GetStatus(c *gin.Context) {
	metrics := k.monitor.GetMetrics()
	c.JSON(http.StatusOK, metrics)
}

func (k *KafkaMonitorController) HealthCheck(c *gin.Context) {
	metrics := k.monitor.GetMetrics()
	c.JSON(http.StatusOK, gin.H{
		"status":  metrics.ClusterHealth,
		"brokers": metrics.BrokerCount,
		"topics":  metrics.TopicCount,
	})
}

func (k *KafkaMonitorController) GenerateReport(c *gin.Context) {
	metrics := k.monitor.GetMetrics()
	alerts := k.monitor.GetAlerts()

	c.JSON(http.StatusOK, gin.H{
		"metrics": metrics,
		"alerts":  alerts,
	})
}

func (k *KafkaMonitorController) StreamEvents(c *gin.Context) {
	// Setup SSE headers
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")

	// Subscribe to events
	eventChan := k.monitor.Subscribe()
	defer k.monitor.Unsubscribe(eventChan)

	// Stream events
	c.Stream(func(w io.Writer) bool {
		select {
		case event, ok := <-eventChan:
			if !ok {
				return false
			}

			data, err := json.Marshal(event)
			if err != nil {
				return true
			}

			fmt.Fprintf(w, "data: %s\n\n", data)
			c.Writer.Flush()
			return true
		case <-c.Request.Context().Done():
			return false
		}
	})
}
