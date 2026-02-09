package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/theanh2906/go-backend/internal/services"
)

type HealthController struct {
	services *services.ServiceContainer
}

func NewHealthController(services *services.ServiceContainer) *HealthController {
	return &HealthController{services: services}
}

func (h *HealthController) Check(c *gin.Context) {
	health := gin.H{
		"status": "healthy",
		"services": gin.H{
			"mongodb":  h.services.MongoDB != nil,
			"firebase": h.services.Firebase != nil,
			"kafka":    h.services.Kafka != nil,
			"rabbitmq": h.services.RabbitMQ != nil,
			"azure":    h.services.Azure != nil,
			"jenkins":  h.services.Jenkins != nil,
		},
	}

	// Get system info
	if h.services.System != nil {
		sysInfo, err := h.services.System.GetSystemInfo()
		if err == nil {
			health["system"] = sysInfo
		}
	}

	c.JSON(http.StatusOK, health)
}
