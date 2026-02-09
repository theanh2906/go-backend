package controllers

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/theanh2906/go-backend/internal/config"
	"github.com/theanh2906/go-backend/pkg/logger"
)

type WebhookController struct {
	config *config.Config
}

func NewWebhookController(cfg *config.Config) *WebhookController {
	return &WebhookController{config: cfg}
}

func (w *WebhookController) HandleGitHub(c *gin.Context) {
	signature := c.GetHeader("X-Hub-Signature-256")
	if signature == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Missing signature"})
		return
	}

	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Verify signature
	if !w.verifyGitHubSignature(signature, body, w.config.GitHubWebhookSecret) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid signature"})
		return
	}

	event := c.GetHeader("X-GitHub-Event")
	logger.Info().
		Str("event", event).
		Msg("Received GitHub webhook")

	// Process webhook payload
	// Implement webhook handling logic here

	c.JSON(http.StatusOK, gin.H{
		"message": "Webhook processed successfully",
		"event":   event,
	})
}

func (w *WebhookController) HandleGitLab(c *gin.Context) {
	token := c.GetHeader("X-Gitlab-Token")
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Missing token"})
		return
	}

	// Verify token
	if token != w.config.GitLabWebhookToken {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
		return
	}

	event := c.GetHeader("X-Gitlab-Event")
	logger.Info().
		Str("event", event).
		Msg("Received GitLab webhook")

	// Process webhook payload
	// Implement webhook handling logic here

	c.JSON(http.StatusOK, gin.H{
		"message": "Webhook processed successfully",
		"event":   event,
	})
}

func (w *WebhookController) HandleBitbucket(c *gin.Context) {
	signature := c.GetHeader("X-Hub-Signature")
	if signature == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Missing signature"})
		return
	}

	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Verify signature
	if !w.verifyBitbucketSignature(signature, body, w.config.BitbucketWebhookSecret) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid signature"})
		return
	}

	event := c.GetHeader("X-Event-Key")
	logger.Info().
		Str("event", event).
		Msg("Received Bitbucket webhook")

	// Process webhook payload
	// Implement webhook handling logic here

	c.JSON(http.StatusOK, gin.H{
		"message": "Webhook processed successfully",
		"event":   event,
	})
}

// verifyGitHubSignature verifies GitHub webhook signature
func (w *WebhookController) verifyGitHubSignature(signature string, body []byte, secret string) bool {
	if secret == "" {
		return true // Skip verification if secret not configured
	}

	// GitHub signature format: sha256=<hash>
	if len(signature) < 7 || signature[:7] != "sha256=" {
		return false
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	expectedMAC := hex.EncodeToString(mac.Sum(nil))

	// Constant time comparison
	return subtle.ConstantTimeCompare([]byte(signature[7:]), []byte(expectedMAC)) == 1
}

// verifyBitbucketSignature verifies Bitbucket webhook signature
func (w *WebhookController) verifyBitbucketSignature(signature string, body []byte, secret string) bool {
	if secret == "" {
		return true // Skip verification if secret not configured
	}

	// Bitbucket signature format: sha256=<hash>
	if len(signature) < 7 || signature[:7] != "sha256=" {
		return false
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	expectedMAC := hex.EncodeToString(mac.Sum(nil))

	// Constant time comparison
	return subtle.ConstantTimeCompare([]byte(signature[7:]), []byte(expectedMAC)) == 1
}
