package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/theanh2906/go-backend/internal/services"
)

type SecretsController struct {
	secrets *services.SecretsService
}

func NewSecretsController(secrets *services.SecretsService) *SecretsController {
	return &SecretsController{secrets: secrets}
}

func (s *SecretsController) GetSecret(c *gin.Context) {
	name := c.Param("name")

	secret, err := s.secrets.GetSecret(name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Secret not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"name":  name,
		"value": secret,
	})
}
