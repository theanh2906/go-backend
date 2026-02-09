package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/theanh2906/go-backend/internal/services"
)

type NotificationsController struct {
	firebase *services.FirebaseService
}

func NewNotificationsController(firebase *services.FirebaseService) *NotificationsController {
	return &NotificationsController{firebase: firebase}
}

func (n *NotificationsController) SaveToken(c *gin.Context) {
	var req struct {
		Token  string `json:"token" binding:"required"`
		UserID string `json:"userId" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Store token in database or memory
	// Placeholder - implement token storage

	c.JSON(http.StatusOK, gin.H{
		"message": "Token saved successfully",
	})
}

func (n *NotificationsController) SendNotification(c *gin.Context) {
	var req struct {
		Token string            `json:"token" binding:"required"`
		Title string            `json:"title" binding:"required"`
		Body  string            `json:"body" binding:"required"`
		Data  map[string]string `json:"data"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := n.firebase.SendNotification(req.Token, req.Title, req.Body, req.Data); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Notification sent successfully",
	})
}
