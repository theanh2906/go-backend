package router

import (
	"github.com/gin-gonic/gin"
	"github.com/theanh2906/go-backend/internal/config"
	"github.com/theanh2906/go-backend/internal/controllers"
	"github.com/theanh2906/go-backend/internal/services"
	"github.com/theanh2906/go-backend/internal/websocket"
)

// SetupRoutes configures all application routes
func SetupRoutes(r *gin.Engine, svc *services.ServiceContainer, cfg *config.Config) {
	// Initialize Socket.IO hub
	hub := websocket.NewHub(cfg.WebSocketPath)
	go hub.Run()

	// API base group
	api := r.Group("/api")

	// Health check
	healthCtrl := controllers.NewHealthController(svc)
	api.GET("/health", healthCtrl.Check)

	// Azure OAuth
	if svc.Azure != nil {
		azureCtrl := controllers.NewAzureController(svc.Azure)
		azure := api.Group("/azure")
		{
			azure.GET("/login", azureCtrl.Login)
			azure.GET("/callback", azureCtrl.Callback)
			azure.POST("/silent-login", azureCtrl.SilentLogin)
		}
	}

	// Files
	filesCtrl := controllers.NewFilesController(svc.File)
	files := api.Group("/files")
	{
		files.POST("/upload", filesCtrl.Upload)
		files.GET("/download/:filename", filesCtrl.Download)
		files.GET("/info/:filename", filesCtrl.GetInfo)

		firebase := files.Group("/firebase")
		{
			firebase.POST("/upload", filesCtrl.UploadToFirebase)
			firebase.POST("/folder", filesCtrl.CreateFirebaseFolder)
			firebase.GET("/download", filesCtrl.DownloadFromFirebase)
			firebase.DELETE("/delete", filesCtrl.DeleteFromFirebase)
		}
	}

	// Jenkins
	if svc.Jenkins != nil {
		jenkinsCtrl := controllers.NewJenkinsController(svc.Jenkins)
		jenkins := api.Group("/jenkins")
		{
			jenkins.GET("/jobs", jenkinsCtrl.ListJobs)
			jenkins.GET("/jobs/:jobName", jenkinsCtrl.GetJobDetails)
			jenkins.GET("/jobs/:jobName/history", jenkinsCtrl.GetBuildHistory)
			jenkins.POST("/jobs/:jobName/build", jenkinsCtrl.TriggerBuild)
			jenkins.POST("/jobs/:jobName/build-with-params", jenkinsCtrl.TriggerBuildWithParams)
			jenkins.GET("/system-info", jenkinsCtrl.GetSystemInfo)
			jenkins.GET("/queue", jenkinsCtrl.GetQueue)
			jenkins.GET("/builds/:jobName/:buildNumber/console", jenkinsCtrl.GetConsoleOutput)
			jenkins.GET("/builds/:jobName/:buildNumber/stream", jenkinsCtrl.StreamConsoleOutput)
			jenkins.POST("/builds/:jobName/:buildNumber/cancel", jenkinsCtrl.CancelBuild)
			jenkins.GET("/health", jenkinsCtrl.HealthCheck)
		}
	}

	// Kafka Monitoring
	if svc.KafkaMonitor != nil {
		kafkaMonitorCtrl := controllers.NewKafkaMonitorController(svc.KafkaMonitor)
		kafkaMonitor := api.Group("/kafka-monitor")
		{
			kafkaMonitor.GET("/status", kafkaMonitorCtrl.GetStatus)
			kafkaMonitor.GET("/health", kafkaMonitorCtrl.HealthCheck)
			kafkaMonitor.POST("/report", kafkaMonitorCtrl.GenerateReport)
			kafkaMonitor.GET("/events", kafkaMonitorCtrl.StreamEvents)
		}
	}

	// Live Share
	if svc.MongoDB != nil {
		liveShareCtrl := controllers.NewLiveShareController(svc.MongoDB, hub)
		liveShare := api.Group("/live-share")
		{
			liveShare.POST("/rooms", liveShareCtrl.CreateRoom)
			liveShare.POST("/rooms/admin", liveShareCtrl.GetOrCreateAdminRoom)
			liveShare.GET("/rooms/:roomId", liveShareCtrl.GetRoom)
			liveShare.GET("/rooms/:roomId/data", liveShareCtrl.GetRoomData)
			liveShare.POST("/rooms/:roomId/messages", liveShareCtrl.AddMessage)
			liveShare.POST("/rooms/:roomId/files", liveShareCtrl.UploadFile)
			liveShare.DELETE("/rooms/:roomId", liveShareCtrl.DeleteRoom)
			liveShare.POST("/rooms/:roomId/clear-history", liveShareCtrl.ClearHistory)
		}
	}

	// Messages (Kafka)
	if svc.Kafka != nil {
		messagesCtrl := controllers.NewMessagesController(svc.Kafka)
		messages := api.Group("/messages")
		{
			messages.POST("/publish", messagesCtrl.PublishMessage)
		}
	}

	// MongoDB
	if svc.MongoDB != nil {
		mongoCtrl := controllers.NewMongoDBController(svc.MongoDB, svc.Migration)
		mongo := api.Group("/mongodb")
		{
			// Collection operations
			mongo.GET("/collections", mongoCtrl.ListCollections)
			mongo.GET("/collections/:collectionName", mongoCtrl.GetCollectionData)
			mongo.POST("/collections/:collectionName/query", mongoCtrl.QueryCollection)
			mongo.DELETE("/collections/:collectionName", mongoCtrl.DropCollection)

			// Document operations
			mongo.GET("/collections/:collectionName/:id", mongoCtrl.GetDocument)
			mongo.POST("/collections/:collectionName", mongoCtrl.CreateDocument)
			mongo.PUT("/collections/:collectionName/:id", mongoCtrl.UpdateDocument)
			mongo.DELETE("/collections/:collectionName/:id", mongoCtrl.DeleteDocument)
			mongo.DELETE("/collections/:collectionName/batch", mongoCtrl.BatchDelete)

			// Advanced operations
			mongo.POST("/collections/:collectionName/count", mongoCtrl.CountDocuments)
			mongo.GET("/collections/:collectionName/stats", mongoCtrl.GetCollectionStats)
			mongo.GET("/stats", mongoCtrl.GetDatabaseStats)
			mongo.POST("/collections/:collectionName/index", mongoCtrl.CreateIndex)
			mongo.POST("/collections/:collectionName/aggregate", mongoCtrl.Aggregate)
			mongo.GET("/export/:collectionName", mongoCtrl.ExportCollection)
			mongo.POST("/import/:collectionName", mongoCtrl.ImportCollection)

			// Migration operations
			if svc.Migration != nil {
				migration := mongo.Group("/migration")
				{
					migration.GET("/status", mongoCtrl.GetMigrationStatus)
					migration.POST("/:collectionName", mongoCtrl.MigrateCollection)
					migration.POST("/all", mongoCtrl.MigrateAll)
					migration.GET("/verify/:collectionName", mongoCtrl.VerifyMigration)
					migration.DELETE("/rollback/:collectionName", mongoCtrl.RollbackMigration)
				}
			}
		}
	}

	// Notifications
	if svc.Firebase != nil {
		notificationsCtrl := controllers.NewNotificationsController(svc.Firebase)
		notifications := api.Group("/notifications")
		{
			notifications.POST("/token", notificationsCtrl.SaveToken)
			notifications.POST("/send", notificationsCtrl.SendNotification)
		}
	}

	// Secrets
	secretsCtrl := controllers.NewSecretsController(svc.Secrets)
	secrets := api.Group("/secrets")
	{
		secrets.GET("/:name", secretsCtrl.GetSecret)
	}

	// SSE Streams
	sseCtrl := controllers.NewSSEController(svc.KafkaMonitor, svc.Jenkins)
	sse := api.Group("/sse")
	{
		sse.GET("/monitor-report", sseCtrl.MonitorReport)
		sse.GET("/build-log", sseCtrl.BuildLog)
		sse.GET("/jenkins-monitoring", sseCtrl.JenkinsMonitoring)
	}

	// Webhooks
	webhookCtrl := controllers.NewWebhookController(cfg)
	webhook := api.Group("/webhook")
	{
		webhook.POST("/github", webhookCtrl.HandleGitHub)
		webhook.POST("/gitlab", webhookCtrl.HandleGitLab)
		webhook.POST("/bitbucket", webhookCtrl.HandleBitbucket)
	}

	// Socket.IO
	r.GET(cfg.WebSocketPath+"/*any", func(c *gin.Context) {
		websocket.ServeWs(hub, c.Writer, c.Request)
	})
	r.POST(cfg.WebSocketPath+"/*any", func(c *gin.Context) {
		websocket.ServeWs(hub, c.Writer, c.Request)
	})
}
