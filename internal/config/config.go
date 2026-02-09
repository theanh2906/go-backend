package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type Config struct {
	Environment string
	Port        int

	// Database
	MongoDBURI      string
	MongoDBDatabase string

	// Firebase
	FirebaseProjectID     string
	FirebaseDatabaseURL   string
	FirebaseConfigPath    string
	ServiceAccountKeyPath string

	// Kafka
	KafkaBrokers         []string
	KafkaConsumerGroup   string
	KafkaMonitoringTopic string

	// RabbitMQ
	RabbitMQURL     string
	RabbitMQEnabled bool

	// Azure AD
	AzureClientID     string
	AzureClientSecret string
	AzureTenantID     string
	AzureRedirectURI  string

	// Jenkins
	JenkinsURL      string
	JenkinsUsername string
	JenkinsToken    string

	// gRPC
	GRPCPort int

	// Rate Limiting
	RateLimit RateLimitConfig

	// CORS
	AllowedOrigins []string

	// Secrets
	SecretsDir string

	// File Upload
	MaxUploadSize     int64
	MaxFilesPerUpload int
	UploadDir         string

	// WebSocket
	WebSocketPath string

	// Webhook Secrets
	GitHubWebhookSecret    string
	GitLabWebhookToken     string
	BitbucketWebhookSecret string
}

type RateLimitConfig struct {
	RequestsPerMinute int
	Enabled           bool
}

func Load() (*Config, error) {
	// Load .env file if exists
	env := os.Getenv("GO_ENV")
	if env == "" {
		env = "local"
	}

	envFile := fmt.Sprintf(".env.%s", env)
	if _, err := os.Stat(envFile); err == nil {
		if err := godotenv.Load(envFile); err != nil {
			return nil, fmt.Errorf("error loading %s file: %w", envFile, err)
		}
	} else {
		// Fallback to .env
		godotenv.Load()
	}

	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./config")
	viper.AddConfigPath(".")

	viper.AutomaticEnv()

	// Set defaults
	viper.SetDefault("port", 3000)
	viper.SetDefault("environment", "local")
	viper.SetDefault("grpc_port", 50051)
	viper.SetDefault("rate_limit.requests_per_minute", 10)
	viper.SetDefault("rate_limit.enabled", true)
	viper.SetDefault("max_upload_size", 10485760) // 10MB
	viper.SetDefault("max_files_per_upload", 20)
	viper.SetDefault("upload_dir", "./uploads")
	viper.SetDefault("secrets_dir", "./secrets")
	viper.SetDefault("websocket_path", "/socket.io")

	// Read config file (optional)
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
	}

	cfg := &Config{
		Environment:           viper.GetString("environment"),
		Port:                  viper.GetInt("port"),
		MongoDBURI:            viper.GetString("mongodb_uri"),
		MongoDBDatabase:       viper.GetString("mongodb_database"),
		FirebaseProjectID:     viper.GetString("firebase_project_id"),
		FirebaseDatabaseURL:   viper.GetString("firebase_database_url"),
		FirebaseConfigPath:    viper.GetString("firebase_config_path"),
		ServiceAccountKeyPath: viper.GetString("service_account_key_path"),
		KafkaBrokers:          viper.GetStringSlice("kafka_brokers"),
		KafkaConsumerGroup:    viper.GetString("kafka_consumer_group"),
		KafkaMonitoringTopic:  viper.GetString("kafka_monitoring_topic"),
		RabbitMQURL:           viper.GetString("rabbitmq_url"),
		RabbitMQEnabled:       viper.GetBool("rabbitmq_enabled"),
		AzureClientID:         viper.GetString("azure_client_id"),
		AzureClientSecret:     viper.GetString("azure_client_secret"),
		AzureTenantID:         viper.GetString("azure_tenant_id"),
		AzureRedirectURI:      viper.GetString("azure_redirect_uri"),
		JenkinsURL:            viper.GetString("jenkins_url"),
		JenkinsUsername:       viper.GetString("jenkins_username"),
		JenkinsToken:          viper.GetString("jenkins_token"),
		GRPCPort:              viper.GetInt("grpc_port"),
		RateLimit: RateLimitConfig{
			RequestsPerMinute: viper.GetInt("rate_limit.requests_per_minute"),
			Enabled:           viper.GetBool("rate_limit.enabled"),
		},
		AllowedOrigins:         viper.GetStringSlice("allowed_origins"),
		SecretsDir:             viper.GetString("secrets_dir"),
		MaxUploadSize:          viper.GetInt64("max_upload_size"),
		MaxFilesPerUpload:      viper.GetInt("max_files_per_upload"),
		UploadDir:              viper.GetString("upload_dir"),
		WebSocketPath:          viper.GetString("websocket_path"),
		GitHubWebhookSecret:    viper.GetString("github_webhook_secret"),
		GitLabWebhookToken:     viper.GetString("gitlab_webhook_token"),
		BitbucketWebhookSecret: viper.GetString("bitbucket_webhook_secret"),
	}

	// Validate required fields
	if cfg.MongoDBURI == "" {
		return nil, fmt.Errorf("mongodb_uri is required")
	}

	return cfg, nil
}
