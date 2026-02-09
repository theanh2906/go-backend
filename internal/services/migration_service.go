package services

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/theanh2906/go-backend/pkg/logger"
	"go.mongodb.org/mongo-driver/bson"
)

type MigrationService struct {
	firebase *FirebaseService
	mongodb  *MongoDBService
	status   map[string]*MigrationStatus
	mu       sync.RWMutex
}

type MigrationStatus struct {
	Collection   string    `json:"collection"`
	Status       string    `json:"status"` // pending, running, completed, failed
	TotalRecords int       `json:"totalRecords"`
	Migrated     int       `json:"migrated"`
	Failed       int       `json:"failed"`
	StartTime    time.Time `json:"startTime"`
	EndTime      time.Time `json:"endTime,omitempty"`
	ErrorMessage string    `json:"errorMessage,omitempty"`
}

func NewMigrationService(firebase *FirebaseService, mongodb *MongoDBService) *MigrationService {
	return &MigrationService{
		firebase: firebase,
		mongodb:  mongodb,
		status:   make(map[string]*MigrationStatus),
	}
}

// MigrateCollection migrates a collection from Firebase to MongoDB
func (s *MigrationService) MigrateCollection(collection string, batchSize int) error {
	s.mu.Lock()
	s.status[collection] = &MigrationStatus{
		Collection: collection,
		Status:     "running",
		StartTime:  time.Now(),
	}
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		if s.status[collection].Status == "running" {
			s.status[collection].Status = "completed"
		}
		s.status[collection].EndTime = time.Now()
		s.mu.Unlock()
	}()

	// Get data from Firebase
	ref := s.firebase.GetDatabaseRef(collection)
	if ref == nil {
		return fmt.Errorf("firebase database not initialized")
	}

	ctx := context.Background()
	var data map[string]interface{}
	if err := ref.Get(ctx, &data); err != nil {
		s.updateStatus(collection, "failed", err.Error())
		return err
	}

	total := len(data)
	s.mu.Lock()
	s.status[collection].TotalRecords = total
	s.mu.Unlock()

	// Migrate in batches
	migrated := 0
	failed := 0

	for key, value := range data {
		doc := value.(map[string]interface{})
		doc["_firebaseKey"] = key

		// Insert into MongoDB
		if _, err := s.mongodb.InsertOne(collection, doc); err != nil {
			logger.Error().Err(err).Str("collection", collection).Str("key", key).Msg("Failed to migrate document")
			failed++
		} else {
			migrated++
		}

		s.mu.Lock()
		s.status[collection].Migrated = migrated
		s.status[collection].Failed = failed
		s.mu.Unlock()
	}

	logger.Info().
		Str("collection", collection).
		Int("total", total).
		Int("migrated", migrated).
		Int("failed", failed).
		Msg("Migration completed")

	return nil
}

// MigrateAll migrates all collections from Firebase to MongoDB
func (s *MigrationService) MigrateAll(collections []string, batchSize int) error {
	var wg sync.WaitGroup
	errors := make(chan error, len(collections))

	for _, collection := range collections {
		wg.Add(1)
		go func(coll string) {
			defer wg.Done()
			if err := s.MigrateCollection(coll, batchSize); err != nil {
				errors <- fmt.Errorf("failed to migrate %s: %w", coll, err)
			}
		}(collection)
	}

	wg.Wait()
	close(errors)

	var errs []error
	for err := range errors {
		errs = append(errs, err)
	}

	if len(errs) > 0 {
		return fmt.Errorf("migration errors: %v", errs)
	}

	return nil
}

// GetStatus returns migration status for a collection
func (s *MigrationService) GetStatus(collection string) (*MigrationStatus, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	status, ok := s.status[collection]
	if !ok {
		return nil, fmt.Errorf("no migration status for collection %s", collection)
	}

	return status, nil
}

// GetAllStatus returns migration status for all collections
func (s *MigrationService) GetAllStatus() map[string]*MigrationStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Create a copy to avoid race conditions
	statusCopy := make(map[string]*MigrationStatus)
	for k, v := range s.status {
		statusCopy[k] = v
	}

	return statusCopy
}

// VerifyMigration verifies that data was migrated correctly
func (s *MigrationService) VerifyMigration(collection string) (bool, error) {
	// Get Firebase count
	ref := s.firebase.GetDatabaseRef(collection)
	if ref == nil {
		return false, fmt.Errorf("firebase database not initialized")
	}

	ctx := context.Background()
	var firebaseData map[string]interface{}
	if err := ref.Get(ctx, &firebaseData); err != nil {
		return false, err
	}

	firebaseCount := len(firebaseData)

	// Get MongoDB count
	mongoCount, err := s.mongodb.CountDocuments(collection, bson.D{})
	if err != nil {
		return false, err
	}

	match := firebaseCount == int(mongoCount)
	logger.Info().
		Str("collection", collection).
		Int("firebase", firebaseCount).
		Int64("mongodb", mongoCount).
		Bool("match", match).
		Msg("Migration verification")

	return match, nil
}

// Rollback removes migrated data from MongoDB
func (s *MigrationService) Rollback(collection string) error {
	err := s.mongodb.GetCollection(collection).Drop(context.Background())
	if err != nil {
		return err
	}

	s.mu.Lock()
	delete(s.status, collection)
	s.mu.Unlock()

	logger.Info().Str("collection", collection).Msg("Migration rolled back")
	return nil
}

// updateStatus updates migration status
func (s *MigrationService) updateStatus(collection, status, errorMsg string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.status[collection] != nil {
		s.status[collection].Status = status
		s.status[collection].ErrorMessage = errorMsg
		s.status[collection].EndTime = time.Now()
	}
}

// Close closes migration service
func (s *MigrationService) Close() error {
	// No persistent connections to close
	return nil
}
