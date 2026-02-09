package services

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/theanh2906/go-backend/internal/config"
	"github.com/theanh2906/go-backend/pkg/logger"
)

type CronJobsService struct {
	cron         *cron.Cron
	firebase     *FirebaseService
	kafkaMonitor *KafkaMonitorService
	backupDir    string
}

func NewCronJobsService(cfg *config.Config, firebase *FirebaseService, kafkaMonitor *KafkaMonitorService) *CronJobsService {
	backupDir := "./data"
	os.MkdirAll(backupDir, 0755)
	os.MkdirAll(filepath.Join(backupDir, "storage"), 0755)

	service := &CronJobsService{
		cron:         cron.New(),
		firebase:     firebase,
		kafkaMonitor: kafkaMonitor,
		backupDir:    backupDir,
	}

	// Setup cron jobs
	service.setupJobs()

	// Start cron scheduler
	service.cron.Start()

	logger.Info().Msg("Cron jobs service started")

	return service
}

// setupJobs configures all cron jobs
func (s *CronJobsService) setupJobs() {
	// Firebase Database Backup - every 30 seconds
	s.cron.AddFunc("*/30 * * * * *", func() {
		logger.Info().Msg("Starting Firebase database backup")
		if err := s.backupFirebaseDatabase(); err != nil {
			logger.Error().Err(err).Msg("Firebase database backup failed")
		} else {
			logger.Info().Msg("Firebase database backup completed")
		}
	})

	// Kafka Monitoring - Every 30 seconds (using time.Ticker instead of cron)
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			if s.kafkaMonitor != nil {
				logger.Debug().Msg("Kafka monitoring tick")
				// Monitoring is handled by KafkaMonitorService
			}
		}
	}()
}

// backupFirebaseDatabase backs up all Firebase Realtime Database data
func (s *CronJobsService) backupFirebaseDatabase() error {
	if s.firebase == nil || s.firebase.db == nil {
		logger.Warn().Msg("Firebase database not initialized, skipping backup")
		return nil
	}

	ctx := context.Background()
	ref := s.firebase.GetDatabaseRef("/")

	var data interface{}
	if err := ref.Get(ctx, &data); err != nil {
		return err
	}

	// Save to JSON file
	backupFile := filepath.Join(s.backupDir, "backup.json")
	file, err := os.Create(backupFile)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(data); err != nil {
		return err
	}

	logger.Info().Str("file", backupFile).Msg("Firebase database backed up")
	return nil
}

// backupFirebaseStorage backs up all Firebase Storage files
func (s *CronJobsService) backupFirebaseStorage() error {
	if s.firebase == nil {
		logger.Warn().Msg("Firebase not initialized, skipping storage backup")
		return nil
	}

	// List all files in Storage
	files, err := s.firebase.ListStorageFiles("")
	if err != nil {
		return err
	}

	if len(files) == 0 {
		logger.Info().Msg("No files found in Firebase Storage")
		return nil
	}

	storageBackupDir := filepath.Join(s.backupDir, "storage")
	os.MkdirAll(storageBackupDir, 0755)

	successCount := 0
	failedCount := 0

	// Download each file
	for _, filename := range files {
		data, err := s.firebase.DownloadStorageFile(filename)
		if err != nil {
			logger.Error().Err(err).Str("file", filename).Msg("Failed to download file")
			failedCount++
			continue
		}

		// Save to local file
		localPath := filepath.Join(storageBackupDir, filename)
		os.MkdirAll(filepath.Dir(localPath), 0755)

		if err := os.WriteFile(localPath, data, 0644); err != nil {
			logger.Error().Err(err).Str("file", filename).Msg("Failed to save file")
			failedCount++
			continue
		}

		successCount++
	}

	logger.Info().
		Int("total", len(files)).
		Int("success", successCount).
		Int("failed", failedCount).
		Str("dir", storageBackupDir).
		Msg("Firebase storage backup completed")

	return nil
}

// Stop stops the cron scheduler
func (s *CronJobsService) Stop() {
	if s.cron != nil {
		ctx := s.cron.Stop()
		<-ctx.Done()
		logger.Info().Msg("Cron jobs service stopped")
	}
}
