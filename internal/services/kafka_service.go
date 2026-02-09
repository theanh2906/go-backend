package services

import (
	"github.com/Shopify/sarama"
	"github.com/theanh2906/go-backend/internal/config"
	"github.com/theanh2906/go-backend/pkg/logger"
)

type KafkaService struct {
	producer sarama.SyncProducer
	consumer sarama.Consumer
	config   *sarama.Config
	brokers  []string
}

func NewKafkaService(cfg *config.Config) (*KafkaService, error) {
	kafkaConfig := sarama.NewConfig()
	kafkaConfig.Producer.Return.Successes = true
	kafkaConfig.Producer.RequiredAcks = sarama.WaitForAll
	kafkaConfig.Producer.Retry.Max = 5

	producer, err := sarama.NewSyncProducer(cfg.KafkaBrokers, kafkaConfig)
	if err != nil {
		return nil, err
	}

	consumer, err := sarama.NewConsumer(cfg.KafkaBrokers, kafkaConfig)
	if err != nil {
		producer.Close()
		return nil, err
	}

	return &KafkaService{
		producer: producer,
		consumer: consumer,
		config:   kafkaConfig,
		brokers:  cfg.KafkaBrokers,
	}, nil
}

// PublishMessage publishes a message to a Kafka topic
func (s *KafkaService) PublishMessage(topic string, key, value []byte) (partition int32, offset int64, err error) {
	msg := &sarama.ProducerMessage{
		Topic: topic,
		Key:   sarama.ByteEncoder(key),
		Value: sarama.ByteEncoder(value),
	}

	return s.producer.SendMessage(msg)
}

// ConsumeMessages starts consuming messages from a topic
func (s *KafkaService) ConsumeMessages(topic string, partition int32, offset int64) (sarama.PartitionConsumer, error) {
	return s.consumer.ConsumePartition(topic, partition, offset)
}

// ListTopics lists all available topics
func (s *KafkaService) ListTopics() ([]string, error) {
	admin, err := sarama.NewClusterAdmin(s.brokers, s.config)
	if err != nil {
		return nil, err
	}
	defer admin.Close()

	topics, err := admin.ListTopics()
	if err != nil {
		return nil, err
	}

	var topicNames []string
	for name := range topics {
		topicNames = append(topicNames, name)
	}

	return topicNames, nil
}

// CreateTopic creates a new Kafka topic
func (s *KafkaService) CreateTopic(topic string, numPartitions int32, replicationFactor int16) error {
	admin, err := sarama.NewClusterAdmin(s.brokers, s.config)
	if err != nil {
		return err
	}
	defer admin.Close()

	topicDetail := &sarama.TopicDetail{
		NumPartitions:     numPartitions,
		ReplicationFactor: replicationFactor,
	}

	return admin.CreateTopic(topic, topicDetail, false)
}

// DeleteTopic deletes a Kafka topic
func (s *KafkaService) DeleteTopic(topic string) error {
	admin, err := sarama.NewClusterAdmin(s.brokers, s.config)
	if err != nil {
		return err
	}
	defer admin.Close()

	return admin.DeleteTopic(topic)
}

// Close closes Kafka connections
func (s *KafkaService) Close() error {
	if s.producer != nil {
		if err := s.producer.Close(); err != nil {
			logger.Error().Err(err).Msg("Failed to close Kafka producer")
		}
	}
	if s.consumer != nil {
		if err := s.consumer.Close(); err != nil {
			logger.Error().Err(err).Msg("Failed to close Kafka consumer")
		}
	}
	return nil
}
