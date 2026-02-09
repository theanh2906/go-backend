package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/theanh2906/go-backend/internal/models"

	"github.com/theanh2906/go-backend/internal/config"
)

type JenkinsService struct {
	BaseURL  string
	Username string
	Token    string
	Client   *http.Client
}

func NewJenkinsService(cfg *config.Config) (*JenkinsService, error) {
	return &JenkinsService{
		BaseURL:  strings.TrimSuffix(cfg.JenkinsURL, "/"),
		Username: cfg.JenkinsUsername,
		Token:    cfg.JenkinsToken,
		Client:   &http.Client{},
	}, nil
}

// MakeRequest creates and executes an HTTP request with Jenkins auth
func (s *JenkinsService) MakeRequest(method, path string, body io.Reader) (*http.Response, error) {
	url := fmt.Sprintf("%s%s", s.BaseURL, path)
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, err
	}

	req.SetBasicAuth(s.Username, s.Token)
	req.Header.Set("Content-Type", "application/json")

	return s.Client.Do(req)
}

// GetCrumb gets Jenkins CSRF crumb
func (s *JenkinsService) GetCrumb() (string, error) {
	resp, err := s.MakeRequest("GET", "/crumbIssuer/api/json", nil)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result struct {
		Crumb string `json:"crumb"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	return result.Crumb, nil
}

// ListJobs lists all Jenkins jobs
func (s *JenkinsService) ListJobs() ([]*models.JenkinsJob, error) {
	resp, err := s.MakeRequest("GET", "/api/json?tree=jobs[name,url,color,buildable,inQueue,description,lastBuild[number,url,timestamp,result,duration,displayName],healthReport[description,iconUrl,score]]", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		Jobs []*models.JenkinsJob `json:"jobs"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result.Jobs, nil
}

// GetJobDetails gets details of a specific job
func (s *JenkinsService) GetJobDetails(jobName string) (map[string]interface{}, error) {
	path := fmt.Sprintf("/job/%s/api/json", jobName)
	resp, err := s.MakeRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result, nil
}

func (s *JenkinsService) GetHealthCheck() (map[string]string, error) {
	resp, err := s.MakeRequest("GET", "/health", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var health map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&health); err != nil {
		return nil, err
	}

	return health, nil
}

// TriggerBuild triggers a build for a job
func (s *JenkinsService) TriggerBuild(jobName string, params map[string]string) error {
	var path string
	if len(params) > 0 {
		path = fmt.Sprintf("/job/%s/buildWithParameters", jobName)
		// Add parameters to request
	} else {
		path = fmt.Sprintf("/job/%s/build", jobName)
	}

	crumb, err := s.GetCrumb()
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", s.BaseURL+path, nil)
	if err != nil {
		return err
	}

	req.SetBasicAuth(s.Username, s.Token)
	req.Header.Set("Jenkins-Crumb", crumb)

	resp, err := s.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("failed to trigger build: status %d", resp.StatusCode)
	}

	return nil
}

// GetBuildHistory gets build history for a job
func (s *JenkinsService) GetBuildHistory(jobName string) ([]*models.JenkinsBuild, error) {
	path := fmt.Sprintf("/job/%s/api/json?tree=builds[number,url,result,building,timestamp]", jobName)
	resp, err := s.MakeRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		Builds []*models.JenkinsBuild `json:"builds"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result.Builds, nil
}

// GetConsoleOutput gets console output for a build
func (s *JenkinsService) GetConsoleOutput(jobName string, buildNumber int) (string, error) {
	path := fmt.Sprintf("/job/%s/%d/consoleText", jobName, buildNumber)
	resp, err := s.MakeRequest("GET", path, nil)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

// StopBuild stops a running build
func (s *JenkinsService) StopBuild(jobName string, buildNumber int) error {
	path := fmt.Sprintf("/job/%s/%d/stop", jobName, buildNumber)

	resp, err := s.MakeRequest("POST", path, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("failed to stop build: status %d", resp.StatusCode)
	}

	return nil
}

// Close closes Jenkins service connections
func (s *JenkinsService) Close() error {
	s.Client.CloseIdleConnections()
	return nil
}
