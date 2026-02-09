package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/theanh2906/go-backend/internal/services"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoDBController struct {
	mongodb   *services.MongoDBService
	migration *services.MigrationService
}

func NewMongoDBController(mongodb *services.MongoDBService, migration *services.MigrationService) *MongoDBController {
	return &MongoDBController{
		mongodb:   mongodb,
		migration: migration,
	}
}

func (m *MongoDBController) ListCollections(c *gin.Context) {
	collections, err := m.mongodb.ListCollections()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"collections": collections})
}

func (m *MongoDBController) GetCollectionData(c *gin.Context) {
	collectionName := c.Param("collectionName")

	cursor, err := m.mongodb.Find(collectionName, bson.D{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer cursor.Close(c.Request.Context())

	var results []bson.M
	if err := cursor.All(c.Request.Context(), &results); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": results})
}

func (m *MongoDBController) QueryCollection(c *gin.Context) {
	collectionName := c.Param("collectionName")

	var req struct {
		Filter map[string]interface{} `json:"filter"`
		Limit  int64                  `json:"limit"`
		Skip   int64                  `json:"skip"`
		Sort   map[string]int         `json:"sort"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	opts := options.Find()
	if req.Limit > 0 {
		opts.SetLimit(req.Limit)
	}
	if req.Skip > 0 {
		opts.SetSkip(req.Skip)
	}
	if req.Sort != nil {
		opts.SetSort(req.Sort)
	}

	filter := bson.M{}
	if req.Filter != nil {
		filter = req.Filter
	}

	cursor, err := m.mongodb.Find(collectionName, filter, opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer cursor.Close(c.Request.Context())

	var results []bson.M
	if err := cursor.All(c.Request.Context(), &results); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": results})
}

func (m *MongoDBController) DropCollection(c *gin.Context) {
	collectionName := c.Param("collectionName")

	if err := m.mongodb.GetCollection(collectionName).Drop(c.Request.Context()); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Collection dropped successfully"})
}

func (m *MongoDBController) GetDocument(c *gin.Context) {
	collectionName := c.Param("collectionName")
	id := c.Param("id")

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid document ID"})
		return
	}

	var result bson.M
	if err := m.mongodb.FindOne(collectionName, bson.M{"_id": objID}).Decode(&result); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Document not found"})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (m *MongoDBController) CreateDocument(c *gin.Context) {
	collectionName := c.Param("collectionName")

	var doc map[string]interface{}
	if err := c.ShouldBindJSON(&doc); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := m.mongodb.InsertOne(collectionName, doc)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Document created successfully",
		"id":      result.InsertedID,
	})
}

func (m *MongoDBController) UpdateDocument(c *gin.Context) {
	collectionName := c.Param("collectionName")
	id := c.Param("id")

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid document ID"})
		return
	}

	var update map[string]interface{}
	if err := c.ShouldBindJSON(&update); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := m.mongodb.UpdateOne(
		collectionName,
		bson.M{"_id": objID},
		bson.M{"$set": update},
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "Document updated successfully",
		"modifiedCount": result.ModifiedCount,
	})
}

func (m *MongoDBController) DeleteDocument(c *gin.Context) {
	collectionName := c.Param("collectionName")
	id := c.Param("id")

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid document ID"})
		return
	}

	result, err := m.mongodb.DeleteOne(collectionName, bson.M{"_id": objID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "Document deleted successfully",
		"deletedCount": result.DeletedCount,
	})
}

func (m *MongoDBController) BatchDelete(c *gin.Context) {
	collectionName := c.Param("collectionName")

	var req struct {
		IDs []string `json:"ids" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var objIDs []primitive.ObjectID
	for _, id := range req.IDs {
		objID, err := primitive.ObjectIDFromHex(id)
		if err != nil {
			continue
		}
		objIDs = append(objIDs, objID)
	}

	result, err := m.mongodb.DeleteMany(collectionName, bson.M{"_id": bson.M{"$in": objIDs}})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "Documents deleted successfully",
		"deletedCount": result.DeletedCount,
	})
}

func (m *MongoDBController) CountDocuments(c *gin.Context) {
	collectionName := c.Param("collectionName")

	var req struct {
		Filter map[string]interface{} `json:"filter"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	filter := bson.M{}
	if req.Filter != nil {
		filter = req.Filter
	}

	count, err := m.mongodb.CountDocuments(collectionName, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"count": count})
}

func (m *MongoDBController) GetCollectionStats(c *gin.Context) {
	// collectionName := c.Param("collectionName")

	// Placeholder - implement with database command
	c.JSON(http.StatusNotImplemented, gin.H{
		"message": "Collection stats - to be implemented",
	})
}

func (m *MongoDBController) GetDatabaseStats(c *gin.Context) {
	// Placeholder - implement with database command
	c.JSON(http.StatusNotImplemented, gin.H{
		"message": "Database stats - to be implemented",
	})
}

func (m *MongoDBController) CreateIndex(c *gin.Context) {
	// collectionName := c.Param("collectionName")

	var req struct {
		Keys map[string]int `json:"keys" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Placeholder - implement index creation
	c.JSON(http.StatusNotImplemented, gin.H{
		"message": "Index creation - to be implemented",
	})
}

func (m *MongoDBController) Aggregate(c *gin.Context) {
	collectionName := c.Param("collectionName")

	var pipeline []interface{}
	if err := c.ShouldBindJSON(&pipeline); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cursor, err := m.mongodb.Aggregate(collectionName, pipeline)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer cursor.Close(c.Request.Context())

	var results []bson.M
	if err := cursor.All(c.Request.Context(), &results); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": results})
}

func (m *MongoDBController) ExportCollection(c *gin.Context) {
	collectionName := c.Param("collectionName")

	cursor, err := m.mongodb.Find(collectionName, bson.D{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer cursor.Close(c.Request.Context())

	var results []bson.M
	if err := cursor.All(c.Request.Context(), &results); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Header("Content-Type", "application/json")
	c.Header("Content-Disposition", "attachment; filename="+collectionName+".json")
	c.JSON(http.StatusOK, results)
}

func (m *MongoDBController) ImportCollection(c *gin.Context) {
	collectionName := c.Param("collectionName")

	var documents []map[string]interface{}
	if err := c.ShouldBindJSON(&documents); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Insert documents
	for _, doc := range documents {
		if _, err := m.mongodb.InsertOne(collectionName, doc); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Collection imported successfully",
		"count":   len(documents),
	})
}

// Migration endpoints
func (m *MongoDBController) GetMigrationStatus(c *gin.Context) {
	if m.migration == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Migration service not available"})
		return
	}

	status := m.migration.GetAllStatus()
	c.JSON(http.StatusOK, status)
}

func (m *MongoDBController) MigrateCollection(c *gin.Context) {
	if m.migration == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Migration service not available"})
		return
	}

	collectionName := c.Param("collectionName")
	batchSize := 100

	go m.migration.MigrateCollection(collectionName, batchSize)

	c.JSON(http.StatusAccepted, gin.H{
		"message":    "Migration started",
		"collection": collectionName,
	})
}

func (m *MongoDBController) MigrateAll(c *gin.Context) {
	if m.migration == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Migration service not available"})
		return
	}

	var req struct {
		Collections []string `json:"collections" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	go m.migration.MigrateAll(req.Collections, 100)

	c.JSON(http.StatusAccepted, gin.H{
		"message": "Migration started for all collections",
	})
}

func (m *MongoDBController) VerifyMigration(c *gin.Context) {
	if m.migration == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Migration service not available"})
		return
	}

	collectionName := c.Param("collectionName")

	match, err := m.migration.VerifyMigration(collectionName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"collection": collectionName,
		"verified":   match,
	})
}

func (m *MongoDBController) RollbackMigration(c *gin.Context) {
	if m.migration == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Migration service not available"})
		return
	}

	collectionName := c.Param("collectionName")

	if err := m.migration.Rollback(collectionName); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Migration rolled back successfully",
	})
}
