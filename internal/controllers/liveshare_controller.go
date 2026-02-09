package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/theanh2906/go-backend/internal/services"
	"github.com/theanh2906/go-backend/internal/websocket"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type LiveShareController struct {
	mongodb *services.MongoDBService
	hub     *websocket.Hub
}

type Room struct {
	ID        primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	RoomID    string             `json:"roomId" bson:"roomId"`
	Name      string             `json:"name" bson:"name"`
	CreatedAt time.Time          `json:"createdAt" bson:"createdAt"`
	Messages  []Message          `json:"messages,omitempty" bson:"messages,omitempty"`
	Files     []FileData         `json:"files,omitempty" bson:"files,omitempty"`
}

type Message struct {
	ID        string    `json:"id" bson:"id"`
	Content   string    `json:"content" bson:"content"`
	Sender    string    `json:"sender" bson:"sender"`
	Timestamp time.Time `json:"timestamp" bson:"timestamp"`
}

type FileData struct {
	ID        string    `json:"id" bson:"id"`
	Name      string    `json:"name" bson:"name"`
	URL       string    `json:"url" bson:"url"`
	Size      int64     `json:"size" bson:"size"`
	Timestamp time.Time `json:"timestamp" bson:"timestamp"`
}

func NewLiveShareController(mongodb *services.MongoDBService, hub *websocket.Hub) *LiveShareController {
	return &LiveShareController{
		mongodb: mongodb,
		hub:     hub,
	}
}

func (l *LiveShareController) CreateRoom(c *gin.Context) {
	var req struct {
		Name string `json:"name" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	room := Room{
		RoomID:    uuid.New().String(),
		Name:      req.Name,
		CreatedAt: time.Now(),
		Messages:  []Message{},
		Files:     []FileData{},
	}

	result, err := l.mongodb.InsertOne("live_share_rooms", room)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	room.ID = result.InsertedID.(primitive.ObjectID)

	c.JSON(http.StatusCreated, room)
}

func (l *LiveShareController) GetOrCreateAdminRoom(c *gin.Context) {
	// Check if admin room exists
	var room Room
	err := l.mongodb.FindOne("live_share_rooms", bson.M{"roomId": "admin"}).Decode(&room)

	if err != nil {
		// Create admin room
		room = Room{
			RoomID:    "admin",
			Name:      "Admin Room",
			CreatedAt: time.Now(),
			Messages:  []Message{},
			Files:     []FileData{},
		}

		result, err := l.mongodb.InsertOne("live_share_rooms", room)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		room.ID = result.InsertedID.(primitive.ObjectID)
	}

	c.JSON(http.StatusOK, room)
}

func (l *LiveShareController) GetRoom(c *gin.Context) {
	roomID := c.Param("roomId")

	var room Room
	err := l.mongodb.FindOne("live_share_rooms", bson.M{"roomId": roomID}).Decode(&room)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Room not found"})
		return
	}

	c.JSON(http.StatusOK, room)
}

func (l *LiveShareController) GetRoomData(c *gin.Context) {
	roomID := c.Param("roomId")

	var room Room
	err := l.mongodb.FindOne("live_share_rooms", bson.M{"roomId": roomID}).Decode(&room)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Room not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"messages": room.Messages,
		"files":    room.Files,
	})
}

func (l *LiveShareController) AddMessage(c *gin.Context) {
	roomID := c.Param("roomId")

	var req struct {
		Content string `json:"content" binding:"required"`
		Sender  string `json:"sender" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	message := Message{
		ID:        uuid.New().String(),
		Content:   req.Content,
		Sender:    req.Sender,
		Timestamp: time.Now(),
	}

	// Add message to room
	_, err := l.mongodb.UpdateOne(
		"live_share_rooms",
		bson.M{"roomId": roomID},
		bson.M{"$push": bson.M{"messages": message}},
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Broadcast to WebSocket clients
	l.hub.BroadcastToRoom(roomID, websocket.Message{
		Type: "live-share-message",
		Data: message,
	})

	c.JSON(http.StatusCreated, message)
}

func (l *LiveShareController) UploadFile(c *gin.Context) {
	roomID := c.Param("roomId")

	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	fileData := FileData{
		ID:        uuid.New().String(),
		Name:      file.Filename,
		Size:      file.Size,
		Timestamp: time.Now(),
		URL:       "/uploads/" + file.Filename, // Placeholder
	}

	// Add file to room
	_, err = l.mongodb.UpdateOne(
		"live_share_rooms",
		bson.M{"roomId": roomID},
		bson.M{"$push": bson.M{"files": fileData}},
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Broadcast to WebSocket clients
	l.hub.BroadcastToRoom(roomID, websocket.Message{
		Type: "live-share-file",
		Data: fileData,
	})

	c.JSON(http.StatusCreated, fileData)
}

func (l *LiveShareController) DeleteRoom(c *gin.Context) {
	roomID := c.Param("roomId")

	_, err := l.mongodb.DeleteOne("live_share_rooms", bson.M{"roomId": roomID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Broadcast to WebSocket clients
	l.hub.BroadcastToRoom(roomID, websocket.Message{
		Type: "room-deleted",
		Data: gin.H{"roomId": roomID},
	})

	c.JSON(http.StatusOK, gin.H{"message": "Room deleted successfully"})
}

func (l *LiveShareController) ClearHistory(c *gin.Context) {
	roomID := c.Param("roomId")

	_, err := l.mongodb.UpdateOne(
		"live_share_rooms",
		bson.M{"roomId": roomID},
		bson.M{"$set": bson.M{"messages": []Message{}, "files": []FileData{}}},
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Broadcast to WebSocket clients
	l.hub.BroadcastToRoom(roomID, websocket.Message{
		Type: "history-cleared",
		Data: gin.H{"roomId": roomID},
	})

	c.JSON(http.StatusOK, gin.H{"message": "History cleared successfully"})
}
