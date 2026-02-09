package controllers

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/theanh2906/go-backend/internal/services"
)

type MessagesController struct {
	kafka *services.KafkaService
}

func NewMessagesController(kafka *services.KafkaService) *MessagesController {
	return &MessagesController{kafka: kafka}
}

func (m *MessagesController) PublishMessage(c *gin.Context) {
	var req struct {
		Topic   string                 `json:"topic" binding:"required"`
		Key     string                 `json:"key"`
		Message map[string]interface{} `json:"message" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Marshal message to JSON
	valueBytes, err := json.Marshal(req.Message)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	partition, offset, err := m.kafka.PublishMessage(
		req.Topic,
		[]byte(req.Key),
		valueBytes,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":   "Message published successfully",
		"topic":     req.Topic,
		"partition": partition,
		"offset":    offset,
	})
}
