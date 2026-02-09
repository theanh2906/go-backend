package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/theanh2906/go-backend/internal/services"
)

type AzureController struct {
	azure *services.AzureService
}

func NewAzureController(azure *services.AzureService) *AzureController {
	return &AzureController{azure: azure}
}

func (a *AzureController) Login(c *gin.Context) {
	state := uuid.New().String()

	// Store state in session/cookie for verification in callback
	c.SetCookie("oauth_state", state, 3600, "/", "", false, true)

	authURL := a.azure.GetAuthURL(state)

	c.JSON(http.StatusOK, gin.H{
		"authUrl": authURL,
		"state":   state,
	})
}

func (a *AzureController) Callback(c *gin.Context) {
	code := c.Query("code")
	state := c.Query("state")

	// Verify state
	savedState, err := c.Cookie("oauth_state")
	if err != nil || savedState != state {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid state parameter"})
		return
	}

	token, err := a.azure.ExchangeCode(c.Request.Context(), code)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"accessToken":  token.AccessToken,
		"refreshToken": token.RefreshToken,
		"expiresAt":    token.Expiry,
	})
}

func (a *AzureController) SilentLogin(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refreshToken" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, err := a.azure.RefreshToken(c.Request.Context(), req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"accessToken":  token.AccessToken,
		"refreshToken": token.RefreshToken,
		"expiresAt":    token.Expiry,
	})
}
