package services

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/theanh2906/go-backend/internal/config"
)

type SecretsService struct {
	secretsDir string
	cache      map[string]string
	mu         sync.RWMutex
}

func NewSecretsService(cfg *config.Config) *SecretsService {
	return &SecretsService{
		secretsDir: cfg.SecretsDir,
		cache:      make(map[string]string),
	}
}

// GetSecret retrieves and decodes a base64-encoded secret
func (s *SecretsService) GetSecret(name string) (string, error) {
	s.mu.RLock()
	if cached, ok := s.cache[name]; ok {
		s.mu.RUnlock()
		return cached, nil
	}
	s.mu.RUnlock()

	// Read from file
	filename := filepath.Join(s.secretsDir, name+".b64")
	data, err := os.ReadFile(filename)
	if err != nil {
		return "", fmt.Errorf("failed to read secret file %s: %w", filename, err)
	}

	// Decode base64
	decoded, err := base64.StdEncoding.DecodeString(string(data))
	if err != nil {
		return "", fmt.Errorf("failed to decode secret %s: %w", name, err)
	}

	secret := string(decoded)

	// Cache the result
	s.mu.Lock()
	s.cache[name] = secret
	s.mu.Unlock()

	return secret, nil
}

// ClearCache clears the secrets cache
func (s *SecretsService) ClearCache() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cache = make(map[string]string)
}

// Close closes secrets service
func (s *SecretsService) Close() error {
	s.ClearCache()
	return nil
}
