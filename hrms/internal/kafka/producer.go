package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"hrms/internal/config"

	"github.com/Shopify/sarama"
	log "github.com/sirupsen/logrus"
)

// Producer interface for Kafka producer
type Producer interface {
	Publish(ctx context.Context, topic string, message interface{}) error
	PublishWithKey(ctx context.Context, topic string, key string, message interface{}) error
	Close() error
}

type producer struct {
	syncProducer sarama.SyncProducer
	cfg          *config.Config
	mu           sync.RWMutex
	closed       bool
}

// NewProducer creates a new Kafka producer with production-ready configuration
func NewProducer(cfg *config.Config) (Producer, error) {
	config := sarama.NewConfig()

	// Producer configuration for reliability
	config.Producer.RequiredAcks = sarama.WaitForAll // Wait for all in-sync replicas to ack
	config.Producer.Retry.Max = cfg.Kafka.Producer.MaxRetries
	config.Producer.Return.Successes = true
	config.Producer.Return.Errors = true

	// Idempotence for exactly-once semantics
	config.Producer.Idempotent = true
	config.Producer.MaxMessageBytes = 10485760 // 10MB max message size

	// Network timeouts
	config.Net.DialTimeout = 30 * time.Second
	config.Net.ReadTimeout = 30 * time.Second
	config.Net.WriteTimeout = 30 * time.Second

	// Metadata refresh
	config.Metadata.Retry.Max = 3
	config.Metadata.Retry.Backoff = 250 * time.Millisecond
	config.Metadata.RefreshFrequency = 10 * time.Minute

	// Set compression based on configuration
	switch cfg.Kafka.Producer.Compression {
	case "snappy":
		config.Producer.Compression = sarama.CompressionSnappy
	case "gzip":
		config.Producer.Compression = sarama.CompressionGZIP
	case "lz4":
		config.Producer.Compression = sarama.CompressionLZ4
	case "zstd":
		config.Producer.Compression = sarama.CompressionZSTD
	default:
		config.Producer.Compression = sarama.CompressionNone
	}

	// Retry backoff
	config.Producer.Retry.Backoff = 100 * time.Millisecond

	// Set client ID for tracking
	config.ClientID = "egov-hrms-producer"
	config.Version = sarama.V2_6_0_0 // Use Kafka 2.6.0 features

	brokers := []string{cfg.Kafka.BootstrapServers}

	log.WithFields(log.Fields{
		"brokers":     brokers,
		"compression": cfg.Kafka.Producer.Compression,
		"maxRetries":  cfg.Kafka.Producer.MaxRetries,
		"idempotent":  config.Producer.Idempotent,
	}).Info("Creating Kafka producer")

	syncProducer, err := sarama.NewSyncProducer(brokers, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create Kafka producer: %w", err)
	}

	log.Info("Kafka producer created successfully")

	return &producer{
		syncProducer: syncProducer,
		cfg:          cfg,
		closed:       false,
	}, nil
}

// Publish publishes a message to Kafka topic
func (p *producer) Publish(ctx context.Context, topic string, message interface{}) error {
	return p.PublishWithKey(ctx, topic, "", message)
}

// PublishWithKey publishes a message to Kafka topic with a specific partition key
func (p *producer) PublishWithKey(ctx context.Context, topic string, key string, message interface{}) error {
	p.mu.RLock()
	if p.closed {
		p.mu.RUnlock()
		return fmt.Errorf("producer is closed")
	}
	p.mu.RUnlock()

	// Marshal message to JSON
	jsonData, err := json.Marshal(message)
	if err != nil {
		log.WithError(err).WithField("topic", topic).Error("Failed to marshal message")
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	// Create producer message
	msg := &sarama.ProducerMessage{
		Topic:     topic,
		Value:     sarama.ByteEncoder(jsonData),
		Timestamp: time.Now(),
	}

	// Add key if provided (for partition ordering)
	if key != "" {
		msg.Key = sarama.StringEncoder(key)
	}

	// Add headers
	msg.Headers = []sarama.RecordHeader{
		{
			Key:   []byte("source"),
			Value: []byte("egov-hrms"),
		},
		{
			Key:   []byte("timestamp"),
			Value: []byte(time.Now().Format(time.RFC3339)),
		},
	}

	// Create context with timeout for publishing
	pubCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// Publish with retry logic
	var partition int32
	var offset int64

	done := make(chan error, 1)
	go func() {
		var publishErr error
		partition, offset, publishErr = p.syncProducer.SendMessage(msg)
		done <- publishErr
	}()

	select {
	case <-pubCtx.Done():
		log.WithFields(log.Fields{
			"topic": topic,
			"error": pubCtx.Err(),
		}).Error("Publish operation timed out")
		return fmt.Errorf("publish timeout: %w", pubCtx.Err())
	case err := <-done:
		if err != nil {
			log.WithError(err).WithFields(log.Fields{
				"topic":       topic,
				"messageSize": len(jsonData),
			}).Error("Failed to publish message to Kafka")
			return fmt.Errorf("failed to publish message: %w", err)
		}
	}

	log.WithFields(log.Fields{
		"topic":       topic,
		"partition":   partition,
		"offset":      offset,
		"messageSize": len(jsonData),
		"hasKey":      key != "",
	}).Debug("Message published to Kafka successfully")

	return nil
}

// Close closes the Kafka producer gracefully
func (p *producer) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed {
		log.Warn("Producer already closed")
		return nil
	}

	log.Info("Closing Kafka producer...")

	// Close with timeout
	done := make(chan error, 1)
	go func() {
		done <- p.syncProducer.Close()
	}()

	select {
	case err := <-done:
		if err != nil {
			log.WithError(err).Error("Error closing Kafka producer")
			p.closed = true
			return err
		}
		p.closed = true
		log.Info("Kafka producer closed successfully")
		return nil
	case <-time.After(10 * time.Second):
		p.closed = true
		log.Warn("Kafka producer close timed out after 10 seconds")
		return fmt.Errorf("producer close timeout")
	}
}
