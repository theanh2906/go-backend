package services

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"strings"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/auth"
	"firebase.google.com/go/v4/db"
	"firebase.google.com/go/v4/messaging"
	"github.com/theanh2906/go-backend/internal/config"
	"github.com/theanh2906/go-backend/pkg/logger"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"

	"cloud.google.com/go/storage"
)

type FirebaseService struct {
	app       *firebase.App
	auth      *auth.Client
	db        *db.Client
	messaging *messaging.Client
	storage   *storage.Client
	bucket    *storage.BucketHandle
	ctx       context.Context
}

func NewFirebaseService(cfg *config.Config) (*FirebaseService, error) {
	ctx := context.Background()

	// Check if credentials file exists
	if cfg.ServiceAccountKeyPath == "" {
		return nil, fmt.Errorf("service account key path not configured")
	}

	if _, err := os.Stat(cfg.ServiceAccountKeyPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("service account key file not found at: %s", cfg.ServiceAccountKeyPath)
	}

	// Read credentials file
	credData, err := os.ReadFile(cfg.ServiceAccountKeyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read credentials file: %w", err)
	}

	// Check if file is base64 encoded (by extension or content)
	isBase64 := strings.HasSuffix(strings.ToLower(cfg.ServiceAccountKeyPath), ".b64") ||
		strings.HasSuffix(strings.ToLower(cfg.ServiceAccountKeyPath), ".base64")

	var credJSON []byte
	if isBase64 {
		// Decode base64
		decoded, err := base64.StdEncoding.DecodeString(string(credData))
		if err != nil {
			return nil, fmt.Errorf("failed to decode base64 credentials: %w", err)
		}
		credJSON = decoded
	} else {
		credJSON = credData
	}

	// Create temporary file with decoded credentials
	tmpFile, err := os.CreateTemp("", "firebase-creds-*.json")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp credentials file: %w", err)
	}
	defer os.Remove(tmpFile.Name()) // Clean up

	if _, err := tmpFile.Write(credJSON); err != nil {
		tmpFile.Close()
		return nil, fmt.Errorf("failed to write temp credentials: %w", err)
	}
	tmpFile.Close()

	opt := option.WithCredentialsFile(tmpFile.Name())

	conf := &firebase.Config{
		ProjectID:   cfg.FirebaseProjectID,
		DatabaseURL: cfg.FirebaseDatabaseURL,
	}

	app, err := firebase.NewApp(ctx, conf, opt)
	if err != nil {
		return nil, err
	}

	authClient, err := app.Auth(ctx)
	if err != nil {
		return nil, err
	}

	dbClient, err := app.Database(ctx)
	if err != nil {
		logger.Warn().Err(err).Msg("Failed to initialize Firebase Database client")
	}

	msgClient, err := app.Messaging(ctx)
	if err != nil {
		logger.Warn().Err(err).Msg("Failed to initialize Firebase Messaging client")
	}

	// Initialize Storage client
	storageClient, err := storage.NewClient(ctx, opt)
	if err != nil {
		logger.Warn().Err(err).Msg("Failed to initialize Firebase Storage client")
	}

	var bucketHandle *storage.BucketHandle
	if storageClient != nil && cfg.FirebaseProjectID != "" {
		bucketHandle = storageClient.Bucket(cfg.FirebaseProjectID + ".appspot.com")
	}

	return &FirebaseService{
		app:       app,
		auth:      authClient,
		db:        dbClient,
		messaging: msgClient,
		storage:   storageClient,
		bucket:    bucketHandle,
		ctx:       ctx,
	}, nil
}

// VerifyIDToken verifies a Firebase ID token
func (s *FirebaseService) VerifyIDToken(idToken string) (*auth.Token, error) {
	return s.auth.VerifyIDToken(s.ctx, idToken)
}

// SendNotification sends a push notification via FCM
func (s *FirebaseService) SendNotification(token string, title, body string, data map[string]string) error {
	if s.messaging == nil {
		logger.Warn().Msg("Firebase Messaging client not initialized")
		return nil
	}

	message := &messaging.Message{
		Token: token,
		Notification: &messaging.Notification{
			Title: title,
			Body:  body,
		},
		Data: data,
	}

	_, err := s.messaging.Send(s.ctx, message)
	return err
}

// GetDatabaseRef gets a reference to a database path
func (s *FirebaseService) GetDatabaseRef(path string) *db.Ref {
	if s.db == nil {
		return nil
	}
	return s.db.NewRef(path)
}

// ListStorageFiles lists all files in Firebase Storage
func (s *FirebaseService) ListStorageFiles(prefix string) ([]string, error) {
	if s.bucket == nil {
		return nil, nil
	}

	var files []string
	it := s.bucket.Objects(s.ctx, &storage.Query{Prefix: prefix})

	for {
		attrs, err := it.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}
		files = append(files, attrs.Name)
	}

	return files, nil
}

// DownloadStorageFile downloads a file from Firebase Storage
func (s *FirebaseService) DownloadStorageFile(objectName string) ([]byte, error) {
	if s.bucket == nil {
		return nil, nil
	}

	obj := s.bucket.Object(objectName)
	reader, err := obj.NewReader(s.ctx)
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	return io.ReadAll(reader)
}

// GetStorageFileMetadata gets metadata for a Storage file
func (s *FirebaseService) GetStorageFileMetadata(objectName string) (*storage.ObjectAttrs, error) {
	if s.bucket == nil {
		return nil, nil
	}

	obj := s.bucket.Object(objectName)
	return obj.Attrs(s.ctx)
}

// Close closes Firebase connections
func (s *FirebaseService) Close() error {
	if s.storage != nil {
		if err := s.storage.Close(); err != nil {
			logger.Error().Err(err).Msg("Failed to close Firebase Storage client")
		}
	}
	return nil
}
