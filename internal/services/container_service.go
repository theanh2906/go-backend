package services

import (
	"github.com/theanh2906/go-backend/internal/config"
	"github.com/theanh2906/go-backend/pkg/logger"
)

// ServiceContainer holds all service instances
type ServiceContainer struct {
	Firebase     *FirebaseService
	MongoDB      *MongoDBService
	Kafka        *KafkaService
	KafkaMonitor *KafkaMonitorService
	RabbitMQ     *RabbitMQService
	Azure        *AzureService
	Jenkins      *JenkinsService
	System       *SystemService
	Secrets      *SecretsService
	File         *FileService
	Migration    *MigrationService
	CronJobs     *CronJobsService
}

// NewServiceContainer initializes all services
func NewServiceContainer(cfg *config.Config) (*ServiceContainer, error) {
	container := &ServiceContainer{}

	// Initialize System service (no dependencies)
	container.System = NewSystemService()
	logger.Info().Msg("System service initialized")

	// Initialize Secrets service
	container.Secrets = NewSecretsService(cfg)
	logger.Info().Msg("Secrets service initialized")

	// Initialize MongoDB
	mongodb, err := NewMongoDBService(cfg)
	if err != nil {
		logger.Warn().Err(err).Msg("Failed to initialize MongoDB service")
	} else {
		container.MongoDB = mongodb
		logger.Info().Msg("MongoDB service initialized")
	}

	// Initialize Firebase
	firebase, err := NewFirebaseService(cfg)
	if err != nil {
		logger.Warn().Err(err).Msg("Firebase service not available - credentials not found. Features requiring Firebase will be disabled.")
	} else {
		container.Firebase = firebase
		logger.Info().Msg("Firebase service initialized successfully")
	}

	// Initialize Kafka
	kafka, err := NewKafkaService(cfg)
	if err != nil {
		logger.Warn().Err(err).Msg("Failed to initialize Kafka service")
	} else {
		container.Kafka = kafka
		logger.Info().Msg("Kafka service initialized")

		// Initialize Kafka Monitor
		container.KafkaMonitor = NewKafkaMonitorService(kafka)
		logger.Info().Msg("Kafka Monitor service initialized")
	}

	// Initialize RabbitMQ
	if cfg.RabbitMQEnabled {
		rabbitmq, err := NewRabbitMQService(cfg)
		if err != nil {
			logger.Warn().Err(err).Msg("Failed to initialize RabbitMQ service")
		} else {
			container.RabbitMQ = rabbitmq
			logger.Info().Msg("RabbitMQ service initialized")
		}
	} else {
		logger.Info().Msg("RabbitMQ service disabled via RABBITMQ_ENABLED")
	}

	// Initialize Azure
	azure, err := NewAzureService(cfg)
	if err != nil {
		logger.Warn().Err(err).Msg("Failed to initialize Azure service")
	} else {
		container.Azure = azure
		logger.Info().Msg("Azure service initialized")
	}

	// Initialize Jenkins
	jenkins, err := NewJenkinsService(cfg)
	if err != nil {
		logger.Warn().Err(err).Msg("Failed to initialize Jenkins service")
	} else {
		container.Jenkins = jenkins
		logger.Info().Msg("Jenkins service initialized")
	}

	// Initialize File service
	container.File = NewFileService(cfg, firebase)
	logger.Info().Msg("File service initialized")

	// Initialize Migration service
	if firebase != nil && mongodb != nil {
		container.Migration = NewMigrationService(firebase, mongodb)
		logger.Info().Msg("Migration service initialized")
	}

	// Initialize Cron Jobs
	container.CronJobs = NewCronJobsService(cfg, firebase, container.KafkaMonitor)
	logger.Info().Msg("Cron jobs service initialized")

	return container, nil
}

// Close closes all service connections
func (sc *ServiceContainer) Close() {
	logger.Info().Msg("Closing service connections...")

	if sc.CronJobs != nil {
		sc.CronJobs.Stop()
	}

	if sc.Firebase != nil {
		sc.Firebase.Close()
	}

	if sc.MongoDB != nil {
		sc.MongoDB.Close()
	}

	if sc.Kafka != nil {
		sc.Kafka.Close()
	}

	if sc.KafkaMonitor != nil {
		sc.KafkaMonitor.Stop()
	}

	if sc.RabbitMQ != nil {
		sc.RabbitMQ.Close()
	}

	if sc.Azure != nil {
		sc.Azure.Close()
	}

	if sc.Jenkins != nil {
		sc.Jenkins.Close()
	}

	if sc.Secrets != nil {
		sc.Secrets.Close()
	}

	logger.Info().Msg("All services closed")
}
