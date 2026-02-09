package services

import (
	"context"
	"time"

	"github.com/theanh2906/go-backend/internal/config"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoDBService struct {
	client   *mongo.Client
	database *mongo.Database
	ctx      context.Context
}

func NewMongoDBService(cfg *config.Config) (*MongoDBService, error) {
	ctx := context.Background()

	clientOptions := options.Client().ApplyURI(cfg.MongoDBURI)
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, err
	}

	// Ping to verify connection
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := client.Ping(ctx, nil); err != nil {
		return nil, err
	}

	database := client.Database(cfg.MongoDBDatabase)

	return &MongoDBService{
		client:   client,
		database: database,
		ctx:      context.Background(),
	}, nil
}

// GetCollection returns a MongoDB collection
func (s *MongoDBService) GetCollection(name string) *mongo.Collection {
	return s.database.Collection(name)
}

// ListCollections lists all collections in the database
func (s *MongoDBService) ListCollections() ([]string, error) {
	ctx, cancel := context.WithTimeout(s.ctx, 10*time.Second)
	defer cancel()

	return s.database.ListCollectionNames(ctx, bson.D{})
}

// InsertOne inserts a single document
func (s *MongoDBService) InsertOne(collection string, document interface{}) (*mongo.InsertOneResult, error) {
	ctx, cancel := context.WithTimeout(s.ctx, 10*time.Second)
	defer cancel()

	return s.GetCollection(collection).InsertOne(ctx, document)
}

// FindOne finds a single document
func (s *MongoDBService) FindOne(collection string, filter interface{}) *mongo.SingleResult {
	ctx, cancel := context.WithTimeout(s.ctx, 10*time.Second)
	defer cancel()

	return s.GetCollection(collection).FindOne(ctx, filter)
}

// Find finds multiple documents
func (s *MongoDBService) Find(collection string, filter interface{}, opts ...*options.FindOptions) (*mongo.Cursor, error) {
	ctx, cancel := context.WithTimeout(s.ctx, 30*time.Second)
	defer cancel()

	return s.GetCollection(collection).Find(ctx, filter, opts...)
}

// UpdateOne updates a single document
func (s *MongoDBService) UpdateOne(collection string, filter, update interface{}) (*mongo.UpdateResult, error) {
	ctx, cancel := context.WithTimeout(s.ctx, 10*time.Second)
	defer cancel()

	return s.GetCollection(collection).UpdateOne(ctx, filter, update)
}

// DeleteOne deletes a single document
func (s *MongoDBService) DeleteOne(collection string, filter interface{}) (*mongo.DeleteResult, error) {
	ctx, cancel := context.WithTimeout(s.ctx, 10*time.Second)
	defer cancel()

	return s.GetCollection(collection).DeleteOne(ctx, filter)
}

// DeleteMany deletes multiple documents
func (s *MongoDBService) DeleteMany(collection string, filter interface{}) (*mongo.DeleteResult, error) {
	ctx, cancel := context.WithTimeout(s.ctx, 30*time.Second)
	defer cancel()

	return s.GetCollection(collection).DeleteMany(ctx, filter)
}

// CountDocuments counts documents matching filter
func (s *MongoDBService) CountDocuments(collection string, filter interface{}) (int64, error) {
	ctx, cancel := context.WithTimeout(s.ctx, 10*time.Second)
	defer cancel()

	return s.GetCollection(collection).CountDocuments(ctx, filter)
}

// Aggregate performs aggregation
func (s *MongoDBService) Aggregate(collection string, pipeline interface{}) (*mongo.Cursor, error) {
	ctx, cancel := context.WithTimeout(s.ctx, 30*time.Second)
	defer cancel()

	return s.GetCollection(collection).Aggregate(ctx, pipeline)
}

// Close closes MongoDB connection
func (s *MongoDBService) Close() error {
	if s.client != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return s.client.Disconnect(ctx)
	}
	return nil
}
