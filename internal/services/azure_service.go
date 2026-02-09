package services

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/theanh2906/go-backend/internal/config"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/microsoft"
)

type AzureService struct {
	config       *oauth2.Config
	clientID     string
	clientSecret string
	tenantID     string
	redirectURI  string
}

func NewAzureService(cfg *config.Config) (*AzureService, error) {
	endpoint := microsoft.AzureADEndpoint(cfg.AzureTenantID)

	oauthConfig := &oauth2.Config{
		ClientID:     cfg.AzureClientID,
		ClientSecret: cfg.AzureClientSecret,
		RedirectURL:  cfg.AzureRedirectURI,
		Scopes: []string{
			"https://graph.microsoft.com/.default",
			"offline_access",
			"Calendars.ReadWrite",
		},
		Endpoint: endpoint,
	}

	return &AzureService{
		config:       oauthConfig,
		clientID:     cfg.AzureClientID,
		clientSecret: cfg.AzureClientSecret,
		tenantID:     cfg.AzureTenantID,
		redirectURI:  cfg.AzureRedirectURI,
	}, nil
}

// GetAuthURL returns the OAuth authorization URL
func (s *AzureService) GetAuthURL(state string) string {
	return s.config.AuthCodeURL(state,
		oauth2.SetAuthURLParam("code_challenge_method", "S256"),
		oauth2.SetAuthURLParam("response_type", "code"),
		oauth2.SetAuthURLParam("response_mode", "query"),
	)
}

// ExchangeCode exchanges authorization code for token
func (s *AzureService) ExchangeCode(ctx context.Context, code string) (*oauth2.Token, error) {
	return s.config.Exchange(ctx, code)
}

// RefreshToken refreshes an access token
func (s *AzureService) RefreshToken(ctx context.Context, refreshToken string) (*oauth2.Token, error) {
	token := &oauth2.Token{
		RefreshToken: refreshToken,
	}

	tokenSource := s.config.TokenSource(ctx, token)
	return tokenSource.Token()
}

// GetUserCalendars gets user's calendar list
func (s *AzureService) GetUserCalendars(ctx context.Context, accessToken string) ([]map[string]interface{}, error) {
	client := s.config.Client(ctx, &oauth2.Token{AccessToken: accessToken})

	resp, err := client.Get("https://graph.microsoft.com/v1.0/me/calendars")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("failed to get calendars: status %d", resp.StatusCode)
	}

	var result struct {
		Value []map[string]interface{} `json:"value"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result.Value, nil
}

// Close closes Azure service connections
func (s *AzureService) Close() error {
	// No persistent connections to close
	return nil
}
