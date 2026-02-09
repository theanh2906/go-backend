package services

import (
	"sync"
	"time"

	"github.com/theanh2906/go-backend/pkg/logger"
)

type KafkaMonitorService struct {
	kafka        *KafkaService
	metrics      *KafkaMetrics
	alerts       []Alert
	ticker       *time.Ticker
	stopChan     chan bool
	mu           sync.RWMutex
	eventStreams []chan MonitorEvent
}

type KafkaMetrics struct {
	BrokerCount    int                   `json:"brokerCount"`
	TopicCount     int                   `json:"topicCount"`
	ConsumerGroups []ConsumerGroupStatus `json:"consumerGroups"`
	ClusterHealth  string                `json:"clusterHealth"`
	LastUpdated    time.Time             `json:"lastUpdated"`
}

type ConsumerGroupStatus struct {
	GroupID string `json:"groupId"`
	Lag     int64  `json:"lag"`
	State   string `json:"state"`
}

type Alert struct {
	Level     string    `json:"level"`
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
}

type MonitorEvent struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
	Time time.Time   `json:"time"`
}

func NewKafkaMonitorService(kafka *KafkaService) *KafkaMonitorService {
	return &KafkaMonitorService{
		kafka:        kafka,
		metrics:      &KafkaMetrics{},
		alerts:       []Alert{},
		stopChan:     make(chan bool),
		eventStreams: make([]chan MonitorEvent, 0),
	}
}

// Start begins monitoring Kafka cluster
func (s *KafkaMonitorService) Start(interval time.Duration) {
	s.ticker = time.NewTicker(interval)

	go func() {
		for {
			select {
			case <-s.ticker.C:
				s.collectMetrics()
			case <-s.stopChan:
				s.ticker.Stop()
				return
			}
		}
	}()

	logger.Info().Msg("Kafka monitoring started")
}

// Stop stops monitoring
func (s *KafkaMonitorService) Stop() {
	if s.ticker != nil {
		s.stopChan <- true
	}
	logger.Info().Msg("Kafka monitoring stopped")
}

// collectMetrics collects Kafka cluster metrics
func (s *KafkaMonitorService) collectMetrics() {
	s.mu.Lock()
	defer s.mu.Unlock()

	topics, err := s.kafka.ListTopics()
	if err != nil {
		logger.Error().Err(err).Msg("Failed to list Kafka topics")
		return
	}

	s.metrics.TopicCount = len(topics)
	s.metrics.LastUpdated = time.Now()
	s.metrics.ClusterHealth = "healthy"

	// Broadcast event to all connected SSE clients
	event := MonitorEvent{
		Type: "metrics_update",
		Data: s.metrics,
		Time: time.Now(),
	}
	s.broadcastEvent(event)
}

// GetMetrics returns current metrics
func (s *KafkaMonitorService) GetMetrics() *KafkaMetrics {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.metrics
}

// GetAlerts returns all alerts
func (s *KafkaMonitorService) GetAlerts() []Alert {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.alerts
}

// Subscribe subscribes to monitor events (for SSE)
func (s *KafkaMonitorService) Subscribe() chan MonitorEvent {
	s.mu.Lock()
	defer s.mu.Unlock()

	ch := make(chan MonitorEvent, 10)
	s.eventStreams = append(s.eventStreams, ch)
	return ch
}

// Unsubscribe unsubscribes from monitor events
func (s *KafkaMonitorService) Unsubscribe(ch chan MonitorEvent) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, stream := range s.eventStreams {
		if stream == ch {
			close(ch)
			s.eventStreams = append(s.eventStreams[:i], s.eventStreams[i+1:]...)
			break
		}
	}
}

// broadcastEvent sends event to all subscribers
func (s *KafkaMonitorService) broadcastEvent(event MonitorEvent) {
	for _, ch := range s.eventStreams {
		select {
		case ch <- event:
		default:
			// Skip if channel is full
		}
	}
}
