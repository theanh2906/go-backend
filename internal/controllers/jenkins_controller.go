package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/theanh2906/go-backend/internal/services"
)

type JenkinsController struct {
	jenkins *services.JenkinsService
}

func NewJenkinsController(jenkins *services.JenkinsService) *JenkinsController {
	return &JenkinsController{jenkins: jenkins}
}

func (j *JenkinsController) ListJobs(c *gin.Context) {
	jobs, err := j.jenkins.ListJobs()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"jobs": jobs})
}

func (j *JenkinsController) GetJobDetails(c *gin.Context) {
	jobName := c.Param("jobName")

	details, err := j.jenkins.GetJobDetails(jobName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, details)
}

func (j *JenkinsController) GetBuildHistory(c *gin.Context) {
	jobName := c.Param("jobName")

	builds, err := j.jenkins.GetBuildHistory(jobName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"builds": builds})
}

func (j *JenkinsController) TriggerBuild(c *gin.Context) {
	jobName := c.Param("jobName")

	if err := j.jenkins.TriggerBuild(jobName, nil); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Build triggered successfully"})
}

func (j *JenkinsController) TriggerBuildWithParams(c *gin.Context) {
	jobName := c.Param("jobName")

	var params map[string]string
	if err := c.ShouldBindJSON(&params); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := j.jenkins.TriggerBuild(jobName, params); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Build triggered successfully"})
}

func (j *JenkinsController) GetSystemInfo(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{
		"message": "Jenkins system info - to be implemented",
	})
}

func (j *JenkinsController) GetQueue(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{
		"message": "Jenkins queue - to be implemented",
	})
}

func (j *JenkinsController) GetConsoleOutput(c *gin.Context) {
	jobName := c.Param("jobName")
	buildNumber, err := strconv.Atoi(c.Param("buildNumber"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid build number"})
		return
	}

	output, err := j.jenkins.GetConsoleOutput(jobName, buildNumber)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"console": output})
}

func (j *JenkinsController) StreamConsoleOutput(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{
		"message": "Console output streaming - to be implemented with SSE",
	})
}

func (j *JenkinsController) CancelBuild(c *gin.Context) {
	jobName := c.Param("jobName")
	buildNumber, err := strconv.Atoi(c.Param("buildNumber"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid build number"})
		return
	}

	if err := j.jenkins.StopBuild(jobName, buildNumber); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Build cancelled successfully"})
}

func (j *JenkinsController) HealthCheck(c *gin.Context) {
	health, err := j.jenkins.GetHealthCheck()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, health)
}
