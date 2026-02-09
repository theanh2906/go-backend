package services

import (
	"github.com/rabbitmq/amqp091-go"
	"github.com/theanh2906/go-backend/internal/config"
	"github.com/theanh2906/go-backend/pkg/logger"
)

type RabbitMQService struct {
	conn    *amqp091.Connection
	channel *amqp091.Channel
}

func NewRabbitMQService(cfg *config.Config) (*RabbitMQService, error) {
	conn, err := amqp091.Dial(cfg.RabbitMQURL)
	if err != nil {
		return nil, err
	}

	channel, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, err
	}

	return &RabbitMQService{
		conn:    conn,
		channel: channel,
	}, nil
}

// DeclareQueue declares a queue
func (s *RabbitMQService) DeclareQueue(name string, durable, autoDelete bool) (amqp091.Queue, error) {
	return s.channel.QueueDeclare(
		name,
		durable,
		autoDelete,
		false, // exclusive
		false, // no-wait
		nil,   // arguments
	)
}

// DeclareExchange declares an exchange
func (s *RabbitMQService) DeclareExchange(name, kind string, durable bool) error {
	return s.channel.ExchangeDeclare(
		name,
		kind,
		durable,
		false, // auto-delete
		false, // internal
		false, // no-wait
		nil,   // arguments
	)
}

// Publish publishes a message to an exchange
func (s *RabbitMQService) Publish(exchange, routingKey string, body []byte) error {
	return s.channel.Publish(
		exchange,
		routingKey,
		false, // mandatory
		false, // immediate
		amqp091.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
}

// Consume starts consuming messages from a queue
func (s *RabbitMQService) Consume(queue string) (<-chan amqp091.Delivery, error) {
	return s.channel.Consume(
		queue,
		"",    // consumer tag
		false, // auto-ack
		false, // exclusive
		false, // no-local
		false, // no-wait
		nil,   // args
	)
}

// BindQueue binds a queue to an exchange
func (s *RabbitMQService) BindQueue(queue, exchange, routingKey string) error {
	return s.channel.QueueBind(
		queue,
		routingKey,
		exchange,
		false, // no-wait
		nil,   // args
	)
}

// Close closes RabbitMQ connection
func (s *RabbitMQService) Close() error {
	if s.channel != nil {
		if err := s.channel.Close(); err != nil {
			logger.Error().Err(err).Msg("Failed to close RabbitMQ channel")
		}
	}
	if s.conn != nil {
		if err := s.conn.Close(); err != nil {
			logger.Error().Err(err).Msg("Failed to close RabbitMQ connection")
		}
	}
	return nil
}
